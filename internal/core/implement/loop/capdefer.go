package loop

// capdefer.go is what a lane does at its fix-round cap (the product thinker's
// ruling of 2 December 2026, iss-2612021201375528, replacing DR1's hand-back of
// every lane at the cap). A lane whose round still does not pass once it has
// taken the run's fix rounds is handed back only while a security finding, or a
// major or critical one, stands. Otherwise each finding the round leaves, minor
// or nitpick, is filed as an open issue through the ledger's capture, in the
// landing's records commit, and the lane goes on to land.
//
// A finding carries no severity of its own, so the rule reads the narrowest
// sound one (dcn-2612021257543635):
//
//   - a security reviewer that did not pass is a security finding, whatever it
//     located, and the intent-auditor that did not pass is a major one: a
//     criterion not met, or not decided;
//   - a ruthless reviewer's finding carries the severity its bullet's tag gives
//     it, `[critical]`, `[major]`, `[minor]` or `[nitpick]` straight after its
//     location, as the reviewer's brief asks (findingSeverityLine); an untagged
//     finding reads as major, and so does a return that did not pass and
//     locates none, since there is then nothing to file;
//   - a finding filed must name a file the lane's worktree holds, as a
//     capture's found_at must, and the reviewer whose words the record carries
//     must name a model the records commit can disclose in its Assisted-by:
//     trailer.
//
// Nothing new is kept in the run's state: the round the landing files from is
// the lane's latest round over its own change, read again from the returns as
// the loop recorded them (recordedReturn), and each record is known by its
// found_during, which names the lane, the run, the round and its head, and its
// found_at, so a call killed after a capture finds the record and files it once.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/issuerecord"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// findingSeverityLine is what a ruthless reviewer's brief says of each finding's
// severity and remedy, which the fix-round cap reads.
const findingSeverityLine = "Tag each finding bullet with its severity straight after its location, one of `[critical]`, `[major]`, `[minor]` or `[nitpick]` " +
	"(`- **path/file.go:12** [minor] — ...`; a NOTE is minor or nitpick), and give a minor or nitpick finding a nested `- *Remedy:* <the fix, one line>`. " +
	"Once the lane has taken the run's fix rounds, a round whose findings are all minor or nitpick lets the lane land with each filed as an open issue, " +
	"and an untagged finding counts as major."

// The severities a finding below major carries, which the cap files.
var belowMajor = []string{string(capture.SeverityMinor), string(capture.SeverityNitpick)}

// severityTagRe is the severity tag a finding bullet's text opens with once its
// location is read.
var severityTagRe = regexp.MustCompile(`^\[(?i:(critical|major|minor|nitpick))\]`)

// remedyLineRe is a nested line of a finding bullet naming its remedy:
// `- *Remedy:* ...`, `**Remedy**: ...` or `Remedy: ...`.
var remedyLineRe = regexp.MustCompile(`^[ \t]+(?:[-*+][ \t]+)?[*_]{0,2}(?i:remedy)[*_]{0,2}[ \t]*:[*_]{0,2}[ \t]*(\S.*)$`)

// The bounds on what a filed record carries of a reviewer's words, in bytes.
const (
	maxCapStatement = 2000
	maxCapRemedy    = 500
)

// capFinding is one finding a lane at its fix-round cap files as an open issue.
type capFinding struct {
	file      string
	line      int
	severity  string
	statement string
	remedy    string
	// role and reviewer are the reviewer whose return located it, and
	// assisted the Assisted-by: value naming that reviewer's model.
	role     string
	reviewer int
	assisted string
}

// foundAt is the finding's found_at.
func (f capFinding) foundAt() string { return f.file + ":" + strconv.Itoa(f.line) }

// capFiling is what a lane's landing files at the fix-round cap: the round's
// findings, each one record, and the found_during every record carries.
type capFiling struct {
	round       ValidationRound
	foundDuring string
	findings    []capFinding
}

// capRound is the lane's round that left findings open at the fix-round cap, the
// round its landing files them from: its latest round over its own change (never
// the round that reads its records commit), when a validator of it did not pass
// and the lane is past its validate stage. nil otherwise, a lane still in its
// first validate stage included, where the cap is yet to be judged.
func (l Lane) capRound() *ValidationRound {
	if l.Stage != StageLand && l.Landing == nil {
		return nil
	}
	for i := len(l.Validation) - 1; i >= 0; i-- {
		r := l.Validation[i]
		if l.readsRecords(r) {
			continue
		}
		if slices.ContainsFunc(r.Validators, func(v ValidatorRun) bool { return v.Verdict != "" && !v.Pass }) {
			return &l.Validation[i]
		}
		return nil
	}
	return nil
}

// capFoundDuring is the found_during of every record a lane files from round r.
func capFoundDuring(st State, lane Lane, r ValidationRound) string {
	return fmt.Sprintf("the review of %s in run %s, round %d at %s, left open at the fix-round cap", lane.ID, st.RunID, r.Round, r.HeadSHA)
}

// capFilingFor reads what round r leaves at the fix-round cap: the filing when
// every validator that did not pass leaves only findings below major, or why
// the lane is handed back instead.
func capFilingFor(c Context, lane Lane, r ValidationRound) (*capFiling, string, error) {
	f := &capFiling{round: r, foundDuring: capFoundDuring(c.State, lane, r)}
	seen := map[location]bool{}
	for _, v := range r.Validators {
		if v.Verdict == "" || v.Pass {
			continue
		}
		switch v.Role {
		case RoleRuthless:
		case RoleSecurity:
			return nil, fmt.Sprintf("the %s said %s, a security finding", v.Role, v.Verdict), nil
		default:
			return nil, fmt.Sprintf("the %s said %s, which reads as a major finding", v.Role, v.Verdict), nil
		}
		assisted, problem := reviewerTrailer(v)
		if problem != "" {
			return nil, fmt.Sprintf("the %s's model cannot be disclosed in the records commit that would carry its words (its model %s)", v.Role, problem), nil
		}
		raw, err := recordedReturn(c.RepoRoot, lane, v)
		if err != nil {
			return nil, "", err
		}
		found := readCapFindings(string(raw), lane.Worktree)
		if len(found) == 0 {
			return nil, fmt.Sprintf("the %s said %s and locates no finding to file, which reads as a major finding", v.Role, v.Verdict), nil
		}
		for _, x := range found {
			switch {
			case x.severity == "":
				return nil, fmt.Sprintf("the %s's finding at %s carries no severity, which reads as major", v.Role, x.foundAt()), nil
			case !slices.Contains(belowMajor, x.severity):
				return nil, fmt.Sprintf("the %s's finding at %s is %s", v.Role, x.foundAt(), x.severity), nil
			case !fileHeld(lane.Worktree, x.file):
				return nil, fmt.Sprintf("the %s's finding at %s names no file the lane's worktree holds, so it cannot be filed there", v.Role, x.foundAt()), nil
			}
			at := location{x.file, x.line}
			if seen[at] {
				// Two reviewers citing one place file one record.
				continue
			}
			seen[at] = true
			x.role, x.reviewer, x.assisted = v.Role, v.Reviewer, assisted
			if x.remedy == "" {
				x.remedy = issueschema.MachineRemedy
			}
			f.findings = append(f.findings, x)
		}
	}
	if len(f.findings) == 0 {
		return nil, "no validator that did not pass left a finding to file", nil
	}
	return f, "", nil
}

// capFilingOf is what the lane's landing files at the fix-round cap, nil when
// its latest round over its own change passed. A round that no longer reads as
// one to file from is refused: the validate stage let the lane land on it.
func capFilingOf(c Context, lane Lane) (*capFiling, error) {
	r := lane.capRound()
	if r == nil {
		return nil, nil
	}
	f, why, err := capFilingFor(c, lane, *r)
	if err != nil {
		return nil, err
	}
	if why != "" {
		return nil, refuse(string(StageLand), "", lane.ID,
			fmt.Sprintf("round %d did not pass, and the lane went to its landing because every finding it left was below major, but now %s", r.Round, why),
			"put back the round's returns as the loop recorded them, or restore the run's state file, then run `abcd implement step` again")
	}
	return f, nil
}

// reviewerTrailer is the Assisted-by: value naming the model whose words a
// reviewer's return carries, or what is wrong with it: the model its runner
// reported, else the one its return named, else the one it was asked for, a
// route's `<provider>/` taken off, as the trailer names a model.
func reviewerTrailer(v ValidatorRun) (string, string) {
	model := v.ReviewerModel
	if v.ModelStatus != ModelReported && v.ReviewerNamed != "" {
		model = v.ReviewerNamed
	}
	if _, problem := modelTrailer(model); problem != "" {
		if i := strings.LastIndex(model, "/"); i >= 0 {
			model = model[i+1:]
		}
	}
	return modelTrailer(model)
}

// fileHeld reports whether the lane's worktree holds a regular file at rel.
func fileHeld(worktree, rel string) bool {
	info, err := os.Lstat(filepath.Join(worktree, filepath.FromSlash(rel)))
	return err == nil && info.Mode().IsRegular()
}

// readCapFindings reads each finding bullet under a return's Findings headings,
// as recordFindings reads their locations, each location once: the severity
// its tag gives, the statement after it, and the remedy a nested line names.
func readCapFindings(text, worktree string) []capFinding {
	var out []capFinding
	seen := map[location]bool{}
	cur := -1
	eachFindingsLine(relativeTo(text, worktree), func(ln string) {
		if at, rest, ok := leadBullet(ln); ok {
			cur = -1
			if seen[at] {
				return
			}
			seen[at] = true
			sev, statement := severityOf(rest)
			out = append(out, capFinding{file: at.file, line: at.line, severity: sev, statement: statement})
			cur = len(out) - 1
			return
		}
		if cur < 0 || strings.TrimSpace(ln) == "" {
			return
		}
		if ln[0] != ' ' && ln[0] != '\t' {
			cur = -1
			return
		}
		if m := remedyLineRe.FindStringSubmatch(ln); m != nil && out[cur].remedy == "" {
			out[cur].remedy = strings.TrimSpace(m[1])
		}
	})
	return out
}

// leadBullet is leadLocation with the text after the location.
func leadBullet(ln string) (location, string, bool) {
	m := leadRe.FindStringIndex(ln)
	if m == nil {
		return location{}, "", false
	}
	c := leadCitationRe.FindStringSubmatch(ln[m[1]:])
	if c == nil {
		return location{}, "", false
	}
	at, ok := toLocation(c[1], c[2])
	return at, ln[m[1]+len(c[0]):], ok
}

// severityOf reads the severity tag and the statement from a finding bullet's
// text after its location: the closing marks the location stood behind go,
// then the tag, then the dash or colon before the statement.
func severityOf(rest string) (string, string) {
	rest = strings.TrimLeft(rest, "*_`)]>\"' \t")
	sev := ""
	if m := severityTagRe.FindStringSubmatch(rest); m != nil {
		sev = strings.ToLower(m[1])
		rest = rest[len(m[0]):]
	}
	rest = strings.TrimLeft(rest, " \t-:—–")
	return sev, strings.TrimSpace(rest)
}

// clipBytes bounds s to n bytes on a rune boundary.
func clipBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return strings.TrimSpace(s[:n]) + "..."
}

// capRecordText is the body of the record a lane files for f.
func capRecordText(st State, lane Lane, filing *capFiling, f capFinding) string {
	statement := clipBytes(termsafe.Sanitize(f.statement), maxCapStatement)
	if statement == "" {
		statement = "The finding states nothing beyond its location."
	}
	what := "building " + st.Intent + " against " + st.Spec
	if iss := st.Issue(); iss != "" {
		what = "fixing " + iss
	}
	r := filing.round
	return fmt.Sprintf("%s\n\nThe %s (reviewer %d) of lane %s in run %s, %s, found this at %s in round %d, which judged %s. "+
		"The round came after the run's cap of %s, and nothing it left was a security, major or critical finding, "+
		"so the lane landed and its landing filed this %s finding as an open issue.\n",
		statement, f.role, f.reviewer, lane.ID, st.RunID, what, f.foundAt(), r.Round, r.HeadSHA, fixRoundsPhrase(st.FixRoundCap()), f.severity)
}

// capRemedy is the remedy of the record a lane files for f: one line.
func capRemedy(f capFinding) string {
	r := clipBytes(strings.Join(strings.Fields(termsafe.Sanitize(f.remedy)), " "), maxCapRemedy)
	if r == "" {
		return issueschema.MachineRemedy
	}
	return r
}

// match is the index of the finding a record's text files, or -1: an issue
// record valid as written whose found_during is the filing's and whose
// found_at and severity are one finding's that taken does not hold already.
func (f *capFiling) match(content string, taken map[int]bool) int {
	fm, _, err := issuerecord.Parse(content)
	if err != nil || issuerecord.ValidateStrict(fm) != nil {
		return -1
	}
	if s, _ := fm["found_during"].(string); s != f.foundDuring {
		return -1
	}
	at, _ := fm["found_at"].(string)
	sev, _ := fm["severity"].(string)
	for i, x := range f.findings {
		if !taken[i] && at == x.foundAt() && sev == x.severity {
			return i
		}
	}
	return -1
}

// fileAtCap files each finding of filing as an open issue in the lane's
// worktree, through the ledger's capture, unless the worktree's open/ already
// holds its record, as a call killed after the capture leaves it. It says how
// many it filed and how many it found.
func fileAtCap(st State, lane Lane, filing *capFiling) (filed, found int, err error) {
	open := filepath.Join(lane.Worktree, filepath.FromSlash(capture.LedgerRelPath), string(capture.StateOpen))
	names, err := filepath.Glob(filepath.Join(open, "iss-*.md"))
	if err != nil {
		return 0, 0, err
	}
	taken := map[int]bool{}
	for _, name := range names {
		info, err := os.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxRecordBytes {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		if i := filing.match(string(data), taken); i >= 0 {
			taken[i] = true
			found++
		}
	}
	for i, x := range filing.findings {
		if taken[i] {
			continue
		}
		if _, err := capture.Capture(capture.CaptureRequest{RepoRoot: lane.Worktree, Text: capRecordText(st, lane, filing, x),
			Severity: capture.Severity(x.severity), Category: "bug", Source: "impl-review",
			FoundDuring: filing.foundDuring, FoundAt: x.foundAt(), Remedy: capRemedy(x)}); err != nil {
			return filed, found, fmt.Errorf("filing the finding at %s: %w", x.foundAt(), err)
		}
		filed++
	}
	return filed, found, nil
}

// openAdds are the entries of git's raw list that add a record to the issue
// store's open/.
func openAdds(raw string) ([]rawEntry, error) {
	entries, err := parseRawDiff(raw)
	if err != nil {
		return nil, err
	}
	var out []rawEntry
	for _, e := range entries {
		if store, bucket, _, ok := storeRecord(e.path); ok && store.rel == issueStore.rel && bucket == string(capture.StateOpen) && e.status == "A" {
			out = append(out, e)
		}
	}
	return out, nil
}

// filedAdds matches each added open record to the finding of filing it files:
// the id each finding's record carries, by the finding's index, and the path
// of the first added record that files none, "" when every one files one.
func filedAdds(repo string, filing *capFiling, adds []rawEntry) (map[int]string, string, error) {
	ids := map[int]string{}
	if len(adds) == 0 {
		return ids, "", nil
	}
	if filing == nil {
		return nil, adds[0].path, nil
	}
	objects := make([]string, len(adds))
	for i, e := range adds {
		objects[i] = e.newObject
	}
	blobs, err := gitutil.CatFileBatch(repo, objects, len(adds)*(maxRecordBytes+256))
	if err != nil || len(blobs) != len(adds) {
		return nil, adds[0].path, nil
	}
	taken := map[int]bool{}
	for k, e := range adds {
		if blobs[k].Missing {
			return nil, e.path, nil
		}
		i := filing.match(blobs[k].Content, taken)
		if i < 0 {
			return nil, e.path, nil
		}
		taken[i] = true
		fm, _, _ := issuerecord.Parse(blobs[k].Content)
		id, _ := fm["id"].(string)
		ids[i] = id
	}
	return ids, "", nil
}

// filingLacks names the first finding of filing no record added in raw files,
// "" when each has its record.
func filingLacks(repo string, filing *capFiling, raw string) (string, error) {
	if filing == nil {
		return "", nil
	}
	adds, err := openAdds(raw)
	if err != nil {
		return "", err
	}
	ids, odd, err := filedAdds(repo, filing, adds)
	if err != nil {
		return "", err
	}
	if odd != "" {
		return "a record of " + strconv.Quote(termsafe.Sanitize(odd)) + " that files no finding left at the fix-round cap", nil
	}
	for i, x := range filing.findings {
		if _, ok := ids[i]; !ok {
			return "the record filing the " + x.severity + " finding at " + x.foundAt() + " left at the fix-round cap", nil
		}
	}
	return "", nil
}

// filedIDs are the ids of the records the commit range base..head adds for
// filing, in finding order.
func filedIDs(repo string, filing *capFiling, base, head string) ([]string, error) {
	if filing == nil {
		return nil, nil
	}
	raw, err := gitutil.RunCappedAsStored(repo, maxBaseListing, "diff-tree", "-r", "--raw", "--no-renames", "--no-abbrev", "--ignore-submodules=none", "-z", base, head, "--")
	if err != nil {
		return nil, fmt.Errorf("reading what %s changes: %w", shortSHA(head), err)
	}
	adds, err := openAdds(raw)
	if err != nil {
		return nil, err
	}
	ids, _, err := filedAdds(repo, filing, adds)
	if err != nil {
		return nil, err
	}
	var out []string
	for i := range filing.findings {
		if id, ok := ids[i]; ok && id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

// landingAssisted are the records commit's Assisted-by: trailers: one per model
// the lane's receipts reported, and, where the commit files findings left at the
// fix-round cap, one per model of the reviewers whose words those records carry.
func landingAssisted(lane Lane, filing *capFiling) ([]string, string) {
	out, gap := assistedByTrailers(lane.Receipts)
	if gap != "" {
		return nil, gap
	}
	if filing != nil {
		for _, f := range filing.findings {
			if t := "Assisted-by: " + f.assisted; !slices.Contains(out, t) {
				out = append(out, t)
			}
		}
	}
	return out, ""
}

// filedPhrase names how many findings a filing holds.
func filedPhrase(n int) string {
	if n == 1 {
		return "1 finding"
	}
	return fmt.Sprintf("%d findings", n)
}

// capFilingScope is what the round that reads a records commit is told of the
// records it files for the findings the lane left at the fix-round cap, "" for
// a lane that left none.
func capFilingScope(lane Lane) string {
	r := lane.capRound()
	if r == nil {
		return ""
	}
	return fmt.Sprintf("This lane reached its landing at the run's cap of fix rounds: round %d at `%s` did not pass, and every finding it left was minor or nitpick, "+
		"so this commit also files each of them as an open issue in `%s/%s/`. Judge each such record against the finding it files: its location, severity, statement and remedy.\n\n",
		r.Round, r.HeadSHA, capture.LedgerRelPath, capture.StateOpen)
}
