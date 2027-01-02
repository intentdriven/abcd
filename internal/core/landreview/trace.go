package landreview

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptrace"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/landing"
)

// trace.go notes a request that went out and drew no usable answer
// (iss-2612241043310887). The provider may charge for it, and without the note
// the checkout would show no sign that it was ever made. The note is abcd's own
// words and figures: nothing of the material, the provider's address or what
// the provider wrote goes into it.

// watchSend is ctx made to notice the material leaving: a request whose body
// is at least size bytes had its headers written. The returned func says
// whether one had. The small requests a call makes first, such as a model
// list, do not count.
func watchSend(ctx context.Context, size int) (context.Context, func() bool) {
	var out atomic.Bool
	// The wait this run allows is for the answer, so no shorter limit of the
	// call ends it first.
	return httptrace.WithClientTrace(modelapi.HoldForAnswer(ctx), &httptrace.ClientTrace{WroteHeaderField: func(key string, value []string) {
		if strings.EqualFold(key, "Content-Length") && len(value) == 1 {
			if n, err := strconv.Atoi(value[0]); err == nil && n >= size {
				out.Store(true)
			}
		}
	}}), out.Load
}

// CallTracesRelDir is where those records stand, under the main checkout.
const CallTracesRelDir = landing.TierRelDir + "/logs/land-review"

// callTrace is one call's record. It is written before the call is sent, so a
// command stopped while it waits leaves it, and removed once the call turns
// out to need none.
type callTrace struct {
	main, rel, head string
	sent            time.Time
	// billed says a request of a role review was not free, so the record is
	// kept.
	billed bool
}

// openTrace writes the record of a call about to be sent, of size bytes of
// material, under main.
func openTrace(main string, res Result, size int) (*callTrace, error) {
	r, err := os.OpenRoot(main)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if err := r.MkdirAll(CallTracesRelDir, 0o700); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	t := &callTrace{main: main, sent: now, head: fmt.Sprintf(
		"Provider: %s\nModel: %s\nHead: %s\nMaterial sent: %d bytes\nSent: %s\n",
		res.Provider, res.Model, res.Head, size, now.Format(time.RFC3339))}
	stem := now.Format("20060102T150405Z") + "-" + strings.Trim(unsafeSegment.ReplaceAllString(res.Provider, "-"), ".-") + "-" + res.Head[:12]
	for n := 1; n <= 99; n++ {
		name := stem + ".md"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.md", stem, n)
		}
		t.rel = CallTracesRelDir + "/" + name
		err := createNewIn(r, t.rel, t.text("not known: the command had not ended",
			"none read yet; a command stopped while it waits leaves this record so",
			"If the request reached the provider, it may still be billed."))
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return t, err
	}
	return nil, errors.New("ninety-nine records of this call's second already stand")
}

func (t *callTrace) text(waited, outcome, billing string) string {
	return "Review call without a usable answer\n\n" + t.head + "Waited: " + waited + "\nOutcome: " + outcome +
		"\n\n" + billing + "\n"
}

// note adds lines to what the record states of the call.
func (t *callTrace) note(lines []string) { t.head += strings.Join(lines, "\n") + "\n" }

func (t *callTrace) path() string { return filepath.Join(t.main, filepath.FromSlash(t.rel)) }

// close ends the record for the call's error. It is removed where nothing is
// owed: the call was answered (err nil), the material never went out, the call
// never connected, or the request was turned down as it stood (a check before
// the call, or a client-error status). Otherwise it is completed with the wait
// and the kind of failure. kept says whether the record stands.
func (t *callTrace) close(err error, sent, cancelled bool) (kept bool) {
	r, oerr := os.OpenRoot(t.main)
	if oerr != nil {
		return true
	}
	defer r.Close()
	st, answered := modelapi.Status(err)
	free := errors.Is(err, modelapi.ErrNoAnswer) || errors.Is(err, modelapi.ErrRefusedBeforeCall) ||
		errors.Is(err, openaiapi.ErrUsageRefused) || (answered && st.Code >= 400 && st.Code < 500)
	if err == nil || !sent || free && !t.billed {
		return r.Remove(t.rel) != nil
	}
	outcome := "the call ended before a whole, usable answer arrived"
	switch {
	case cancelled:
		outcome = "the command was cancelled while it waited"
	case errors.Is(err, modelapi.ErrFirstByteLimit):
		outcome = "no answer began within the time limit"
	case answered:
		outcome = fmt.Sprintf("the provider answered with HTTP status %d", st.Code)
	}
	t.complete(r, outcome, "The request went out and no usable answer came back. It may still be billed.")
	return true
}

// unkept completes the record of a call whose answer arrived and could not be
// written.
func (t *callTrace) unkept() {
	r, err := os.OpenRoot(t.main)
	if err != nil {
		return
	}
	defer r.Close()
	t.complete(r, "the answer arrived and could not be written", "No file holds the answer. It may still be billed.")
}

// complete rewrites the record, in root, with what came of the call. Where the
// rewrite cannot open it, the record written before the send still says the
// call was made.
func (t *callTrace) complete(root *os.Root, outcome, billing string) {
	f, err := root.OpenFile(t.rel, os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(t.text(time.Since(t.sent).Round(time.Millisecond).String(), outcome, billing))
}
