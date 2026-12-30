package guard

import (
	"context"
	"errors"
	"os/exec"
	"testing"
)

// TestMainCheckoutBlockPassesNoAllow: a delete the person could allow once is
// not allowable beside a change to a main checkout, since that change would run
// with it.
func TestMainCheckoutBlockPassesNoAllow(t *testing.T) {
	root := t.TempDir()
	prev := mainGit
	mainGit = func(context.Context, string, int, ...string) (string, error) { return "x", nil }
	t.Cleanup(func() { mainGit = prev })
	reg := deleteRegistry(t, root, nil).ProtectingMainCheckouts(MainCheckouts{
		At:    func(path string) (string, string, bool) { return root, path, true },
		Route: func(string) string { return "make a worktree" },
	})
	for line, allowable := range map[string]bool{
		"git branch -D feat/x":                    true,
		"git branch -D feat/x && git commit -m x": false,
	} {
		d, err := reg.Check(line)
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if d.Verdict != VerdictBlock || d.AllowableOnce != allowable {
			t.Errorf("%q: verdict %q, allowable %v, want a block, allowable %v", line, d.Verdict, d.AllowableOnce, allowable)
		}
	}
}

// TestMainCheckoutUnjudgedIsAnyFailureButAPlainNo: git's exit status 1 is an
// answer. Every other failure, a list cut at the cap included, leaves the
// change unjudged, and refuses nothing.
func TestMainCheckoutUnjudgedIsAnyFailureButAPlainNo(t *testing.T) {
	root := t.TempDir()
	no := exec.Command("false").Run()
	if no == nil {
		t.Fatal("false exited 0")
	}
	prev := mainGit
	t.Cleanup(func() { mainGit = prev })
	reg := deleteRegistry(t, root, nil).ProtectingMainCheckouts(MainCheckouts{
		At:    func(path string) (string, string, bool) { return root, path, true },
		Route: func(string) string { return "make a worktree" },
	})
	for name, tc := range map[string]struct {
		line     string
		err      error
		unjudged bool
	}{
		"a plain no":       {"git commit -m x", no, false},
		"a failed git":     {"git commit -m x", errors.New("git rev-parse: cannot run"), true},
		"out of time":      {"git commit -m x", context.DeadlineExceeded, true},
		"a list has no no": {"echo y > f", no, true},
	} {
		mainGit = func(context.Context, string, int, ...string) (string, error) { return "", tc.err }
		d, err := reg.Check(tc.line)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if d.Verdict == VerdictBlock || d.Unjudged != tc.unjudged {
			t.Errorf("%s: verdict %q, unjudged %v, want no block, unjudged %v", name, d.Verdict, d.Unjudged, tc.unjudged)
		}
	}
}
