package autonomy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestASessionStateThatIsAPipeIsRefusedWithoutBlocking: a named pipe with no
// writer at the session's state path is refused as not a regular file, and
// promptly, instead of the open waiting forever for a writer; the stop hook
// reads the state under a two-second budget, and an open that never returns
// outlasts it.
func TestASessionStateThatIsAPipeIsRefusedWithoutBlocking(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(SessionsDir)), 0o700); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(root, filepath.FromSlash(SessionsDir), "sess-1.json")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("no fifo: %v", err)
	}
	t.Cleanup(func() {
		// An open still waiting on the pipe is released by a writer that
		// opens and closes.
		if w, err := os.OpenFile(fifo, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = w.Close()
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := LoadSession(ctx, root, "sess-1")
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Fatalf("LoadSession over a pipe = %v; want it refused as not a regular file", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("LoadSession over a pipe with no writer had not returned after 2s")
	}
}
