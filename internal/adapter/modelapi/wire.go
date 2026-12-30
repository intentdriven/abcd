package modelapi

// wire.go is the part of a call's network path every adapter shares
// (spc-2612081304326083 step 3): the redirect-refusing client, the call's
// limits (a total cap, a first-byte limit, an idle limit between reads and,
// on a stream, an event limit between events), the bounded read of a failed
// call's body, and the one wording of a call that ended without an answer.
// A protocol's adapter keeps its own endpoint, headers and answer shape, and
// reaches these through a Wire it builds from its own fields.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/intentdriven/abcd/internal/termsafe"
)

// MaxErrorBodyBytes bounds how much of a failed call's body is read at all;
// a body longer than this is reported as cut off and not quoted.
const MaxErrorBodyBytes = 16 << 10

// ErrRedirect is what a client NewHTTPClient made answers a redirect with.
var ErrRedirect = errors.New("redirect refused")

// ErrStreamTooLarge ends a read past a Capped reader's allowance.
var ErrStreamTooLarge = errors.New("stream too large")

// The causes a call's limits cancel it with, read back by CallError.
var (
	errFirstByte = errors.New("first-byte limit")
	errIdle      = errors.New("idle limit")
	errEvents    = errors.New("event limit")
	errTotal     = errors.New("total limit")
	// errErrorBody ends the read of a failed call's body; the status is
	// reported whatever arrived.
	errErrorBody = errors.New("error-body limit")
)

// NewHTTPClient is the client every adapter sends a call through. The base
// URL is pinned: a redirect, to this host or another, is never followed, so
// the key and the brief go only where the block says; the client answers one
// with ErrRedirect. It has no Timeout, which would bound a whole streamed
// answer as one deadline: a call is bounded by its Limits, through the
// request's context.
func NewHTTPClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return ErrRedirect },
	}
}

// Reach is how far the checks an adapter makes before its call got with the
// provider, which a call that then never connects reports.
type Reach int

const (
	// ReachedNothing: no check connected, so nothing left this machine.
	ReachedNothing Reach = iota
	// ReachedKey: a check connected (a model listing), so the key, where
	// there is one, may have left this machine.
	ReachedKey
	// ReachedBrief: a check carried the brief to the provider (a size
	// count).
	ReachedBrief
)

// Limits is one call's bounds, applied through its request's context: the
// total cap as the context's deadline, and one timer that first waits for the
// answer's first byte and then, re-armed by every read that returns one,
// bounds the silence between reads. A stream is bounded besides by the time
// between two of its events (WatchEvents), because a keep-alive comment is a
// read but not an answer. Whichever fires cancels the request, and net/http
// then closes the connection, so the server sees the client go.
type Limits struct {
	parent context.Context
	ctx    context.Context
	cancel context.CancelCauseFunc
	total  context.CancelFunc
	timer  *time.Timer
	idle   time.Duration
	begun  atomic.Bool
	// reached records how far the checks made before the call got with the
	// provider: one that connected means the key, and the brief a count
	// carries, may have left this machine, so the call is then never
	// reported unreachable.
	reached Reach
	// quiet bounds the time between two events of a stream, and progress
	// records that one arrived. Both are nil and false outside a stream.
	quiet    *time.Timer
	events   time.Duration
	progress atomic.Bool
	// held says the caller holds the call to its first-byte wait
	// (HoldForAnswer). sentAt and firstByte are when the brief was sent and
	// how long its first byte is waited for; first is how long a held call's
	// first event is given, where that is longer than events.
	held      bool
	sentAt    time.Time
	firstByte time.Duration
	first     time.Duration
}

type heldKey struct{}

// HoldForAnswer is ctx for a call whose first-byte wait is to hold until the
// answer begins: a provider that sends its headers or a keep-alive and then
// says nothing is not ended sooner by the limit between reads or between a
// stream's events. A call made without it keeps those limits as they are,
// whatever its first-byte wait.
func HoldForAnswer(ctx context.Context) context.Context {
	return context.WithValue(ctx, heldKey{}, true)
}

// Held reports whether ctx is HoldForAnswer's.
func Held(ctx context.Context) bool {
	held, _ := ctx.Value(heldKey{}).(bool)
	return held
}

// rest is what is left of a held call's wait for an answer.
func (l *Limits) rest() time.Duration {
	if !l.held {
		return 0
	}
	return time.Until(l.sentAt.Add(l.firstByte))
}

// StartLimits starts a call's total cap under parent; idle is the silence
// allowed between two reads once the answer has begun. The first-byte limit
// starts when the brief is sent (Send), so checks made before it are spent
// inside the total cap and never added to it. Stop releases them.
func StartLimits(parent context.Context, total, idle time.Duration) *Limits {
	l := &Limits{parent: parent, idle: idle, held: Held(parent)}
	ctx, cancel := context.WithCancelCause(parent)
	l.ctx, l.total = context.WithTimeoutCause(ctx, total, errTotal)
	l.cancel = cancel
	return l
}

// Context is the call's own context: every request of the call is made with
// it, so whichever limit ends the call cancels the request.
func (l *Limits) Context() context.Context { return l.ctx }

// SetReached records how far the checks before the call got with the
// provider.
func (l *Limits) SetReached(r Reach) { l.reached = r }

// Send starts the first-byte limit: the brief is about to be sent, and the
// answer's first byte is waited for no longer than firstByte.
func (l *Limits) Send(firstByte time.Duration) {
	l.sentAt, l.firstByte = time.Now(), firstByte
	l.timer = time.AfterFunc(firstByte, func() {
		if l.begun.Load() {
			l.cancel(errIdle)
			return
		}
		l.cancel(errFirstByte)
	})
}

// alive records that the server sent something, and re-arms the idle limit.
func (l *Limits) alive() {
	l.begun.Store(true)
	silence := l.idle
	if l.quiet != nil && !l.progress.Load() {
		silence = max(silence, l.rest())
	}
	l.timer.Reset(silence)
}

// WatchEvents starts the event limit: a stream that sends no event for d, its
// keep-alive comments not counting, is ended. The first event of a held call
// has whatever remains of its first-byte wait where that is longer than d.
func (l *Limits) WatchEvents(d time.Duration) {
	l.events = d
	first := d
	if rest := l.rest(); rest > d {
		first, l.first = rest, l.firstByte
	}
	l.quiet = time.AfterFunc(first, func() { l.cancel(errEvents) })
}

// Event records that the stream sent an event, and re-arms the event limit.
func (l *Limits) Event() {
	// The first event ends a held call's longer silence.
	if !l.progress.Swap(true) && l.held {
		l.timer.Reset(l.idle)
	}
	l.quiet.Reset(l.events)
}

// ours reports whether cause is one of the call's own limits, rather than the
// caller's context ending.
func ours(cause error) bool {
	switch cause {
	case errFirstByte, errIdle, errEvents, errTotal, errErrorBody:
		return true
	}
	return false
}

// Stop releases the call's limits, cancelling its request if it is still
// open.
func (l *Limits) Stop() {
	if l.timer != nil {
		l.timer.Stop()
	}
	if l.quiet != nil {
		l.quiet.Stop()
	}
	l.total()
	l.cancel(nil)
}

// Body is the answer's body r, each read that returns a byte counted as the
// server being alive: a chunk, or a keep-alive comment between chunks. Send
// must have been called first.
func (l *Limits) Body(r io.Reader) io.Reader { return &liveBody{r: r, l: l} }

type liveBody struct {
	r io.Reader
	l *Limits
}

func (b *liveBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if n > 0 {
		b.l.alive()
	}
	return n, err
}

// Capped is r refusing, with ErrStreamTooLarge, to read past n bytes.
func Capped(r io.Reader, n int64) io.Reader { return &capped{r: r, left: n} }

type capped struct {
	r    io.Reader
	left int64
}

func (c *capped) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, ErrStreamTooLarge
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	return n, err
}

// EventStream reports whether a response's content type is an event stream.
func EventStream(contentType string) bool {
	mt, _, err := mime.ParseMediaType(contentType)
	return err == nil && mt == "text/event-stream"
}

// Wire is what an adapter's errors are worded from: its prefix, the pinned
// host, the scrub of its key, and the limits its calls run under (as the
// adapter holds them, so a refusal names the limit that ended the call).
type Wire struct {
	// Prefix starts every error ("openaiapi"), so a reader sees which
	// adapter refused.
	Prefix   string
	Host     string
	Scrubber Scrubber
	// Total, FirstByte and Idle are the limits StartLimits and Send were
	// given; ErrorWait bounds the read of a failed call's body.
	Total, FirstByte, Idle, ErrorWait time.Duration
}

// Fail is every error an adapter returns: prefixed, and scrubbed of the key
// a last time, whatever built it.
func (w Wire) Fail(msg string) error {
	return errors.New(w.Prefix + ": " + w.Scrubber.Scrub(msg))
}

// noAnswerError is a scrubbed refusal for a call that never connected:
// ErrNoAnswer, with ErrUnreachable or ErrBriefCounted beside it as before
// says.
type noAnswerError struct {
	msg    string
	before Reach
}

func (e *noAnswerError) Error() string { return e.msg }
func (e *noAnswerError) Unwrap() []error {
	// The message is ReachFailure's.
	wraps := []error{ErrNoAnswer, ErrTransportWords}
	switch e.before {
	case ReachedNothing:
		return append(wraps, ErrUnreachable)
	case ReachedBrief:
		return append(wraps, ErrBriefCounted)
	}
	return wraps
}

// ErrTransportWords is what a call's error wraps when its message holds a
// transport fault in the transport's own words, which the other end or the way
// there may have chosen: a certificate's names, a proxy's status. A caller that
// repeats it marks it as not abcd's.
var ErrTransportWords = errors.New("modelapi: the fault is said in the transport's own words")

// transportError is such a fault, its wording kept.
type transportError struct{ error }

func (transportError) Is(target error) bool { return target == ErrTransportWords }

// ErrFirstByteLimit is what a call's error wraps when a time limit ended it
// before its answer began, whichever limit that was, for a caller that says
// how the wait for an answer is set.
var ErrFirstByteLimit = errors.New("modelapi: no answer began within the time limit")

// ErrRefusedBeforeCall is what a call's error wraps when a check made before
// the call turned it down, so no call that a provider charges for was made.
var ErrRefusedBeforeCall = errors.New("modelapi: refused before the call")

// refusedBeforeCall is such a refusal, its wording kept.
type refusedBeforeCall struct{ error }

func (refusedBeforeCall) Is(target error) bool { return target == ErrRefusedBeforeCall }

// Unwrap is the refusal itself, so the mark hides nothing of it.
func (r refusedBeforeCall) Unwrap() error { return r.error }

// RefusedBeforeCall marks err as a refusal made before the call.
func RefusedBeforeCall(err error) error { return refusedBeforeCall{err} }

// firstByteError is such a refusal, its wording kept.
type firstByteError struct{ error }

func (firstByteError) Is(target error) bool { return target == ErrFirstByteLimit }

// CallError is a call that ended without an answer: refused, cancelled,
// never connected, or ended by one of its limits, each said in its own words.
// A limit is read from the cause it cancelled the call with, never from the
// transport's error, which says only that the request was cancelled.
func (w Wire) CallError(l *Limits, err error) error {
	var ne net.Error
	switch {
	case errors.Is(err, ErrRedirect):
		return w.Fail(w.Host + " answered with a redirect, and abcd never follows one: the base URL is pinned, so the key and the brief go nowhere else")
	case errors.Is(l.parent.Err(), context.Canceled):
		return OwnWords(w.Fail("the call to " + w.Host + " was cancelled"))
	case errors.Is(l.parent.Err(), context.DeadlineExceeded) && !ours(context.Cause(l.ctx)):
		// The caller's own deadline, not one of the call's limits.
		return OwnWords(w.Fail("the caller's deadline for the call to " + w.Host + " passed, so the call is abandoned"))
	case NeverConnected(err):
		// No answer was received. A check before the call that connected
		// means the key, and the brief a count carries, may have left this
		// machine, so the error is then never ErrUnreachable.
		return &noAnswerError{msg: w.ReachFailure(err).Error(), before: l.reached}
	}
	switch context.Cause(l.ctx) {
	case errFirstByte:
		return firstByteError{w.Fail(fmt.Sprintf("no answer within %s from %s, so the call is abandoned", w.FirstByte, w.Host))}
	case errIdle:
		if l.held && l.quiet != nil && !l.progress.Load() {
			return firstByteError{w.Fail(fmt.Sprintf("%s went silent before its answer began, %s after the brief was sent, so the call is abandoned",
				w.Host, time.Since(l.sentAt).Round(time.Millisecond)))}
		}
		return w.Fail(fmt.Sprintf("%s sent nothing for %s in the middle of its answer, so the call is abandoned", w.Host, w.Idle))
	case errEvents:
		waited := l.events
		if l.first > 0 && !l.progress.Load() {
			waited = l.first
		}
		var refusal error
		switch {
		case !l.begun.Load():
			refusal = w.Fail(fmt.Sprintf("no answer within %s from %s, so the call is abandoned", waited, w.Host))
		case l.progress.Load():
			return w.Fail(fmt.Sprintf("%s sent only keep-alives for %s in the middle of its answer, so the call is abandoned", w.Host, waited))
		default:
			refusal = w.Fail(fmt.Sprintf("%s sent only keep-alives for %s and never began its answer, so the call is abandoned", w.Host, waited))
		}
		return firstByteError{refusal}
	case errTotal:
		switch {
		case !l.begun.Load():
			return firstByteError{w.Fail(fmt.Sprintf("no answer within %s from %s, so the call is abandoned", w.Total, w.Host))}
		case l.quiet != nil && !l.progress.Load():
			return firstByteError{w.Fail(fmt.Sprintf("%s sent only keep-alives for %s, the call's total limit, and never began its answer, so the call is abandoned", w.Host, w.Total))}
		}
		return w.Fail(fmt.Sprintf("%s was still answering at the call's total limit of %s, so the call is abandoned", w.Host, w.Total))
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || (errors.As(err, &ne) && ne.Timeout()) {
		return OwnWords(w.Fail(fmt.Sprintf("no answer within %s from %s, so the call is abandoned", w.Total, w.Host)))
	}
	return w.ReachFailure(err)
}

// ReachFailure is a transport fault in the transport's own words. The
// *url.Error text names the endpoint (no secret) and the fault; it is
// scrubbed and bounded all the same.
func (w Wire) ReachFailure(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return transportError{w.Fail("could not reach " + w.Host + ": " + termsafe.Sanitize(Bound(w.Scrubber.Scrub(err.Error()))))}
}

// NeverConnected reports whether err is a failure to connect at all: a name
// that did not resolve, or a dial (to the provider, or to the proxy in front
// of it) that did not complete, so no byte of the request was sent.
func NeverConnected(err error) bool {
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return true
	}
	var op *net.OpError
	return errors.As(err, &op) && (op.Op == "dial" || op.Op == "proxyconnect")
}

// FailedStatus reports a non-200 answer on its status, quoting what its body
// says when the whole body arrives within ErrorWait and MaxErrorBodyBytes.
// The body is read past Limits.Body, so its bytes re-arm no limit: the
// first-byte, idle and total limits still run, and whichever ends the read
// first, the status is reported. A body cut off, by the wait, the size bound
// or a read error, is not quoted at all: the cut can end inside a key the
// provider echoed, and the scrub matches whole key forms only
// (iss-2610031210435016). The whole body, scrubbed, comes back beside the
// error, "" when it was cut off, so the caller can read what the refusal
// names without quoting more.
func (w Wire) FailedStatus(l *Limits, resp *http.Response) (string, error) {
	body, _, err := w.FailedStatusRead(l, resp, nil)
	return body, err
}

// FailedStatusRead is FailedStatus that also hands a read of the body as it
// came to read, before any scrub, and returns only its boolean: a scrub can
// leave a JSON body invalid, so a caller that classifies the refusal does it
// on the raw bytes. The raw text is never surfaced. A nil read, or a body cut
// off, reads false.
func (w Wire) FailedStatusRead(l *Limits, resp *http.Response, read func(raw []byte) bool) (string, bool, error) {
	wait := time.AfterFunc(w.ErrorWait, func() { l.cancel(errErrorBody) })
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxErrorBodyBytes+1))
	wait.Stop()
	msg := fmt.Sprintf("%s answered HTTP %d", w.Host, resp.StatusCode)
	if err != nil || len(raw) > MaxErrorBodyBytes {
		return "", false, w.Fail(msg + " (its body was cut off, so it is not quoted)")
	}
	flag := read != nil && read(raw)
	said := w.Scrubber.ProviderSaid(raw)
	if said != "" {
		msg += ": " + said
	}
	return w.Scrubber.Scrub(string(raw)), flag, &StatusError{Code: resp.StatusCode, Said: said, err: w.Fail(msg)}
}

// StatusError is a call the service answered with a status other than 200:
// its code, for a caller that acts on it (a setup asks again for the model
// a 404 names, or for the key a 401 or 403 refuses), and the message the
// wire built, scrubbed. KeyRefused marks a refusal the adapter read as the
// key's whatever the code (Google answers an invalid key with 400).
type StatusError struct {
	Code       int
	KeyRefused bool
	// Said is what the service's answer gave as its reason, scrubbed, ""
	// when it gave none that could be quoted.
	Said string
	// Whole says the refusal's body arrived whole, and Usage that it reported
	// token counts, which a spending ledger charges a refused call by. An
	// adapter that does not say leaves both false.
	Whole, Usage bool
	err          error
}

func (e *StatusError) Error() string { return e.err.Error() }

// RejectedAnswer is the error of an answer that arrived whole, its finish
// reason read, and that the adapter turned down all the same: the model it
// named and the counts it reported, by which what it cost is still worked out.
type RejectedAnswer struct {
	Model string
	Usage *Usage
	// Text says the answer had text, so counts of no output did not count it.
	Text bool
	Err  error
}

func (r *RejectedAnswer) Error() string { return r.Err.Error() }

// Unwrap is the refusal itself.
func (r *RejectedAnswer) Unwrap() error { return r.Err }

// WithStatus is err carrying the status code it answers, its message kept.
func WithStatus(code int, keyRefused bool, err error) error {
	return &StatusError{Code: code, KeyRefused: keyRefused, err: err}
}

// Status returns the status a call's error carries, anywhere in its chain.
func Status(err error) (*StatusError, bool) {
	var s *StatusError
	ok := errors.As(err, &s)
	return s, ok
}
