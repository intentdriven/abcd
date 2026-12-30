package guard

import (
	"context"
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
