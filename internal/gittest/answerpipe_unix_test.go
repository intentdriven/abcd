//go:build unix

package gittest

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/testtiming"
)

// TestAnswerPipeAfterEndsAWaitingRead: a read waiting on the pipe, as a git
// reading its configuration there does, reads an empty file once the answer
// comes, and not before.
func TestAnswerPipeAfterEndsAWaitingRead(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "config")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	const after = 200 * time.Millisecond
	start := time.Now()
	AnswerPipeAfter(t, pipe, after)
	data, err := os.ReadFile(pipe)
	if err != nil || len(data) != 0 {
		t.Fatalf("the read got %q, %v; want an empty file", data, err)
	}
	// A lower bound: a slow runner only lengthens the read.
	if took := time.Since(start); took < after/2 {
		t.Errorf("the read ended after %v, before the answer at %v", took, after)
	}
}

// A reader that opens the pipe only after the answer's time is answered too:
// on a busy machine the process a test starts can reach its read late, and an
// answer given once would leave it waiting for good (iss-2612161015537268).
func TestAnswerPipeAfterAnswersALateReader(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "config")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	const after = 10 * time.Millisecond
	AnswerPipeAfter(t, pipe, after)
	time.Sleep(20 * after)
	for _, read := range []string{"first", "second"} {
		ended := make(chan error, 1)
		go func() {
			_, err := os.ReadFile(pipe)
			ended <- err
		}()
		select {
		case err := <-ended:
			if err != nil {
				t.Fatalf("the %s late read: %v", read, err)
			}
		case <-time.After(testtiming.Patience(t)):
			t.Fatalf("the %s late read was never answered", read)
		}
	}
}
