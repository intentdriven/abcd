//go:build unix

package needs

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestACopyIsNotAdmittedBesideAHeldLane: the trees around a lane a fenced
// launch holds cannot be told, so both rules refuse a program in the main
// checkout, and one outside every tree, as not to be examined, saying why.
// Once the launch has ended the first is refused as repository content.
func TestACopyIsNotAdmittedBesideAHeldLane(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", tree(t, root, "home"))
	repo := gittest.NewRepo(t)
	repo.Write("a.txt", "a\n")
	repo.Commit("one")
	lane := filepath.Join(root, "lane")
	repo.Git("worktree", "add", "-q", "-b", "lane", lane)
	program(t, repo.Root(), "go")
	program(t, tree(t, root, "opt"), "go")
	_, restore := gittest.HoldLane(t, lane)
	rule := Rule{Guards: []string{lane}}
	asked := func(p string) []error {
		_, admit := rule.Admit(p)
		_, judge := rule.Judge("go", p)
		return []error{admit, judge}
	}
	inside := filepath.Join(repo.Root(), "go")
	for _, p := range []string{inside, filepath.Join(root, "opt", "go")} {
		for _, err := range asked(p) {
			var r *Refusal
			if !errors.As(err, &r) || r.Kind != Unexaminable || !errors.Is(err, gitutil.ErrLaneHeld) {
				t.Errorf("held: %v, want the refusal that says a fenced launch holds the lane", err)
			}
		}
	}
	restore()
	for _, err := range asked(inside) {
		var r *Refusal
		if !errors.As(err, &r) || r.Kind != Inside {
			t.Errorf("after the launch: %v, want the refusal of repository content", err)
		}
	}
}
