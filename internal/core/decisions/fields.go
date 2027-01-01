package decisions

// fields.go is what a decision keeps beyond its line (spc-2610040741034208,
// step 6): its door, its risk and the steps that reverse it, the files it
// touched, the texts it changes on who may do an act (ruletexts.go), the run,
// agent and intent it was taken in, whether it was taken
// while the technical facilitator was on auto and, on auto, a one-way door held
// for the facilitator (decision 53), and the review mark a person makes at a
// terminal (D39). Every field is optional: a record written before them reads as
// it always did, and a value outside its shape reads as absent rather than
// refusing the record, so a reader never loses a decision over a field.
//
// The fields sit in the record's frontmatter, after the three required keys,
// in a fixed order:
//
//	door: one-way | two-way
//	risk: high | low
//	reverse: "<the steps that reverse it, one line>"
//	files: ["<repository-relative path>", ...]
//	rule_texts: none | ["<repository-relative path>", ...]
//	rule_texts_edited: true
//	rule_issue: iss-<N>
//	run: run-<16 digits>
//	agent: <the agent that took it>
//	intent: itd-<digits>
//	on_auto: true
//	held_for: facilitator
//	reviewed_by: "the person"
//	reviewed_at: <RFC 3339 instant, UTC>
//	verdict: accepted | kept
//
// A record takes two edits after it is written, both in its frontmatter: the
// review mark, three lines added before the block closes, in place of any lines
// of a mark record-lint reports as not one; and what record-lint asks of a
// declaration of rule texts, or of the id and date of one dated after today. The
// verdict is the person's answer (iss-2612162232239900): accepted puts the
// decision in force; kept withdraws it, so the earlier rule it would have
// changed stands, and a plan that cites it owes rework (the kept_decisions row,
// keptRow in internal/core/intent/keptcite.go). A mark written before the verdict existed carries no verdict line and reads as
// accepted, which is the one answer the review could then give.

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The closed sets of the door, the risk and the hold.
const (
	DoorOneWay         = "one-way"
	DoorTwoWay         = "two-way"
	RiskHigh           = "high"
	RiskLow            = "low"
	HeldForFacilitator = "facilitator"
	// VerdictAccepted is a review that puts the decision in force.
	VerdictAccepted = "accepted"
	// VerdictKept is a review that withdraws the decision: the earlier rule
	// it would have changed stands.
	VerdictKept = "kept"
)

// verdicts is the review's closed set of answers, in the order the help lists
// them.
func verdicts() []string { return []string{VerdictAccepted, VerdictKept} }

// Doors is the door's closed set, in the order the help lists it.
func Doors() []string { return []string{DoorOneWay, DoorTwoWay} }

// Risks is the risk's closed set, in the order the help lists it.
func Risks() []string { return []string{RiskHigh, RiskLow} }

// The refusals of the fields and of the review mark, each a sentinel a front
// door can tell apart. Nothing is written on any of them.
var (
	// ErrInvalidField: a field given to RecordWith is not one the record can
	// carry; the error says which.
	ErrInvalidField = errors.New("a field the decision record cannot carry")
	// ErrUnknownDecision: the id is not a decision id, or names no record the
	// folder's reader reads.
	ErrUnknownDecision = errors.New("no such decision record")
	// ErrAlreadyReviewed: the record carries a review mark already, which is
	// never overwritten.
	ErrAlreadyReviewed = errors.New("the decision is already marked reviewed")
)

const (
	// maxFiles bounds the files one decision names.
	maxFiles = 64
	// maxFileBytes bounds one file's path.
	maxFileBytes = 512
	// maxReverseBytes bounds the reversal's one line.
	maxReverseBytes = 2048
)

var (
	runRe    = regexp.MustCompile(`^run-[0-9]{16}$`)
	agentRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_./-]{0,127}$`)
	intentRe = regexp.MustCompile(`^itd-[0-9]+$`)
	// volumeRe is a path that opens with a drive letter, absolute elsewhere.
	volumeRe = regexp.MustCompile(`^[A-Za-z]:`)
)

// Meta is what a recording keeps beside its line. The zero value keeps
// nothing, and the record is the plain shape.
type Meta struct {
	// Door is DoorOneWay or DoorTwoWay, or "" for not said.
	Door string
	// Risk is RiskHigh or RiskLow, or "" for not said.
	Risk string
	// Reverse is the steps that reverse the decision, collapsed to one line.
	Reverse string
	// Files are the files it touched, each relative to the repository's root.
	Files []string
	// NoRuleText says it changes no text on who may do an act; RuleTexts are
	// the texts it does change, each relative to the repository's root. The
	// two are never both set. RuleTextsEdited says the change that recorded it
	// edited every one, and RuleIssue names the open issue that rewords them.
	NoRuleText      bool
	RuleTexts       []string
	RuleTextsEdited bool
	RuleIssue       string
	// Run, Agent and Intent are the run it was taken in, the agent that took
	// it and the intent the run delivers.
	Run, Agent, Intent string
	// OnAuto says it was taken while the technical facilitator was on auto.
	OnAuto bool
	// HeldFor is HeldForFacilitator for a one-way door taken on auto, which
	// waits for the facilitator rather than being acted on.
	HeldFor string

	// redacted counts the spans normalise had the redactor replace.
	redacted int
}

// ValidFile is p as a decision names a file: a path relative to the
// repository's root, slash-separated and cleaned. It refuses an empty path, an
// absolute one, one that climbs out of the repository, a backslash (a climb on
// another system), a first segment that holds a colon (a scheme or a drive),
// opens with a tilde (a home) or with a hyphen (an option, to a tool handed
// it), and a byte the record's list cannot carry: a control or hidden rune, a
// comma, a quote or a bracket. The refusal never repeats p.
func ValidFile(p string) (string, error) {
	switch {
	case p == "" || strings.TrimSpace(p) != p:
		return "", fmt.Errorf("%w: a file is a path relative to the repository's root, not blank or padded", ErrInvalidField)
	case strings.IndexFunc(p, func(r rune) bool { return unicode.IsControl(r) || termsafe.IsHidden(r) }) >= 0:
		return "", fmt.Errorf("%w: a file's path holds a control or hidden character", ErrInvalidField)
	case strings.ContainsAny(p, `,"'[]\`):
		return "", fmt.Errorf("%w: a file's path holds a comma, a quote, a bracket or a backslash, which the record's list cannot carry", ErrInvalidField)
	case strings.HasPrefix(p, "/") || filepath.IsAbs(p) || volumeRe.MatchString(p):
		return "", fmt.Errorf("%w: a file is a path relative to the repository's root, and an absolute path was given", ErrInvalidField)
	}
	if err := opening(p); err != nil {
		return "", err
	}
	// Cleaning can bring another segment to the front (./-rf, a/../~/x), so
	// the opening is judged again on the path the record keeps.
	c := path.Clean(p)
	if err := opening(c); err != nil {
		return "", err
	}
	switch {
	case c == "." || c == "":
		return "", fmt.Errorf("%w: a file names a file, and the path given names the repository's root", ErrInvalidField)
	case c == ".." || strings.HasPrefix(c, "../"):
		return "", fmt.Errorf("%w: a file is a path inside the repository, and the path given climbs out of it", ErrInvalidField)
	case len(c) > maxFileBytes:
		return "", fmt.Errorf("%w: a file's path is past %d bytes", ErrInvalidField, maxFileBytes)
	}
	return c, nil
}

// opening refuses a path whose first segment holds a colon (a scheme or a
// drive) or opens with a tilde (a home) or a hyphen (an option).
func opening(p string) error {
	switch {
	case strings.Contains(strings.SplitN(p, "/", 2)[0], ":"):
		return fmt.Errorf("%w: a file is a path relative to the repository's root, and the path given opens with a scheme or a drive", ErrInvalidField)
	case strings.HasPrefix(p, "~"):
		return fmt.Errorf("%w: a file is a path relative to the repository's root, and the path given opens with a home", ErrInvalidField)
	case strings.HasPrefix(p, "-"):
		return fmt.Errorf("%w: a file's path opens with a hyphen, which a tool handed it reads as an option", ErrInvalidField)
	}
	return nil
}

// normalise checks m and returns it as the record keeps it: the reversal as
// one line passed through the canonical scanner, the files cleaned and each
// kept once in the order given.
func (m Meta) normalise(root string) (Meta, error) {
	out := m
	if m.Door != "" && !slices.Contains(Doors(), m.Door) {
		return Meta{}, fmt.Errorf("%w: the door is one of %s", ErrInvalidField, strings.Join(Doors(), ", "))
	}
	if m.Risk != "" && !slices.Contains(Risks(), m.Risk) {
		return Meta{}, fmt.Errorf("%w: the risk is one of %s", ErrInvalidField, strings.Join(Risks(), ", "))
	}
	if m.HeldFor != "" && m.HeldFor != HeldForFacilitator {
		return Meta{}, fmt.Errorf("%w: a decision is held only for the %s", ErrInvalidField, HeldForFacilitator)
	}
	// A stamp is what the checkout said of the moment, not what the recorder
	// typed, so one out of its shape is left off rather than refusing a
	// recording that cannot correct it.
	if !runRe.MatchString(m.Run) {
		out.Run = ""
	}
	if !agentRe.MatchString(m.Agent) {
		out.Agent = ""
	}
	if !intentRe.MatchString(m.Intent) {
		out.Intent = ""
	}
	out.Reverse = strings.Join(strings.Fields(m.Reverse), " ")
	if out.Reverse != "" {
		if strings.IndexFunc(out.Reverse, func(r rune) bool { return unicode.IsControl(r) || termsafe.IsHidden(r) }) >= 0 {
			return Meta{}, fmt.Errorf("%w: the steps that reverse it hold a control or hidden character", ErrInvalidField)
		}
		if len(out.Reverse) > maxReverseBytes {
			return Meta{}, fmt.Errorf("%w: the steps that reverse it are past %d bytes; name them in one line", ErrInvalidField, maxReverseBytes)
		}
		red, spans, err := redactText(root, out.Reverse)
		if err != nil {
			return Meta{}, err
		}
		out.Reverse, out.redacted = red, spans
	}
	var err error
	if out.Files, err = committedPaths(root, m.Files, "files"); err != nil {
		return Meta{}, err
	}
	if out.RuleTexts, err = committedPaths(root, m.RuleTexts, "rule texts"); err != nil {
		return Meta{}, err
	}
	switch {
	case m.NoRuleText && len(out.RuleTexts) > 0:
		return Meta{}, fmt.Errorf("%w: a decision names its rule texts or says there are none, not both", ErrInvalidField)
	case len(out.RuleTexts) == 0 && (m.RuleIssue != "" || m.RuleTextsEdited):
		return Meta{}, fmt.Errorf("%w: an issue or an edited mark goes with named rule texts", ErrInvalidField)
	case m.RuleIssue != "" && !ruleIssueRe.MatchString(m.RuleIssue):
		return Meta{}, fmt.Errorf("%w: the issue that rewords the rule texts is named iss-<N>", ErrInvalidField)
	}
	return out, nil
}

// committedPaths is paths as the record keeps them: each cleaned, kept once in
// the order given, and refused where the secret scanner flags it. noun names
// the field in a refusal.
func committedPaths(root string, paths []string, noun string) ([]string, error) {
	var out []string
	for _, p := range paths {
		c, err := ValidFile(p)
		if err != nil {
			return nil, err
		}
		// A path is committed prose as the line is, so it passes the same
		// scanner; one it flags is refused, since a redacted path names
		// nothing.
		red, _, err := redactText(root, c)
		if err != nil {
			return nil, err
		}
		if red != c {
			return nil, fmt.Errorf("%w: the secret scanner flags a file's path, so it is not committed", ErrInvalidField)
		}
		if !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	if len(out) > maxFiles {
		return nil, fmt.Errorf("%w: a decision names at most %d %s", ErrInvalidField, maxFiles, noun)
	}
	return out, nil
}

// lines is m's frontmatter lines, in the fixed order, each ending in a
// newline; "" for the zero Meta.
func (m Meta) lines() string {
	var b strings.Builder
	put := func(k, v string) {
		if v != "" {
			b.WriteString(k + ": " + v + "\n")
		}
	}
	put("door", m.Door)
	put("risk", m.Risk)
	if m.Reverse != "" {
		put("reverse", frontmatter.QuoteScalar(m.Reverse))
	}
	put("files", quotedList(m.Files))
	if m.NoRuleText {
		put("rule_texts", noRuleTextsWord)
	}
	put("rule_texts", quotedList(m.RuleTexts))
	if m.RuleTextsEdited {
		put("rule_texts_edited", "true")
	}
	put("rule_issue", m.RuleIssue)
	put("run", m.Run)
	put("agent", m.Agent)
	put("intent", m.Intent)
	if m.OnAuto {
		put("on_auto", "true")
	}
	put("held_for", m.HeldFor)
	return b.String()
}

// noRuleTextsWord is the value of rule_texts that says there are none.
const noRuleTextsWord = "none"

// quotedList is paths as a frontmatter list, "" for none.
func quotedList(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	q := make([]string, len(paths))
	for i, p := range paths {
		q[i] = frontmatter.QuoteScalar(p)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// readList is the paths a frontmatter list names, one outside its shape left
// out; a value that is not a list names none.
func readList(raw string) []string {
	var out []string
	if raw = strings.TrimSpace(raw); strings.HasPrefix(raw, "[") {
		for _, p := range frontmatter.StringList(raw) {
			if c, err := ValidFile(p); err == nil {
				out = append(out, c)
			}
		}
	}
	return out
}

// apply sets m's fields on d.
func (m Meta) apply(d *Decision) {
	d.Door, d.Risk, d.Reverse, d.Files = m.Door, m.Risk, m.Reverse, m.Files
	d.NoRuleText, d.RuleTexts, d.RuleTextsEdited, d.RuleIssue = m.NoRuleText, m.RuleTexts, m.RuleTextsEdited, m.RuleIssue
	d.Run, d.Agent, d.Intent, d.OnAuto, d.HeldFor = m.Run, m.Agent, m.Intent, m.OnAuto, m.HeldFor
}

// refusedRuleFields is each declaration field fields holds with something the
// lenient read leaves out: a rule_texts that is neither the word for none nor
// a list, a list entry ValidFile refuses, or a rule_issue that is no issue id.
func refusedRuleFields(d *Decision, fields map[string]frontmatter.Field) []string {
	var refused []string
	if f, ok := fields["rule_texts"]; ok && !d.NoRuleText {
		raw := strings.TrimSpace(f.Value)
		if !strings.HasPrefix(raw, "[") || len(frontmatter.StringList(raw)) != len(d.RuleTexts) {
			refused = append(refused, "rule_texts")
		}
	}
	if _, ok := fields["rule_issue"]; ok && d.RuleIssue == "" {
		refused = append(refused, "rule_issue")
	}
	return refused
}

// readFields reads the optional fields into d, leniently: a value outside its
// shape is left absent.
func readFields(d *Decision, fields map[string]frontmatter.Field) {
	scalar := func(k string) string {
		v, ok := frontmatter.ScalarString(fields[k].Value)
		if !ok || strings.IndexFunc(v, func(r rune) bool { return unicode.IsControl(r) || termsafe.IsHidden(r) }) >= 0 {
			return ""
		}
		return v
	}
	if v := scalar("door"); slices.Contains(Doors(), v) {
		d.Door = v
	}
	if v := scalar("risk"); slices.Contains(Risks(), v) {
		d.Risk = v
	}
	d.Reverse = scalar("reverse")
	d.Files = readList(fields["files"].Value)
	d.NoRuleText = scalar("rule_texts") == noRuleTextsWord
	d.RuleTexts = readList(fields["rule_texts"].Value)
	d.RuleTextsEdited = scalar("rule_texts_edited") == "true"
	if v := scalar("rule_issue"); ruleIssueRe.MatchString(v) {
		d.RuleIssue = v
	}
	d.RefusedRuleFields = refusedRuleFields(d, fields)
	if v := scalar("run"); runRe.MatchString(v) {
		d.Run = v
	}
	if v := scalar("agent"); agentRe.MatchString(v) {
		d.Agent = v
	}
	if v := scalar("intent"); intentRe.MatchString(v) {
		d.Intent = v
	}
	d.OnAuto = scalar("on_auto") == "true"
	if scalar("held_for") == HeldForFacilitator {
		d.HeldFor = HeldForFacilitator
	}
	d.ReviewedBy = scalar("reviewed_by")
	if v := scalar("reviewed_at"); v != "" {
		if _, err := time.Parse(time.RFC3339, v); err == nil {
			d.ReviewedAt = v
		}
	}
	// The verdict is part of the mark: one on an unmarked record means
	// nothing, and a mark without one is the accept the review alone gave.
	if d.ReviewedBy != "" || d.ReviewedAt != "" {
		d.Verdict = VerdictAccepted
		if scalar("verdict") == VerdictKept {
			d.Verdict = VerdictKept
		}
	}
	// Review writes both fields, the fixed words and its own form of instant,
	// with a verdict of the closed set; a mark made before the verdict existed
	// has none.
	_, named := fields["reviewed_by"]
	_, dated := fields["reviewed_at"]
	_, answered := fields["verdict"]
	d.verbMark = d.ReviewedBy == ReviewedByWords && reviewStamp(d.ReviewedAt) &&
		(!answered || slices.Contains(verdicts(), scalar("verdict")))
	d.strayMark = !d.verbMark && (named || dated || answered)
}

// MarkedVerdict is the answer of a review mark in the form Review writes, and
// "" for any other record. Verdict reads any mark, for a reader that shows the
// record or must not write over it; record-lint's ruling_texts rule acts on
// this one.
func (d Decision) MarkedVerdict() string {
	if !d.verbMark {
		return ""
	}
	return d.Verdict
}

// StrayMark reports whether the record carries lines of a review mark that are
// not the mark: MarkedVerdict answers nothing for them, and only
// ReviewOverStray writes the mark in their place.
func (d Decision) StrayMark() bool { return d.strayMark }

// markKeys are the frontmatter keys of the review mark.
var markKeys = []string{"reviewed_by", "reviewed_at", "verdict"}

// dropMarkLines is a record's lines without the frontmatter's lines of a review
// mark, each taken with the indented lines that continue it. lines open with a
// frontmatter block that closes.
func dropMarkLines(lines []string) []string {
	closeAt := frontmatter.Close(lines)
	out := []string{lines[0]}
	dropping := false
	for _, line := range lines[1:closeAt] {
		if dropping && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			continue
		}
		fields := frontmatter.Fields([]string{"---", line, "---"})
		dropping = slices.ContainsFunc(markKeys, func(k string) bool { _, ok := fields[k]; return ok })
		if !dropping {
			out = append(out, line)
		}
	}
	return append(out, lines[closeAt:]...)
}

// reviewStamp reports whether v is an instant as Review writes one: a real date
// and time, in UTC.
func reviewStamp(v string) bool {
	at, err := time.Parse(time.RFC3339, v)
	return err == nil && at.UTC().Format(time.RFC3339) == v
}

// citedRe is a decision id as another record's text cites it.
var citedRe = regexp.MustCompile(Family + `-[0-9]{1,32}`)

// Cited is every decision id text names, each once, in the order first named.
// An id is read whole: a run of digits is never cut short to match.
func Cited(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, loc := range citedRe.FindAllStringIndex(text, -1) {
		if loc[1] < len(text) && text[loc[1]] >= '0' && text[loc[1]] <= '9' {
			continue
		}
		if id := text[loc[0]:loc[1]]; !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// Kept reads the records of ids from repoRoot's folder and returns those whose
// review verdict is kept, in id order. Only the named records are read, so a
// caller judging one plan does not read the whole folder. An id with no
// record, or a record the reader refuses, is not kept: what cannot be read
// was never answered keep where anyone could see it. A folder that is a link,
// or cannot be listed, is an error, as it is for List.
func Kept(repoRoot string, ids []string) ([]Decision, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	dirAbs := filepath.Join(repoRoot, filepath.FromSlash(RelDir))
	fi, err := os.Lstat(dirAbs)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("decisions: reading %s: %w", RelDir, err)
	case fi.Mode()&os.ModeSymlink != 0:
		return nil, fmt.Errorf("decisions: %s is a link; the folder is read only where it is", RelDir)
	case !fi.IsDir():
		return nil, nil
	}
	entries, err := os.ReadDir(dirAbs)
	if err != nil {
		return nil, fmt.Errorf("decisions: reading %s: %w", RelDir, err)
	}
	var out []Decision
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasSuffix(name, ".md") {
			continue
		}
		if !slices.ContainsFunc(ids, func(id string) bool { return strings.HasPrefix(name, id+"-") }) {
			continue
		}
		content, err := fsutil.ReadGuarded(filepath.Join(dirAbs, name), readLimit)
		if err != nil {
			continue
		}
		d, err := Parse(RelDir+"/"+name, content)
		if err != nil || d.Verdict != VerdictKept {
			continue
		}
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b Decision) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// Find reads the decision id names in the repository dir sits in. It refuses,
// with ErrUnknownDecision, an id that is not a decision id and one no record the
// folder's reader reads carries, naming the reason a file with that id was
// skipped where one was.
func Find(dir, id string) (Decision, error) {
	root, err := gitutil.CheckoutRoot(dir, "the decisions folder")
	if err != nil {
		return Decision{}, err
	}
	if !idRe.MatchString(id) {
		return Decision{}, fmt.Errorf("%w: the id given is not %s-<digits>", ErrUnknownDecision, Family)
	}
	ds, skipped, err := List(root)
	if err != nil {
		return Decision{}, err
	}
	for _, d := range ds {
		if d.ID == id {
			return d, nil
		}
	}
	for _, s := range skipped {
		if strings.HasPrefix(path.Base(s.Path), id+"-") {
			return Decision{}, fmt.Errorf("%w: %s cannot be read as a decision record: %s", ErrUnknownDecision, s.Path, s.Reason)
		}
	}
	return Decision{}, fmt.Errorf("%w: no record in %s carries %s", ErrUnknownDecision, RelDir, id)
}

// ReviewedByWords is what a review mark records as the reviewer: the fixed
// words, never a git author name or a forge login. The verb refuses every agent
// session, so the field only ever means a person at a terminal, and the commit
// that carries the mark already names its author.
const ReviewedByWords = "the person"

// Review stamps the decision id names reviewed by the person (the fixed
// ReviewedByWords, never a git author name or a forge login) at at, with the
// person's answer, before its frontmatter closes, and returns the record as
// read back.
// VerdictAccepted puts the decision in force, VerdictKept withdraws it so the
// earlier rule stands; the verdict is written as the mark's third line,
// `verdict: <answer>`. shown is the line the person was shown: the mark is
// bound to it, and a record whose line is no longer shown is refused
// (ErrUnknownDecision). It refuses a record that carries any line of a mark
// (ErrAlreadyReviewed), so a mark is never overwritten, an unknown id
// (ErrUnknownDecision) and a verdict outside the closed set (ErrInvalidField);
// nothing is written on any refusal.
//
// The core makes no judgement of who is acting: the front door runs D39's
// checks before it calls this.
func Review(dir, id, shown, verdict string, at time.Time) (Decision, error) {
	return review(dir, id, shown, verdict, at, false)
}

// ReviewOverStray is Review for a record record-lint reports as carrying lines
// that are not the mark (StrayMark): the mark is written in their place. A
// record that carries the mark is refused as Review refuses it.
func ReviewOverStray(dir, id, shown, verdict string, at time.Time) (Decision, error) {
	return review(dir, id, shown, verdict, at, true)
}

func review(dir, id, shown, verdict string, at time.Time, overStray bool) (Decision, error) {
	if !slices.Contains(verdicts(), verdict) {
		return Decision{}, fmt.Errorf("%w: a review's verdict is one of %s", ErrInvalidField, strings.Join(verdicts(), ", "))
	}
	who := ReviewedByWords
	root, err := gitutil.CheckoutRoot(dir, "the decisions folder")
	if err != nil {
		return Decision{}, err
	}
	d, err := Find(root, id)
	if err != nil {
		return Decision{}, err
	}
	stamp := at.UTC().Format(time.RFC3339)
	var made Decision
	err = withMintLock(root, func() error {
		r, err := os.OpenRoot(root)
		if err != nil {
			return fmt.Errorf("decisions: opening the repository: %w", err)
		}
		defer r.Close()
		raw, err := fsutil.ReadGuardedInRoot(r, d.Path, readLimit)
		if err != nil {
			return fmt.Errorf("decisions: reading %s: %w", d.Path, err)
		}
		cur, err := Parse(d.Path, raw)
		if err != nil || cur.ID != id {
			return fmt.Errorf("%w: %s cannot be read as the decision record it was", ErrUnknownDecision, d.Path)
		}
		if cur.Text != shown {
			return fmt.Errorf("%w: %s changed after its line was shown, so the mark is not written; run it again to see the line it holds now", ErrUnknownDecision, id)
		}
		lines := strings.Split(string(raw), "\n")
		if overStray && cur.StrayMark() {
			lines = dropMarkLines(lines)
		}
		fields := frontmatter.Fields(lines)
		if _, by := fields["reviewed_by"]; by {
			return fmt.Errorf("%w: %s carries a review mark already", ErrAlreadyReviewed, id)
		}
		if _, at := fields["reviewed_at"]; at {
			return fmt.Errorf("%w: %s carries a review mark already", ErrAlreadyReviewed, id)
		}
		if _, v := fields["verdict"]; v {
			return fmt.Errorf("%w: %s carries a review verdict already", ErrAlreadyReviewed, id)
		}
		closeAt := frontmatter.Close(lines)
		end := ""
		if strings.HasSuffix(lines[closeAt], "\r") {
			end = "\r"
		}
		add := []string{"reviewed_by: " + frontmatter.QuoteScalar(who) + end, "reviewed_at: " + stamp + end, "verdict: " + verdict + end}
		out := slices.Concat(lines[:closeAt], add, lines[closeAt:])
		next := []byte(strings.Join(out, "\n"))
		back, err := Parse(d.Path, next)
		if err != nil || back.ReviewedBy != who || back.ReviewedAt != stamp || back.MarkedVerdict() != verdict {
			return fmt.Errorf("decisions: the mark on %s would not read back, so it is not written", id)
		}
		if err := fsutil.WriteFileAtomicPreserveModeInRoot(r, d.Path, next); err != nil {
			return fmt.Errorf("decisions: writing %s: %w", d.Path, err)
		}
		made = back
		return nil
	})
	if err != nil {
		return Decision{}, err
	}
	return made, nil
}
