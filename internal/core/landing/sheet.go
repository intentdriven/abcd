package landing

// sheet.go is the hand-run lane's half of the review fact sheet
// (itd-2612181318193433, spc-2612181856357566, step 4): the act that writes
// the merge gate's receipt for a passing pair also writes that round to the
// sheet (RecordReviewDeclared, RecordDeltaReviewDeclared), and a round of any
// verdict goes to the sheet alone, with no receipt the gate could read, through
// RecordRound (`abcd land --record-round`).
//
// A hand round is one head and one cause, which the sheet's writer folds; what
// this file adds is the reading of a return into a round (its reviewers, its
// findings with their severity, the dispositions the author declares, the
// builder), checked whole before anything is written, so a declaration misused
// refuses the call with nothing written, the receipt included. A sheet that
// cannot be written never stops the receipt: the failure is a note the caller
// says in one line, and the lane's rounds read as the lower bound they are.
//
// The loop never reaches this file: its own receipts go through
// WriteReviewReceipt, which writes no round, since the loop writes each round
// from its run state (D3). This package imports only the sheet's writer.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// SheetHome is the home directory the review sheets are kept under: the
// account's. "" writes no sheet and says nothing, which is what a test of
// anything but the sheet is given (TestMain), so no test writes under the
// machine's own home; a test of the sheet names its own.
var SheetHome = func() (string, error) { return abcdhome.MachineHome() }

// SheetUsageError is a declaration or a return the sheet cannot take: the
// call is refused (exit 2) with nothing written.
type SheetUsageError struct{ Msg string }

func (e *SheetUsageError) Error() string { return e.Msg }

// SheetStoreError is a sheet store that could not be written: a recording of
// the sheet alone writes nothing (exit 1); a passing pair's receipt is still
// written, and this is said in one line.
type SheetStoreError struct{ Err error }

func (e *SheetStoreError) Error() string {
	return "the review sheet could not be written: " + e.Err.Error()
}
func (e *SheetStoreError) Unwrap() error { return e.Err }

func usage(format string, a ...any) error { return &SheetUsageError{Msg: fmt.Sprintf(format, a...)} }

// SheetReviewer is what the author declares of one return: the reviewer's role
// (ruthless, security, auditor or other) and its model as the host names it.
type SheetReviewer struct{ Role, Model string }

// SheetDisposition is what the author declares became of the finding at a
// location: fixed, left or filed.
type SheetDisposition struct{ Location, Value string }

// SheetDecl is everything the author declares when a round is recorded. The
// reviewers pair with the returns by position; a return with no pair reads
// role and model unknown. Cause is one of first, fix, sync, full-check-fix,
// ci-fix or records, "" declaring none; a delta review is declared by the
// recording's base alone and takes no Cause. Builder is read only where no
// commit of the lane carries a trailer naming a model.
type SheetDecl struct {
	Reviewers    []SheetReviewer
	Cause        string
	Builder      string
	Dispositions []SheetDisposition
	NewSheet     bool
}

// SheetOutcome is what recording a round to the sheet did.
type SheetOutcome struct {
	// Written is what this call wrote, nil when it wrote no round.
	Written *reviewsheet.Written
	// Notes are the lines the caller says: a sheet that could not be
	// written, a stored sheet that could not be read.
	Notes []string
}

// SheetCauses are the causes a recording may declare.
var SheetCauses = []string{"first", "fix", "sync", "full-check-fix", "ci-fix", "records"}

// SheetRoles are the roles a recording may declare for a reviewer.
var SheetRoles = []string{"ruthless", "security", "auditor", "other"}

// SheetDispositions are the dispositions a recording may declare.
var SheetDispositions = []string{"fixed", "left", "filed"}

var sheetCauseOf = map[string]reviewsheet.Cause{
	"first": reviewsheet.CauseFirst, "fix": reviewsheet.CauseFix, "sync": reviewsheet.CauseSync,
	"full-check-fix": reviewsheet.CauseFullCheckFix, "ci-fix": reviewsheet.CauseCIFix, "records": reviewsheet.CauseRecords,
}

var sheetDispOf = map[string]reviewsheet.Disposition{
	"fixed": reviewsheet.DispFixed, "left": reviewsheet.DispLeft, "filed": reviewsheet.DispFiled,
}

// maxSheetFindings is how many findings one round's write holds, as the
// writer bounds it.
const maxSheetFindings = 500

// maxSheetLine is the greatest line a sheet's location holds (seven digits).
const maxSheetLine = 9_999_999

// check refuses a declaration the sheet cannot take, whole, before anything is
// written. delta says the recording is a delta review, which names its own
// cause.
func (d SheetDecl) check(returns int, delta bool) error {
	if len(d.Reviewers) > returns {
		return usage("%d --reviewer pairs are given for %d returns; a pair stands for a return, by position", len(d.Reviewers), returns)
	}
	for _, r := range d.Reviewers {
		if !slices.Contains(SheetRoles, r.Role) {
			return usage("the reviewer role %s is none of %s", clip(r.Role), strings.Join(SheetRoles, ", "))
		}
		if !reviewsheet.ValidModel(r.Model) {
			return usage("the reviewer model %s is not a model's name", clip(r.Model))
		}
	}
	if d.Cause != "" {
		if delta {
			return usage("--rests-on declares a delta review, so it takes no --cause")
		}
		if _, ok := sheetCauseOf[d.Cause]; !ok {
			return usage("the cause %s is none of %s", clip(d.Cause), strings.Join(SheetCauses, ", "))
		}
	}
	if d.Builder != "" && !reviewsheet.ValidModel(d.Builder) {
		return usage("the builder %s is not a model's name", clip(d.Builder))
	}
	seen := map[string]string{}
	for _, x := range d.Dispositions {
		if _, ok := sheetDispOf[x.Value]; !ok {
			return usage("the disposition %s is none of %s", clip(x.Value), strings.Join(SheetDispositions, ", "))
		}
		if x.Location == "" || x.Location == reviewsheet.LocationUnknown {
			return usage("a disposition is keyed on a finding's file and line, never an unknown location")
		}
		if prev, ok := seen[x.Location]; ok && prev != x.Value {
			return usage("the location %s is given two dispositions, %s and %s", clip(x.Location), prev, x.Value)
		}
		seen[x.Location] = x.Value
	}
	return nil
}

// digestOfText is the digest a return is kept by, as the receipt keeps it.
func digestOfText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// sheetLocation is the location a cited file and line name on a sheet, or ""
// where the line is past what a sheet holds.
func sheetLocation(file string, line int) string {
	if line < 1 || line > maxSheetLine {
		return ""
	}
	return fmt.Sprintf("%s:%d", file, line)
}

// roundOf reads the returns into a round of the sheet: each reviewer with its
// declared role and model, each finding with its severity as its reviewer gave
// it, and the dispositions the author declares. A disposition whose location
// matches no finding of the returns refuses the call, so a misspelt one is not
// silently dropped. verdicts pair with the returns.
func roundOf(repoRoot, branch, head string, returns []ReviewReturn, verdicts []reviewsheet.Verdict, d SheetDecl, cause reviewsheet.Cause) (reviewsheet.RoundInput, error) {
	if len(returns) == 0 {
		return reviewsheet.RoundInput{}, usage("a round holds a return; none given")
	}
	in := reviewsheet.RoundInput{
		Target: reviewsheet.Target{Branch: branch, Route: reviewsheet.RouteHand, NewSheet: d.NewSheet},
		Head:   head, Cause: cause,
	}
	disp := map[string]string{}
	for _, x := range d.Dispositions {
		disp[x.Location] = x.Value
	}
	matched := map[string]bool{}
	seen := map[string]bool{}
	for i, r := range returns {
		digest := digestOfText(r.Text)
		if seen[digest] {
			return reviewsheet.RoundInput{}, usage("the return %s is the same text as another recorded in this call, so it is one review given twice", clip(r.Name))
		}
		seen[digest] = true
		v := reviewsheet.Reviewer{ID: digest[:16], Role: reviewsheet.RoleUnknown, Model: reviewsheet.ModelUnknown,
			ModelStatus: reviewsheet.StatusUnknown, Verdict: verdicts[i], Digest: digest}
		if i < len(d.Reviewers) {
			v.Role, v.Model, v.ModelStatus = reviewsheet.Role(d.Reviewers[i].Role), d.Reviewers[i].Model, reviewsheet.StatusDeclared
		}
		in.Reviewers = append(in.Reviewers, v)
		for _, f := range reviewsheet.ReadFindings(NormalizeLineBreaks(r.Text), repoRoot, v.Role) {
			loc := sheetLocation(f.File, f.Line)
			fd := reviewsheet.Finding{Reviewer: v.ID, Location: loc, Severity: f.Severity, Security: f.Security}
			if val, ok := disp[loc]; ok && loc != "" {
				fd.Disposition, fd.DispositionStatus = sheetDispOf[val], reviewsheet.StatusDeclared
				matched[loc] = true
			}
			if len(in.Findings) < maxSheetFindings {
				in.Findings = append(in.Findings, fd)
			}
		}
	}
	for _, x := range d.Dispositions {
		if !matched[x.Location] {
			return reviewsheet.RoundInput{}, usage("the disposition for %s matches no finding of the recorded returns", clip(x.Location))
		}
	}
	return in, nil
}

// laneBuilder is the lane's first writer model as its commits name it: the
// model the Assisted-by trailer of the earliest commit not on origin's default
// branch names, a `None` or `abcd:<version>` trailer passed over. The trailer
// gives Vendor:model and the sheet holds the model alone, as the loop's run
// state names it, so the vendor is dropped and a loop lane and a hand-run
// lane of one builder read alike. ok is false where no commit names one.
func laneBuilder(repoRoot, head string) (string, bool) {
	tip := gitutil.TrackedDefaultBranch(repoRoot, Remote)
	if tip == "" {
		return "", false
	}
	out, err := gitutil.Run(repoRoot, "log", "--reverse", "--no-show-signature",
		"--format=%(trailers:key=Assisted-by,valueonly,unfold)%x1e", tip+".."+head)
	if err != nil {
		return "", false
	}
	for _, commit := range strings.Split(out, "\x1e") {
		for _, line := range strings.Split(commit, "\n") {
			vendor, model, ok := strings.Cut(strings.TrimSpace(line), ":")
			if !ok || strings.EqualFold(vendor, "abcd") {
				continue
			}
			if m := strings.TrimSpace(model); reviewsheet.ValidModel(m) {
				return m, true
			}
		}
	}
	return "", false
}

// writeSheet writes the round and, where it knows one worth writing, the
// lane's builder. A write that fails is the error; the caller decides whether
// that stops it.
func writeSheet(repoRoot string, in reviewsheet.RoundInput, d SheetDecl) (SheetOutcome, error) {
	home, err := SheetHome()
	if err != nil {
		return SheetOutcome{}, &SheetStoreError{err}
	}
	if home == "" {
		return SheetOutcome{}, &SheetStoreError{errors.New("this process has no home for the store")}
	}
	store, err := reviewsheet.Open(home, repoRoot)
	if err != nil {
		return SheetOutcome{}, &SheetStoreError{err}
	}
	w, err := store.WriteRound(in)
	if err != nil {
		return SheetOutcome{}, &SheetStoreError{err}
	}
	out := SheetOutcome{Written: &w}
	if w.Notice != "" {
		out.Notes = append(out.Notes, w.Notice)
	}
	// The lane's builder, with the status of its naming: the commits' trailer
	// where one names a model, else the author's declaration. It goes onto a
	// sheet this call opened, or where the author declares it, so a recording
	// onto a sheet the loop opened never replaces the loop's own.
	b := reviewsheet.Builder{}
	if m, ok := laneBuilder(repoRoot, in.Head); ok {
		b = reviewsheet.Builder{Model: m, Status: reviewsheet.StatusCommit}
	} else if d.Builder != "" {
		b = reviewsheet.Builder{Model: d.Builder, Status: reviewsheet.StatusDeclared}
	}
	// the sheet is open by now: --new-sheet named the one the round opened, and
	// an event is written onto the sheet that stands.
	eventTarget := in.Target
	eventTarget.NewSheet = false
	if b.Model != "" && (w.Opened || b.Status == reviewsheet.StatusDeclared) {
		if _, err := store.WriteEvent(reviewsheet.EventInput{Target: eventTarget, Name: reviewsheet.EventBuilder, Head: in.Head, Builder: b}); err != nil {
			out.Notes = append(out.Notes, "the lane's builder could not be written to the sheet: "+err.Error())
		}
	}
	return out, nil
}

// SheetNote is the one line a failed or noisy sheet write is said in.
func SheetNote(err error) string {
	why := strings.Join(strings.Fields(fsutil.RedactHome(err.Error())), " ")
	return "the review sheet could not be written (" + why + "); the receipt stands, and this lane's rounds read as a lower bound on its sheet"
}

// RecordReviewDeclared is RecordReview with the round written beside the
// receipt: the same act that writes the merge gate's receipt for a passing
// pair writes that round to the sheet, with what the author declares. A
// declaration misused refuses the call before anything is written; a sheet
// that cannot be written leaves the receipt written, and the failure comes
// back as a note, never an error. branch is the sheet's branch, "" for a
// detached head, which keeps no sheet.
func RecordReviewDeclared(repoRoot, sha, branch string, returns []ReviewReturn, d SheetDecl) (string, SheetOutcome, error) {
	if err := d.check(len(returns), false); err != nil {
		return "", SheetOutcome{}, err
	}
	in, err := passingRound(repoRoot, branch, sha, returns, d, reviewsheet.Cause(sheetCauseName(d.Cause)))
	if err != nil {
		return "", SheetOutcome{}, err
	}
	receipt, err := WriteReviewReceipt(repoRoot, sha, returns)
	if err != nil {
		return "", SheetOutcome{}, err
	}
	return receipt, sheetAfterReceipt(repoRoot, branch, in, d), nil
}

// RecordDeltaReviewDeclared is RecordDeltaReview with the round written
// beside the receipt, as RecordReviewDeclared does, under the cause delta.
func RecordDeltaReviewDeclared(repoRoot, head, base, branch string, returns []ReviewReturn, d SheetDecl) (string, SheetOutcome, error) {
	if err := d.check(len(returns), true); err != nil {
		return "", SheetOutcome{}, err
	}
	in, err := passingRound(repoRoot, branch, head, returns, d, reviewsheet.CauseDelta)
	if err != nil {
		return "", SheetOutcome{}, err
	}
	receipt, err := RecordDeltaReview(repoRoot, head, base, returns)
	if err != nil {
		return "", SheetOutcome{}, err
	}
	return receipt, sheetAfterReceipt(repoRoot, branch, in, d), nil
}

func sheetCauseName(name string) string {
	if c, ok := sheetCauseOf[name]; ok {
		return string(c)
	}
	return ""
}

// passingRound is the round a passing pair makes, read before the receipt is
// written so that a declaration misused refuses the whole call.
func passingRound(repoRoot, branch, head string, returns []ReviewReturn, d SheetDecl, cause reviewsheet.Cause) (reviewsheet.RoundInput, error) {
	verdicts := make([]reviewsheet.Verdict, len(returns))
	for i := range verdicts {
		verdicts[i] = reviewsheet.VerdictPass // the receipt refuses a pair that does not pass
	}
	return roundOf(repoRoot, branch, head, returns, verdicts, d, cause)
}

// sheetAfterReceipt writes in to the sheet once the receipt stands, and turns
// any failure into a note.
func sheetAfterReceipt(repoRoot, branch string, in reviewsheet.RoundInput, d SheetDecl) SheetOutcome {
	if branch == "" {
		return SheetOutcome{Notes: []string{"the head is detached, so no sheet is kept for it; the receipt stands"}}
	}
	if h, err := SheetHome(); err == nil && h == "" {
		return SheetOutcome{} // no home named for the sheets: none is written and nothing is said
	}
	out, err := writeSheet(repoRoot, in, d)
	if err != nil {
		return SheetOutcome{Notes: []string{SheetNote(err)}}
	}
	return out
}

// RecordRound writes the round the returns make to the sheet alone, whatever
// their verdicts: no receipt is written, so the merge gate reads none of it.
// The head is the one the returns name in full on their verdict line, which
// must be a commit the branch holds, and every return names the same. restsOn,
// a base head, makes it a delta review. A return that names no head the
// branch holds or has no verdict it can read is refused (SheetUsageError), as
// is a declaration misused, with nothing written; a store that cannot be
// written is a SheetStoreError and nothing is written either.
func RecordRound(repoRoot, branch, tip string, returns []ReviewReturn, restsOn string, d SheetDecl) (SheetOutcome, error) {
	if err := refuseInDriveLane(repoRoot); err != nil {
		return SheetOutcome{}, usage("%v", err)
	}
	if err := d.check(len(returns), restsOn != ""); err != nil {
		return SheetOutcome{}, err
	}
	if branch == "" {
		return SheetOutcome{}, usage("a sheet is kept for a branch, and HEAD is detached; name the branch")
	}
	if len(returns) == 0 {
		return SheetOutcome{}, usage("--record-round needs a return to record")
	}
	if len(returns) > 16 {
		return SheetOutcome{}, usage("a round holds one to sixteen returns; %d given", len(returns))
	}
	var head string
	verdicts := make([]reviewsheet.Verdict, len(returns))
	for i, r := range returns {
		if len(r.Text) > MaxReviewReturnBytes {
			return SheetOutcome{}, usage("the return %s is larger than %d bytes", clip(r.Name), MaxReviewReturnBytes)
		}
		h, v, err := namedHead(repoRoot, tip, r.Text)
		if err != nil {
			return SheetOutcome{}, usage("the return %s: %v", clip(r.Name), err)
		}
		if head != "" && h != head {
			return SheetOutcome{}, usage("the return %s judges %s, and the others judge %s; a round is one head", clip(r.Name), short(h), short(head))
		}
		head, verdicts[i] = h, v
	}
	cause := reviewsheet.Cause(sheetCauseName(d.Cause))
	if restsOn != "" {
		if !fullSHA.MatchString(restsOn) {
			return SheetOutcome{}, usage("the base head %s is not a commit's full object name", clip(restsOn))
		}
		if restsOn == head {
			return SheetOutcome{}, usage("%s", restsOnItself)
		}
		if err := holdsCommit(repoRoot, restsOn); err != nil {
			return SheetOutcome{}, usage("%v", err)
		}
		if on, err := gitutil.IsAncestor(repoRoot, restsOn, head); err != nil || !on {
			return SheetOutcome{}, usage("%s does not descend from the base head %s", short(head), short(restsOn))
		}
		cause = reviewsheet.CauseDelta
	}
	// Each return must state the kind of round the flags declare, as the
	// receipt writer binds a return to what it read: a delta's return states
	// the delta it read, and a full round's states none.
	for _, r := range returns {
		text := NormalizeLineBreaks(r.Text)
		switch {
		case restsOn != "":
			if err := statesDelta(text, restsOn, head); err != nil {
				return SheetOutcome{}, usage("the return %s: %v", clip(r.Name), err)
			}
		case anyDeltaLine.MatchString(text):
			return SheetOutcome{}, usage("the return %s has a Reviewed delta line, so it read a delta and not the head; name the base head with --rests-on to record it as a delta review", clip(r.Name))
		}
	}
	in, err := roundOf(repoRoot, branch, head, returns, verdicts, d, cause)
	if err != nil {
		return SheetOutcome{}, err
	}
	return writeSheet(repoRoot, in, d)
}

// namedHead reads the head a return judges and its verdict: the full name its
// verdict line gives (VerdictHead), which must be a commit the branch (at tip)
// holds and under which the return states a verdict (ReadVerdict). No other
// name in the return is looked up.
func namedHead(repoRoot, tip, text string) (string, reviewsheet.Verdict, error) {
	text = NormalizeLineBreaks(text)
	name, err := VerdictHead(text)
	if err != nil {
		return "", "", err
	}
	if holdsCommit(repoRoot, name) != nil {
		return "", "", fmt.Errorf("its verdict names %s, which this repository does not hold", name)
	}
	if on, err := gitutil.IsAncestor(repoRoot, name, tip); err != nil || !on {
		return "", "", fmt.Errorf("its verdict names %s, which the branch does not hold", name)
	}
	word, err := ReadVerdict(text, name)
	if err != nil {
		return "", "", err
	}
	switch word {
	case "SHIP", "APPROVE":
		return name, reviewsheet.VerdictPass, nil
	case "FIX FIRST", "BLOCK":
		return name, reviewsheet.VerdictFail, nil
	}
	return name, reviewsheet.VerdictUnknown, nil
}
