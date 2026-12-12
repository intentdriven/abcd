package cli

// drain_drive_version.go names the abcd a drive runs on its header lines
// (iss-2612111525367881): on 11 Dec nobody could tell from the drive's screen
// whether it ran the installed release, a dogfood build of the default branch
// or a checkout's own build, and that decided why the drive stopped.

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/abcdrepo"
	"github.com/intentdriven/abcd/internal/core"
	"github.com/intentdriven/abcd/internal/core/copies"
	"github.com/intentdriven/abcd/internal/core/dogfood"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/vintage"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// driveVersion is the abcd the drive's headers name, read once: a seam the
// tests pin, since a test binary is no build any person runs.
var driveVersion = sync.OnceValue(func() string {
	return buildLabel(core.Version, dogfoodHome(), runner.SelfBinary(), vintage.CheckoutBuild, vintage.CurrentBuildVintage)
})

// buildLabel is the running abcd as a header names it, from the binary's own
// build information: a release's tag (core.Version, as the release stamps it);
// else a dogfood build's branch and commit (`main@3296db9 dogfood`), read from
// the store it runs from; else a checkout's own build by the commit its tree
// stands at (`@3296db9 checkout`); else the commit a stamped build carries;
// else `dev`, an unstamped build that names nothing more.
func buildLabel(version, home, self string, checkout func() (string, string, bool), current func() vintage.Current) string {
	if tag := copies.Normalize(version); tag != "" {
		return tag
	}
	if branch, commit, ok := dogfood.BuildOf(home, self); ok {
		return termsafe.Sanitize(branch) + "@" + headerCommit(commit) + " dogfood"
	}
	if _, exe, ok := checkout(); ok {
		// The script builds the tree as it stands to abcdrepo.CheckoutBuildRel
		// in the checkout, so the checkout's HEAD is the commit it is built on.
		rel := "/" + abcdrepo.CheckoutBuildRel
		if p := filepath.ToSlash(exe); strings.HasSuffix(p, rel) {
			if head, err := gitutil.Run(filepath.FromSlash(strings.TrimSuffix(p, rel)), "rev-parse", "HEAD"); err == nil && gitutil.IsFullSHA(head) {
				return "@" + headerCommit(head) + " checkout"
			}
		}
		return "checkout"
	}
	if cur := current(); gitutil.IsFullSHA(cur.Revision) {
		return "@" + headerCommit(cur.Revision)
	}
	return "dev"
}

// headerCommit is a commit as a header names it: its first seven digits.
func headerCommit(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
