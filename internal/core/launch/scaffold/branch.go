package scaffold

// branch.go — the default branch the written workflows release from. The forge
// is asked first, for the scaffold and for `abcd site setup` alike: a checkout
// with no origin/HEAD knows only the branch it is on, which may be a feature
// branch, and a release workflow triggered by one never runs after the
// merge.

import (
	"context"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// BranchForge is the one question asked of the forge for a default branch.
type BranchForge interface {
	DefaultBranch(ctx context.Context) (string, error)
}

// ResolveDefaultBranch is the repository's default branch: the forge's answer,
// and where it gives none this checkout's (localBranch). why is "" where
// the forge answered, and otherwise says why it did not. guessed reports that
// neither the forge nor origin/HEAD named the branch.
func ResolveDefaultBranch(ctx context.Context, repoRoot string, forge BranchForge) (branch string, guessed bool, why string) {
	local, recorded := localBranch(repoRoot)
	why = "the forge is not reachable from this checkout"
	if forge != nil {
		b, err := forge.DefaultBranch(ctx)
		switch {
		case err != nil:
			why = "the forge did not answer: " + err.Error()
		case !safeBranchName(b):
			why = "the forge's default-branch name has characters a workflow may not carry"
		default:
			return b, false, ""
		}
	}
	return local, !recorded, why
}

// branchNote says that the forge did not name branch, and how to put it right:
// guessed, that nothing named it, and otherwise that origin/HEAD did, which a
// rename on the forge leaves stale. why is ResolveDefaultBranch's, held to one
// line with no path of this machine in it.
func branchNote(repoRoot, branch string, guessed bool, why string) string {
	why, _, _ = strings.Cut(why, "\n")
	why = fsutil.RedactHome(fsutil.RedactRoot(why, repoRoot, "."))
	const fix = "run `git remote set-head origin --auto`, commit your changes, then run `abcd launch scaffold " +
		"--confirm`, which overwrites every file of abcd's edited by hand."
	if !guessed {
		return fmt.Sprintf("branch %s comes from origin/HEAD as last recorded: the default branch was not read from the "+
			"forge (%s). If the default branch has changed since, "+fix, branch, why)
	}
	return fmt.Sprintf("branch %s is a guess: the default branch was not read from the forge (%s) and origin/HEAD is not "+
		"set, so it is this checkout's own branch, or %s where git would not name the branch. If the default branch is another, "+
		fix, branch, why, defaultBranch)
}
