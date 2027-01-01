package loop

// brief_standing.go is what a brief says of the standing of each decision it
// hands an implementer (iss-2612222313424910). A quoted decision is as old as
// its date, and the record that changed it may not name the lane's intent,
// spec or issue at all, so the brief looks for it: the later decisions naming a
// quoted one, the ADRs whose frontmatter changes a cited ADR or a quoted
// decision, and a review that withdrew one. It states which records name which
// and never judges from their prose which rule won.

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/decide"
	"github.com/intentdriven/abcd/internal/core/decisions"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// laterDecisionsRule tells the implementer what a named later decision is for.
const laterDecisionsRule = "Where a later decision is named under one of these, read it before you build on the one it\n" +
	"names: it may have changed or replaced it, and the later record says which.\n"

// withdrawnLine is said under a quoted decision a review answered keep.
const withdrawnLine = "Withdrawn on review: the earlier rule it would have changed stands, so do not build on it."

// maxBriefReason caps a reader's reason as a brief prints it: it may echo a
// value out of the file it refused.
const maxBriefReason = 300

// How much of one file's own text a brief repeats: the bytes of a path or of an
// ADR's title, the record ids of one frontmatter value, and the files it could
// not read.
const (
	maxBriefPath    = 300
	maxBriefHandles = 5
	maxBriefUnread  = 20
)

// The frontmatter fields by which an ADR says it changes another record, each
// with the verb a brief says it with.
var adrChangeFields = []struct{ field, verb string }{
	{"supersedes", "supersedes"}, {"reverses", "reverses"}, {"refines", "refines"},
}

var (
	// adrStatusRe is a status a brief repeats: a plain word or a few.
	adrStatusRe = regexp.MustCompile(`^[A-Za-z][A-Za-z -]{0,39}$`)
	// recordHandleRe is a record id as an ADR's frontmatter names one, in
	// either case, as recordid reads one.
	recordHandleRe = regexp.MustCompile(`^(?i:[a-z]{3})-[0-9]{1,32}$`)
)

// adrChange is one ADR that says in its frontmatter that it changes another
// record: the ADR, where it is, its own standing, and how it says so.
type adrChange struct {
	id, path, standing, verb string
}

func (c adrChange) String() string {
	return c.id + " (" + briefPath(c.path) + ", " + c.standing + ") " + c.verb
}

// skippedNaming is a file the record reader refused that names decisions a
// brief quotes: which, in the brief's order.
type skippedNaming struct {
	decisions.Skipped
	ids []string
}

// byDecisionID is the order a brief lists decision records in: their ids'.
// Every parsed id opens with its mint stamp, so it is the order of their dates.
func byDecisionID(x, y decisions.Decision) int { return strings.Compare(x.ID, y.ID) }

// filesMentioning is every record file directly under dir at the base that
// holds one of ids as a substring, by repo-relative path: one `git grep`, whose
// hits the caller reads and judges by the whole id. Case is ignored, since an
// ADR's id is read in either. Empty ids are ignored, and with none left nothing
// is searched. A record file is decisions.IsRecordFile's, so a README and a
// file that is not markdown are left out. Colour is off by name: a checkout's own
// color.grep would otherwise wrap each path in escapes that match no entry.
//
// git passes over a file whose content the checkout does not hold with a line
// on stderr and an exit that says all is well, so a record file the listing
// gives no size is returned too: the caller's read of it fails, and is named.
func (b baseTree) filesMentioning(base, dir string, ids []string) ([]baseEntry, error) {
	args := []string{"grep", "--no-color", "-z", "-l", "-i", "-F"}
	n := len(args)
	for _, id := range ids {
		if id != "" {
			// The pattern is -e's own word (-e<id>), so an id that starts
			// with a dash is never read as an option, by git or by abcd.
			args = append(args, "-e"+id)
		}
	}
	if len(args) == n {
		return nil, nil
	}
	hits, none, err := gitutil.RunCappedExitOneAsStored(b.root, maxBaseListing, append(args, b.sha, "--", dir+"/")...)
	if err != nil {
		return nil, fmt.Errorf("searching %s at %s: %w", dir, base, err)
	}
	mentions := map[string]bool{}
	if !none {
		for _, hit := range strings.Split(string(hits), "\x00") {
			if _, rel, ok := strings.Cut(hit, ":"); ok {
				mentions[rel] = true
			}
		}
	}
	entries, err := b.list(dir+"/", false)
	if err != nil {
		return nil, fmt.Errorf("reading %s at %s: %w", dir, base, err)
	}
	return slices.DeleteFunc(entries, func(e baseEntry) bool {
		missing := e.kind == "blob" && e.size < 0
		return !(mentions[e.path] || missing) || !decisions.IsRecordFile(strings.TrimPrefix(e.path, dir+"/"))
	}), nil
}

// adrStanding is an ADR's standing as its frontmatter gives it: its status, and
// the records that replaced it where it names any. A status that is not a plain
// word or a few is not repeated.
func adrStanding(fields map[string]frontmatter.Field) string {
	standing := "its record gives no plain status"
	if s, ok := frontmatter.ScalarString(fields["status"].Value); ok && adrStatusRe.MatchString(s) {
		standing = s
	}
	by, more := handlesIn(fields["superseded_by"].Value), ""
	if n := len(by) - maxBriefHandles; n > 0 {
		by, more = by[:maxBriefHandles], fmt.Sprintf(" and %d more", n)
	}
	if len(by) > 0 {
		standing += "; its superseded_by names " + strings.Join(by, " and ") + more
	}
	return standing
}

// handlesIn is every record id a frontmatter value names, one id or an inline
// list of them, each once however it is spelled; anything else in it is left
// out.
func handlesIn(value string) []string {
	if frontmatter.IsNull(value) {
		return nil
	}
	seen := map[string]bool{}
	return slices.DeleteFunc(frontmatter.StringList(value), func(h string) bool {
		key := h
		if c := recordid.CanonADRID(h); c != "" {
			key = c
		}
		if seen[key] || !recordHandleRe.MatchString(h) {
			return true
		}
		seen[key] = true
		return false
	})
}

// sameRecord reports whether two record ids name one record: an ADR by its
// canonical id, whatever its zeros, and any other by its spelling.
func sameRecord(a, b string) bool {
	if c := recordid.CanonADRID(a); c != "" {
		return c == recordid.CanonADRID(b)
	}
	return a == b
}

// adrsChanging is, by each of ids, the ADRs at the base whose frontmatter says
// they supersede, reverse or refine it, in the folder's order; and the files
// that mention one of ids but cannot be read.
func (b baseTree) adrsChanging(base string, ids []string) (map[string][]adrChange, []decisions.Skipped, error) {
	// An ordinal is written with or without leading zeros, up to four digits,
	// and the search is by substring, so each spelling is searched for.
	spellings := slices.Clone(ids)
	for _, id := range ids {
		if n, ok := strings.CutPrefix(id, "adr-"); ok {
			for ; len(n) < 4; n = "0" + n {
				spellings = append(spellings, "adr-0"+n)
			}
		}
	}
	entries, err := b.filesMentioning(base, decide.ADRsRelDir, spellings)
	if err != nil {
		return nil, nil, err
	}
	changes := map[string][]adrChange{}
	var unread []decisions.Skipped
	for _, e := range entries {
		id := recordid.ADRFileID(strings.TrimPrefix(e.path, decide.ADRsRelDir+"/"))
		if id == "" {
			continue
		}
		data, err := b.blob(e, maxRecordBytes)
		if err != nil {
			unread = append(unread, decisions.Skipped{Path: e.path, Reason: err.Error()})
			continue
		}
		fields := frontmatter.Fields(strings.Split(string(data), "\n"))
		standing := adrStanding(fields)
		for _, f := range adrChangeFields {
			for _, h := range handlesIn(fields[f.field].Value) {
				for _, want := range ids {
					if sameRecord(h, want) && !sameRecord(id, want) {
						changes[want] = append(changes[want], adrChange{id: id, path: e.path, standing: standing, verb: f.verb})
					}
				}
			}
		}
	}
	return changes, unread, nil
}

// markADRs writes on each cited ADR found at the base the ADRs that change it,
// each with its own standing: a replacement may have been replaced in turn.
func (b baseTree) markADRs(base string, adrs []citedADR) ([]decisions.Skipped, error) {
	var ids []string
	for _, a := range adrs {
		if a.Found {
			ids = append(ids, a.ID)
		}
	}
	changes, unread, err := b.adrsChanging(base, ids)
	if err != nil {
		return nil, err
	}
	for i := range adrs {
		adrs[i].changed = changes[adrs[i].ID]
	}
	return unread, nil
}

// maxBriefClaimants is how many files under one number a brief names.
const maxBriefClaimants = 5

// line is the cited ADR as a brief lists it, its title quoted.
func (a citedADR) line() string {
	if !a.Found {
		return fmt.Sprintf("- %s — not found at the lane's base\n", a.ID)
	}
	s := fmt.Sprintf("- %s — %q (%s): %s", a.ID, clipBytes(termsafe.SanitizeLine(a.Title), maxBriefPath), briefPath(a.Path), a.standing)
	if len(a.claimants) > 0 {
		var paths []string
		for _, p := range a.claimants[:min(len(a.claimants), maxBriefClaimants)] {
			paths = append(paths, briefPath(p))
		}
		s = fmt.Sprintf("- %s — %d files claim this number, so none of them is taken as its text: %s", a.ID, len(a.claimants), strings.Join(paths, " and "))
		if more := len(a.claimants) - len(paths); more > 0 {
			s += fmt.Sprintf(" and %d more", more)
		}
	}
	for _, c := range a.changed {
		s += "; " + c.String() + " it"
	}
	return s + "\n"
}

// standings fills out's later, changed, laterRefused and unread for the records
// it quotes: the decisions folder is searched once more, for the quoted
// records' own ids, and the ADRs once for the same. A record is later than
// another when its id sorts after it; a file the reader refuses has no id to
// order by, so it is kept wherever it names a quoted record.
func (b baseTree) standings(base string, out *namedDecisions) error {
	if len(out.records) == 0 {
		return nil
	}
	quoted := map[string]decisions.Decision{}
	ids := make([]string, len(out.records))
	for i, d := range out.records {
		quoted[d.Path], ids[i] = d, d.ID
	}
	named := func(text string) []string {
		cited := decisions.Cited(text)
		return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !slices.Contains(cited, id) })
	}
	entries, err := b.filesMentioning(base, decisions.RelDir, ids)
	if err != nil {
		return err
	}
	out.later = map[string][]decisions.Decision{}
	for _, e := range entries {
		d, ok := quoted[e.path]
		if !ok {
			data, err := b.blob(e, maxRecordBytes)
			if err != nil {
				out.addUnread(decisions.Skipped{Path: e.path, Reason: err.Error()})
				continue
			}
			if d, err = decisions.Parse(e.path, data); err != nil {
				if of := named(string(data)); len(of) > 0 {
					out.laterRefused = append(out.laterRefused, skippedNaming{decisions.Skipped{Path: e.path, Reason: err.Error()}, of})
				}
				continue
			}
		}
		for _, id := range named(d.Text) {
			if d.ID > id {
				out.later[id] = append(out.later[id], d)
			}
		}
	}
	for _, l := range out.later {
		slices.SortFunc(l, byDecisionID)
	}
	changed, unread, err := b.adrsChanging(base, ids)
	if err != nil {
		return err
	}
	out.changed = changed
	for _, s := range unread {
		out.addUnread(s)
	}
	return nil
}

// addUnread names a file that matched a search and could not be read, once.
func (d *namedDecisions) addUnread(s decisions.Skipped) {
	if !slices.ContainsFunc(d.unread, func(o decisions.Skipped) bool { return o.Path == s.Path }) {
		d.unread = append(d.unread, s)
	}
}

// renderStanding writes, under the quoted record r, what the base says of its
// standing: that a review withdrew it, the later records naming it (each quoted
// in this brief or at its path), and the ADRs that say they change it. A record
// none of these is true of gets no line.
func (d namedDecisions) renderStanding(b *bytes.Buffer, r decisions.Decision) {
	if r.Verdict == decisions.VerdictKept {
		b.WriteString("  " + withdrawnLine + "\n")
	}
	if later := d.later[r.ID]; len(later) > 0 {
		names := make([]string, len(later))
		for i, l := range later {
			where := briefPath(l.Path)
			if slices.ContainsFunc(d.records, func(q decisions.Decision) bool { return q.ID == l.ID }) {
				where = "quoted here"
			}
			if l.Verdict == decisions.VerdictKept {
				where += ", withdrawn on review"
			}
			names[i] = l.ID + " (" + where + ")"
		}
		fmt.Fprintf(b, "  Later decisions name %s, and one may have changed it: %s.\n", r.ID, strings.Join(names, ", "))
	}
	for _, c := range d.changed[r.ID] {
		fmt.Fprintf(b, "  %s %s.\n", c, r.ID)
	}
}

// renderSkipped writes a line for each file a search matched and the reader
// refused, saying of each only what is known: it names the lane's record, it
// names a quoted decision, or it was never read.
func (d namedDecisions) renderSkipped(b *bytes.Buffer) {
	for _, s := range d.refused {
		fmt.Fprintf(b, "- %s names it but is not read as a record: %s\n", briefPath(s.Path), briefReason(s))
	}
	for _, s := range d.laterRefused {
		fmt.Fprintf(b, "- %s names %s, quoted here, but is not read as a record: %s\n", briefPath(s.Path), strings.Join(s.ids, " and "), briefReason(s.Skipped))
	}
	renderUnread(b, d.unread)
}

// renderUnread writes a line for each file a search gave whose text could not
// be read, up to maxBriefUnread, and how many more there are: what any of them
// says of a record in the brief is unknown.
func renderUnread(b *bytes.Buffer, unread []decisions.Skipped) {
	for i, s := range unread {
		if i == maxBriefUnread {
			fmt.Fprintf(b, "- and %d more files there could not be read.\n", len(unread)-i)
			return
		}
		fmt.Fprintf(b, "- %s could not be read, so whether it names any of these is unknown: %s\n", briefPath(s.Path), briefReason(s))
	}
}

// briefPath is a path as a brief prints it, in a code span on one line whatever
// the file is called: quoted and escaped where the name holds a control or
// hidden character. A long one is cut, and said to be, so that it is not read
// as a whole path.
func briefPath(p string) string {
	cut := ""
	if len(p) > maxBriefPath {
		p, cut = strings.TrimSuffix(clipBytes(p, maxBriefPath), "..."), " (the path is longer)"
	}
	if termsafe.SanitizeLine(p) != p {
		p = strconv.QuoteToASCII(p)
	}
	return termsafe.CodeSpan(p) + cut
}

// briefReason is a reader's reason on one line, cleaned and capped.
func briefReason(s decisions.Skipped) string {
	return termsafe.CleanProseLine(s.Reason, maxBriefReason)
}
