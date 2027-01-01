package cli

import (
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/landreview"
)

// The help says how a role review ends where a bound leaves no last request,
// what is taken out of what is stored, and what a tool sends.
func TestLandReviewHelpSaysWhereARoleReviewEndsAndWhatItSends(t *testing.T) {
	asJSON := false
	long := strings.Join(strings.Fields(newLandReviewCommand(&asJSON).Long), " ")
	for _, want := range []string{"ends the run without a review", "the stored answer included",
		"A listing sends the names of files, and a search also sends the lines that match in files never read"} {
		if !strings.Contains(long, want) {
			t.Errorf("land review --help does not say %q", want)
		}
	}
}

// A role review stopped by a signal while it waits for the model ends the
// command as a stop: its project folder is removed, and the record of the call
// keeps what the conversation had come to.
func TestLandReviewWithARoleStopsOnASignalAndKeepsItsFigures(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "unused" })
	reviewHome(t, f, false)
	pinReviewPrice(t, "gemini-2.5-flash")
	// The test's own catch keeps the signal from ending the test binary where
	// the command takes none.
	caught := make(chan os.Signal, 1)
	signal.Notify(caught, syscall.SIGINT)
	t.Cleanup(func() { signal.Stop(caught) })
	f.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The body is read whole, so the server sees the client go.
		_, _ = io.Copy(io.Discard, r.Body)
		part := `{"functionCall":{"name":"list_files","args":{}}}`
		if f.calls.Add(1) > 1 {
			if self, err := os.FindProcess(os.Getpid()); err == nil {
				_ = self.Signal(syscall.SIGINT)
			}
			select {
			case <-r.Context().Done():
				return
			// A command that takes no signal is answered, so the test fails
			// rather than waits.
			case <-time.After(5 * time.Second):
				part = `{"text":"an answer after the signal"}`
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"candidates":[{"content":{"role":"model","parts":[`+part+`]},"finishReason":"STOP"}],`+
			`"modelVersion":"gemini-2.5-flash-001","usageMetadata":{"promptTokenCount":40,"candidatesTokenCount":6,"totalTokenCount":46}}`+
			"\r\n\r\n")
	})
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)

	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--role", "code")
	if code != 1 || f.calls.Load() != 2 {
		t.Fatalf("exit %d after %d requests, stderr %q", code, f.calls.Load(), stderr)
	}
	if left, err := os.ReadDir(scratch); err != nil || len(left) != 0 {
		t.Errorf("the temporary folder holds %v (%v)", left, err)
	}
	records, _ := filepath.Glob(filepath.Join(dir, filepath.FromSlash(landreview.CallTracesRelDir), "*.md"))
	if len(records) != 1 {
		t.Fatalf("records %q, stderr %q", records, stderr)
	}
	record, err := os.ReadFile(records[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"the command was cancelled", "Rounds: 2", "Tool calls: 1", "Cost over all rounds: $", "Tokens: 40 prompt"} {
		if !strings.Contains(string(record), want) {
			t.Errorf("the record lacks %q:\n%s", want, record)
		}
	}
}
