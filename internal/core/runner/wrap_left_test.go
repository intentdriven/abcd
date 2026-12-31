package runner

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestAFencedLaunchsFolderThatStaysIsSaid: where a launch's folders cannot be
// removed, the person is told, and the launch's answer stands.
func TestAFencedLaunchsFolderThatStaysIsSaid(t *testing.T) {
	fencedHere(t)
	f := newFake(t, "ok", Claude)
	req, _ := workRequest(t, f, "implementer")
	var said []string
	stand := &standFence{stays: errors.New("a-folder was not removed")}
	cfg := fencedOwn(t).Telling(func(line string) { said = append(said, line) }).
		WithFence(stand, fence.Evidence{Version: "test"})
	if out, err := newHarness(t, cfg, true).d.Dispatch(context.Background(), req); err != nil || out.Answer == nil {
		t.Fatalf("the role did not run: %+v %v", out, err)
	}
	if len(said) != 1 || !strings.Contains(said[0], "a-folder was not removed") {
		t.Errorf("said %q", said)
	}
}

// TestAWorkFolderWithItsRightsTakenIsRemoved: the one directory of a judge or a
// probe goes with what a launch wrote in it, rights taken or not.
func TestAWorkFolderWithItsRightsTakenIsRemoved(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	dir, remove, err := ownDir(fenceWord{said: true, asked: true}, "", "abcd-test-")
	if err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	remove()
	if _, err := os.Lstat(filepath.Dir(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the folder stays: %v", err)
	}
}
