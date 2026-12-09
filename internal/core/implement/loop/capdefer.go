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
	"errors"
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
	"github.com/intentdriven/abcd/internal/core/mdrecord"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// findingSeverityLine is what a ruthless reviewer's brief says of each finding's
// severity and remedy, which the fix-round cap reads.
const findingSeverityLine = "Tag each finding bullet with its severity straight after its location, one of `[security]`, `[critical]`, `[major]`, `[minor]` or `[nitpick]` " +
	"(`- **path/file.go:12** [minor] — ...`; a NOTE is minor or nitpick, and any finding bearing on security is `[security]`), and give a minor or nitpick finding a nested `- *Remedy:* <the fix, one line>`. " +
	"Once the lane has taken the run's fix rounds, a round whose findings are all minor or nitpick lets the lane land with each filed as an open issue; " +
	"a security finding, an untagged one and a bullet that does not lead with its `file:line` hold the lane instead."

// The severities a finding below major carries, which the cap files.
var belowMajor = []string{string(capture.SeverityMinor), string(capture.SeverityNitpick)}

// severityTagRe is the severity tag a finding bullet's text opens with once its
// location is read.
var severityTagRe = regexp.MustCompile(`^\[(?i:(security|critical|major|minor|nitpick))\]`)

// severitySecurity is the severity a ruthless reviewer's finding reads as when
// its tag or its words bear on security: it holds the lane as a failing
// security reviewer does, and nothing is filed for it in public.
const severitySecurity = "security"

// securityWordsRe is the wording that makes a ruthless reviewer's finding read
// as bearing on security, wherever in its bullet or the lines nested under it
// (the rule the run's coordinator set for the facilitator in auto mode,
// dcn-2612021257543635). Each stem matches anywhere, in any case, inside an
// identifier too (access_token, api_secret, oauth, unsanitized), with two
// exceptions: cwe and leak only at the start of a word, and auth not where or
// follows it (author, authored, authority) unless authoris or authoriz does
// (authorization, unauthorized). The false holds this brings, an escaped
// string or a tokenizer, are the cost the rule accepts.
var securityWordsRe = regexp.MustCompile(`(?i)security|vulnerab|inject|traversal|secret|credential|token|privileg|bypass|\bcwe|` +
	`attacker|exploit|\bleak|symlink|untrusted|sanitiz|escap|overflow|password|auth(?:$|[^o]|o(?:$|[^r])|ori[sz])`)

// capLabelRe is a label a return writes between its findings, as a line or a
// sub-heading, which names no finding of its own.
var capLabelRe = regexp.MustCompile(`(?i)^[ \t]*(?:#{1,6}[ \t]+)?[*_]*[ \t]*(?:fix[- ]first|notes?|non[- ]blocking|blocking)[ \t]*[*_]*[ \t]*:?[ \t]*[*_]*[ \t]*$`)

// severityRank orders the severities a location may carry, so the worst tag
// read at one location is the one it keeps; an untagged finding ranks as the
// worst, since nothing says it is small.
var severityRank = map[string]int{"nitpick": 1, "minor": 2, "major": 3, "critical": 4, severitySecurity: 5, "": 6}

// nestedItemRe is an indented list item, the shape of a line nested under a
// finding bullet.
var nestedItemRe = regexp.MustCompile(`^(?:[ \t]{2,}|\t)(?:[-*+]|[0-9]{1,9}[.)])[ \t]+`)

// recordIDRe is a record id written in prose, which record-lint holds to name a
// record the repository has.
var recordIDRe = regexp.MustCompile(`\b(?:iss|itd|spc|adr|dcn)-[0-9]+\b`)

// The kinds of line eachCapFindingsLine hands over.
const (
	capLineSection = iota // a line of a Findings section
	capLineMasked         // one a code fence or HTML comment masks there
	capLineAfter          // one after a heading ended a Findings section
)

// eachCapFindingsLine is eachFindingsLine with more handed over, so the cap
// reads every line a finding could hide in: the lines a code fence or an HTML
// comment masks inside a Findings section, a heading indented one to three
// columns there (as inside a list item) as a line of the section rather than
// its end, and every line after a column-0 heading ended a section, where a
// finding bullet stands outside any section.
func eachCapFindingsLine(text string, fn func(ln string, kind int)) {
	lines := strings.Split(text, "\n")
	mask := mdrecord.Read(lines, mdrecord.ListNested).Mask
	depth, ended := 0, false
	for i, ln := range lines {
		if mask[i]&(mdrecord.MaskFence|mdrecord.MaskComment) != 0 {
			if depth > 0 {
				fn(ln, capLineMasked)
			}
			continue
		}
		d := headingDepth(ln)
		switch {
		case d > 0 && findingsHeading.MatchString(ln):
			if depth == 0 || d < depth {
				depth = d
			}
		case d > 0 && depth > 0 && (d > depth || ln[0] == ' ' || ln[0] == '\t'):
			fn(ln, capLineSection)
		case d > 0 && depth > 0:
			depth, ended = 0, true
		case depth > 0:
			fn(ln, capLineSection)
		case ended:
			fn(ln, capLineAfter)
		}
	}
}

// outsideFindingRe is a list item outside any Findings section that reads as
// a finding bullet: one leading with a bold location, or with a severity tag.
var outsideFindingRe = regexp.MustCompile("^[ \t]{0,3}(?:[-*+]|[0-9]{1,9}[.)])[ \t]+(?:(?:\\*\\*|__)`?/?[A-Za-z0-9_.][A-Za-z0-9_./+@-]*:[0-9]|[*_`]*\\[(?i:security|critical|major|minor|nitpick)\\])")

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
//
// A round a sync opened that passed after the cap round withdraws nothing: the
// sync merged the default branch and changed none of the lane's own work, so
// the findings the cap let the lane land with still stand, and the landing
// files them from the cap round.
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
		if !l.opensAfterSync(r) {
			return nil
		}
	}
	return nil
}

// capRoundBefore reports whether round r, which a sync of the lane opened,
// follows a round the lane went to its landing from at the fix-round cap: the
// lane's latest round before it over its own change, past any other passing
// round a sync opened, did not pass.
func (l Lane) capRoundBefore(r ValidationRound) bool {
	if !l.opensAfterSync(r) {
		return false
	}
	at := slices.IndexFunc(l.Validation, func(v ValidationRound) bool { return v.Round == r.Round })
	for i := at - 1; i >= 0; i-- {
		p := l.Validation[i]
		if l.readsRecords(p) {
			continue
		}
		if slices.ContainsFunc(p.Validators, func(v ValidatorRun) bool { return v.Verdict != "" && !v.Pass }) {
			return true
		}
		if !l.opensAfterSync(p) {
			return false
		}
	}
	return false
}

// opensAfterSync reports whether a sync of the lane opened round r.
func (l Lane) opensAfterSync(r ValidationRound) bool {
	return slices.ContainsFunc(l.Syncs, func(s Sync) bool { return s.Round == r.Round })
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
		found, unread := readCapFindings(string(raw), lane.Worktree)
		if unread != "" {
			return nil, fmt.Sprintf("the %s's return holds %s, which reads as a major finding", v.Role, unread), nil
		}
		if len(found) == 0 {
			return nil, fmt.Sprintf("the %s said %s and locates no finding to file, which reads as a major finding", v.Role, v.Verdict), nil
		}
		for _, x := range found {
			switch {
			case x.severity == severitySecurity:
				// Neither the finding nor its place is named: a security finding is
				// named nowhere public.
				return nil, fmt.Sprintf("a finding of the %s bears on security, which holds the lane as a security finding does", v.Role), nil
			case x.severity == "":
				return nil, fmt.Sprintf("the %s's finding at %s carries no severity, which reads as major", v.Role, x.foundAt()), nil
			case !slices.Contains(belowMajor, x.severity):
				return nil, fmt.Sprintf("the %s's finding at %s is %s", v.Role, x.foundAt(), x.severity), nil
			case !fileHeld(lane.Worktree, x.file):
				return nil, fmt.Sprintf("the %s's finding at %s names no file the lane's worktree holds, so it cannot be filed there", v.Role, x.foundAt()), nil
			}
			if id := unresolvedID(lane.Worktree, x.statement+" "+x.remedy); id != "" {
				return nil, fmt.Sprintf("the %s's finding at %s cites %s, which names no record the lane's worktree holds, so record-lint would refuse its record", v.Role, x.foundAt(), id), nil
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
// one to file from (a sync took away a file a finding names, say) is refused:
// capLanding hands the lane back on it instead, where the landing may.
func capFilingOf(c Context, lane Lane) (*capFiling, error) {
	f, why, err := capLanding(c, lane)
	if err != nil {
		return nil, err
	}
	if why != "" {
		return nil, refuse(string(StageLand), "", lane.ID, why,
			"put back the round's returns as the loop recorded them, or restore the run's state file, then run `abcd implement step` again")
	}
	return f, nil
}

// capLanding is capFilingOf with why the round no longer reads as one to file
// from, "" when it does or there is none.
func capLanding(c Context, lane Lane) (*capFiling, string, error) {
	r := lane.capRound()
	if r == nil {
		return nil, "", nil
	}
	f, why, err := capFilingFor(c, lane, *r)
	if err != nil || why == "" {
		return f, "", err
	}
	return nil, fmt.Sprintf("round %d did not pass, and the lane went to its landing because every finding it left was below major, but now %s", r.Round, why), nil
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
// as recordFindings reads their locations: the severity its tag gives, or
// severitySecurity where its words bear on security, the statement after it,
// and the remedy a nested line names. A location cited twice keeps the worst
// severity read at it and both statements. It also says what of the section it
// cannot read, "" when it reads all of it. Every line of the section is read:
// a line at column 0 straight after a finding continues it, its tag and words
// read with it; a label (FIX-FIRST, NOTES) names no finding. What holds is a
// top-level list item that does not lead with a `file:line`, an indented one
// nested under no located finding or opening with a tag or a location, a
// sub-heading or a paragraph attached to no finding, and a finding bullet a
// code fence or comment hides, wherever in the section it opens or closes.
func readCapFindings(text, worktree string) ([]capFinding, string) {
	var out []capFinding
	index := map[location]int{}
	cur := -1
	unread := ""
	hold := func(why string) {
		if unread == "" {
			unread = why
		}
	}
	// blank is whether the line before was blank, which ends a paragraph: a line
	// at column 0 after it continues nothing.
	blank := false
	eachCapFindingsLine(relativeTo(text, worktree), func(ln string, kind int) {
		switch kind {
		case capLineAfter:
			if outsideFindingRe.MatchString(ln) || locatedAndTagged(ln) {
				hold("a finding bullet after a heading that ended the Findings section")
			}
			return
		case capLineMasked:
			if hiddenFinding(ln) {
				hold("a finding bullet a code fence or comment hides")
			}
			blank = false
			return
		}
		if strings.TrimSpace(ln) == "" {
			blank = true
			return
		}
		wasBlank := blank
		blank = false
		if capLabelRe.MatchString(ln) {
			cur = -1
			return
		}
		if headingDepth(ln) > 0 {
			hold("a sub-heading under Findings that is not a label")
			cur = -1
			return
		}
		if at, rest, ok := leadBullet(ln); ok {
			sev, statement := severityOf(rest)
			if securityWordsRe.MatchString(rest) {
				sev = severitySecurity
			}
			if i, seen := index[at]; seen {
				if severityRank[sev] > severityRank[out[i].severity] {
					out[i].severity = sev
				}
				if statement != "" {
					out[i].statement = strings.TrimSpace(out[i].statement + "; " + statement)
				}
				cur = i
				return
			}
			index[at] = len(out)
			out = append(out, capFinding{file: at.file, line: at.line, severity: sev, statement: statement})
			cur = len(out) - 1
			return
		}
		if leadRe.MatchString(ln) {
			hold("a finding bullet that does not lead with its file:line")
			cur = -1
			return
		}
		if ln[0] != ' ' && ln[0] != '\t' {
			if cur < 0 || wasBlank {
				hold("a paragraph under Findings attached to no finding")
				cur = -1
				return
			}
			// The finding's own text, wrapped onto a line at column 0.
			line := strings.TrimSpace(ln)
			if m := severityTagRe.FindStringSubmatch(strings.TrimLeft(line, "*_`")); m != nil {
				if sev := strings.ToLower(m[1]); severityRank[sev] > severityRank[out[cur].severity] {
					out[cur].severity = sev
				}
			}
			if securityWordsRe.MatchString(line) {
				out[cur].severity = severitySecurity
			}
			out[cur].statement = strings.TrimSpace(out[cur].statement + " " + line)
			return
		}
		if cur < 0 {
			hold("an indented line under Findings attached to no finding")
			return
		}
		if m := nestedItemRe.FindStringIndex(ln); m != nil {
			item := ln[m[1]:]
			if bare := strings.TrimLeft(item, "*_`(<\"' \t"); severityTagRe.MatchString(bare) ||
				leadCitationRe.MatchString(strings.TrimLeft(bare, "[")) {
				hold("an indented finding bullet under another finding")
				return
			}
		}
		if nestedItemRe.FindStringIndex(ln) == nil {
			// An indented line of the finding's own text: a tag it opens with is
			// the finding's too.
			if m := severityTagRe.FindStringSubmatch(strings.TrimLeft(ln, " \t*_`")); m != nil {
				if sev := strings.ToLower(m[1]); severityRank[sev] > severityRank[out[cur].severity] {
					out[cur].severity = sev
				}
			}
		}
		if securityWordsRe.MatchString(ln) {
			out[cur].severity = severitySecurity
		}
		if m := remedyLineRe.FindStringSubmatch(ln); m != nil && out[cur].remedy == "" {
			out[cur].remedy = strings.TrimSpace(m[1])
		}
	})
	if unread == "" && unclosedBlock(text) {
		unread = "a code fence or comment left open, which hides every line after it"
	}
	return out, unread
}

// locatedAndTagged reports whether a list item leads with a `file:line`, in
// whatever marks, followed by a severity tag: a finding's shape, never a
// verdict's line.
func locatedAndTagged(ln string) bool {
	_, rest, ok := leadBullet(ln)
	if !ok {
		return false
	}
	sev, _ := severityOf(rest)
	return sev != ""
}

// hiddenFinding reports whether a line a fence or comment masks would read as a
// finding bullet: any list item at the top level, and at any indent one leading
// with a `file:line` or opening with a severity tag. A list quoted at the top
// level of an evidence fence holds the lane too, the cost of the rule.
func hiddenFinding(ln string) bool {
	// A list item at the top level holds whatever it says: a fence closed in the
	// wrong place may hide any finding, located or not.
	if leadRe.MatchString(ln) {
		return true
	}
	t := " " + strings.TrimLeft(ln, " \t")
	if _, _, ok := leadBullet(t); ok {
		return true
	}
	m := nestedItemRe.FindStringIndex(" " + t)
	if m == nil {
		return false
	}
	// The marks a location stands behind go; a tag keeps its own bracket.
	return severityTagRe.MatchString(strings.TrimLeft((" " + t)[m[1]:], "*_`(<\"' \t"))
}

// unclosedBlock reports whether text ends inside a fenced code block or an HTML
// comment, which masks every finding bullet after its opening: a line set after
// the text reads as masked only then.
func unclosedBlock(text string) bool {
	lines := append(strings.Split(text, "\n"), "", "end")
	mask := mdrecord.Read(lines, mdrecord.ListNested).Mask
	return mask[len(lines)-1]&(mdrecord.MaskFence|mdrecord.MaskComment) != 0
}

// unresolvedID is the first record id text cites that names no record file
// under the worktree's .abcd/, "" when each names one.
func unresolvedID(worktree, text string) string {
	ids := recordIDRe.FindAllString(text, -1)
	if len(ids) == 0 {
		return ""
	}
	var names, adrs []string
	adrDir := filepath.Join(worktree, ".abcd", "development", "decisions", "adrs")
	_ = filepath.WalkDir(filepath.Join(worktree, ".abcd"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			names = append(names, d.Name())
			if filepath.Dir(path) == adrDir {
				adrs = append(adrs, d.Name())
			}
		}
		return nil
	})
	named := func(in []string, key string) bool {
		return slices.ContainsFunc(in, func(n string) bool { return n == key+".md" || strings.HasPrefix(n, key+"-") })
	}
	for _, id := range ids {
		if num, ok := strings.CutPrefix(id, "adr-"); ok {
			// An ADR's file in the ADR store carries its number alone, an ordinal
			// padded to four digits (adr-43 is 0043-...), and no adr- prefix.
			if len(num) < 4 {
				num = strings.Repeat("0", 4-len(num)) + num
			}
			if !named(adrs, num) {
				return id
			}
			continue
		}
		if !named(names, id) {
			return id
		}
	}
	return ""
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

// captureAtCap is the ledger's capture the cap files through; a test stands in
// for it to make the capture refuse or degrade.
var captureAtCap = capture.Capture

// capFiled is what fileAtCap did: how many records it filed, how many it found
// a killed call had filed, and what the capture said of each record it altered
// or could not redact (its redaction-degraded note), for the run's record.
type capFiled struct {
	filed, found int
	notes        []string
	// paths are the records this call wrote, which a refusal that will come
	// again takes back out, so the hand-back leaves the worktree as it was.
	paths []string
}

// fileAtCap files each finding of filing as an open issue in the lane's
// worktree, through the ledger's capture, unless the worktree's open/ already
// holds its record, as a call killed after the capture leaves it.
func fileAtCap(st State, lane Lane, filing *capFiling) (capFiled, error) {
	var done capFiled
	open := filepath.Join(lane.Worktree, filepath.FromSlash(capture.LedgerRelPath), string(capture.StateOpen))
	names, err := filepath.Glob(filepath.Join(open, "iss-*.md"))
	if err != nil {
		return done, err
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
			done.found++
			// A record a killed call filed is taken back out with this call's own.
			done.paths = append(done.paths, name)
		}
	}
	for i, x := range filing.findings {
		if taken[i] {
			continue
		}
		res, err := captureAtCap(capture.CaptureRequest{RepoRoot: lane.Worktree, Text: capRecordText(st, lane, filing, x),
			Severity: capture.Severity(x.severity), Category: "bug", Source: "impl-review",
			FoundDuring: filing.foundDuring, FoundAt: x.foundAt(), Remedy: capRemedy(x)})
		if err != nil {
			return done, fmt.Errorf("filing the finding at %s: %w", x.foundAt(), err)
		}
		// The capture names its record relative to the worktree.
		p := filepath.FromSlash(res.Path)
		if !filepath.IsAbs(p) {
			p = filepath.Join(lane.Worktree, p)
		}
		done.paths = append(done.paths, p)
		if res.Degraded != "" {
			done.notes = append(done.notes, fmt.Sprintf("the record filing the finding at %s was written with redaction degraded: %s", x.foundAt(), termsafe.Sanitize(res.Degraded)))
		}
		if res.Redacted > 0 {
			done.notes = append(done.notes, fmt.Sprintf("the record filing the finding at %s had %d span(s) redacted", x.foundAt(), res.Redacted))
		}
		done.filed++
	}
	return done, nil
}

// capRefusalFinal reports whether the capture's refusal is one a later call
// meets again: the request itself refused (a found_at, a remedy, a field
// value), or text the redactor cannot resolve or has no scanner for. Contention
// for the ledger's lock, and a write that failed, may pass on a later call.
func capRefusalFinal(err error) bool {
	var field *capture.FieldValueError
	return errors.As(err, &field) || errors.Is(err, capture.ErrRequestRefused) || errors.Is(err, capture.ErrRemedyRequired) ||
		errors.Is(err, capture.ErrRedactionResidual) || errors.Is(err, capture.ErrScannerUnavailable)
}

// capHandBackOutcome is the outcome handing a lane back at its fix-round cap
// from round r: the hand-back's own summary for the run's record, and why the
// cap rule did not let the lane land, which names no finding's words.
func capHandBackOutcome(st State, r ValidationRound, why string) Outcome {
	hb := capLandingHandBack(st, r)
	return Outcome{HandBack: hb, Note: handBackSummary(keyOf(st), *hb) + "; " + why}
}

// capLandingHandBack is the hand-back of a lane at its fix-round cap, at its
// validate stage or at a landing that cannot file what the cap round left: the
// round's verdicts, the returns of the validators that did not pass, and what
// an audit among them left unmet or undecided.
func capLandingHandBack(st State, r ValidationRound) *HandBack {
	hb := &HandBack{Verdict: VerdictUnachievable, Round: r.Round, FixRounds: st.FixRoundCap(), Verdicts: verdictsLine(r)}
	for _, v := range r.Validators {
		if v.Verdict == "" || v.Pass {
			continue
		}
		hb.Findings = append(hb.Findings, v.Return)
		if v.Audit != nil {
			hb.NotMet = append(hb.NotMet, v.Audit.NotMet...)
			hb.Undecided = append(hb.Undecided, v.Audit.Inconclusive...)
			hb.Unmeetable = append(hb.Unmeetable, v.Audit.Unmeetable...)
		}
	}
	return hb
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
		"so this commit also files each of them as an open issue in `%s/%s/`. Judge each such record against the finding it files: its location, severity, statement and remedy. "+
		"A record that bears on security must not be public: say so as a FIX FIRST finding against it, naming only its file.\n\n",
		r.Round, r.HeadSHA, capture.LedgerRelPath, capture.StateOpen)
}
