package landreview

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/landing"
)

// trace.go notes a request that went out and drew no usable answer
// (iss-2612241043310887). The provider may charge for it, and without the note
// the checkout would show no sign that it was ever made.

// CallTracesRelDir is where those records stand, under the main checkout.
const CallTracesRelDir = landing.TierRelDir + "/logs/land-review"

// callTrace is one call's record. It is written before the call is sent, so a
// command stopped while it waits leaves it, and removed once the call turns
// out to need none.
type callTrace struct {
	main, rel, head string
	sent            time.Time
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
			"none read yet; a command stopped while it waits leaves this record so"))
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return t, err
	}
	return nil, errors.New("ninety-nine records of this call's second already stand")
}

func (t *callTrace) text(waited, outcome string) string {
	return "Review call sent and not answered\n\n" + t.head + "Waited: " + waited + "\nOutcome: " + outcome +
		"\n\nThe provider was sent this request. It may still be billed.\n"
}

func (t *callTrace) path() string { return filepath.Join(t.main, filepath.FromSlash(t.rel)) }

// close ends the record for the call's error: removed where the call was
// answered (err nil), never connected, or was refused by the service with a
// client-error status; otherwise completed with the wait and outcome. kept
// says whether the record stands.
func (t *callTrace) close(err error, outcome string) (kept bool) {
	r, oerr := os.OpenRoot(t.main)
	if oerr != nil {
		return true
	}
	defer r.Close()
	st, refused := modelapi.Status(err)
	if err == nil || errors.Is(err, modelapi.ErrNoAnswer) || (refused && st.Code >= 400 && st.Code < 500) {
		return r.Remove(t.rel) != nil
	}
	f, oerr := r.OpenFile(t.rel, os.O_WRONLY|os.O_TRUNC, 0o600)
	if oerr != nil {
		return true
	}
	defer f.Close()
	// Should the rewrite fail, the record written before the send still says
	// the call was made.
	_, _ = f.WriteString(t.text(time.Since(t.sent).Round(time.Millisecond).String(), outcome))
	return true
}
