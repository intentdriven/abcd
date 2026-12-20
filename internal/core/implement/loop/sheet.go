package loop

// sheet.go is the loop's half of the review fact sheet (itd-2612181318193433,
// spc-2612181856357566, step 3): the rounds a lane's reviewers judge, written
// to the account's store as each closes, from the run state. The loop imports
// only the sheet's writer (internal/core/reviewsheet), never its reader, so
// nothing the sheets hold can reach the loop's choice of a reviewer's model or
// tier (D2); TestTheLoopImportsOnlyTheSheetWriter holds it.
//
// The loop writes at four moments, and a lane run in the model-matrix trial
// mode writes at none, since a trial lands nothing and is no change:
//
//   - a round closes (every validator of it has a verdict): the round, its
//     reviewers and each finding's location and severity, read from the
//     returns as the loop recorded them (sheetRoundClosed);
//   - a round's fix report is verified, before the next round opens: each
//     finding's disposition, as D9 maps the run state's statuses
//     (sheetFixVerified);
//   - a preflight's fix round opens: the full check's failure, with the head
//     it failed on and the path of its log (sheetPreflightFailed);
//   - a lane lands at the fix-round cap: the cap mark with the lane's builder
//     and changed-file count, and each finding the landing's records commit
//     files as an issue, filed (sheetCapLanded).
//
// A write that fails never stops the step: the verdict, the receipt and the
// landing go on, and the failure is said in one line in the run's record. The
// sheet's reader then finds a lane's round numbers with a gap, or a landed
// head with no round, and reads its rounds as unknown; nothing here relies on
// the receipt or the run state, which go with the worktree.
//
// A return the run state holds is written here, from the run state alone,
// keyed by the digest the loop recorded for it. The receipt the loop writes
// for the merge gate (landing.WriteReviewReceipt) writes no round, so the same
// return is never written a second time from it.

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// reviewSheetHome is the home directory the review sheets are kept under: the
// account's. "" writes no sheet and says nothing, which is what a test of
// anything but the sheet is given (TestMain), so no test writes under the
// machine's own home; a test of the sheet names its own.
var reviewSheetHome = func() (string, error) { return abcdhome.MachineHome() }

// maxSheetFindings is how many findings one round's write holds, as the
// writer bounds it (reviewsheet.WriteRound).
const maxSheetFindings = 500

// maxSheetLine is the greatest line a sheet's location holds (seven digits).
const maxSheetLine = 9_999_999

// sheetWriter is the writer for one lane: its store and the sheet it writes
// to, a loop lane's sheet being its branch's under its run.
type sheetWriter struct {
	store  *reviewsheet.Store
	target reviewsheet.Target
}

// openSheet is the writer for lane, or nil with the one-line failure, or nil
// and "" where no sheet is written: a model-matrix trial, and a process with
// no home named for the sheets.
func openSheet(c Context, lane Lane) (*sheetWriter, string) {
	if c.State.Trial {
		return nil, ""
	}
	home, err := reviewSheetHome()
	if err != nil {
		return nil, sheetFailure(err)
	}
	if home == "" {
		return nil, ""
	}
	store, err := reviewsheet.Open(home, c.RepoRoot)
	if err != nil {
		return nil, sheetFailure(err)
	}
	return &sheetWriter{store: store, target: reviewsheet.Target{Branch: lane.Branch, Route: reviewsheet.RouteLoop, Run: c.State.RunID}}, ""
}

// sheetFailure is the one line a failed write is said in.
func sheetFailure(err error) string {
	why := strings.Join(strings.Fields(termsafe.Sanitize(fsutil.RedactHome(err.Error()))), " ")
	return "the review sheet could not be written (" + why + "); the step goes on, and this lane's rounds read unknown on its sheet"
}

// sheetNoticed adds, to a write's line, what the store said of a sheet it
// could not read and passed over.
func sheetNoticed(line string, w reviewsheet.Written) string {
	if w.Notice == "" {
		return line
	}
	return joinLine(line, strings.Join(strings.Fields(termsafe.Sanitize(w.Notice)), " "))
}

// sheetRole is the sheet's name for a loop role: the loop's security reviewer
// is the sheet's security role, and a role the sheet has no name for reads as
// other.
func sheetRole(role string) reviewsheet.Role {
	switch role {
	case RoleRuthless:
		return reviewsheet.RoleRuthless
	case RoleSecurity:
		return reviewsheet.RoleSecurity
	case RoleAuditor:
		return reviewsheet.RoleAuditor
	}
	return reviewsheet.RoleOther
}

// sheetReviewerID names a validator within its round: its role and its index
// among the role's reviewers. A finding and a disposition name a reviewer by
// it, so the loop can say which it means from the run state alone.
func sheetReviewerID(v ValidatorRun) string {
	return fmt.Sprintf("%s.%d", sheetRole(v.Role), v.Reviewer)
}

// sheetLocation is the location a cited file and line name on a sheet, or ""
// where the line is past what a sheet holds.
func sheetLocation(file string, line int) string {
	if line < 1 || line > maxSheetLine {
		return ""
	}
	return file + ":" + strconv.Itoa(line)
}

// sheetCause is why round idx of lane was run (D3), derived from the run
// state, which a round has no field for: the round that reads the records
// commit is a records review; one a sync opened is a re-review after merging
// the default branch, or, where the sync is a preflight's fix round, a fix of
// a failed full check; one that follows a round whose findings went to a
// fresh implementer is a fix of the last round's findings; the lane's first is
// a first review. The cause of a fix of a failed CI run is the reader's, since
// the run state has no such round.
func sheetCause(lane Lane, idx int) reviewsheet.Cause {
	r := lane.Validation[idx]
	if lane.readsRecords(r) {
		return reviewsheet.CauseRecords
	}
	if r.Round != 0 {
		for _, s := range lane.Syncs {
			if s.Round == r.Round {
				if s.isPreflightFix() {
					return reviewsheet.CauseFullCheckFix
				}
				return reviewsheet.CauseSync
			}
		}
	}
	switch {
	case idx == 0:
		return reviewsheet.CauseFirst
	case lane.Validation[idx-1].Fix != "":
		return reviewsheet.CauseFix
	}
	return reviewsheet.CauseUnknown
}

// sheetModelStatus is how far a reviewer's model is known: the run state's
// word for it where it keeps one, else (a reviewer no class was asked of) the
// model its runner reported, else the one its return named. A reviewer whose
// model was not recorded reads unknown, never guessed.
func sheetModelStatus(v ValidatorRun) reviewsheet.Status {
	if v.ReviewerModel == "" {
		return reviewsheet.StatusUnknown
	}
	switch v.ModelStatus {
	case ModelReported, ModelAsked, ModelUnsent:
		return reviewsheet.StatusFromRunState(v.ModelStatus)
	}
	if v.Route != nil && v.Route.Model != "" {
		return reviewsheet.StatusReported
	}
	return reviewsheet.StatusNamed
}

// sheetVerdict is a validator's verdict as the sheet words it.
func sheetVerdict(v ValidatorRun) reviewsheet.Verdict {
	switch {
	case v.Verdict == "":
		return reviewsheet.VerdictUnknown
	case v.Pass:
		return reviewsheet.VerdictPass
	}
	return reviewsheet.VerdictFail
}

// sheetReviewer is a validator's entry on the sheet: its role, its model
// class, its model with the model's status, the model its return named where
// that is another, its verdict, and the digest of its return, which is all a
// sheet keeps of it.
func sheetReviewer(v ValidatorRun) reviewsheet.Reviewer {
	r := reviewsheet.Reviewer{ID: sheetReviewerID(v), Role: sheetRole(v.Role), Tier: v.Class, Model: v.ReviewerModel,
		ModelStatus: sheetModelStatus(v), NamedModel: v.ReviewerNamed, Verdict: sheetVerdict(v)}
	if sha256Hex(v.ReturnSHA256) {
		r.Digest = v.ReturnSHA256
	}
	return r
}

// sheetFindings are round r's findings: each located finding of a reviewer's
// return, with the severity its brief's own shape gives it (D5), read from the
// return as the loop recorded it; and for the intent-auditor each criterion it
// did not meet or could not decide, at the criterion, the verdict giving no
// severity. A return that cannot be read as the loop recorded it leaves its
// reviewer's findings out, and says which in the second result.
func sheetFindings(c Context, lane Lane, r ValidationRound) ([]reviewsheet.Finding, string) {
	var out []reviewsheet.Finding
	var unread []string
	for _, v := range r.Validators {
		id := sheetReviewerID(v)
		if v.Role == RoleAuditor {
			if v.Audit == nil {
				continue
			}
			for _, crit := range slices.Concat(v.Audit.NotMet, v.Audit.Inconclusive) {
				out = append(out, reviewsheet.Finding{Reviewer: id, Location: "criterion:" + crit, Severity: reviewsheet.SeverityUnknown})
			}
			continue
		}
		if v.Verdict == "" {
			continue
		}
		raw, err := recordedReturn(c.RepoRoot, lane, v)
		if err != nil {
			unread = append(unread, v.Role)
			continue
		}
		for _, f := range readFindings(landing.NormalizeLineBreaks(string(raw)), lane.Worktree, v.Role) {
			out = append(out, reviewsheet.Finding{Reviewer: id, Location: sheetLocation(f.File, f.Line), Severity: f.Severity, Security: f.Security})
		}
	}
	if len(out) > maxSheetFindings {
		out = out[:maxSheetFindings]
	}
	if len(unread) > 0 {
		return out, "the findings of " + strings.Join(unread, " and ") + " were left out of the review sheet, its return no longer being the one the loop recorded"
	}
	return out, ""
}

// sheetBuilder is the lane's first writer model, with the status of its
// naming: reported where a runner reported it, asked where a runner was only
// started on it, else named by the receipt; unknown where no writer is known.
func sheetBuilder(lane Lane) reviewsheet.Builder {
	writers, why := laneWriters(lane, len(lane.Receipts))
	if why != "" || len(writers) == 0 {
		return reviewsheet.Builder{Model: reviewsheet.ModelUnknown, Status: reviewsheet.StatusUnknown}
	}
	first := writers[0]
	b := reviewsheet.Builder{Model: first, Status: reviewsheet.StatusNamed}
	switch {
	case slices.ContainsFunc(lane.Receipts, func(r ReceiptRecord) bool { return r.Route != nil && r.Route.Model == first }):
		b.Status = reviewsheet.StatusReported
	case slices.ContainsFunc(lane.Launched, func(w LaunchedWriter) bool { return w.Model == first }):
		b.Status = reviewsheet.StatusAsked
	}
	return b
}

// sheetRoundClosed writes round idx of lane, whose every validator has a
// verdict, to the lane's sheet, with the lane's builder beside the first
// round and a mark where a failed round moved a validator up a tier. It
// returns the one line a failed write is said in, "" when it wrote.
func sheetRoundClosed(c Context, lane Lane, idx int) string {
	w, line := openSheet(c, lane)
	if w == nil {
		return line
	}
	r := lane.Validation[idx]
	in := reviewsheet.RoundInput{Target: w.target, Number: r.Round, Head: r.HeadSHA, Cause: sheetCause(lane, idx), Full: !lane.readsRecords(r)}
	for _, v := range r.Validators {
		in.Reviewers = append(in.Reviewers, sheetReviewer(v))
	}
	var unread string
	in.Findings, unread = sheetFindings(c, lane, r)
	wrote, err := w.store.WriteRound(in)
	if err != nil {
		return sheetFailure(err)
	}
	line = sheetNoticed("", wrote)
	line = joinLine(line, unread)
	if idx == 0 {
		line = joinLine(line, sheetEvent(w, reviewsheet.EventInput{Name: reviewsheet.EventBuilder, Head: r.HeadSHA, Builder: sheetBuilder(lane)}))
	}
	if slices.ContainsFunc(r.Routes, func(rt Round) bool { return rt.Role != RoleImplementer && rt.EscalatedFrom != "" }) {
		line = joinLine(line, sheetEvent(w, reviewsheet.EventInput{Name: reviewsheet.EventTierMove, Head: r.HeadSHA}))
	}
	return line
}

// sheetEvent writes one event of the lane's sheet and returns the one line a
// failed write is said in, "" when it wrote.
func sheetEvent(w *sheetWriter, in reviewsheet.EventInput) string {
	in.Target = w.target
	wrote, err := w.store.WriteEvent(in)
	if err != nil {
		return sheetFailure(err)
	}
	return sheetNoticed("", wrote)
}

// joinLine joins what a hook has to say of the sheet into the one line.
func joinLine(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "" || a == b:
		return a
	}
	return a + "; " + b
}

// sheetDisposition is what became of a finding (D9), from the status a fix
// report or the round's judge gave it: applied is fixed in the change,
// rejected is left, struck is struck by the judge, anything else unknown.
func sheetDisposition(status string) reviewsheet.Disposition {
	switch status {
	case FindingApplied:
		return reviewsheet.DispFixed
	case FindingRejected:
		return reviewsheet.DispLeft
	case FindingStruck:
		return reviewsheet.DispStruck
	}
	return reviewsheet.DispUnknown
}

// sheetFixVerified writes the dispositions of the findings round idx of lane
// handed to the fresh implementer whose report has just been verified: before
// the next round opens, so the next round's findings are never taken for
// these. A finding of a reviewer that passed the round was handed on to no
// one and says nothing; it reads unknown on the sheet. A failed round that
// moved the implementer up a tier is marked too.
func sheetFixVerified(c Context, lane Lane, idx int) string {
	w, line := openSheet(c, lane)
	if w == nil {
		return line
	}
	r := lane.Validation[idx]
	in := reviewsheet.DispositionInput{Target: w.target, Round: strconv.Itoa(r.Round)}
	for _, v := range r.Validators {
		for _, f := range v.Findings {
			if f.Status == "" {
				continue
			}
			loc := sheetLocation(f.File, f.Line)
			if loc == "" {
				continue
			}
			in.Entries = append(in.Entries, reviewsheet.DispositionEntry{Reviewer: sheetReviewerID(v), Location: loc, Disposition: sheetDisposition(f.Status)})
		}
	}
	if len(in.Entries) > 0 {
		wrote, err := w.store.SetDispositions(in)
		if err != nil {
			return sheetFailure(err)
		}
		line = sheetNoticed("", wrote)
	}
	if slices.ContainsFunc(r.Routes, func(rt Round) bool { return rt.Role == RoleImplementer && rt.EscalatedFrom != "" }) {
		line = joinLine(line, sheetEvent(w, reviewsheet.EventInput{Name: reviewsheet.EventTierMove, Head: r.HeadSHA}))
	}
	return line
}

// sheetPreflightFailed writes the full check's failure at the landing head a
// preflight fix round opens over: the head it failed on, as the sync's merged
// head records it, and the path of its log, which goes with the lane's
// worktree (the reader reads the check as unknown when the log is gone).
func sheetPreflightFailed(c Context, lane Lane, s Sync) string {
	w, line := openSheet(c, lane)
	if w == nil {
		return line
	}
	return sheetEvent(w, reviewsheet.EventInput{Name: reviewsheet.EventFullCheckFailed, Head: s.Merged, LogPath: abs(c.RepoRoot, s.PreflightLog)})
}

// diffBaseAt is where the lane's own changes started as of round r: the
// default-branch sha the last sync that round followed merged in, or the
// lane's base (diffBase, as it stood then).
func diffBaseAt(l Lane, r ValidationRound) string {
	for k := len(l.Syncs) - 1; k >= 0; k-- {
		if s := l.Syncs[k]; s.Head != "" && !s.isPreflightFix() && s.Round != 0 && s.Round <= r.Round {
			return s.Merged
		}
	}
	return l.BaseSHA
}

// sheetChangedFiles is how many files the lane's own changes touched over a
// round's range: from where its own changes started to the head the round
// read, leaving out what a merge of the default branch brought in. 0 where git
// cannot say.
func sheetChangedFiles(c Context, lane Lane, r ValidationRound) int {
	dir := lane.Worktree
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		dir = c.RepoRoot
	}
	out, err := gitutil.Run(dir, "diff", "--name-only", "-z", diffBaseAt(lane, r), r.HeadSHA, "--")
	if err != nil {
		return 0
	}
	n := 0
	for _, name := range strings.Split(out, "\x00") {
		if strings.TrimSpace(name) != "" {
			n++
		}
	}
	return n
}

// sheetCapLanded writes that lane lands at the fix-round cap, over the filing
// its landing's records commit makes: the cap mark with the lane's builder and
// changed-file count over the cap round's range, and each finding the filing
// files as an issue, filed, whichever reviewer of the round cited the place.
// The run state keeps no cap mark, so this is where it is written.
func sheetCapLanded(c Context, lane Lane, f *capFiling) string {
	if f == nil {
		return ""
	}
	w, line := openSheet(c, lane)
	if w == nil {
		return line
	}
	r := f.round
	line = sheetEvent(w, reviewsheet.EventInput{Name: reviewsheet.EventCapLanded, Head: r.HeadSHA,
		Builder: sheetBuilder(lane), ChangedFiles: sheetChangedFiles(c, lane, r)})
	in := reviewsheet.DispositionInput{Target: w.target, Round: strconv.Itoa(r.Round)}
	for _, x := range f.findings {
		loc := sheetLocation(x.file, x.line)
		if loc == "" {
			continue
		}
		for _, v := range r.Validators {
			if v.Role == RoleRuthless && v.Verdict != "" && !v.Pass {
				in.Entries = append(in.Entries, reviewsheet.DispositionEntry{Reviewer: sheetReviewerID(v), Location: loc, Disposition: reviewsheet.DispFiled})
			}
		}
	}
	if len(in.Entries) > 0 {
		wrote, err := w.store.SetDispositions(in)
		if err != nil {
			return joinLine(line, sheetFailure(err))
		}
		line = joinLine(line, sheetNoticed("", wrote))
	}
	return line
}
