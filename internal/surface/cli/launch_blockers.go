package cli

import (
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/intentdriven/abcd/internal/core/changelog"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// cutBlockerList is what `abcd launch --dry-run` lists as the next cut's
// blockers (iss-2612060937498377): the findings the findings gate
// (changelog.GuardFindings) refuses a cut on, read against the latest release
// tag, each by record id, whether or not the cut itself can be read, so the
// refusal is never first met at launch ship.
type cutBlockerList struct {
	Tag         string   `json:"tag"`
	Unfixed     []string `json:"unfixed"`
	Deleted     []string `json:"deleted"`
	Uncommitted []string `json:"uncommitted"`
}

// cutBlockers reads the list from the checkout root, or says why it cannot.
func cutBlockers(cwd string) (cutBlockerList, string) {
	root, err := gitutil.CheckoutRoot(cwd, "the release record")
	if err != nil {
		return cutBlockerList{}, scrubPaths(err)
	}
	tag, ok, err := changelog.LatestReleaseTag(root)
	switch {
	case err != nil:
		return cutBlockerList{}, scrubPaths(err)
	case !ok:
		return cutBlockerList{}, "no release tag yet, so no cycle to measure findings from"
	}
	g, err := changelog.GuardFindings(root, tag.Tag())
	if err != nil {
		return cutBlockerList{}, scrubPaths(err)
	}
	b := cutBlockerList{Tag: tag.Tag(), Unfixed: []string{}, Deleted: []string{}, Uncommitted: []string{}}
	for _, f := range g.Unfixed {
		b.Unfixed = append(b.Unfixed, f.ID)
	}
	for _, f := range g.Deleted {
		b.Deleted = append(b.Deleted, f.ID)
	}
	for _, p := range g.Uncommitted {
		b.Uncommitted = append(b.Uncommitted, recordIDOf(p))
	}
	return b, ""
}

// recordIDOf is the record id a ledger path's file name starts with, or the
// file name when it starts with none.
func recordIDOf(p string) string {
	name := strings.TrimSuffix(path.Base(p), ".md")
	if parts := strings.SplitN(name, "-", 3); len(parts) >= 2 && parts[0] == "iss" {
		return parts[0] + "-" + parts[1]
	}
	return name
}

// renderBlockers writes the blockers line of the plain dry run.
func renderBlockers(w io.Writer, b cutBlockerList, why string) {
	if why != "" {
		fmt.Fprintf(w, "  cut blockers:   not read — %s\n", termsafe.Sanitize(why))
		return
	}
	var parts []string
	if len(b.Unfixed) > 0 {
		parts = append(parts, "unfixed "+strings.Join(b.Unfixed, ", "))
	}
	if len(b.Deleted) > 0 {
		parts = append(parts, "deleted "+strings.Join(b.Deleted, ", "))
	}
	if len(b.Uncommitted) > 0 {
		parts = append(parts, "uncommitted "+strings.Join(b.Uncommitted, ", "))
	}
	if len(parts) == 0 {
		fmt.Fprintf(w, "  cut blockers:   none since %s\n", b.Tag)
		return
	}
	fmt.Fprintf(w, "  cut blockers:   %s (since %s; fix, wontfix or `abcd capture defer` each)\n", termsafe.Sanitize(strings.Join(parts, "; ")), b.Tag)
}
