package landing

import (
	"errors"
	"fmt"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// mergecheck.go is the cheap check that a branch still merges cleanly into
// the default branch (iss-2612060710383977): `make preflight` runs it before
// its load gate's wait (cmd/merge-check), and `abcd land` before its gate and
// push, so a branch that needs a merge is merged before an hour of gated runs
// is spent on a tree the merge queue will never take.
//
// The merge is git's own `merge-tree --write-tree`, computed as the forge
// computes it (the conflict probe's pins: every merge driver git's text
// merge, no renormalising, history as stored), writing no ref, index or
// worktree. It is fail-safe: a merge git cannot compute is no verdict, and
// the caller warns and goes on rather than refusing.

// maxMergeCheckOutput bounds merge-tree's output: the merged tree's name and
// one conflicted path per entry.
const maxMergeCheckOutput = 1 << 20

// mergeConflicts merges tracking (the default branch as just fetched) and
// head without writing anything, and returns the paths that conflict, none
// when the merge is clean. An error is git unable to compute the merge, which
// is no verdict either way.
func mergeConflicts(dir, tracking, head string) ([]string, error) {
	overrides, err := gitutil.MergeDriverOverrides(dir)
	if err != nil {
		return nil, err
	}
	args := append(overrides, "-c", "merge.union.driver="+gitutil.BuiltinMergeDriver(),
		"merge-tree", "--write-tree", "--name-only", "--no-messages", "-z", tracking, head)
	out, conflicted, err := gitutil.RunCappedExitOneAsStored(dir, maxMergeCheckOutput, args...)
	if err != nil {
		return nil, err
	}
	entries := strings.Split(string(out), "\x00")
	if !gitutil.IsFullSHA(entries[0]) {
		return nil, fmt.Errorf("git merge-tree named no merged tree for %s and %s", tracking, short(head))
	}
	if !conflicted {
		return nil, nil
	}
	var paths []string
	seen := map[string]bool{}
	for _, p := range entries[1:] {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		paths = append(paths, p)
	}
	if len(paths) == 0 {
		return nil, errors.New("git merge-tree reported a conflict and named no path")
	}
	return paths, nil
}

// maxConflictsNamed bounds the paths a refusal names; the rest are counted.
const maxConflictsNamed = 20

// ConflictText is the refusal's reason for paths that conflict between head
// and origin's default branch def, naming the first maxConflictsNamed.
func ConflictText(def, head string, paths []string) string {
	named := paths[:min(len(paths), maxConflictsNamed)]
	more := ""
	if n := len(paths) - len(named); n > 0 {
		more = fmt.Sprintf(" and %d more", n)
	}
	return fmt.Sprintf("%s no longer merges cleanly into %s/%s as just fetched: %d path(s) conflict, %s%s",
		short(head), Remote, def, len(paths), strings.Join(named, ", "), more)
}

// ConflictFix is what to do about it.
func ConflictFix(def string) string {
	return "merge " + Remote + "/" + def + " into the branch, resolve what conflicts and commit (git merge " + Remote + "/" + def + "), then run it again"
}

// PreflightMerge is the merge check's verdict for `make preflight`: the
// default branch it read, the conflicting paths (none when clean), and a
// warning when no verdict could be reached, which never refuses.
type PreflightMerge struct {
	Default   string
	Conflicts []string
	Warning   string
}

// CheckPreflightMerge fetches origin's default branch into its
// remote-tracking ref through git and merges HEAD against it. The default is
// origin/HEAD's target as this checkout last fetched it (trackedDefault), the
// first reading land starts from; a checkout with none, a fetch that fails
// (offline), and a merge git cannot compute each come back as a warning, so
// the preflight goes on: the check saves an hour when it can, and never
// costs one when it cannot. It reads nothing the preflight receipt reads: the
// fetch moves a remote-tracking ref only, which git status never shows.
func CheckPreflightMerge(git GitFunc, dir string) PreflightMerge {
	def := trackedDefault(dir)
	if def == "" {
		return PreflightMerge{Warning: Remote + " names no default branch here (no " + Remote + "/HEAD), so the merge check did not run; git remote set-head " + Remote + " --auto sets it"}
	}
	v := PreflightMerge{Default: def}
	head, err := gitutil.Run(dir, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		v.Warning = "HEAD cannot be read, so the merge check did not run: " + fsutil.RedactHome(err.Error())
		return v
	}
	tracking, err := FetchDefault(git, dir, def)
	if err != nil {
		v.Warning = fsutil.RedactHome(clean(err.Error())) + "; the merge check did not run (offline?), so the preflight goes on"
		return v
	}
	paths, err := mergeConflicts(dir, tracking, head)
	if err != nil {
		v.Warning = "the merge of " + short(head) + " into " + Remote + "/" + def + " could not be computed, so the merge check did not run: " + fsutil.RedactHome(clean(err.Error()))
		return v
	}
	v.Conflicts = paths
	return v
}
