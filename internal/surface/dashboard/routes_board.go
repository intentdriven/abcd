package dashboard

// routes_board.go — the board model and its live stream (spc-2610040741034208
// step 11): `GET /board.json`, the model every admitted device reads from the
// one snapshot (D18), with `?fresh=1` as Live's refresh, a read rate-limited
// for the whole server (D26); and `GET /events`, one stream per page that
// says when the snapshot's generation moves, capped at 16 open and four per
// device (D8). Both sit behind the gate, the host check and the identity
// check, so a connection the gate refused never reaches the snapshot.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	coredash "github.com/intentdriven/abcd/internal/core/dashboard"
)

// The live stream's limits (D8).
const (
	maxStreams          = 16
	maxStreamsPerDevice = 4
	// streamKeepAlive is how often a quiet stream sends a comment, so a page
	// whose connection died is found by the next write.
	streamKeepAlive = 25 * time.Second
	// streamWriteTimeout bounds each write to a stream: the server's write
	// timeout is lifted for a stream as a whole, never for one write.
	streamWriteTimeout = 10 * time.Second
	// streamRetryMillis is how long a page waits before it opens a stream
	// again.
	streamRetryMillis = 5000
)

// boardServer answers the board's two routes from one holder.
type boardServer struct {
	holder *coredash.Holder

	mu       sync.Mutex
	open     int
	byDevice map[string]int

	// done ends every open stream when the server shuts down.
	done     chan struct{}
	stopOnce sync.Once

	// keepAlive and writeTimeout are streamKeepAlive and
	// streamWriteTimeout, set before the server serves; a test shortens
	// them.
	keepAlive, writeTimeout time.Duration

	// token is this server's stream token: drawn when the server starts,
	// held only in memory, handed to the board's own page in the model it
	// reads, and asked of every stream that page opens. It is written
	// nowhere else.
	token string
}

func newBoardServer(h *coredash.Holder) *boardServer {
	return &boardServer{holder: h, byDevice: map[string]int{}, done: make(chan struct{}),
		keepAlive: streamKeepAlive, writeTimeout: streamWriteTimeout, token: rand.Text()}
}

// streamTokenParam is the query parameter the page names the token in.
const streamTokenParam = "token"

// tokenMatches reports whether r names this server's stream token,
// compared in constant time.
func (b *boardServer) tokenMatches(r *http.Request) bool {
	got := r.URL.Query().Get(streamTokenParam)
	return got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(b.token)) == 1
}

// withStreamToken is the board model with the server's stream token in its
// field stream_token, once, in a fresh slice. The snapshot's model is every
// viewer's and the token this server's, so it is added here, on the way
// out, and the model itself never holds it. A model that is not a JSON
// object is answered as an object holding the token alone, so the page
// still learns it.
func withStreamToken(model []byte, token string) []byte {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(model, &fields); err != nil || fields == nil {
		fields = map[string]json.RawMessage{}
	}
	field, err := json.Marshal(token)
	if err != nil {
		return []byte("{}")
	}
	fields["stream_token"] = field
	out, err := json.Marshal(fields)
	if err != nil {
		return []byte("{}")
	}
	return out
}

// stop ends every open stream; the server's shutdown calls it.
func (b *boardServer) stop() { b.stopOnce.Do(func() { close(b.done) }) }

// take reserves a stream for device, false past either cap.
func (b *boardServer) take(device string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.open >= maxStreams || b.byDevice[device] >= maxStreamsPerDevice {
		return false
	}
	b.open++
	b.byDevice[device]++
	return true
}

// give returns device's stream.
func (b *boardServer) give(device string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.open--
	if b.byDevice[device]--; b.byDevice[device] <= 0 {
		delete(b.byDevice, device)
	}
}

// serveBoard answers `/board.json`: the current snapshot's model, or with
// `?fresh=1` the snapshot Live's refresh rebuilds, at most once every five
// seconds for the whole server. Either way it reads; nothing in the project
// changes.
func (b *boardServer) serveBoard(w http.ResponseWriter, r *http.Request) {
	var snap *coredash.Snapshot
	if r.URL.Query().Get("fresh") == "1" {
		snap, _ = b.holder.Fresh(r.Context())
	} else {
		snap = b.holder.Current(r.Context())
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(withStreamToken(snap.BoardJSON(), b.token))
}

// fromTheBoardsPage reports whether r may open a live stream: only the
// board's own page, from its own origin, opening the stream as a
// subresource, is answered. A stream holds one of its device's few places
// for as long as it stays open, so neither a request another site started
// nor a page opened on the stream itself may take one.
//
// An EventSource always asks for text/event-stream, and a page opened on the
// address asks for a document, so Accept must name the stream. An Origin
// that is sent must be the dashboard's own, http://name:port: an
// EventSource from another origin always sends its own. Where a browser
// adds fetch metadata (an https or loopback address, not the plain-http
// tailnet one the dashboard is served on), the site must be the same origin
// and the destination not a document as well.
func fromTheBoardsPage(r *http.Request, name string, port int) bool {
	if !acceptsEventStream(r.Header.Values("Accept")) {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" && !isOwnOrigin(origin, name, port) {
		return false
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return false
	}
	return r.Header.Get("Sec-Fetch-Dest") != "document"
}

// acceptsEventStream reports whether an Accept header names
// text/event-stream as a media range of its own, parameters aside.
func acceptsEventStream(values []string) bool {
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			mt, _, _ := strings.Cut(part, ";")
			if strings.EqualFold(strings.TrimSpace(mt), "text/event-stream") {
				return true
			}
		}
	}
	return false
}

// isOwnOrigin reports whether origin is the dashboard's own:
// http://name:port, the name compared as the host check compares it.
func isOwnOrigin(origin, name string, port int) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	want := strings.ToLower(strings.TrimSuffix(name, "."))
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".") == want && u.Port() == strconv.Itoa(port)
}

// serveEvents answers `/events`: a stream of server-sent events, one
// `changed` event each time the snapshot's generation moves, naming the
// generation and the sections whose part changed. A device past four open
// streams, or the server past sixteen, is answered 503, and its page falls
// back to fetching the model when it comes to the foreground.
func (b *boardServer) serveEvents(w http.ResponseWriter, r *http.Request) {
	id, ok := identityFrom(r.Context())
	if !ok {
		panic(http.ErrAbortHandler)
	}
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "text/event-stream")
		return
	}
	if !b.take(id.Node) {
		w.Header().Set("Retry-After", "30")
		http.Error(w, "too many live updates are open", http.StatusServiceUnavailable)
		return
	}
	defer b.give(id.Node)

	rc := http.NewResponseController(w)
	// The server's read timeout bounds a request's arrival, not a stream's
	// life: left standing, it would end the stream when it passed. A stream
	// that has died is found by the next write instead.
	if err := rc.SetReadDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return
	}
	changes, unsubscribe := b.holder.Subscribe()
	defer unsubscribe()
	gen := b.holder.Current(r.Context()).Generation()

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	write := func(msg string) bool {
		if err := rc.SetWriteDeadline(time.Now().Add(b.writeTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return false
		}
		if _, err := fmt.Fprint(w, msg); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !write(fmt.Sprintf("retry: %d\nevent: generation\ndata: {\"generation\":%d}\n\n", streamRetryMillis, gen)) {
		return
	}
	keepAlive := time.NewTicker(b.keepAlive)
	defer keepAlive.Stop()
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-b.done:
			return
		case c := <-changes:
			data, err := json.Marshal(c)
			if err != nil || !write("event: changed\ndata: "+string(data)+"\n\n") {
				return
			}
		case <-keepAlive.C:
			if !write(": still here\n\n") {
				return
			}
		}
	}
}
