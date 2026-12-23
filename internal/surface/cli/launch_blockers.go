package cli

import (
	"path"
	"regexp"
	"strconv"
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
	latest, ok, err := changelog.LatestReleaseTag(root)
	if err != nil {
		return cutBlockerList{}, scrubPaths(err)
	}
	// A first release has no tag and is read as the cut reads it, from
	// nothing; any other checkout with no tag has no cycle to measure.
	tag := ""
	if ok {
		tag = latest.Tag()
	} else {
		first, err := changelog.FirstRelease(root)
		if err != nil {
			return cutBlockerList{}, scrubPaths(err)
		}
		if !first {
			return cutBlockerList{}, "no release tag yet, so no cycle to measure findings from"
		}
	}
	g, err := changelog.GuardFindings(root, tag)
	if err != nil {
		return cutBlockerList{}, scrubPaths(err)
	}
	b := cutBlockerList{Tag: tag, Unfixed: []string{}, Deleted: []string{}, Uncommitted: []string{}}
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

// blockerLine is the cut-blockers line of the dry run's --list: the blockers
// by kind and id, none since the tag, or why they were not read. It is
// prepared text: the caller draws it whole.
func blockerLine(b *cutBlockerList, why string) string {
	if b == nil {
		return "not read — " + termsafe.SanitizeLine(why)
	}
	var parts []string
	if len(b.Unfixed) > 0 {
		parts = append(parts, "unfixed "+listedIDs(b.Unfixed))
	}
	if len(b.Deleted) > 0 {
		parts = append(parts, "deleted "+listedIDs(b.Deleted))
	}
	if len(b.Uncommitted) > 0 {
		parts = append(parts, "uncommitted "+listedIDs(b.Uncommitted))
	}
	if len(parts) == 0 {
		return "none since " + b.since()
	}
	// A deferral names a tag, so before the first release there is none.
	remedy := "; fix, wontfix or `abcd capture defer` each)"
	if b.Tag == "" {
		remedy = "; fix or wontfix each)"
	}
	return termsafe.SanitizeLine(strings.Join(parts, "; ")) + " (since " + b.since() + remedy
}

// since names what the list is counted from: the anchor tag, or the first
// commit before there is a release.
func (b cutBlockerList) since() string {
	if b.Tag == "" {
		return "the first commit"
	}
	return b.Tag
}

// plainRecordID is an id the blockers line draws bare: a family and a number,
// which holds neither of the line's separators.
var plainRecordID = regexp.MustCompile(`^[a-z]+-[0-9]+$`)

// listedIDs joins ids for the blockers line, each one not a plain record id
// quoted, so a ledger file name holding a comma or a semicolon reads as the one
// id it is rather than as several (dcn-2612061724500044).
func listedIDs(ids []string) string {
	out := make([]string, len(ids))
	for i, id := range ids {
		if plainRecordID.MatchString(id) {
			out[i] = id
		} else {
			out[i] = strconv.Quote(id)
		}
	}
	return strings.Join(out, ", ")
}

// blockerRows are the rows of `--show blockers`: one per blocker, its kind
// and id, or one saying why they were not read; none draws as none.
func blockerRows(b *cutBlockerList, why string) []string {
	if b == nil {
		return []string{"not read: " + termsafe.SanitizeLine(why)}
	}
	var rows []string
	for _, k := range []struct {
		kind string
		ids  []string
	}{{"unfixed", b.Unfixed}, {"deleted", b.Deleted}, {"uncommitted", b.Uncommitted}} {
		for _, id := range k.ids {
			rows = append(rows, termsafe.SanitizeLine(id)+" "+k.kind+" (since "+b.since()+")")
		}
	}
	return rows
}
