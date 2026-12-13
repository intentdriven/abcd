package dashboard

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/tailscale"
	coredash "github.com/intentdriven/abcd/internal/core/dashboard"
	"github.com/intentdriven/abcd/internal/gittest"
)

// boardProject is a checkout the board reads, a second checkout of another
// project beside it, and the person's home, all under t.TempDir().
type boardProject struct {
	repo              *gittest.Repo
	home, root, other string
	rootCommit        string
}

func newBoardProject(t *testing.T) boardProject {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	repo := gittest.NewRepo(t)
	repo.Write("README.md", "this project\n")
	repo.Commit("this project's first commit")
	other := gittest.NewRepo(t)
	other.Write("README.md", "another project\n")
	other.Commit("another project's first commit")
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	return boardProject{repo: repo, home: home, root: repo.Root(), other: other.Root(), rootCommit: gittest.RootCommit(t, repo.Root())}
}

func (p boardProject) sources() coredash.Sources {
	return coredash.Sources{Root: p.root, Home: p.home}
}

// startBoardServer is startTestServer with the board's routes served from
// a holder over src.
func startBoardServer(t *testing.T, src coredash.Sources) (*testServer, *boardServer) {
	t.Helper()
	return startBoardServerWith(t, src, nil)
}

// startBoardServerWith is startBoardServer, with tune given the server
// before it serves.
func startBoardServerWith(t *testing.T, src coredash.Sources, tune func(*http.Server)) (*testServer, *boardServer) {
	t.Helper()
	return startBoardServerTuned(t, src, tune, nil)
}

// startBoardServerTuned is startBoardServerWith, with tuneBoard given the
// board's server before it serves too.
func startBoardServerTuned(t *testing.T, src coredash.Sources, tune func(*http.Server), tuneBoard func(*boardServer)) (*testServer, *boardServer) {
	t.Helper()
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := raw.Addr().(*net.TCPAddr).Port
	ts := &testServer{addr: raw.Addr().String(), spy: &handlerSpy{}, seen: &seenSpy{}, nonce: []byte("0123456789abcdef0123456789abcdef")}
	sc := newSelfCheck(ts.nonce, nil)
	ts.gl = newGatedListener([]net.Listener{raw}, newGate(passing().lookup, loopbackPrefixes, sc, ""))
	board := newBoardServer(coredash.NewHolder(src))
	if tuneBoard != nil {
		tuneBoard(board)
	}
	h := newHandler(handlerConfig{name: testName, port: port, self: sc, seen: ts.seen.record, board: board})
	ts.srv = newHTTPServer(h)
	if tune != nil {
		tune(ts.srv)
	}
	go func() { _ = ts.srv.Serve(ts.gl) }()
	t.Cleanup(func() {
		board.stop()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = ts.srv.Shutdown(ctx)
	})
	return ts, board
}

// eventsPath is /events naming b's stream token, as the board's page asks
// for it.
func eventsPath(b *boardServer) string {
	return "/events?" + streamTokenParam + "=" + b.token
}

// openStream opens b's /events on a fresh connection and returns the
// connection once the stream's first event arrived, or nil and the response
// when the server answered with anything but a stream.
func openStream(t *testing.T, addr string, b *boardServer) (net.Conn, *http.Response) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	_, _ = io.WriteString(c, "GET "+eventsPath(b)+" HTTP/1.1\r\nHost: "+testName+"\r\nAccept: text/event-stream\r\n\r\n")
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		c.Close()
		t.Fatalf("no answer to /events: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		c.Close()
		return nil, resp
	}
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "event: generation") {
			_ = c.SetDeadline(time.Time{})
			t.Cleanup(func() { c.Close() })
			return c, resp
		}
	}
	c.Close()
	t.Fatalf("the stream sent no generation: %v", sc.Err())
	return nil, nil
}

// streamWriter is a ResponseWriter a stream can flush, which says when the
// first event was written.
type streamWriter struct {
	mu     sync.Mutex
	header http.Header
	code   int
	buf    bytes.Buffer
	first  chan struct{}
	once   sync.Once
}

func newStreamWriter() *streamWriter {
	return &streamWriter{header: http.Header{}, first: make(chan struct{})}
}

func (w *streamWriter) Header() http.Header { return w.header }
func (w *streamWriter) WriteHeader(code int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.code == 0 {
		w.code = code
	}
}
func (w *streamWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.code == 0 {
		w.code = http.StatusOK
	}
	return w.buf.Write(p)
}
func (w *streamWriter) Flush() { w.once.Do(func() { close(w.first) }) }
func (w *streamWriter) status() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.code
}

func eventsRequest(ctx context.Context, node string) *http.Request {
	r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/events", nil)
	return r.WithContext(context.WithValue(r.Context(), identityKey{}, tailscale.Identity{Node: node}))
}

// TestLiveUpdateConnectionsAreCapped: one device keeps at most four live
// streams open, and the server sixteen in all; a stream past either cap is
// answered 503 at once, and a stream that closes gives its place back (D8).
func TestLiveUpdateConnectionsAreCapped(t *testing.T) {
	p := newBoardProject(t)

	t.Run("four for one device", func(t *testing.T) {
		ts, b := startBoardServer(t, p.sources())
		var open []net.Conn
		for i := 0; i < maxStreamsPerDevice; i++ {
			c, resp := openStream(t, ts.addr, b)
			if c == nil {
				t.Fatalf("stream %d of one device answered %d", i+1, resp.StatusCode)
			}
			open = append(open, c)
		}
		if c, resp := openStream(t, ts.addr, b); c != nil || resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("a fifth stream from one device was let open (answer %v)", resp.StatusCode)
		}
		open[0].Close()
		deadline := time.Now().Add(5 * time.Second)
		for {
			c, resp := openStream(t, ts.addr, b)
			if c != nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("a closed stream never gave its place back (answer %d)", resp.StatusCode)
			}
			time.Sleep(50 * time.Millisecond)
		}
	})

	t.Run("sixteen in all", func(t *testing.T) {
		b := newBoardServer(coredash.NewHolder(p.sources()))
		defer b.stop()
		ctx, cancel := context.WithCancel(context.Background())
		var wg sync.WaitGroup
		for i := 0; i < maxStreams; i++ {
			w := newStreamWriter()
			node := "n" + string(rune('a'+i/maxStreamsPerDevice)) + string(rune('a'+i%maxStreamsPerDevice))
			wg.Add(1)
			go func() { defer wg.Done(); b.serveEvents(w, eventsRequest(ctx, node)) }()
			select {
			case <-w.first:
			case <-time.After(10 * time.Second):
				t.Fatalf("stream %d never opened", i+1)
			}
		}
		w := newStreamWriter()
		// Bounded, so a cap that let it open fails here rather than hangs.
		late, stopLate := context.WithTimeout(context.Background(), 2*time.Second)
		b.serveEvents(w, eventsRequest(late, "a-new-device"))
		stopLate()
		if w.status() != http.StatusServiceUnavailable {
			t.Errorf("a seventeenth stream answered %d, want 503", w.status())
		}
		cancel()
		wg.Wait()
		if !b.take("a-new-device") {
			t.Error("closed streams did not give their places back")
		}
	})
}

// TestALiveStreamOutlastsTheTimeouts: a stream stays open past the server's
// read and write timeouts, which bound one request and one write, not a
// stream's life.
func TestALiveStreamOutlastsTheTimeouts(t *testing.T) {
	p := newBoardProject(t)
	ts, b := startBoardServerWith(t, p.sources(), func(s *http.Server) {
		s.ReadTimeout = 200 * time.Millisecond
		s.WriteTimeout = 200 * time.Millisecond
	})
	c, resp := openStream(t, ts.addr, b)
	if c == nil {
		t.Fatalf("no stream: %d", resp.StatusCode)
	}
	time.Sleep(700 * time.Millisecond)
	_ = c.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	_, err := c.Read(make([]byte, 1))
	var ne net.Error
	if !errors.As(err, &ne) || !ne.Timeout() {
		t.Errorf("the stream ended when the server's timeouts passed: %v", err)
	}
}

// openStreams is how many live streams b holds open.
func openStreams(b *boardServer) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}

// waitStreams waits up to within for b to hold want streams, and says
// whether it came to.
func waitStreams(b *boardServer, want int, within time.Duration) bool {
	deadline := time.Now().Add(within)
	for openStreams(b) != want {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
	return true
}

// TestAStreamNobodyReadsGivesItsPlaceBack: a page that opens a stream and
// then reads nothing fills its connection's buffers with the stream's
// writes; the next write then waits, and each write's own bound ends the
// stream, so its place comes back. Both ends' buffers are made small and
// the keep-alive quick, so the buffers fill in moments.
func TestAStreamNobodyReadsGivesItsPlaceBack(t *testing.T) {
	p := newBoardProject(t)
	var shrunk atomic.Bool
	ts, b := startBoardServerTuned(t, p.sources(), func(s *http.Server) {
		next := s.ConnContext
		s.ConnContext = func(ctx context.Context, c net.Conn) context.Context {
			if ic, ok := c.(*identConn); ok {
				if tc, ok := ic.Conn.(*net.TCPConn); ok && tc.SetWriteBuffer(4096) == nil {
					shrunk.Store(true)
				}
			}
			return next(ctx, c)
		}
	}, func(b *boardServer) {
		b.keepAlive = time.Millisecond
		b.writeTimeout = 200 * time.Millisecond
	})
	d := net.Dialer{Control: func(_, _ string, rc syscall.RawConn) error {
		var serr error
		if err := rc.Control(func(fd uintptr) {
			serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 4096)
		}); err != nil {
			return err
		}
		return serr
	}}
	c, err := d.Dial("tcp", ts.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if _, err := io.WriteString(c, "GET "+eventsPath(b)+" HTTP/1.1\r\nHost: "+testName+"\r\nAccept: text/event-stream\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	// The page reads the answer's head, which the stream sends only once it
	// holds its place, and then reads nothing more.
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("the stream never opened: %v %v", resp, err)
	}
	if !shrunk.Load() {
		t.Fatal("the server's side of the connection was not made small")
	}
	if !waitStreams(b, 0, 30*time.Second) {
		t.Fatal("a stream nobody read still held its place thirty seconds on")
	}
}

// TestStoppingTheBoardEndsItsStreams: the server's shutdown stops the board
// first, which ends every open stream, so the shutdown is not left waiting
// on a stream that never goes idle and each stream's place comes back.
func TestStoppingTheBoardEndsItsStreams(t *testing.T) {
	p := newBoardProject(t)
	ts, b := startBoardServer(t, p.sources())
	c, err := net.Dial("tcp", ts.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.WriteString(c, "GET "+eventsPath(b)+" HTTP/1.1\r\nHost: "+testName+"\r\nAccept: text/event-stream\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("no stream: %v %v", resp, err)
	}
	br := bufio.NewReader(resp.Body)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("the stream sent no generation: %v", err)
		}
		if strings.HasPrefix(line, "event: generation") {
			break
		}
	}

	b.stop()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := ts.srv.Shutdown(ctx); err != nil {
		t.Errorf("the shutdown waited on an open stream: %v", err)
	}
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.Copy(io.Discard, br); err != nil {
		t.Errorf("the stream did not end when the board stopped: %v", err)
	}
	if !waitStreams(b, 0, 5*time.Second) {
		t.Error("a stream the stop ended still holds its place")
	}
}

// streamAnswer is the status a request for path with headers is answered
// with, on a connection of its own closed at once after.
func streamAnswer(t *testing.T, addr, path, headers string) int {
	t.Helper()
	code, _ := streamHead(t, addr, path, headers)
	return code
}

// streamHead is streamAnswer with the first bytes of the answer's body.
func streamHead(t *testing.T, addr, path, headers string) (int, string) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.WriteString(c, "GET "+path+" HTTP/1.1\r\nHost: "+testName+"\r\n"+headers+"\r\n"); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatalf("no answer with %q: %v", headers, err)
	}
	buf := make([]byte, 512)
	n, _ := resp.Body.Read(buf)
	return resp.StatusCode, string(buf[:n])
}

// TestTheStreamAsksForTheTokenTheBoardHandsItsPage: the board model names
// this server's stream token, new at every start; a stream request that
// names no token, a wrong one, or the token of a server started earlier is
// refused and takes no place, and one naming the token is answered. The
// token appears in no refusal and in nothing the stream sends.
func TestTheStreamAsksForTheTokenTheBoardHandsItsPage(t *testing.T) {
	p := newBoardProject(t)
	earlierTS, earlier := startBoardServer(t, p.sources())
	earlierToken := boardToken(t, earlierTS.addr)
	if earlierToken != earlier.token || len(earlierToken) < 22 {
		t.Fatalf("the board names the token %q, want the server's own of at least 128 bits", earlierToken)
	}
	ts, b := startBoardServer(t, p.sources())
	token := boardToken(t, ts.addr)
	if token == earlierToken {
		t.Fatal("two starts drew the same token")
	}
	const stream = "Accept: text/event-stream\r\n"
	wrong := []byte(token)
	wrong[len(wrong)-1] ^= 1
	for name, path := range map[string]string{
		"no token":               "/events",
		"an empty token":         "/events?" + streamTokenParam + "=",
		"a wrong token":          "/events?" + streamTokenParam + "=" + string(wrong),
		"a token cut short":      "/events?" + streamTokenParam + "=" + token[:len(token)-1],
		"an earlier start's":     "/events?" + streamTokenParam + "=" + earlierToken,
		"the token, another key": "/events?other=" + token,
	} {
		code, body := streamHead(t, ts.addr, path, stream)
		if code != http.StatusForbidden {
			t.Errorf("%s: answered %d, want 403", name, code)
		}
		if strings.Contains(body, token) {
			t.Errorf("%s: the refusal names the token", name)
		}
	}
	if n := openStreams(b); n != 0 {
		t.Errorf("refused requests hold %d places", n)
	}
	code, body := streamHead(t, ts.addr, eventsPath(b), stream)
	if code != http.StatusOK || !strings.Contains(body, "event: generation") {
		t.Fatalf("the board's token: answered %d, %q", code, body)
	}
	if strings.Contains(body, token) {
		t.Error("the stream sends its token")
	}
}

// TestTheBoardNamesTheTokenOnce: whatever the model's shape (a model as
// the snapshot writes it, one indented, an empty object, one that already
// names a token, or a body that is no object at all), the answer is valid
// JSON naming this server's token exactly once, and keeps every field of a
// model that is an object.
func TestTheBoardNamesTheTokenOnce(t *testing.T) {
	const token = "TOKENABCDEFGHIJKLMNOPQRSTU"
	for name, model := range map[string]string{
		"a model":                   `{"schema":1,"status":{"tiles":[]}}`,
		"an indented model":         "{\n  \"schema\": 1,\n  \"status\": {\n    \"tiles\": []\n  }\n}\n",
		"an empty object":           `{}`,
		"a model naming a token":    `{"stream_token":"OLD","schema":1}`,
		"an empty body":             ``,
		"an array":                  `[1,2]`,
		"a string":                  `"text"`,
		"null":                      `null`,
		"a body that is not JSON":   `{"schema":`,
		"an object with whitespace": " \t{ }\n",
	} {
		out := withStreamToken([]byte(model), token)
		if !json.Valid(out) {
			t.Errorf("%s: the answer is not valid JSON: %q", name, out)
			continue
		}
		if n := strings.Count(string(out), `"stream_token"`); n != 1 {
			t.Errorf("%s: the answer names stream_token %d times: %q", name, n, out)
		}
		var got map[string]json.RawMessage
		if err := json.Unmarshal(out, &got); err != nil || string(got["stream_token"]) != `"`+token+`"` {
			t.Errorf("%s: the answer does not name the token as stream_token: %q", name, out)
			continue
		}
		var in map[string]json.RawMessage
		if json.Unmarshal([]byte(model), &in) == nil {
			for k := range in {
				if _, ok := got[k]; !ok {
					t.Errorf("%s: the answer lost the model's field %q", name, k)
				}
			}
		}
	}
}

// TestTheSharedModelNeverHoldsTheToken: the board's answer names the
// server's token, and the snapshot every viewer shares, its model's bytes
// and the board they decode to, never does, however often it is served.
func TestTheSharedModelNeverHoldsTheToken(t *testing.T) {
	p := newBoardProject(t)
	ts, b := startBoardServer(t, p.sources())
	for range 3 {
		if got := boardToken(t, ts.addr); got != b.token {
			t.Fatalf("the board named %q, want the server's token", got)
		}
	}
	model := b.holder.Current(context.Background()).BoardJSON()
	if strings.Contains(string(model), "stream_token") || strings.Contains(string(model), b.token) {
		t.Errorf("the shared model holds the stream token: %s", model)
	}
	var board map[string]json.RawMessage
	if err := json.Unmarshal(model, &board); err != nil {
		t.Fatal(err)
	}
	if _, ok := board["stream_token"]; ok {
		t.Error("the shared board decodes with a stream token")
	}
}

// boardToken is the stream token the board model at addr names.
func boardToken(t *testing.T, addr string) string {
	t.Helper()
	var m struct {
		Token  *string         `json:"stream_token"`
		Status json.RawMessage `json:"status"`
	}
	if err := json.Unmarshal([]byte(body(t, parse(t, exchange(t, addr, get("/board.json", testName))))), &m); err != nil {
		t.Fatal(err)
	}
	if m.Token == nil || len(m.Status) == 0 {
		t.Fatalf("the board model names no stream token beside its status row")
	}
	return *m.Token
}

// TestOnlyTheBoardsPageOpensTheStream: where a browser adds fetch metadata,
// the board's own page opens its stream from its own origin as a
// subresource, and that is answered; a request another site started, one a
// person started outside the page, and a page opened on the stream itself
// are refused, though each asks for the stream, and take no place.
func TestOnlyTheBoardsPageOpensTheStream(t *testing.T) {
	p := newBoardProject(t)
	ts, b := startBoardServer(t, p.sources())
	const stream = "Accept: text/event-stream\r\n"
	for name, headers := range map[string]string{
		"another site":                "Sec-Fetch-Site: cross-site\r\nSec-Fetch-Mode: cors\r\nSec-Fetch-Dest: empty\r\n",
		"a sibling site":              "Sec-Fetch-Site: same-site\r\nSec-Fetch-Mode: cors\r\nSec-Fetch-Dest: empty\r\n",
		"a person outside the page":   "Sec-Fetch-Site: none\r\nSec-Fetch-Mode: navigate\r\nSec-Fetch-Dest: document\r\n",
		"a navigation from elsewhere": "Sec-Fetch-Site: cross-site\r\nSec-Fetch-Mode: navigate\r\nSec-Fetch-Dest: document\r\n",
		"a page on the stream itself": "Sec-Fetch-Site: same-origin\r\nSec-Fetch-Mode: navigate\r\nSec-Fetch-Dest: document\r\n",
		"a document, no site named":   "Sec-Fetch-Dest: document\r\n",
	} {
		if got := streamAnswer(t, ts.addr, eventsPath(b), stream+headers); got != http.StatusForbidden {
			t.Errorf("%s: answered %d, want 403", name, got)
		}
	}
	if n := openStreams(b); n != 0 {
		t.Errorf("refused requests hold %d places", n)
	}
	page := stream + "Sec-Fetch-Site: same-origin\r\nSec-Fetch-Mode: cors\r\nSec-Fetch-Dest: empty\r\n"
	if got := streamAnswer(t, ts.addr, eventsPath(b), page); got != http.StatusOK {
		t.Errorf("the board's own page: answered %d, want 200", got)
	}
}

// TestTheStreamIsOpenedOnlyAsAStreamFromItsOwnOrigin: with no fetch
// metadata, as a browser sends to the dashboard's plain-http address, a
// request that does not ask for an event stream (a page opened on the
// address asks for a document) and one an EventSource of another origin
// sends, naming that origin, are refused and take no place; the page's own
// request, asking for the stream with no Origin or its own, is answered.
func TestTheStreamIsOpenedOnlyAsAStreamFromItsOwnOrigin(t *testing.T) {
	p := newBoardProject(t)
	ts, b := startBoardServer(t, p.sources())
	_, port, err := net.SplitHostPort(ts.addr)
	if err != nil {
		t.Fatal(err)
	}
	own := "http://" + testName + ":" + port
	const stream = "Accept: text/event-stream\r\n"
	for name, headers := range map[string]string{
		"a page opened on the address":    "Accept: text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8\r\n",
		"anything at all":                 "Accept: */*\r\n",
		"no Accept":                       "",
		"a stream type inside another":    "Accept: text/event-streamer\r\n",
		"another origin":                  stream + "Origin: http://elsewhere.example\r\n",
		"the same name on another port":   stream + "Origin: http://" + testName + ":1\r\n",
		"the same name and port, https":   stream + "Origin: https://" + testName + ":" + port + "\r\n",
		"an opaque origin":                stream + "Origin: null\r\n",
		"its own origin, asking for html": "Accept: text/html\r\nOrigin: " + own + "\r\n",
	} {
		if got := streamAnswer(t, ts.addr, eventsPath(b), headers); got != http.StatusForbidden {
			t.Errorf("%s: answered %d, want 403", name, got)
		}
	}
	if n := openStreams(b); n != 0 {
		t.Errorf("refused requests hold %d places", n)
	}
	for name, headers := range map[string]string{
		"the page, no Origin":           stream,
		"the page, its own origin":      stream + "Origin: " + own + "\r\n",
		"the page, with a charset":      "Accept: text/event-stream; charset=utf-8\r\n",
		"the page, the name's last dot": stream + "Origin: http://" + testName + ".:" + port + "\r\n",
	} {
		if got := streamAnswer(t, ts.addr, eventsPath(b), headers); got != http.StatusOK {
			t.Errorf("%s: answered %d, want 200", name, got)
		}
	}
}

// TestNoResponseCarriesAPathOrASecret, at the server: what every route
// answers carries no path of the checkout or the home, no root commit and no
// secret, with a second checkout of another project on the same computer.
func TestNoResponseCarriesAPathOrASecret(t *testing.T) {
	p := newBoardProject(t)
	token := "ghp_" + strings.Repeat("Z9", 18)
	p.repo.Git("checkout", "-q", "-b", "feature-"+token)
	ts, b := startBoardServer(t, p.sources())
	var bodies []string
	for _, path := range []string{"/board.json", "/board.json?fresh=1", "/nowhere"} {
		resp := parse(t, exchange(t, ts.addr, get(path, testName)))
		bodies = append(bodies, body(t, resp))
	}
	c, _ := openStream(t, ts.addr, b)
	if c == nil {
		t.Fatal("no stream")
	}
	if !strings.Contains(bodies[0], `"status"`) {
		t.Fatalf("the board read no status row: %s", bodies[0])
	}
	bad := []string{p.root, p.home, p.other, p.rootCommit, token}
	for _, dir := range []string{p.root, p.home, p.other} {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			bad = append(bad, real)
		}
	}
	for i, b := range bodies {
		for _, s := range bad {
			if strings.Contains(b, s) {
				t.Errorf("response %d carries %q", i, s)
			}
		}
	}
}

// TestNoRouteReadsTranscripts: the route table is fixed, and no route's
// answer carries a session transcript's words, from the person's store or
// the checkout's local tier.
func TestNoRouteReadsTranscripts(t *testing.T) {
	p := newBoardProject(t)
	const canary = "transcript-canary-words"
	for _, dir := range []string{
		abcdhome.Path(p.home, "transcripts", p.rootCommit, "records"),
		filepath.Join(p.root, ".abcd", ".work.local", "transcripts"),
	} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(`{"text":"`+canary+`"}`+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ts, board := startBoardServer(t, p.sources())
	var paths []string
	for path := range routeTable(handlerConfig{board: board}) {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	want := []string{"/", "/board.json", "/dashboard.css", "/dashboard.js", "/events", "/self-check"}
	if !slices.Equal(paths, want) {
		t.Errorf("the route table holds %q, want %q", paths, want)
	}
	for _, path := range paths {
		if path == "/events" {
			continue
		}
		if b := exchange(t, ts.addr, get(path, testName)); bytes.Contains(b, []byte(canary)) {
			t.Errorf("%s carries a transcript's words", path)
		}
	}
}

// TestOneSnapshotServesEveryViewer, at the server: many devices reading the
// board at once all read the one snapshot, byte for byte.
func TestOneSnapshotServesEveryViewer(t *testing.T) {
	p := newBoardProject(t)
	ts, _ := startBoardServer(t, p.sources())
	got := make([]string, 12)
	var wg sync.WaitGroup
	for i := range got {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got[i] = string(exchange(t, ts.addr, get("/board.json", testName)))
		}(i)
	}
	wg.Wait()
	first := ""
	for i, raw := range got {
		resp := parse(t, []byte(raw))
		b := body(t, resp)
		if resp.StatusCode != http.StatusOK || b == "" {
			t.Fatalf("viewer %d: %d %q", i, resp.StatusCode, b)
		}
		if first == "" {
			first = b
		} else if b != first {
			t.Errorf("viewer %d read another board", i)
		}
	}
}

// TestLiveRefreshIsARead, at the server: Live's refresh answers the board,
// a write to the board is refused, and the checkout and the home are as they
// were.
func TestLiveRefreshIsARead(t *testing.T) {
	p := newBoardProject(t)
	ts, _ := startBoardServer(t, p.sources())
	_ = exchange(t, ts.addr, get("/board.json", testName))
	before := map[string]map[string]string{"checkout": hashTree(t, p.root), "home": hashTree(t, p.home)}
	for i := 0; i < 3; i++ {
		resp := parse(t, exchange(t, ts.addr, get("/board.json?fresh=1", testName)))
		if resp.StatusCode != http.StatusOK || !strings.Contains(body(t, resp), `"status"`) {
			t.Fatalf("refresh %d answered %d", i+1, resp.StatusCode)
		}
	}
	post := "POST /board.json?fresh=1 HTTP/1.1\r\nHost: " + testName + "\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"
	if resp := parse(t, exchange(t, ts.addr, post)); resp.StatusCode == http.StatusOK {
		t.Error("a POST to the board was answered as a read")
	}
	after := map[string]map[string]string{"checkout": hashTree(t, p.root), "home": hashTree(t, p.home)}
	for name := range before {
		if len(before[name]) != len(after[name]) {
			t.Errorf("the refresh changed the %s's entries", name)
		}
		for path, v := range before[name] {
			if after[name][path] != v {
				t.Errorf("the refresh changed %s in the %s", filepath.Base(path), name)
			}
		}
	}
}

// hashTree is every entry under root with its mode and content hash.
func hashTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		v := info.Mode().String() + " " + info.ModTime().String()
		if info.Mode().IsRegular() {
			data, _ := os.ReadFile(path)
			sum := sha256.Sum256(data)
			v += " " + string(sum[:])
		}
		out[path] = v
		return nil
	})
	return out
}
