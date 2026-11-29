package loop

// checkoutff_merge_test.go holds the one merge setting of the person's that a
// drive's fast-forward keeps: a signature check the default branch's
// mergeOptions asks for.

import (
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestTheFastForwardKeepsTheSignatureCheckThePersonSet: with
// --verify-signatures in branch.main.mergeOptions, an unsigned tip is declined
// by git, as the person's own merge would decline it, with nothing changed.
// A later --no-verify-signatures in the same key does not take the check back
// (TestAFastForwardKeepsTheSignatureCheckWheneverTheMergeOptionsNameIt), and
// a key that never names the check leaves the merge as it was.
func TestTheFastForwardKeepsTheSignatureCheckThePersonSet(t *testing.T) {
	t.Run("asked for", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("config", "branch.main.mergeOptions", "--ff-only --verify-signatures")
		res := f.declined(ffGitRefused, "")
		if !strings.Contains(res.Sentence, "signature") {
			t.Fatalf("git's own words say why: %+v", res)
		}
	})
	t.Run("never asked for", func(t *testing.T) {
		f := newFF(t)
		f.land(func(up *gittest.Repo) { up.Write("f.txt", "b\n") })
		f.co.Git("config", "branch.main.mergeOptions", "--ff-only --no-verify-signatures")
		f.moved(1)
	})
	t.Run("the argument vector", func(t *testing.T) {
		tip := strings.Repeat("a", 40)
		with, without := ffMergeArgv("main", tip, true), ffMergeArgv("main", tip, false)
		if !slices.Contains(with, "--verify-signatures") || slices.Contains(without, "--verify-signatures") || with[len(with)-1] != tip {
			t.Fatalf("the check is carried only where asked, before the object: %q / %q", with, without)
		}
	})
}
