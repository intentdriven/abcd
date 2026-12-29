//go:build unix

package site

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// TestLoadHistoryEndsGitWhenItRefuses holds git still once it has named a path:
// the newest commit's tree is a FIFO, so git writes the older commit and then
// waits to read. Left alone, it is answered only after gitStall, and a refusal
// that ends git cuts that wait short (testtiming.CutShort). gitStall is a share
// of the time the test binary has left, so a slow runner's process starts are
// small beside it, and it still ends before the binary does.
func TestLoadHistoryEndsGitWhenItRefuses(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Write("first.md", "one\n")
	r.Commit("first")
	r.Write("second.md", "two\n")
	r.Commit("second")
	tree := r.Git("rev-parse", "HEAD^{tree}")
	object := filepath.Join(r.Root(), ".git", "objects", tree[:2], tree[2:])
	if err := os.Remove(object); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(object, 0o600); err != nil {
		t.Fatal(err)
	}

	saved := maxHeldCharge
	t.Cleanup(func() { maxHeldCharge = saved })
	maxHeldCharge = 0

	patience := testtiming.Patience(t)
	gitStall := patience / 2
	gittest.AnswerPipeAfter(t, object, gitStall)
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		_, err := LoadHistory(r.Root())
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "too many paths") {
			t.Fatalf("LoadHistory: %v, want the refusal of too many paths", err)
		}
		if err := testtiming.CutShort.Check("a refused history read over a git that waits", time.Since(start), gitStall); err != nil {
			t.Fatal(err)
		}
	case <-time.After(patience):
		t.Fatalf("LoadHistory had not returned after %v, with git answered from %v on", patience, gitStall)
	}
}
