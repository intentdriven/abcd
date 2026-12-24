//go:build unix

package loop

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestAStalledHooksChildrenAreStoppedWithIt is the security review's finding
// on the deadline: SIGTERM reached git alone, so a hook it ran and the
// programs that hook started outlived the stop and went on writing into the
// lane's worktree, which the undo of a stopped sync had just reset. The stop
// now reaches git's descendants too: a child the hook left waiting, which
// would write a file once the stop had returned, is gone, and the file never
// appears. Git and its hook stay in the caller's process group, where the
// person's own git runs them, so a prompt on the terminal and an interrupt
// behave as there.
//
// A stop is judged by those only where it came after the hook had recorded its
// process group and its child, which the child says by writing ready: a loaded
// machine can spend the whole deadline before the hook's first line, and then
// the commit is made again under a longer one (iss-2612071843561017). The child
// writes only on the test's word, so a stop slow to land changes nothing. It
// gives up after 1200 waits of a tenth of a second, writing nothing, so a test
// binary that dies mid-commit leaves none looping. A child cannot give up while
// the test still waits on it: assertStopped fails a commit that took more than
// its deadline and 19 seconds, under a minute at the longest, and the child
// waits two minutes or more.
func TestAStalledHooksChildrenAreStoppedWithIt(t *testing.T) {
	const longest = 32 * time.Second // well short of the hook's sleep
	r := stalledCommitRepo(t)
	head := r.Git("rev-parse", "HEAD")
	r.Write("a.md", "picked\n")

	var pidFile, late, pgidFile, returned string
	for bound := time.Second; ; bound = min(4*bound, longest) {
		out := t.TempDir() // a fresh one, so no earlier launch writes into it
		pidFile, late = filepath.Join(out, "child.pid"), filepath.Join(out, "late.txt")
		pgidFile, returned = filepath.Join(out, "hook.pgid"), filepath.Join(out, "returned")
		ready := filepath.Join(out, "ready")
		child := "echo $$ > \"" + pidFile + "\"; : > \"" + ready + "\"; " +
			"i=0; while [ $i -lt 1200 ] && [ ! -e \"" + returned + "\" ]; do i=$((i+1)); sleep 0.1; done; " +
			"[ ! -e \"" + returned + "\" ] || echo late > \"" + late + "\""
		hook := "#!/bin/sh\n" +
			"ps -o pgid= -p $$ > \"" + pgidFile + "\"\n" +
			"sh -c '" + child + "' &\n" +
			"exec sleep 60\n"
		if err := os.WriteFile(filepath.Join(r.Root(), ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
			t.Fatal(err)
		}
		shortCommitTimeout(t, bound)

		began := time.Now()
		_, err := commitGit(r.Root(), "commit", "-q", "-m", "pick", "--", "a.md")
		assertStopped(t, r, head, began, err)
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if bound == longest {
			t.Fatalf("the hook never recorded itself and its child: each stop came first, the last under %s", bound)
		}
	}

	if raw, err := os.ReadFile(pgidFile); err != nil || strings.TrimSpace(string(raw)) != strconv.Itoa(syscall.Getpgrp()) {
		t.Fatalf("the hook ran in process group %q (%v); want the caller's, %d", raw, err, syscall.Getpgrp())
	}
	raw, rerr := os.ReadFile(pidFile)
	if rerr != nil {
		t.Fatalf("the hook's child never started: %v", rerr)
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(string(raw)))
	if perr != nil {
		t.Fatal(perr)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	// The stop has returned, so a child still running is one it missed: given
	// the word, it writes within a tenth of a second.
	if err := os.WriteFile(returned, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	if _, err := os.Lstat(late); err == nil {
		t.Fatal("the hook's child outlived the stop and wrote after it")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("the hook's child %d is still running after the stop (kill 0: %v)", pid, err)
	}
}
