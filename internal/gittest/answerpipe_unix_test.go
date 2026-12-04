//go:build unix

package gittest

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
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
	AnswerPipeAfter(t, pipe, after)
	start := time.Now()
	data, err := os.ReadFile(pipe)
	if err != nil || len(data) != 0 {
		t.Fatalf("the read got %q, %v; want an empty file", data, err)
	}
	// A lower bound: a slow runner only lengthens the read.
	if took := time.Since(start); took < after/2 {
		t.Errorf("the read ended after %v, before the answer at %v", took, after)
	}
}
