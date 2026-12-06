// Command merge-check is the first line of `make preflight`
// (iss-2612060710383977): before the load gate's wait it fetches origin's
// default branch and merges HEAD against it with `git merge-tree
// --write-tree` (landing.CheckPreflightMerge), so a branch that no longer
// merges cleanly is refused with its conflicting paths named, in seconds,
// rather than after an hour of gated runs on a tree the merge queue will
// never take. `abcd land` makes the same check before its gate and push.
//
// It is fail-safe: a checkout with no origin/HEAD, a fetch that fails
// (offline) or a merge git cannot compute is one warning on stderr and exit
// 0, so the preflight goes on. A conflict exits 1. It reads and writes
// nothing the preflight receipt reads: the fetch moves a remote-tracking ref
// only. It is developer tooling, never part of a release.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/gitutil"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "merge-check: the working directory cannot be read, so the merge check did not run")
		return
	}
	os.Exit(report(landing.CheckPreflightMerge(gitutil.Net, dir), os.Stderr))
}

// report writes the verdict to w and returns the exit code.
func report(v landing.PreflightMerge, w io.Writer) int {
	switch {
	case v.Warning != "":
		fmt.Fprintln(w, "merge-check: warning: "+v.Warning)
		return 0
	case len(v.Conflicts) > 0:
		fmt.Fprintln(w, "merge-check: "+landing.ConflictText(v.Default, "HEAD", v.Conflicts))
		fmt.Fprintln(w, "merge-check: "+landing.ConflictFix(v.Default)+"; the preflight did not start")
		return 1
	default:
		return 0
	}
}
