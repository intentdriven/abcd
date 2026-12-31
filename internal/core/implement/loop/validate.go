package loop

// validate.go is the validate stage (spec piece 8; criteria 5 and 12). The
// stage hands the lane's head to validators that did not implement it, each a
// fresh agent, side by side up to the run's ceiling (ruling DR6): the ruthless
// reviewer, the security reviewer and, on the lane whose landing closes the
// spec, the intent-auditor over the whole delivery (ruling AI, 2026-09-29:
// "audit ONCE, on the lane that closes the spec, over the whole delivery"). A
// lane that does not close the spec takes no audit step. The validators read
// the lane's head and treat it as read-only; a fix brief is written only once
// every validator of the round has returned.
//
// Only the loop writes a verdict (decision 9, itd-58 folded in). Each validator
// writes its return; the loop parses the verdict out of that return and records
// it into the state file before the advance is decided. A lane has no write to
// it: the implementer's receipt carries no verdict field (its strict decode
// refuses one), and a lane report stating a verdict is refused at the advance,
// naming the report.
//
// A round whose validators all pass advances the lane to its landing. A round one
// of them did not pass hands their returns to a fresh implementer, who applies
// each finding with a commit on the lane's branch or rejects it in writing in
// its report; the next round then hands the lane's head to every validator
// again, fresh, so no verdict stands over a head it did not read and a rejection
// is judged by the validator it answers. How many fix rounds a lane may take is
// the run's cap, set beside its pace (ruling DR1, 2026-09-29; itd-50's
// criterion 2), five when nothing sets it (the ruling of 2 December 2026): a
// round that does not pass once the lane has taken that many hands the lane
// back to the person (handback.go) while a security, major or critical finding
// stands, and otherwise sends it to its landing, which files each finding left
// as an open issue (capdefer.go).
//
// The fidelity audit passes only when it judges every criterion met: a
// criterion it could not decide (INCONCLUSIVE) fails the round exactly as a
// not-met one does, so the work goes back to a fresh implementer with the
// finding and the lane never lands on an undecided audit (ruling DQ1a,
// 2026-09-29: "an undecided audit reopens the work, never closes like a
// pass"). A return the loop cannot read as a verdict records nothing and is
// refused, so it starts no fix round and counts against nothing (itd-50's
// criterion 5). A criterion the audit judges unmeetable as written (its
// `unmeetable` reason on a NOT_MET) starts no fix round either: the lane is
// handed back unachievable on that round, whatever the cap leaves (itd-50's
// criterion 2).
//
// The files of a round live in the lane's directory:
//
//	validate/round-<n>/<role>/brief.md      the brief the loop renders for the validator
//	validate/round-<n>/<role>/return.md     a reviewer's return
//	validate/round-<n>/<role>.<i>/...       the same files of the role's reviewer i, from 1 (reviewers.go)
//	validate/round-<n>/<role>/request.md    a reviewer's request, when the reviewer route takes it
//	validate/round-<n>/<role>/rp-return.md  the route's answer, kept aside when a host's return stood first
//	validate/round-<n>/intent-auditor/request.md   the fidelity request
//	validate/round-<n>/intent-auditor/verdict.json the auditor's verdict
//	validate/round-<n>/fix/brief.md         the fresh implementer's brief
//	validate/round-<n>/fix/receipt.json     its receipt (report and output beside it)
//
// The fidelity request is composed by internal/core/intent as the close's own
// emit composes it, so the auditor's verdict here is the one the landing's
// close consumes (piece 9): the run records the receipt, the request and the
// verdict's path on the auditor's run.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/localtier"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The validators, by the agent definition each is started as.
const (
	RoleRuthless = "ruthless-reviewer"
	RoleSecurity = "security-reviewer"
	RoleAuditor  = "intent-auditor"
)

// The files of a validation round.
const (
	ValidateDirName      = "validate"
	FixDirName           = "fix"
	ReturnFileName       = "return.md"
	VerdictFileName      = "verdict.json"
	AuditRequestFileName = "request.md"
)

// StageAuditInconclusive is the run record's stage for an intent-auditor's
// return the loop could not read as a verdict its request issued (itd-50,
// criterion 5): named in the record, it starts no fix round and counts
// against nothing.
const StageAuditInconclusive = "audit-inconclusive"

// Read caps for what a validator and an implementer hand back.
const (
	maxReturnBytes = 256 * 1024
	maxReportBytes = 1 << 20
)

// verdictWord is one verdict a reviewer's agent definition lets it state, and
// whether it lets the lane advance.
type verdictWord struct {
	word string
	pass bool
}

// reviewerVerdicts are the verdicts each reviewer's agent definition names
// (agents/ruthless-reviewer.md, agents/security-reviewer.md), in its order.
var reviewerVerdicts = map[string][]verdictWord{
	RoleRuthless: {{"SHIP", true}, {"FIX FIRST", false}},
	RoleSecurity: {{"APPROVE", true}, {"BLOCK", false}, {"NEEDS-INPUT", false}},
}

// verdictHeadingRe is a Verdict heading in a report, at any depth: a report states
// no verdict, so this reads wider than landing.ReadVerdict reads a return.
var verdictHeadingRe = regexp.MustCompile(`(?im)^[ \t]{0,3}#{1,6}[ \t]+verdict[ \t]*#*[ \t]*$`)

// reportVerdictRe is a verdict stated as a field on one line of a report:
// `Verdict: SHIP`, `**Verdict:** APPROVE`, `- verdict: MET`, `"verdict": "SHIP"`.
var reportVerdictRe = regexp.MustCompile(`(?m)^[ \t>]*(?:[-*+][ \t]+)?[*_"]*(?i:verdict)[*_"]*[ \t]*[:=][ \t]*[*_"]*[ \t]*` +
	`(SHIP|FIX[ _-]FIRST|APPROVE|BLOCK|NEEDS[ _-]INPUT|NOT_MET|MET_WITH_CONCERNS|MET|INCONCLUSIVE)\b`)

// allVerdicts is every verdict word a validator states, for reading a report.
var allVerdicts = []verdictWord{
	{"SHIP", true}, {"FIX FIRST", false}, {"APPROVE", true}, {"BLOCK", false}, {"NEEDS-INPUT", false},
	{"NOT_MET", false}, {"MET_WITH_CONCERNS", true}, {"MET", true}, {"INCONCLUSIVE", false},
}

// validateStage is the validate stage's body. Each call opens the lane's next
// round when there is none or the last one's findings were handed on, then
// hands the lane to the round's first validator without a recorded verdict, or,
// once every one has one, to a fresh implementer when one did not pass, or
// completes the stage. What it writes it writes again on a repeat, so a call
// killed before the state write is taken again whole.
func validateStage(c Context, lane *Lane) (Outcome, error) {
	if !gitutil.IsFullSHA(lane.BaseSHA) || !gitutil.IsFullSHA(lane.HeadSHA) || lane.Worktree == "" || lane.Branch == "" {
		return Outcome{}, refuse(string(StageValidate), "", lane.ID, "the lane records no branch, worktree, base and head for its validators to read",
			"the implement stage's verified receipt records them; restore the run's state file")
	}
	if err := loopWorktree(c, *lane, string(StageValidate)); err != nil {
		return Outcome{}, err
	}
	if s := lane.pendingSync(); s != nil {
		note := fmt.Sprintf("the sync of %s with the default branch conflicted; a fresh implementer resolves it from the brief %s", lane.ID, s.Brief)
		if s.isPreflightFix() {
			note = fmt.Sprintf("the preflight of %s failed at its landing head %s; a fresh implementer fixes it from the brief %s", lane.ID, shortSHA(s.Merged), s.Brief)
		}
		return Outcome{Await: &Await{Role: RoleImplementer, Brief: s.Brief, Receipt: s.Receipt}, Note: note}, nil
	}
	n := len(lane.Validation)
	if n == 0 || lane.Validation[n-1].Fix != "" || lane.syncRoundDue() || lane.recordsRoundDue() {
		round, err := openRound(c, *lane, n+1)
		if err != nil {
			return Outcome{}, err
		}
		lane.Validation = append(slices.Clone(lane.Validation), round)
		n++
		if lane.syncRoundDue() {
			syncs := slices.Clone(lane.Syncs)
			syncs[len(syncs)-1].Round = round.Round
			lane.Syncs = syncs
		}
	}
	// The round's record gains each role's route as it is handed out, so the
	// lane's rounds are copied before any is written.
	lane.Validation = slices.Clone(lane.Validation)
	cur := &lane.Validation[n-1]
	if cur.HeadSHA != lane.HeadSHA {
		return Outcome{}, refuse(string(StageValidate), "", lane.ID,
			fmt.Sprintf("round %d judges %s, but the lane's head is %s", cur.Round, shortSHA(cur.HeadSHA), shortSHA(lane.HeadSHA)),
			"the loop moves the head only on a verified receipt; restore the run's state file")
	}
	for i := range cur.Validators {
		v := &cur.Validators[i]
		if v.Verdict != "" || lane.awaited(v.Return) || v.connectedModels() {
			continue
		}
		// The model the reviewer is handed out on, to the host or to a
		// runner (the await carries it), is settled before either: never the
		// writer's (reviewers.go).
		if hb := chooseReviewerModel(c.State, *lane, *cur, v); hb != nil {
			return Outcome{HandBack: hb}, nil
		}
		// The person's connected review takes the place it names, once, as
		// that reviewer falls due (connected_review.go). Where the setting does
		// not say which place it names, each of the role's not yet handed out
		// is kept as the model's, and waits on the setting there: none goes to
		// the host over it.
		if s := c.router.connectedSetting(); s != nil && v.Connected == nil {
			named, unclear := connectedNames(s, cur.Validators, i)
			if unclear != "" || named && !connectedHasOther(cur.Validators, i) {
				return takeConnectedPlace(s, *lane, *cur, v), nil
			}
		}
		// A role the person routes to codex takes one place of the round in
		// the same way (codex_place.go). Where codex does not take this one,
		// the hand-out names the review as one codex did not make; a place
		// codex gave back carries its receipt already.
		var missed *unmadeReview
		if a := c.router.codexAsked(v.Role); a != nil && !(v.Connected != nil && v.Connected.Codex) {
			why := a.unaskedFor(cur.Validators, i, c.State.Trial)
			if why == "" {
				return takeCodexPlace(*a, *lane, *cur, v), nil
			}
			missed = unmade(c.Now, cur.Round, v.Role, v.Return, why, a.ran)
		}
		route, moved, err := routeRound(c, *lane, cur, v.Role, failedBefore(*lane, cur.Round))
		if err != nil {
			return Outcome{}, err
		}
		if err := writeValidatorBrief(c, *lane, *cur, v, route); err != nil {
			return Outcome{}, err
		}
		aw := v.await()
		who := v.Role
		if p := v.phrase(); p != "" {
			who += " (" + p + ")"
		}
		return Outcome{Await: &aw, unmade: missed,
			Note: fmt.Sprintf("round %d: %s's head %s handed to a fresh %s; awaiting its return at %s%s", cur.Round, lane.ID, shortSHA(cur.HeadSHA), who, v.Return, moved)}, nil
	}
	for _, v := range cur.Validators {
		if v.Verdict == "" && v.connectedModels() {
			waits := "connected review"
			if v.Connected.Codex {
				waits = "Codex review"
			}
			return Outcome{}, contend(string(StageValidate), "", lane.ID, fmt.Sprintf("round %d waits on its %s, %s", cur.Round, waits, v.Connected.Status),
				"`abcd implement step` sends a waiting one and says why a held one is held")
		}
		if v.Verdict == "" {
			return Outcome{}, contend(string(StageValidate), "", lane.ID, fmt.Sprintf("round %d's validators are all out", cur.Round),
				"hand back their returns with `abcd implement receipt <path>`")
		}
	}
	// Any failing validator fails the round, two reviewers of one role
	// included: where they disagree, the stricter verdict decides.
	var failing []ValidatorRun
	for _, v := range cur.Validators {
		if !v.Pass {
			failing = append(failing, v)
		}
	}
	if len(failing) > 0 && lane.readsRecords(*cur) && lane.capRound() != nil {
		// The records commit files what the cap round left: a round over it that
		// does not pass hands the lane back with nothing pushed, so no filed record
		// reaches the forge unread (capdefer.go).
		return capHandBackOutcome(c.State, *cur, fmt.Sprintf("round %d read the landing's records commit at %s, which files what the fix-round cap left, and did not pass (%s), so nothing is pushed",
			cur.Round, shortSHA(cur.HeadSHA), verdictsLine(*cur))), nil
	}
	if len(failing) > 0 && lane.readsRecords(*cur) {
		// No fix round: the landing goes on to its pull request and leaves it open,
		// naming the finding (recordOwnReview), for a person to see.
		return Outcome{Note: fmt.Sprintf("round %d read the landing's records at %s and did not pass (%s); the lane parks at its pull request for a person", cur.Round, shortSHA(cur.HeadSHA), verdictsLine(*cur))}, nil
	}
	if len(failing) > 0 {
		// A criterion the audit judged unmeetable as written ends the lane's
		// fix rounds whatever the cap leaves: no change can meet it, so the
		// intent is the person's to replan (itd-50, criterion 2).
		if hb := unmeetableHandBack(c.State, *lane, *cur); hb != nil {
			return Outcome{HandBack: hb, Note: handBackSummary(keyOf(c.State), *hb)}, nil
		}
		if taken, limit := lane.fixRoundsTaken(), c.State.FixRoundCap(); taken >= limit {
			// At the cap the lane lands with what it leaves filed as open
			// issues, unless a security, major or critical finding stands
			// (capdefer.go).
			if lane.capRoundBefore(*cur) {
				// One round's findings are filed, never another's in their place.
				return capHandBackOutcome(c.State, *cur, fmt.Sprintf("round %d, which the landing's sync opened over a merged default branch, did not pass after the round the lane went to its landing from at the cap, "+
					"and the cap files one round's findings, not one round's in place of another's", cur.Round)), nil
			}
			if lane.pastRecords() {
				// The records commit is made, so a landing past it files
				// nothing: its findings would reach no record while the pull
				// request said the records commit files them.
				return capHandBackOutcome(c.State, *cur, fmt.Sprintf("round %d did not pass at %s (%s) after %s, the run's cap, over a head past the landing's records commit %s, "+
					"which is made and files nothing more, so its findings are the person's to take", cur.Round, shortSHA(cur.HeadSHA), verdictsLine(*cur),
					fixRoundsPhrase(limit), shortSHA(lane.Landing.Records))), nil
			}
			filing, why, err := capFilingFor(c, *lane, *cur)
			if err != nil {
				return Outcome{}, err
			}
			if filing != nil {
				// Only the loop writes a verdict, on this route to the landing too.
				if err := reportsCarryNoVerdict(c, *lane); err != nil {
					return Outcome{}, err
				}
				return Outcome{Note: fmt.Sprintf("round %d did not pass at %s (%s) after %s, the run's cap, and every finding it leaves is minor or nitpick, "+
					"so the lane goes to its landing, which files %s as open issues", cur.Round, shortSHA(cur.HeadSHA), verdictsLine(*cur),
					fixRoundsPhrase(limit), filedPhrase(len(filing.findings)))}, nil
			}
			return capHandBackOutcome(c.State, *cur, why), nil
		}
		// Where a role's reviewers disagree and the run's judge is active, the
		// judge rules before the fix round, and strikes only (judge.go).
		unlaunched := ""
		switch judgeStep(c.State, *lane, *cur) {
		case judgeOut:
			return Outcome{}, contend(string(StageValidate), "", lane.ID, fmt.Sprintf("round %d's judge is out", cur.Round),
				"hand back its return with `abcd implement receipt "+cur.Judge.Return+"`")
		case judgeLaunch:
			aw, note, err := launchJudge(c, *lane, cur)
			if err != nil {
				return Outcome{}, err
			}
			if aw != nil {
				return Outcome{Await: aw, Note: note}, nil
			}
			unlaunched = note + "; "
		}
		route, moved, err := routeRound(c, *lane, cur, RoleImplementer, cur)
		if err != nil {
			return Outcome{}, err
		}
		brief, receipt, err := writeFixBrief(c, *lane, *cur, failing, route)
		if err != nil {
			return Outcome{}, err
		}
		return Outcome{Await: &Await{Role: RoleImplementer, Brief: brief, Receipt: receipt},
			Note: fmt.Sprintf("%sround %d did not pass (%s); its findings go to a fresh implementer, who applies each or rejects it in writing%s", unlaunched, cur.Round, verdictsLine(*cur), moved)}, nil
	}
	if err := reportsCarryNoVerdict(c, *lane); err != nil {
		return Outcome{}, err
	}
	return Outcome{Note: fmt.Sprintf("round %d passed at %s (%s); the lane goes to its landing", cur.Round, shortSHA(cur.HeadSHA), verdictsLine(*cur))}, nil
}

// openRound is the lane's round n at its head: the two reviewer roles on every
// lane, each with the reviewers the run's review set names for it, in reviewer
// order (reviewers.go), and the intent-auditor on the lane whose landing
// closes the spec.
func openRound(c Context, lane Lane, n int) (ValidationRound, error) {
	roles := []string{RoleRuthless, RoleSecurity}
	// A round over the records commit takes no audit: the verdict is on that record.
	// Nor does a round over a head past it (a preflight's fix round, a sync after
	// the records): the audit was taken before the close, which ingested it, and
	// the intent is shipped at such a head, so there is no delivery to audit.
	if !lane.recordsRoundDue() && !lane.pastRecords() {
		audits, err := auditsHere(c, lane)
		if err != nil {
			return ValidationRound{}, err
		}
		if audits {
			roles = append(roles, RoleAuditor)
		}
	}
	r := ValidationRound{Round: n, HeadSHA: lane.HeadSHA}
	for _, res := range lane.Resolves {
		r.ResolvesShown = append(r.ResolvesShown, res.Issue)
	}
	for _, role := range roles {
		for _, v := range roundReviewers(c.State, role) {
			dir, err := reviewerDir(c.State.RunID, lane.ID, n, role, v.Reviewer)
			if err != nil {
				return ValidationRound{}, err
			}
			v.Brief, v.Return = dir+"/"+BriefFileName, dir+"/"+ReturnFileName
			if role == RoleAuditor {
				v.Return = dir + "/" + VerdictFileName
			}
			r.Validators = append(r.Validators, v)
		}
	}
	return r, nil
}

// auditsHere reports whether the lane takes the fidelity audit: it is the lane
// whose landing closes the spec — the closing lane, which reaches its landing
// with no spec step pending, no other lane of the run open, and no lane handed
// back (spc-2609202134341288; with `- needs: none` a later lane can finish
// first, so it is not simply the last lane opened) — for an intent (an issue
// has no criteria), and closing the spec ships the intent, since no other open
// spec names it. A lane whose close leaves the intent planned leaves the audit
// to the lane that closes its last spec: the criteria are the intent's, and an
// intent is audited once, whole. After a hand-back no lane closes the spec.
func auditsHere(c Context, lane Lane) (bool, error) {
	st := c.State
	if !recordid.ValidIntentID(lane.Key) || len(st.Pending) > 0 || st.handedBack() {
		return false, nil
	}
	for _, l := range st.Lanes {
		if l.ID != lane.ID && l.Stage != StageDone {
			return false, nil
		}
	}
	store, err := spec.Load(c.RepoRoot)
	if err != nil {
		return false, fmt.Errorf("reading the spec store to place the audit: %w", err)
	}
	for _, sp := range store.OpenSpecsForIntent(st.Intent) {
		if !recordid.SameID(sp.ID, st.Spec) {
			return false, nil
		}
	}
	return true, nil
}

// roundDir is the directory of one agent of a round, relative to the checkout
// root.
func roundDir(runID, laneID string, round int, agent string) (string, error) {
	dir, err := laneRel(runID, laneID, StageValidate)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/round-%d/%s", dir, ValidateDirName, round, agent), nil
}

// writeRoundFile writes one file of a round inside the checkout, making its
// directory real on the way.
func writeRoundFile(repoRoot, rel string, body []byte) error {
	if err := fsutil.EnsureRealDirAll(repoRoot, filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel))), dirPerm); err != nil {
		return fmt.Errorf("creating the round's directory: %w", err)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	if err := fsutil.WriteFileAtomicInRoot(root, rel, body, filePerm); err != nil {
		return fmt.Errorf("writing %s: %w", rel, err)
	}
	return nil
}

// abs is a checkout-relative path as an agent in another checkout addresses it.
func abs(repoRoot, rel string) string { return filepath.Join(repoRoot, filepath.FromSlash(rel)) }

// readerDiff is the git command a validator reads a range with: git's own text of the
// objects as stored, whatever attributes, drivers, replace refs or submodule settings the
// lane's worktree holds.
const readerDiff = "--no-replace-objects diff --text --ignore-submodules=none --no-ext-diff --no-textconv"

// gitlinkMode is a submodule commit's mode in git's lists: it names no blob here.
const gitlinkMode = "160000"

// maxReaderBlobBytes bounds a blob read for a NUL byte; a larger one stays in git's text,
// where a large binary overflows the request.
const maxReaderBlobBytes = 4 << 20

// maxReaderNulBytes bounds a file with a NUL byte that a reader is shown, escaped.
const maxReaderNulBytes = 64 << 10

// gitBinaryProbeBytes is how much of a file git's own test looks through for a NUL byte.
const gitBinaryProbeBytes = 8000

// errReviewDiffPastCap is the request's diff past what a request carries.
var errReviewDiffPastCap = fmt.Errorf("the lane's diff exceeds the %d-byte cap on a review request", maxReviewDiffBytes)

// laneDiffForReader is the diff a reviewer's request carries: git's own text of each file
// as stored, whatever the repository configures (no external diff program, no textconv
// driver, no colour, no attribute calling text binary, no replace ref, no file git's diff
// is asked to pass over). A file with a NUL byte is shown with what cannot be printed
// escaped, so text beside the NUL stays readable. Past maxReaderNulBytes, one whose NUL git's
// own test would find is one line giving its path, modes, size and blob, the request saying
// such a file is unread, and what takes its place is shown after its line; any other stays
// in git's text. Every other changed file is in that text, or there is no request.
func laneDiffForReader(worktree, base, head string) ([]byte, error) {
	ctx := context.Background()
	raw, err := gitutil.RunCappedBytesAsStoredContext(ctx, worktree, "", maxBaseListing, "diff-tree", "-r", "--raw", "--no-renames", "--no-abbrev", "--ignore-submodules=none", "-z", base, head, "--")
	if err != nil {
		return nil, err
	}
	entries, err := parseRawDiff(string(raw))
	if err != nil {
		return nil, err
	}
	blobs, err := readerBlobs(worktree, entries)
	if err != nil {
		return nil, err
	}
	var notes bytes.Buffer
	gitDiff := []string{"diff", "--text", "--ignore-submodules=none", "--no-ext-diff", "--no-textconv", "--no-color", base + ".." + head, "--"}
	args := slices.Clone(gitDiff)
	excluded := false
	var inText []string
	for _, e := range entries {
		if notes.Len() > maxReviewDiffBytes {
			return nil, errReviewDiffPastCap
		}
		was, now := blobs[e.oldObject], blobs[e.newObject]
		if !was.apart() && !now.apart() {
			inText = append(inText, e.path)
			continue
		}
		if !excluded {
			args, excluded = append(args, "."), true
		}
		args = append(args, ":(top,literal,exclude)"+e.path)
		object, side := e.newObject, now
		if !now.apart() || (was.pastBound() && !now.pastBound()) {
			object, side = e.oldObject, was
		}
		name := strconv.Quote(termsafe.Sanitize(e.path))
		if !side.pastBound() {
			shown, err := gitutil.RunCappedBytesAsStoredContext(ctx, worktree, "", maxReviewDiffBytes, append(slices.Clone(gitDiff), ":(top,literal)"+e.path)...)
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&notes, "# a NUL byte, so what cannot be printed is escaped: %s: mode %s to %s, %d bytes, blob %s\n", name, e.oldMode, e.newMode, side.size, object)
			notes.Write(escapedBytes(shown))
			continue
		}
		fmt.Fprintf(&notes, "# binary, not shown: %s: mode %s to %s, %d bytes, blob %s (a NUL byte, past the %d bytes shown)\n", name, e.oldMode, e.newMode, side.size, object, maxReaderNulBytes)
		if !now.pastBound() {
			if err := newSideForReader(&notes, worktree, e, now); err != nil {
				return nil, err
			}
		}
	}
	if excluded {
		listed, err := gitutil.RunCappedBytesAsStoredContext(ctx, worktree, "", maxBaseListing, slices.Insert(slices.Clone(args), 1, "--no-renames", "--name-only", "-z")...)
		if err != nil {
			return nil, err
		}
		got := slices.DeleteFunc(strings.Split(string(listed), "\x00"), func(p string) bool { return p == "" })
		slices.Sort(got)
		slices.Sort(inText)
		if !slices.Equal(got, inText) {
			return nil, errors.New("git's text of the lane's diff does not hold each file the diff changes")
		}
	}
	text, err := gitutil.RunCappedBytesAsStoredContext(ctx, worktree, "", maxReviewDiffBytes, args...)
	if err != nil {
		return nil, err
	}
	text = bytes.ReplaceAll(text, []byte{0}, []byte(`\x00`))
	if len(text)+notes.Len() > maxReviewDiffBytes {
		return nil, errReviewDiffPastCap
	}
	return append(text, notes.Bytes()...), nil
}

// newSideForReader adds what takes the place of a file not shown: a gitlink's commit, or
// a blob's lines, escaped when it has a NUL byte itself. A deleted file adds nothing.
func newSideForReader(notes *bytes.Buffer, worktree string, e rawEntry, now readerBlob) error {
	switch {
	case e.newMode == gitlinkMode:
		fmt.Fprintf(notes, "+Subproject commit %s\n", e.newObject)
		return nil
	case now.size == 0:
		return nil
	case now.size > maxReviewDiffBytes:
		return errReviewDiffPastCap
	}
	got, err := gitutil.CatFileBatch(worktree, []string{e.newObject}, int(now.size)+len(e.newObject)+64)
	if err != nil {
		return err
	}
	content := []byte(got[0].Content)
	if now.nul {
		content = escapedBytes(content)
	}
	fmt.Fprintf(notes, "# what takes its place:\n")
	for line := range bytes.SplitSeq(bytes.TrimSuffix(content, []byte("\n")), []byte("\n")) {
		fmt.Fprintf(notes, "+%s\n", line)
	}
	return nil
}

// escapedBytes is data with each byte or character a reader cannot read spelt out: a tab,
// a line feed and the CR of a CRLF stay as they are.
func escapedBytes(data []byte) []byte {
	var out bytes.Buffer
	for len(data) > 0 {
		r, n := utf8.DecodeRune(data)
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&out, `\x%02x`, data[0])
		case r == '\t' || r == '\n' || (r == '\r' && len(data) > 1 && data[1] == '\n'):
			out.WriteByte(data[0])
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&out, `\x%02x`, r)
		case (r >= 0x80 && r <= 0x9f) || r == 0x2028 || r == 0x2029:
			fmt.Fprintf(&out, `\u%04x`, r)
		default:
			out.Write(data[:n])
		}
		data = data[n:]
	}
	return out.Bytes()
}

// readerBlob is what a reader's diff knows of one blob: whether it has a NUL byte, whether
// git's own test finds one, and its size. An absent side, a gitlink and a blob past
// maxReaderBlobBytes read as having none.
type readerBlob struct {
	nul, nulToGit bool
	size          int64
}

// pastBound says the blob is one line in a reader's diff: git's own test calls it binary and
// it is too large to show.
func (b readerBlob) pastBound() bool { return b.nulToGit && b.size > maxReaderNulBytes }

// apart says the blob's file is not in git's text of a reader's diff: it is too large to
// show, or it has a NUL byte and is shown escaped.
func (b readerBlob) apart() bool { return b.pastBound() || (b.nul && b.size <= maxReaderNulBytes) }

// readerBlobs reads, as stored, each blob the entries name and says which have a NUL byte.
func readerBlobs(worktree string, entries []rawEntry) (map[string]readerBlob, error) {
	var names []string
	for _, e := range entries {
		if e.oldMode != gitlinkMode && strings.Trim(e.oldObject, "0") != "" {
			names = append(names, e.oldObject)
		}
		if e.newMode != gitlinkMode && strings.Trim(e.newObject, "0") != "" {
			names = append(names, e.newObject)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	out := map[string]readerBlob{}
	if len(names) == 0 {
		return out, nil
	}
	checked, err := gitutil.RunCappedBytesAsStoredContext(context.Background(), worktree, strings.Join(names, "\n")+"\n", len(names)*128, "cat-file", "--batch-check")
	if err != nil {
		return nil, err
	}
	sizes := map[string]int64{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(checked)), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 {
			return nil, fmt.Errorf("git cat-file --batch-check answered %q, a line it does not document", line)
		}
		n, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("git cat-file --batch-check answered %q, a line it does not document", line)
		}
		sizes[f[0]] = n
	}
	var batch []string
	budget := 0
	flush := func() error {
		got, err := gitutil.CatFileBatch(worktree, batch, budget)
		if err != nil {
			return err
		}
		for _, o := range got {
			first := strings.IndexByte(o.Content, 0)
			out[o.Name] = readerBlob{size: sizes[o.Name], nul: first >= 0, nulToGit: first >= 0 && first < gitBinaryProbeBytes}
		}
		batch, budget = nil, 0
		return nil
	}
	for _, name := range names {
		size := sizes[name]
		if size > maxReaderBlobBytes {
			out[name] = readerBlob{size: size}
			continue
		}
		if budget+int(size) > 8*maxReaderBlobBytes {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		batch = append(batch, name)
		budget += int(size) + len(name) + 64
	}
	if len(batch) > 0 {
		if err := flush(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// writeValidatorBrief renders the brief of one validator of a round and, for
// the intent-auditor, the fidelity request it reads.
func writeValidatorBrief(c Context, lane Lane, r ValidationRound, v *ValidatorRun, route *oracle.Route) error {
	var b bytes.Buffer
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	st := c.State
	p("# Validator brief: %s, round %d of %s in %s\n\n", v.Role, r.Round, lane.ID, st.RunID)
	p("You are a fresh %s agent (agents/%s.md): you did not implement this lane, and\n", v.Role, v.Role)
	p("nothing its implementer wrote binds your judgement. No one will answer a question about this\n")
	p("brief; what it does not settle, say so in your return.\n\n")
	if iss := st.Issue(); iss != "" {
		p("- the run: `abcd build %s`, fixing %s by its remedy (the issue's record is in the lane's brief, `%s`)\n", st.Key, iss, lane.Brief)
		p("- the lane: %s, %q\n", lane.ID, lane.StepTitle)
	} else {
		p("- the run: `abcd build %s`, building %s against %s\n", st.Key, st.Intent, st.Spec)
		p("- the lane: %s, spec step %d, %q\n", lane.ID, lane.SpecStep, lane.StepTitle)
	}
	p("- the worktree: `%s`, branch `%s`\n", lane.Worktree, lane.Branch)
	p("- the lane's diff: `%s..%s` (`git -C %s %s %s..%s`); `--text` prints a binary's bytes too, so you may leave out with `':(exclude)<path>'` a file in which `git -C %s --no-replace-objects cat-file blob '%s:<path>' | head -c %d | LC_ALL=C tr -dc '\\000' | wc -c` counts a NUL; read any other, and a file left out is unread: a verdict passes over one only by naming it and saying its kind fits its path and the lane, and otherwise it is a finding\n", lane.BaseSHA, r.HeadSHA, lane.Worktree, readerDiff, lane.BaseSHA, r.HeadSHA, lane.Worktree, r.HeadSHA, gitBinaryProbeBytes)
	p("- the implementer's report: `%s`\n", reportPathOf(c, lane, lane.Receipt))
	for _, prev := range lane.Validation {
		if prev.Round < r.Round && prev.Fix != "" {
			p("- round %d's fix report (findings applied, or rejected in writing with the reason): `%s`\n", prev.Round, reportPathOf(c, lane, prev.Fix))
		}
	}
	if lane.readsRecords(r) {
		p("\n%s", recordsRoundScope(lane.recordsBase(r), r.HeadSHA))
		p("%s", capFilingScope(lane))
	} else if lane.pastRecords() {
		p("\n%s", pastRecordsScope(lane.Landing.Records))
	}
	if s := resolutionsSection(lane, r); s != "" {
		p("\n%s", s)
	}
	p("\nRead only; change nothing in the worktree or on the branch.\n\n")
	p("%s", routingSection(route))
	if v.Role == RoleAuditor {
		a, delivered, err := composeAudit(c, lane)
		if err != nil {
			return err
		}
		req := filepath.ToSlash(filepath.Dir(filepath.FromSlash(v.Return))) + "/" + AuditRequestFileName
		if err := writeRoundFile(c.RepoRoot, req, []byte(a.Request(delivered))); err != nil {
			return err
		}
		v.Audit = &AuditRun{ReceiptID: a.ReceiptID, Request: req, BaseSHA: diffBase(lane), HeadSHA: r.HeadSHA}
		p("## The audit\n\n")
		p("This lane's landing closes the spec, so the fidelity audit runs here, once, over the whole delivery\n")
		p("(receipt %s). The request states the criteria, the scope conditions, the rubric, the verdict's\n", a.ReceiptID)
		p("shape and the delivered range:\n\n`%s`\n\n", abs(c.RepoRoot, req))
		p("## What you hand back\n\n")
		p("Write the verdict JSON, in the request's shape and nothing else, to:\n\n`%s`\n\n", abs(c.RepoRoot, v.Return))
		p("The loop checks it against the request and records what it reads; the landing's close consumes it.\n")
	} else {
		p("## What you hand back\n\n")
		p("%s\n\n", reviewedHeadLine(r.HeadSHA))
		p("%s\n\n", reviewerModelLine)
		if v.Role == RoleRuthless {
			p("%s\n\n", findingSeverityLine)
		}
		p("Write your whole return, in your agent definition's shape, to:\n\n`%s`\n\n", abs(c.RepoRoot, v.Return))
		p("%s\n", oneVerdictLine)
		p("%s The loop reads that\n", namesTheHeadLine(reviewerVerdicts[v.Role], r.HeadSHA))
		p("section and records the verdict itself; a verdict written anywhere else is nobody's.\n")
	}
	return writeRoundFile(c.RepoRoot, v.Brief, b.Bytes())
}

// composeAudit composes the fidelity request for the run's intent at the lane's
// head, over the whole delivery: from the base of the run's first lane to this
// lane's head, with each lane's own range and every spec step landed before the
// run by what landed it.
func composeAudit(c Context, lane Lane) (intent.DeliveryAudit, string, error) {
	st := c.State
	at := baseTree{root: c.RepoRoot, sha: lane.HeadSHA}
	head := "the lane's head (" + lane.Branch + " at " + shortSHA(lane.HeadSHA) + ")"
	it, err := at.record(intent.IntentsRelDir, "itd", st.Intent)
	if err != nil {
		return intent.DeliveryAudit{}, "", fmt.Errorf("reading the intents at %s: %w", head, err)
	}
	if len(it) != 1 || it[0].folder != intent.BucketPlanned {
		return intent.DeliveryAudit{}, "", refuse(string(StageValidate), "", lane.ID,
			fmt.Sprintf("%s is not planned at %s, so there is no delivery to audit before the close", st.Intent, head),
			"the landing's close ships the intent; leave it in planned/ on the lane's branch")
	}
	content, err := at.blob(it[0], maxRecordBytes)
	if err != nil {
		return intent.DeliveryAudit{}, "", refuse(string(StageValidate), "", lane.ID, fmt.Sprintf("%s cannot be read at %s: %v", it[0].path, head, err),
			"restore the intent as a regular file within its cap on the lane's branch")
	}
	store, err := spec.Load(c.RepoRoot)
	if err != nil {
		return intent.DeliveryAudit{}, "", fmt.Errorf("reading the spec store: %w", err)
	}
	var realised []string
	for _, sp := range store.SpecsForIntent(st.Intent) {
		if sp.Status == spec.StatusClosed || recordid.SameID(sp.ID, st.Spec) {
			realised = append(realised, sp.ID)
		}
	}
	a, err := intent.ComposeDeliveryAudit(st.Intent, it[0].path, string(content), realised)
	if err != nil {
		return intent.DeliveryAudit{}, "", refuse(string(StageValidate), "", lane.ID, "the fidelity request cannot be composed: "+err.Error(),
			"correct the intent on the lane's branch so the close can ship it")
	}

	// The whole delivery is the run's own lanes' changes, lane by lane: each
	// lane's head against the default-branch sha it last merged in, or its
	// base when it never synced, so no sibling's or outside change reads as
	// this run's (spc-2609202134341288, ruling AI).
	var d strings.Builder
	fmt.Fprintf(&d, "- the whole delivery: the diff of each of the run's lanes, below, each read with `git %s <range>`\n", readerDiff)
	for _, l := range st.Lanes {
		if l.ID == lane.ID {
			l = lane
		}
		pr := ""
		if l.PR > 0 {
			pr = fmt.Sprintf(", pull request #%d", l.PR)
		}
		fmt.Fprintf(&d, "- %s (spec step %d, %q): `%s..%s` on `%s`%s\n", l.ID, l.SpecStep, l.StepTitle, diffBase(l), l.HeadSHA, l.Branch, pr)
	}
	if e, ok := at.recordEntry(spec.SpecsRelDir, "spc", st.Spec); ok {
		if text, err := at.blob(e, maxRecordBytes); err == nil {
			if steps, err := spec.Steps(string(text)); err == nil {
				for _, s := range steps {
					if s.Landed != "" && !ranInRun(st, s.Number) {
						fmt.Fprintf(&d, "- spec step %d (%q), landed before this run: %s\n", s.Number, s.Title, strings.TrimSpace(s.Landed))
					}
				}
			}
		}
	}
	return a, d.String(), nil
}

// diffBase is where a lane's own changes start: the default-branch sha its
// last sync merged in, or its base when it never synced. Each is an ancestor of
// the lane's head. A preflight's fix round merged nothing in, so it moves no
// base: its fix is the lane's own change (preflightfix.go).
func diffBase(l Lane) string {
	for k := len(l.Syncs) - 1; k >= 0; k-- {
		if l.Syncs[k].Head != "" && !l.Syncs[k].isPreflightFix() {
			return l.Syncs[k].Merged
		}
	}
	return l.BaseSHA
}

// recordEntry is the one copy of a record the tree carries, if it carries
// exactly one.
func (b baseTree) recordEntry(dir, family, id string) (baseEntry, bool) {
	found, err := b.record(dir, family, id)
	if err != nil || len(found) != 1 {
		return baseEntry{}, false
	}
	return found[0], true
}

// ranInRun reports whether a lane of the run lands spec step n.
func ranInRun(st State, n int) bool {
	for _, l := range st.Lanes {
		if l.SpecStep == n {
			return true
		}
	}
	return false
}

// writeFixBrief renders the brief of the fresh implementer a round's findings
// go to, and returns it and the receipt it awaits.
func writeFixBrief(c Context, lane Lane, r ValidationRound, failing []ValidatorRun, route *oracle.Route) (string, string, error) {
	dir, err := roundDir(c.State.RunID, lane.ID, r.Round, FixDirName)
	if err != nil {
		return "", "", err
	}
	laneDir, err := laneRel(c.State.RunID, lane.ID, StageValidate)
	if err != nil {
		return "", "", err
	}
	inLane := strings.TrimPrefix(dir, laneDir+"/")
	brief, receipt := dir+"/"+BriefFileName, dir+"/"+ReceiptFileName
	var b bytes.Buffer
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	p("# Fix brief: round %d of %s in %s\n\n", r.Round, lane.ID, c.State.RunID)
	p("You are a fresh implementer: you did not build this lane and did not review it. The round's\n")
	p("validators judged the lane's head %s, and these did not pass:\n\n", r.HeadSHA)
	for _, v := range failing {
		who := v.Role
		if ph := v.phrase(); ph != "" {
			who += " (" + ph + ")"
		}
		p("- %s: %s — its return: `%s`\n", who, v.Verdict, abs(c.RepoRoot, v.Return))
		if handed := handedFindings(v.Findings); len(handed) > 0 {
			p("  - located findings: %s\n", strings.Join(findingLocations(handed), ", "))
		}
		if struck := struckFindings(v.Findings); len(struck) > 0 {
			p("  - struck by the round's judge as false, and not handed on: %s\n", strings.Join(findingLocations(struck), ", "))
		}
		if v.Audit != nil {
			if len(v.Audit.NotMet) > 0 {
				p("  - criteria not met: %s\n", strings.Join(v.Audit.NotMet, ", "))
			}
			if len(v.Audit.Inconclusive) > 0 {
				p("  - criteria the audit could not decide (undecided, INCONCLUSIVE): %s. An undecided criterion\n", strings.Join(v.Audit.Inconclusive, ", "))
				p("    reopens the work as a not-met one does: make the delivery show it is met, with evidence the\n")
				p("    auditor can cite, or reject it in writing naming why the evidence already stands\n")
			}
		}
	}
	p("\nThe round's verdicts, as the loop recorded them: %s.\n\n", verdictsLine(r))
	if j := r.Judge; j != nil && j.Ruled {
		p("Where the reviewers of %s disagreed, the round's judge ruled on their returns. It may only strike\n", strings.Join(j.Roles, " and "))
		p("a finding it rules false, and passes nothing: the stricter verdict stands. A struck finding is\n")
		p("not yours: neither apply it nor answer it in your report.\n\n")
		if handsOnNothing(r, failing) {
			p("The judge struck every located finding the round failed on, so this brief hands on no finding.\n")
			p("The round did not pass all the same; make no change for a struck finding, and when nothing else\n")
			p("in the returns needs one, hand back a receipt naming the branch's tip. The next round judges the\n")
			p("lane's head afresh.\n\n")
		}
		p("For every finding in those returns the judge did not strike, either apply it with a commit on `%s` in the worktree\n", lane.Branch)
	} else {
		p("For every finding in those returns, either apply it with a commit on `%s` in the worktree\n", lane.Branch)
	}
	p("`%s`, or reject it in writing in your report, naming the finding and the reason. The next\n", lane.Worktree)
	p("round hands the lane's head to every validator again, fresh; they read your report.\n")
	p("Name each located finding in your report on a line of its own: its `file:line` first, then\n")
	p("`applied` or `rejected` and not both, so the round's record can say which you did. A word\n")
	p("speaks of the location before it on its line, so on a line naming two, a word written\n")
	p("before the second is read as said of the first, and the second gets none. A line naming a\n")
	p("finding with neither word says nothing of it, and a finding no line says a word of is\n")
	p("recorded as unknown.\n\n")
	p("Your brief as the lane's implementer, with the record it was rendered from: `%s`\n\n", abs(c.RepoRoot, lane.Brief))
	p("%s", routingSection(route))
	p("%s", standingFilesRule)
	p("## What you hand back\n\n")
	p("- your report, at `%s` (in the receipt: `%s/%s`)\n", abs(c.RepoRoot, dir+"/"+ReportFileName), inLane, ReportFileName)
	p("- the definition of done's whole output, at `%s` (in the receipt: `%s/%s`)\n", abs(c.RepoRoot, dir+"/"+DoDFileName), inLane, DoDFileName)
	p("- the receipt, at `%s`: one JSON object with exactly the lane receipt's fields —\n", abs(c.RepoRoot, receipt))
	p("  `schema_version` %d, `run_id` %q, `lane` %q, `branch` %q, `commits` (the full object names of\n", ReceiptSchemaVersion, c.State.RunID, lane.ID, lane.Branch)
	p("  the commits you made; when you rejected every finding and made none, the branch's tip),\n")
	p("  `definition_of_done` (`command`, `exit_code`, `output`), `report`, and `model`, the model id\n")
	p("  your harness reports (required: the landing's Assisted-by: trailer names it).\n")
	if c.State.hasMembers() {
		p("  In this run, also `resolves` and `handbacks`, as below.\n")
	}
	p("  No verdict: a verdict is the loop's to record from a validator's return.\n")
	p("Before you hand the lane's work back, commit what is worth keeping and remove the rest, since\n")
	p("anything uncommitted in the worktree refuses the hand-back.\n")
	if c.State.hasMembers() {
		writeFixBundle(p, c.State, lane)
	}
	if err := writeRoundFile(c.RepoRoot, brief, b.Bytes()); err != nil {
		return "", "", err
	}
	return brief, receipt, nil
}

// writeFixBundle is the fix brief's paragraph for a run with members: every
// receipt names each issue the run still holds exactly once, so a fix round's
// does too (bundleReceiptGaps), with each resolution's commit named afresh.
// Past the landing's records commit no issue is handed back alone, so the
// brief names the two ways that pass (dcn-2612231146398095).
func writeFixBundle(p func(string, ...any), st State, lane Lane) {
	p("\nThis lane fixes several issues of one kind in one place: %s. Name each of them exactly once in this receipt,\n", andList(st.Issues()))
	p("as in every receipt of the lane: in `resolves`, as `{\"issue\", \"commit\", \"note\", \"impact\", \"grounds\"}` with the commit that fixes it\n")
	p("as the branch stands now, whether you made it in this round or it stands from an earlier one (list that commit in `commits`\n")
	if lane.pastRecords() {
		p("too). The landing's records commit has recorded these issues as resolved, so none of them is handed back alone: fix\n")
		p("what is wrong on top of `%s` and name the commit in `resolves`, or hand back every issue the run still holds, each in\n", lane.Branch)
		p("`handbacks`, as `{\"issue\", \"kind\", \"reason\", \"home\"}`. A receipt that leaves one out, names one in both lists or twice,\n")
		p("names an issue outside the run or one already handed back, or carries a top-level `handback` is refused.\n")
		return
	}
	p("too); or in `handbacks`, as `{\"issue\", \"kind\", \"reason\", \"home\"}`, for an issue that is a person's to decide, once its\n")
	p("changes are off the branch. A receipt that leaves one out, names one in both lists or twice, names an issue outside the\n")
	p("run or one already handed back, or carries a top-level `handback` is refused.\n")
}

// reportPathOf is the report a verified receipt names, as an absolute path, or
// the receipt itself when it cannot be read back.
func reportPathOf(c Context, lane Lane, receiptRel string) string {
	root, err := os.OpenRoot(c.RepoRoot)
	if err != nil {
		return abs(c.RepoRoot, receiptRel)
	}
	defer root.Close()
	rc, err := readReceipt(c.RepoRoot, root, receiptRel, lane.ID)
	if err != nil || rc.Report == "" {
		return abs(c.RepoRoot, receiptRel)
	}
	dir, err := laneRel(c.State.RunID, lane.ID, StageValidate)
	if err != nil {
		return abs(c.RepoRoot, receiptRel)
	}
	return abs(c.RepoRoot, dir+"/"+rc.Report)
}

// fixReportText is the report a verified fix receipt names, read through the
// guarded reader, line breaks normalised; "" when it cannot be read, so every
// finding it was handed reads as one it does not speak of (unknown).
func fixReportText(c Context, lane Lane, receiptRel string) string {
	root, err := os.OpenRoot(c.RepoRoot)
	if err != nil {
		return ""
	}
	defer root.Close()
	rc, err := readReceipt(c.RepoRoot, root, receiptRel, lane.ID)
	if err != nil || rc.Report == "" || !fsutil.ValidRelPath(rc.Report) {
		return ""
	}
	dir, err := laneRel(c.State.RunID, lane.ID, StageValidate)
	if err != nil {
		return ""
	}
	data, err := localtier.ReadInRoot(root, dir+"/"+rc.Report, maxReportBytes)
	if err != nil {
		return ""
	}
	return landing.NormalizeLineBreaks(string(data))
}

// verifyValidation is the validate stage's verifier, and writes what it
// verified to the lane's review sheet (sheet.go): the round, once every
// validator of it has a verdict, and the findings' dispositions, once its fix
// report is verified. A sheet that cannot be written never refuses a receipt:
// the failure is said in one line in the run's record (Context.sheetNote).
func verifyValidation(c Context, lane *Lane, receiptRel string) error {
	if c.Await == nil || len(lane.Validation) == 0 {
		return verifyValidationReceipt(c, lane, receiptRel)
	}
	// A sync's or a preflight fix's implementer is no fix of a round's findings.
	syncFix := false
	if s := lane.pendingSync(); s != nil && c.Await.Role == RoleImplementer && receiptRel == s.Receipt {
		syncFix = true
	}
	if err := verifyValidationReceipt(c, lane, receiptRel); err != nil {
		return err
	}
	if syncFix {
		return nil
	}
	idx := len(lane.Validation) - 1
	line := ""
	switch c.Await.Role {
	case RoleImplementer:
		line = sheetFixVerified(c, *lane, idx)
	case RoleJudge:
	default:
		if !slices.ContainsFunc(lane.Validation[idx].Validators, func(v ValidatorRun) bool { return v.Verdict == "" }) {
			line = sheetRoundClosed(c, *lane, idx)
		}
	}
	if line != "" && c.sheetNote != nil {
		*c.sheetNote = line
	}
	return nil
}

// verifyValidationReceipt is verifyValidation's check of the receipt itself. A
// validator's return is read and its verdict parsed and recorded by the loop,
// on the validator's run; a fresh implementer's receipt is verified as a lane
// receipt is, and closes the round, so the next step opens the next.
func verifyValidationReceipt(c Context, lane *Lane, receiptRel string) error {
	if c.Await == nil {
		return refuse("receipt", "", lane.ID, "the lane's validate stage has handed nothing out", "run `abcd implement step`")
	}
	if s := lane.pendingSync(); s != nil && c.Await.Role == RoleImplementer && receiptRel == s.Receipt {
		return verifySync(c, lane, receiptRel)
	}
	n := len(lane.Validation)
	if n == 0 {
		return refuse("receipt", "", lane.ID, "the lane's validate stage has handed nothing out", "run `abcd implement step`")
	}
	cur := &lane.Validation[n-1]
	if c.Await.Role == RoleImplementer {
		want, err := roundDir(c.State.RunID, lane.ID, cur.Round, FixDirName)
		if err != nil {
			return err
		}
		if err := verifyLaneReceipt(c, lane, receiptRel, want+"/"+ReceiptFileName); err != nil {
			return err
		}
		cur.Fix = receiptRel
		joinFixReport(cur, fixReportText(c, *lane, receiptRel), lane.Worktree)
		return nil
	}
	if c.Await.Role == RoleJudge {
		return verifyJudge(c, lane, cur, receiptRel)
	}
	for i := range cur.Validators {
		v := &cur.Validators[i]
		if v.Return != receiptRel || v.Verdict != "" {
			continue
		}
		// The connected review's filing judges the bytes it wrote; every
		// other return is read where it was handed in.
		raw := c.connectedReturn
		if raw == nil {
			var err error
			if raw, err = readReturn(c.RepoRoot, receiptRel, lane.ID); err != nil {
				return err
			}
		}
		if v.Role == RoleAuditor {
			return recordAudit(c, lane, v, raw)
		}
		if err := landing.StatesFullPair(string(raw), cur.HeadSHA); err != nil {
			return refuse("receipt", "", lane.ID, fmt.Sprintf("%s does not state the head it read: %v", receiptRel, err),
				"start a fresh "+v.Role+" with the brief "+v.Brief+"; its first line reads exactly `Reviewed head: "+cur.HeadSHA+"`, then hand it back")
		}
		word, err := parseVerdict(string(raw), reviewerVerdicts[v.Role], cur.HeadSHA)
		if err != nil {
			return refuse("receipt", "", lane.ID, fmt.Sprintf("%s states no verdict the loop can record: %v", receiptRel, err),
				"start a fresh "+v.Role+" with the brief "+v.Brief+"; its return ends with one `### Verdict` section whose first line opens with the verdict and names the head, `"+cur.HeadSHA+"`, then hand it back")
		}
		reported := ""
		if c.Route != nil {
			reported = c.Route.Model
		}
		// The route's answer, as its step placed and recorded it, is the
		// route's review: judged on the bytes this verifier read, once.
		// Only a reviewer's verdict parses, so only a reviewer reaches here.
		// Codex, asked by abcd's own pass, is as the route: the class's model
		// was never asked of it.
		codex := c.Route != nil && c.Route.Ran == runner.Codex
		a := c.Await.Answered
		unsent := codex || a != nil && a.Route == oracle.ReviewRP && a.SHA256 == answerDigest(raw)
		if err := v.recordReviewerModel(*lane, receiptRel, reported, string(raw), unsent); err != nil {
			return err
		}
		v.Verdict, v.Pass = word.word, word.pass
		v.ReturnSHA256 = answerDigest(raw)
		switch {
		case codex:
			r := *c.Route
			v.Route = &r
		case unsent:
			v.Route = &runner.RouteRecord{Asked: a.Route, Ran: a.Route}
		}
		v.recordModelStatus(reported)
		v.recordFindings(landing.NormalizeLineBreaks(string(raw)), lane.Worktree)
		markCitedBy(cur)
		compareRole(cur, v.Role)
		return nil
	}
	return refuse("receipt", "", lane.ID, "no validator of round "+fmt.Sprint(cur.Round)+" awaits "+receiptRel,
		"hand back the return `abcd implement step` names")
}

// recordAudit checks the auditor's verdict against the request this lane
// issued, composed again at the round's head, and records what it reads.
func recordAudit(c Context, lane *Lane, v *ValidatorRun, raw []byte) error {
	if v.Audit == nil {
		return refuse("receipt", "", lane.ID, "the auditor's run records no request", "restore the run's state file")
	}
	a, _, err := composeAudit(c, *lane)
	if err != nil {
		return err
	}
	if a.ReceiptID != v.Audit.ReceiptID {
		return refuse("receipt", "", lane.ID, fmt.Sprintf("the intent's criteria moved since the request was issued (receipt %s, now %s)", v.Audit.ReceiptID, a.ReceiptID),
			"restore the criteria the request was issued over on the lane's branch")
	}
	got, err := a.Check(raw)
	if err != nil {
		why := scanner.RedactRefusal(c.RepoRoot, err.Error())
		if c.inconclusive != nil {
			*c.inconclusive = inconclusiveNote(*lane, v.Return, raw, why)
		}
		return refuse("receipt", "", lane.ID, fmt.Sprintf("%s is not a fidelity verdict this request issued: %s", v.Return, why),
			"start a fresh intent-auditor with the brief "+v.Brief+"; its verdict echoes the request's receipt and Provenance block, then hand it back")
	}
	// An undecided criterion fails the round as a not-met one does (DQ1a).
	v.Verdict, v.Pass = got.Worst, len(got.NotMet) == 0 && len(got.Inconclusive) == 0
	v.Audit.Worst, v.Audit.NotMet, v.Audit.Inconclusive = got.Worst, got.NotMet, got.Inconclusive
	v.Audit.Unmeetable = unmeetableLines(c.RepoRoot, got.Unmeetable)
	v.ReturnSHA256 = answerDigest(raw)
	return nil
}

// unmeetableReasonBytes caps how much of the auditor's reason a criterion
// judged unmeetable keeps in the run's state: the reason is an agent's text.
const unmeetableReasonBytes = 200

// unmeetableLines are the criteria an audit judged unmeetable as written, each
// as "ac-N: <reason>": the reason redacted as a refusal is, made one safe line
// and cut to unmeetableReasonBytes, so what the state and every surface
// reading it show is the loop's text whatever the auditor wrote.
func unmeetableLines(repoRoot string, us []intent.UnmeetableCriterion) []string {
	var out []string
	for _, u := range us {
		reason := strings.Join(strings.Fields(termsafe.Sanitize(scanner.RedactRefusal(repoRoot, u.Reason))), " ")
		if len(reason) > unmeetableReasonBytes {
			cut := unmeetableReasonBytes
			for cut > 0 && !utf8.RuneStart(reason[cut]) {
				cut--
			}
			reason = reason[:cut] + "…"
		}
		out = append(out, termsafe.Sanitize(u.Criterion)+": "+reason)
	}
	return out
}

// unmeetableHandBack is the hand-back of a lane whose round's audit judged a
// criterion unmeetable as written (itd-50, criterion 2): the round's record as
// the cap's hand-back keeps it, with the fix rounds the lane took, which may be
// fewer than the cap. nil when no audit of the round judged one so.
func unmeetableHandBack(st State, lane Lane, r ValidationRound) *HandBack {
	hb := capLandingHandBack(st, r)
	if len(hb.Unmeetable) == 0 {
		return nil
	}
	hb.FixRounds = lane.fixRoundsTaken()
	return hb
}

// inconclusiveWhyBytes caps how much of the decoder's refusal an inconclusive
// audit's line keeps: the return is an agent's, and the refusal can echo it
// whole, so the line holds only the start of why.
const inconclusiveWhyBytes = 200

// inconclusiveNote is the run record's line naming an intent-auditor's return
// at rel, in lane's latest round, that the loop could not read as a verdict
// its request issued (itd-50, criterion 5): the round, the return's path and
// the sha256 of its bytes, and the start of why, so what one line adds is
// bounded whatever the return holds.
func inconclusiveNote(lane Lane, rel string, raw []byte, why string) string {
	return fmt.Sprintf("%sits return at %s (sha256 %s) is not a verdict the loop can read (%s); "+
		"no fix round starts and it counts against nothing, and the round's audit is still owed",
		inconclusivePrefix(latestRound(lane)), rel, answerDigest(raw), clipWhy(why))
}

// inconclusivePrefix opens the inconclusive line of round, and is what a
// round's line is found by: it holds no home and no character the state's
// masking changes.
func inconclusivePrefix(round int) string {
	return fmt.Sprintf("the fidelity audit of round %d is inconclusive: ", round)
}

// latestRound is lane's latest validation round, 0 before its first.
func latestRound(lane Lane) int {
	if n := len(lane.Validation); n > 0 {
		return lane.Validation[n-1].Round
	}
	return 0
}

// clipWhy is why cut to inconclusiveWhyBytes at a rune boundary, marked as cut.
func clipWhy(why string) string {
	if len(why) <= inconclusiveWhyBytes {
		return why
	}
	cut := inconclusiveWhyBytes
	for cut > 0 && !utf8.RuneStart(why[cut]) {
		cut--
	}
	return why[:cut] + "…"
}

// noteInconclusive writes note, the inconclusive audit's line of round, into
// st's record for laneID, once per lane and round: a round whose line the
// record already holds writes nothing more, whatever return is handed in, so
// a round's unreadable audits add one bounded line between them. It reports
// whether it wrote the line.
func noteInconclusive(st *State, laneID string, round int, note string, now time.Time) bool {
	prefix := inconclusivePrefix(round)
	for _, e := range st.Record {
		if e.Stage == StageAuditInconclusive && e.Lane == laneID && strings.HasPrefix(e.Note, prefix) {
			return false
		}
	}
	st.Record = append(st.Record, Entry{At: now, Lane: laneID, Stage: StageAuditInconclusive, Note: note})
	st.UpdatedAt = now
	return true
}

// readReturn reads a validator's return through the guarded reader.
func readReturn(repoRoot, rel, laneID string) ([]byte, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil, fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	data, err := localtier.ReadInRoot(root, rel, maxReturnBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, refuse("receipt", "", laneID, "no return at "+rel, "the validator writes it there; hand it back once it exists")
	}
	if rf := tierRefusal("receipt", laneID, err); rf != nil {
		return nil, rf
	}
	if err != nil {
		return nil, refuse("receipt", "", laneID, fmt.Sprintf("%s cannot be read as a return: %v", rel, err),
			fmt.Sprintf("write the return as a regular file of at most %d bytes", maxReturnBytes))
	}
	return data, nil
}

// recordedReturn reads v's return again as the bytes the loop recorded its
// verdict from: a return whose digest is not the one recorded with the verdict
// (ValidatorRun.ReturnSHA256) is refused, so what the landing ingests, records
// or names is what the loop judged. A verdict recorded with no digest, by an
// abcd before state version 31, has its return read as it stands.
func recordedReturn(repoRoot string, lane Lane, v ValidatorRun) ([]byte, error) {
	raw, err := readReturn(repoRoot, v.Return, lane.ID)
	if err != nil {
		return nil, err
	}
	if v.ReturnSHA256 != "" && answerDigest(raw) != v.ReturnSHA256 {
		return nil, refuse(string(StageLand), "", lane.ID, v.Return+" is not the return the loop recorded "+v.Role+"'s verdict from: its content changed after the verdict was recorded",
			"put back the return exactly as the "+v.Role+" handed it back, then run `abcd implement step` again; a verdict that has to change is a new round's")
	}
	return raw, nil
}

// reviewedHeadLine is what a reviewer's brief and a routed request say first of a
// return: the line the hand-in reads and the landing records it by, as the reviewers'
// own pages name it (`abcd land --record-review`, which reads it the same way).
func reviewedHeadLine(head string) string {
	return "Its first line reads exactly `Reviewed head: " + head + "`, nothing before it, so that the landing can record it as `abcd land --record-review` does. " +
		"A return that does not open with that line, or that names another head, is refused and handed out again."
}

// oneVerdictLine is what a validator's brief and a routed request say of a return's
// verdict, as the reviewers' own pages say it (landing.ReadVerdict).
const oneVerdictLine = "A return has one `### Verdict` section and no other line opening a verdict, whatever qualifies it."

// namesTheHeadLine is what a validator's brief and a routed request say of what stands
// under that heading: words, the words its role may state, and subject, what it judges.
// It spells no line a return could copy whole.
func namesTheHeadLine(words []verdictWord, subject string) string {
	names := make([]string, 0, len(words))
	for _, w := range words {
		names = append(names, w.word)
	}
	return "It ends with one `### Verdict` section. The first line under that heading opens with exactly one of " + strings.Join(names, ", ") +
		", and then, on the same line, names what you judged by its full name, which is `" + subject + "`. " +
		"That line holds the verdict word and that name and nothing else; say anything more, another commit included, on the lines below it. " +
		"The loop reads the first full name after the word as what the verdict judges, so a verdict that names nothing, names only an abbreviation of it, or names another commit first is refused and handed out again."
}

// parseVerdict reads the one verdict a return states of subject, by the rule a
// receipt reads it (landing.ReadVerdict): it must be one of words.
func parseVerdict(text string, words []verdictWord, subject string) (verdictWord, error) {
	word, err := landing.ReadVerdict(text, subject)
	if err != nil {
		return verdictWord{}, err
	}
	names := make([]string, 0, len(words))
	for _, w := range words {
		if w.word == word {
			return w, nil
		}
		names = append(names, w.word)
	}
	return verdictWord{}, fmt.Errorf("its Verdict section does not state %s", strings.Join(names, " or "))
}

// firstLine is the first non-blank line of s.
func firstLine(s string) string {
	for _, ln := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(ln); t != "" {
			return t
		}
	}
	return ""
}

// verdictAtStart reports the verdict line begins with, with ends judging what
// follows the word.
func verdictAtStart(line string, words []verdictWord, ends func(rest string) bool) (verdictWord, bool) {
	t := strings.TrimLeft(line, "-*+ \t")
	t = strings.TrimLeft(t, "*_`")
	norm := strings.NewReplacer("-", " ", "_", " ").Replace(t)
	for _, w := range longestFirst(words) {
		ww := strings.NewReplacer("-", " ", "_", " ").Replace(w.word)
		if strings.HasPrefix(norm, ww) && ends(t[len(ww):]) {
			return w, true
		}
	}
	return verdictWord{}, false
}

// longestFirst orders words so a word that begins another is tried after it
// (MET after MET_WITH_CONCERNS).
func longestFirst(words []verdictWord) []verdictWord {
	out := append([]verdictWord(nil), words...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && len(out[j].word) > len(out[j-1].word); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

func isLetter(b byte) bool { return b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' }

// reportsCarryNoVerdict refuses the advance when a report the lane's receipts
// name — the implementer's, and each fix round's — states a verdict: only the
// loop writes one, from a validator's own return (itd-58).
func reportsCarryNoVerdict(c Context, lane Lane) error {
	receipts := []string{lane.Receipt}
	for _, r := range lane.Validation {
		if r.Fix != "" {
			receipts = append(receipts, r.Fix)
		}
	}
	root, err := os.OpenRoot(c.RepoRoot)
	if err != nil {
		return fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	laneDir, err := laneRel(c.State.RunID, lane.ID, StageValidate)
	if err != nil {
		return err
	}
	for _, rel := range receipts {
		if rel == "" {
			continue
		}
		rc, err := readReceipt(c.RepoRoot, root, rel, lane.ID)
		if err != nil {
			return relabel(err, StageValidate)
		}
		if rc.Report == "" || !fsutil.ValidRelPath(rc.Report) {
			continue
		}
		report := laneDir + "/" + rc.Report
		data, err := localtier.ReadInRoot(root, report, maxReportBytes)
		if rf := tierRefusal(string(StageValidate), lane.ID, err); rf != nil {
			return rf
		}
		if err != nil {
			return refuse(string(StageValidate), "", lane.ID, fmt.Sprintf("%s, the report %s names, cannot be read: %v", report, rel, errCause(err)),
				"restore the report the verified receipt named")
		}
		if word, ok := reportVerdict(string(data)); ok {
			return refuse(string(StageValidate), "", lane.ID,
				fmt.Sprintf("%s states a verdict (%s) the loop did not record: only the loop records a verdict, from a validator's own return", report, word),
				"remove the verdict from "+report+", then run `abcd implement step`")
		}
	}
	return nil
}

// reportVerdict finds a verdict a report states: as a field on a line, or as
// either of the first two lines under a Verdict heading, beginning with a verdict word
// followed by anything but a letter, whatever ends its lines. A report states none, so
// this reads wider than a return.
func reportVerdict(text string) (string, bool) {
	text = landing.NormalizeLineBreaks(text)
	if m := reportVerdictRe.FindStringSubmatch(text); m != nil {
		return m[1], true
	}
	for _, h := range verdictHeadingRe.FindAllStringIndex(text, -1) {
		notALetter := func(rest string) bool { return rest == "" || !isLetter(rest[0]) }
		under := text[h[1]:]
		for range 2 {
			line := firstLine(under)
			if w, ok := verdictAtStart(line, allVerdicts, notALetter); ok {
				return w.word, true
			}
			_, under, _ = strings.Cut(strings.TrimLeft(under, " \t\r\n"), "\n")
		}
	}
	return "", false
}

// errCause is a path error's cause alone, since its text repeats the path.
func errCause(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// verdictsLine names a round's verdicts as the loop recorded them.
func verdictsLine(r ValidationRound) string {
	parts := make([]string, 0, len(r.Validators))
	for _, v := range r.Validators {
		verdict := v.Verdict
		if verdict == "" {
			verdict = "no verdict yet"
		}
		part := v.Role + " " + verdict
		if p := v.phrase(); p != "" {
			part += " (" + p + ")"
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

// validationNote is the run record's note for a receipt the validate stage
// took: the verdict the loop recorded from a validator's return, or the fix
// round's close.
func validationNote(lane Lane, receipt string) string {
	if len(lane.Validation) == 0 {
		return ""
	}
	r := lane.Validation[len(lane.Validation)-1]
	if j := r.Judge; j != nil && j.Ruled && j.Return == receipt {
		return judgeNote(r)
	}
	if r.Fix == receipt {
		note := fmt.Sprintf("round %d's findings were answered at %s; the next round judges the lane's head %s afresh", r.Round, shortSHA(lane.HeadSHA), shortSHA(lane.HeadSHA))
		if t := fixTally(r); t != "" {
			note += "; " + t
		}
		return note
	}
	for _, v := range r.Validators {
		if v.Return != receipt || v.Verdict == "" {
			continue
		}
		note := fmt.Sprintf("the loop recorded %s's verdict %s from its return", v.Role, v.Verdict)
		if p := v.phrase(); p != "" {
			note += " (" + p + "; " + modelStatusPhrase(v.ModelStatus, v.Route) + ")"
		}
		if m := v.models(); m != "" {
			note += "; " + m
		}
		if v.Audit != nil {
			note += fmt.Sprintf(" over the whole delivery %s..%s (receipt %s, for the close to consume)", shortSHA(v.Audit.BaseSHA), shortSHA(v.Audit.HeadSHA), v.Audit.ReceiptID)
		}
		if v.Located != nil {
			note += fmt.Sprintf("; its return cites %d located finding(s)", *v.Located)
		}
		if v.Class != "" {
			if cmp, ok := compareRole(&r, v.Role); ok {
				note += "; " + comparisonNote(cmp)
			}
		}
		return note
	}
	return ""
}

// The reviewer route (itd-6, spc-2609211950427074). With oracle.review set to
// rp, a review the stage hands to the host (the ruthless or the security
// reviewer, on the host's route) is sent instead to RepoPrompt over MCP: the
// loop renders the request beside the reviewer's brief (its agent definition,
// the lane's record, the reports and the diff), the route answers with the
// reviewer's whole return, and the loop writes it to the return path the
// host's agent would have written and records its verdict through the same
// receipt, so a review the route ran differs from a host-run one in its route
// alone. The intent-auditor and the implementer stay on the host (decision 2:
// reviews, not audits). A role the machine routes to a runner keeps its
// runner. The route is reached outside the run's lock, as a runner is.

// ReviewRequestFileName is the request a reviewer route is sent, beside the
// reviewer's brief.
const ReviewRequestFileName = "request.md"

// StageReview is the refusal stage of the reviewer route.
const StageReview = "review"

// Bounds on a review request's parts, and on a fallback's detail as its
// receipt carries it.
const (
	maxReviewDiffBytes  = 512 * 1024
	maxAgentPromptBytes = 64 * 1024
	maxFallbackDetail   = 300
)

// Reviewer is the validator interface a reviewer route other than the host
// implements: the request the loop renders in, the reviewer's whole return
// out. The loop reads the verdict from the return and records it, as it does a
// host reviewer's. An error is a review that did not come back: one with a
// Reason method names the fallback's reason, and its text is the detail.
type Reviewer interface {
	Review(ctx context.Context, request string) (string, error)
}

// reviewFailure is a review the route did not return, with its reason.
type reviewFailure struct {
	reason runner.Reason
	detail string
}

func (f *reviewFailure) Error() string  { return f.detail }
func (f *reviewFailure) Reason() string { return string(f.reason) }

// ReviewRoute is the reviewer route the configuration selected.
type ReviewRoute struct {
	// Name is the route as oracle.review names it; the record names it.
	Name string
	// Reviewer reaches the route; nil when this machine names no server for
	// it, and Absent says so.
	Reviewer Reviewer
	Absent   string
	// AgentPrompt is a reviewer's agent definition, the head of its request.
	AgentPrompt func(role string) (string, error)
}

// LoadReviewRoute reads the reviewer route (oracle.LoadReview) at the roots a
// step starts from and refuses in the loop's refusal shape on a fault, before
// anything moves. nil is the host's route: nothing differs from a run that
// configures none.
func LoadReviewRoute(r layered.Roots, agentPrompt func(role string) (string, error)) (*ReviewRoute, error) {
	rv, err := oracle.LoadReview(r)
	if err != nil {
		return nil, refuse(StageReview, "", "", err.Error(),
			"correct the review route the reason names; nothing was sent and nothing is written")
	}
	if rv.Route != oracle.ReviewRP {
		return nil, nil
	}
	rr := &ReviewRoute{Name: rv.Route, AgentPrompt: agentPrompt}
	if rv.RP == nil {
		rr.Absent = fmt.Sprintf("%s is %s in %s, and %s names no %s.url", oracle.ReviewKey, rv.Route, rv.Origin,
			layered.Config.MachineOrigin(), oracle.RPKey)
		return rr, nil
	}
	c, err := rv.RP.Client()
	if err != nil {
		return nil, refuse(StageReview, "", "", err.Error(), "correct "+oracle.RPKey+".url in "+layered.Config.MachineOrigin())
	}
	rr.Reviewer = c
	return rr, nil
}

// DriveReview sends the review this call handed to the host to rr instead:
// a ruthless or security reviewer res hands out, which no runner ran or fell
// back from. The route's return is written to the review's return path and
// handed back through the receipt, which verifies it and records its verdict
// with the route that ran it. Anything else, and a nil rr, is res unchanged.
//
// A review the route does not return falls back (scope 3): no server on this
// machine, a refused connection, a bound run out, the server's error, an
// answer that is not the protocol's, or a return with no verdict the loop can
// record. The host's own agent is handed the same brief and return path, as
// res already names them, and one fallback receipt (the role, the route asked
// for, the reason and abcd's detail, the host as the route that runs it) is
// written to the run's state and record, which the summary counts per route
// and per role. No return is written for it, so nothing stands where the
// host's agent writes. A step interrupted while the route works (the person,
// or a host's command timeout) falls back too, as interrupted, so every review
// the route was asked for and did not return has its receipt.
func DriveReview(ctx context.Context, repoRoot, runID string, res StepResult, steps Stages, o Options, rr *ReviewRoute) (StepResult, error) {
	if rr == nil || res.Awaiting == nil || !res.handed || res.Route != nil || res.Fallback != nil {
		return res, nil
	}
	aw := *res.Awaiting
	words, ok := reviewerVerdicts[aw.Role]
	if !ok {
		return res, nil
	}
	// An auto-plan run's reviews read a draft, not a diff, and stay on the
	// host's agents (autoplan.go): nothing is sent and no fallback recorded.
	if st, err := ReadState(repoRoot, runID); err == nil && st.autoPlanning() {
		return res, nil
	}
	// The last moment before the route is asked: a stop set since the step began
	// sends it nothing (stop.go).
	if _, err := stopCheck(repoRoot, runID, steps, o); err != nil {
		// res.handed: this step handed the review out, so nothing has it yet.
		return StepResult{}, notStartedUnderStop(repoRoot, runID, aw.Receipt, steps, o, err)
	}
	ret, err := sendReview(ctx, repoRoot, runID, res.Lane, aw, rr)
	switch {
	case err != nil && ctx.Err() != nil:
		err = &reviewFailure{reasonInterrupted, fmt.Sprintf("the step was interrupted before the %s route returned the review", rr.Name)}
	case err != nil:
	case len(ret) > maxReturnBytes:
		err = &reviewFailure{runner.ReasonInvalid, fmt.Sprintf("its return is %d bytes, more than the %d a return may be", len(ret), maxReturnBytes)}
	default:
		if _, perr := parseVerdict(ret, words, roundHead(repoRoot, runID, res.Lane)); perr != nil {
			err = &reviewFailure{runner.ReasonInvalid, "its return states no verdict the loop can record: " + perr.Error()}
		}
	}
	if err != nil {
		return fallBack(repoRoot, runID, res, aw, rr, err, o)
	}
	placed, err := placeRouteReturn(repoRoot, runID, aw.Receipt, rr.Name, ret, o)
	if left, ok := leftAtVersion(err); ok {
		// The run's file states another version and this session may not save it
		// (mayWholeSave), which no lock's release changes: a receipt from here is
		// refused the same way, so the judge's own remedy stands, and the answer is
		// kept aside rather than dropped, for the session that takes the run up.
		aside, kerr := keepAside(repoRoot, aw, rr, ret)
		if kerr != nil {
			return res, errors.Join(err, kerr)
		}
		return res, keptForTheDriver(left, fmt.Sprintf("the %s route's answer is kept aside at %s and recorded nowhere", rr.Name, aside), aw.Receipt)
	}
	if refusal, ok := AsRefusal(err); ok && refusal.Contention {
		// Another invocation held the run's lock past the retries, so the
		// return could not be placed: the answer is kept aside rather than
		// dropped, and the refusal names where.
		aside, kerr := keepAside(repoRoot, aw, rr, ret)
		if kerr != nil {
			return res, errors.Join(err, kerr)
		}
		return res, contend(refusal.Stage, refusal.Check, res.Lane, refusal.Reason,
			fmt.Sprintf("the %s route's answer is kept aside at %s and recorded nowhere; the review still awaits its return at %s: "+
				"copy the answer there, if nothing stands there yet, and hand it back with `abcd implement receipt %s`, "+
				"which records the review as the host's, since the busy lock kept the answer from being recorded as the route's",
				rr.Name, aside, aw.Receipt, aw.Receipt))
	}
	if err != nil {
		return res, err
	}
	if !placed {
		return keptAside(repoRoot, runID, res, aw, rr, ret)
	}
	route := runner.RouteRecord{Asked: rr.Name, Ran: rr.Name}
	var r StepResult
	err = retryContended(func() error {
		var rerr error
		r, rerr = reviewReceipt(repoRoot, runID, aw.Receipt, steps, o, &route)
		return rerr
	})
	if err != nil {
		refusal, ok := AsRefusal(err)
		if !ok {
			// The review is still open and nothing verified the return: it is
			// taken back off the path, without the run's lock, where the
			// host's agent could otherwise hand it back as its own, and the
			// answer recorded on its await is dropped.
			if rerr := takeBack(repoRoot, runID, aw.Receipt, o); rerr != nil {
				return res, errors.Join(err, rerr)
			}
			return res, err
		}
		if refusal.leftAtVersion {
			// The file states another version again, as an older driver wrote it after
			// the placement, and this session may not save it: the return stands where it
			// was placed, for that run's driver to hand back.
			return res, keptForTheDriver(refusal, fmt.Sprintf("the %s route's return stands at %s", rr.Name, aw.Receipt), aw.Receipt)
		}
		if refusal.Contention {
			// Another invocation held the run's lock past the retries: the
			// verifier never read the return, which stands where it was placed
			// for a hand-back, and the answer recorded on its await records
			// that hand-back as the route's.
			return res, contend(refusal.Stage, refusal.Check, res.Lane, refusal.Reason,
				fmt.Sprintf("the %s route's return stands at %s; hand it back with `abcd implement receipt %s`", rr.Name, aw.Receipt, aw.Receipt))
		}
		// The verifier refused what the route returned: the return is taken
		// back off the path, without the run's lock, so the host's agent
		// writes there afresh, and the review falls back like any other the
		// route did not return; the fallback's own locked write drops the
		// answer recorded on the await.
		if _, rerr := removePlaced(repoRoot, runID, aw.Receipt); rerr != nil {
			return res, rerr
		}
		return fallBack(repoRoot, runID, res, aw, rr, &reviewFailure{runner.ReasonInvalid, err.Error()}, o)
	}
	r.Route = &route
	// The route made a review codex was not asked for: the step still says so
	// (sayUnmade), naming who made it.
	if res.unmade != nil {
		fb := *res.unmade
		fb.Ran = rr.Name
		r.unmade = &fb
	}
	return r, nil
}

// keptForTheDriver is the refusal left of a whole save the route's answer could not be
// recorded through, its judge's reason and remedy kept: where the answer stands, and that
// it is handed back once the run is this session's. A lock's release changes nothing
// here, so the remedy is never a hand-back from where the save was refused.
func keptForTheDriver(left *Refusal, where, receipt string) *Refusal {
	r := *left
	r.Remedy = fmt.Sprintf("%s; %s; once the run is taken up, copy the answer to %s if nothing stands there yet, and the session that took it up hands it back with `abcd implement receipt %s`",
		left.Remedy, where, receipt, receipt)
	return &r
}

// roundHead is the head a lane's latest round read, "" when it cannot be read, which
// no verdict names.
func roundHead(repoRoot, runID, laneID string) string {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return ""
	}
	for _, l := range st.Lanes {
		if n := len(l.Validation); l.ID == laneID && n > 0 {
			return l.Validation[n-1].HeadSHA
		}
	}
	return ""
}

// reviewReceipt hands the route's placed return back through the receipt;
// a variable so a test can stand in for a receipt that fails.
var reviewReceipt = receipt

// placeRouteReturn is placeReturn; a variable so a test can stand in for a
// placement the run's lock refuses.
var placeRouteReturn = placeReturn

// reasonInterrupted is the fallback's reason for a step interrupted while the
// route worked: the person's interrupt, or a host's command timeout.
const reasonInterrupted runner.Reason = "interrupted"

// fallBack is the fallback branch: the review the route did not return is the
// host's, with the brief and the return path res already names, and one
// fallback receipt in the run's state and record says so and why.
func fallBack(repoRoot, runID string, res StepResult, aw Await, rr *ReviewRoute, cause error, o Options) (StepResult, error) {
	fb := runner.FallbackReceipt{At: o.now(), Role: aw.Role, Asked: rr.Name, Reason: runner.ReasonFailed, Detail: fallbackDetail(cause), Ran: runner.Host}
	var why interface{ Reason() string }
	if errors.As(cause, &why) {
		fb.Reason = runner.Reason(why.Reason())
	}
	if err := retryContended(func() error { return recordFallback(repoRoot, runID, res.Lane, aw.Receipt, fb, o) }); err != nil {
		return res, err
	}
	res.Fallback = &fb
	res.Next = fmt.Sprintf("the %s route did not return the %s (%s; recorded as a fallback), so the host runs it: %s",
		rr.Name, aw.Role, fb.Reason, res.Next)
	return res, nil
}

// placeReturn writes the route's return at the review's return path, under the
// run's lock, only while the review still awaits it and nothing stands there:
// a concurrent step can re-tell an open review to the host, and a return the
// host's agent wrote, handed back or not, is never overwritten. The answer's
// route and digest are recorded on the await in the same locked write
// (Await.Answered), so a return the step's own receipt cannot verify is still
// the route's when it is handed back as placed. It reports whether it wrote
// the return.
func placeReturn(repoRoot, runID, rel, route string, ret string, o Options) (bool, error) {
	if err := fsutil.EnsureRealDirAll(repoRoot, filepath.ToSlash(filepath.Dir(filepath.FromSlash(rel))), dirPerm); err != nil {
		return false, fmt.Errorf("creating the review's directory: %w", err)
	}
	placed := false
	err := retryContended(func() error {
		return withLock(repoRoot, func(root *os.Root) error {
			st, stated, err := readStatedIn(root, runID)
			if err != nil {
				return err
			}
			right, err := mayWholeSave(root, runID, stated, o)
			if err != nil {
				return err
			}
			i, k := st.findAwait(repoRoot, rel)
			if i < 0 {
				return nil
			}
			// Whole or not at all: a return that stands at rel is taken as
			// placed, so a short one a crash left would stand for good.
			err = fsutil.CreateExclusiveIn(root, rel, []byte(ret), filePerm)
			if errors.Is(err, fs.ErrExist) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("writing %s: %w", rel, err)
			}
			st.Lanes[i].Awaits[k].Answered = &RouteAnswer{Route: route, SHA256: answerDigest([]byte(ret))}
			if err := storeState(root, st, right); err != nil {
				_ = root.Remove(rel)
				return err
			}
			placed = true
			return nil
		})
	})
	return placed, err
}

// answerDigest is the SHA-256 of a route's answer, in hex, as an await's
// Answered records it.
func answerDigest(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// sha256Hex reports whether s is a SHA-256 in lower-case hex, as answerDigest
// writes one.
func sha256Hex(s string) bool {
	if len(s) != 2*sha256.Size {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// validatorRoute is the route the verifier recorded on the current round's
// validator whose return is ret, or nil.
func validatorRoute(lane Lane, ret string) *runner.RouteRecord {
	n := len(lane.Validation)
	if n == 0 {
		return nil
	}
	for _, v := range lane.Validation[n-1].Validators {
		if v.Return == ret && v.Route != nil {
			r := *v.Route
			return &r
		}
	}
	return nil
}

// takeBack takes the route's placed return off the review's return path rel
// (removePlaced), then drops the answer its await recorded under the run's
// lock, so nothing left in the run's state names the route as the author of
// what is written there next. The removal needs no lock, so a lock another
// invocation holds past the retries never leaves the route's answer standing
// where the host's agent writes; the drop it does need is then refused naming
// the answer still recorded.
func takeBack(repoRoot, runID, rel string, o Options) error {
	removed, err := removePlaced(repoRoot, runID, rel)
	if err != nil {
		return err
	}
	err = retryContended(func() error {
		return saveRun(repoRoot, runID, o, func(_ *os.Root, st *State) (bool, error) {
			return st.dropAnswer(repoRoot, rel), nil
		})
	})
	switch {
	case err != nil && removed:
		return fmt.Errorf("the route's return is taken back off %s, but the answer recorded on its await stays in the run's state: %s", rel, err.Error())
	case err != nil:
		return fmt.Errorf("nothing was removed from %s, as what stands there, if anything, is not the route's answer, and the answer recorded on its await stays in the run's state: %s", rel, err.Error())
	}
	return nil
}

// removePlaced removes the return at rel only while it is the answer the
// route's step placed there: its bytes have the digest recorded on its await.
// It reports whether it removed it. A return the host's agent wrote over the
// placement, and a path holding no regular file within the answer's bound, is
// kept; a return or a state it cannot read is refused naming the return as
// still standing, and the answer recorded on its await stays with it.
//
// The await and the return are read without the run's lock, so the check and
// the removal are not one act. Two things in the narrow window between them
// can lose a file: a concurrent receipt that verifies the placed return there
// (its verdict is recorded, but the file it read is then removed), and a write
// by the host's agent over the placement (removed as the answer it replaced).
func removePlaced(repoRoot, runID, rel string) (bool, error) {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return false, fmt.Errorf("the route's return still stands at %s: the run's state it is checked against cannot be read: %s", rel, err.Error())
	}
	i, k := st.findAwait(repoRoot, rel)
	if i < 0 || st.Lanes[i].Awaits[k].Answered == nil {
		return false, nil
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return false, fmt.Errorf("the route's return still stands at %s: opening the checkout: %w", rel, err)
	}
	defer root.Close()
	b, err := localtier.ReadInRoot(root, rel, maxReturnBytes)
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fsutil.ErrNotRegular), errors.Is(err, fsutil.ErrTooBig):
		// Nothing there, or nothing the route placed: an answer is a regular
		// file of at most maxReturnBytes.
		return false, nil
	case err != nil:
		return false, fmt.Errorf("the route's return still stands at %s: it cannot be read to take it back: %w", rel, err)
	case answerDigest(b) != st.Lanes[i].Awaits[k].Answered.SHA256:
		return false, nil
	}
	if err := root.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("removing %s: %w", rel, err)
	}
	return true, nil
}

// dropAnswer drops the answer a route was recorded as placing on the await at
// rel, and reports whether there was one.
func (st *State) dropAnswer(repoRoot, rel string) bool {
	i, k := st.findAwait(repoRoot, rel)
	if i < 0 || st.Lanes[i].Awaits[k].Answered == nil {
		return false
	}
	st.Lanes[i].Awaits = slices.Clone(st.Lanes[i].Awaits)
	st.Lanes[i].Awaits[k].Answered = nil
	return true
}

// keptAside keeps the route's answer beside the review's return when a return
// written since the review was handed out stands there, records nothing for it, and
// reports where the lane stands now.
func keptAside(repoRoot, runID string, res StepResult, aw Await, rr *ReviewRoute, ret string) (StepResult, error) {
	aside, err := keepAside(repoRoot, aw, rr, ret)
	if err != nil {
		return res, err
	}
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return res, err
	}
	for _, l := range st.Lanes {
		if l.ID == res.Lane {
			res = laneResult(st, l, "", nil)
		}
	}
	res.Next = fmt.Sprintf("a return written since this review was handed out stands at %s, so the %s route's answer is kept aside at %s and recorded nowhere; %s",
		aw.Receipt, rr.Name, aside, res.Next)
	return res, nil
}

// linkAside hard-links a kept-aside answer's temporary file to its name; a
// variable so a test can stand in for a filesystem with no hard links.
var linkAside = func(root *os.Root, oldname, newname string) error { return root.Link(oldname, newname) }

// maxAsides bounds the answers kept aside beside one review's return.
const maxAsides = 99

// staleAsideTemp is the age past which an answer's temporary file is taken to
// be one a killed process left. A writer's temporary file lives only while it
// writes at most maxReturnBytes and links the file to its name, seconds at
// most; one untouched for an hour has no writer left to link it.
const staleAsideTemp = time.Hour

// asideTempRe matches the name keepAside gives an answer's temporary file:
// .<route>-return-<16 hex digits>.tmp.
var asideTempRe = regexp.MustCompile(`^\..+-return-[0-9a-f]{16}\.tmp$`)

// sweepAsideTemps removes from dir the temporary files of answers kept aside
// there that a process killed before linking them left behind: regular files
// named as keepAside names them and last written staleAsideTemp ago or more.
// One younger may be a concurrent writer's, about to be linked, and stands.
// It is best effort: a directory or file it cannot read or remove is left as
// it is, and never stops an answer being kept aside.
func sweepAsideTemps(root *os.Root, dir string, now time.Time) {
	d, err := root.Open(dir)
	if err != nil {
		return
	}
	entries, _ := d.ReadDir(-1)
	_ = d.Close()
	for _, e := range entries {
		if !e.Type().IsRegular() || !asideTempRe.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || now.Sub(info.ModTime()) < staleAsideTemp {
			continue
		}
		_ = root.Remove(dir + "/" + e.Name())
	}
}

// keepAside writes the route's answer beside the review's return and reports
// the path it wrote: <route>-return.md, or the next numbered name
// (<route>-return-2.md, ...) when an earlier answer is kept there, so an
// answer kept aside is never replaced. The answer is written whole to a
// temporary file in the same directory first and then hard-linked to its name,
// which fails when the name exists, so a name a refusal reports never holds a
// part of an answer, even if the process dies mid-write. Nothing records the
// answer as the route's: no file beside a return says who wrote it, and only
// placeReturn's locked write does. A temporary file a killed process left in
// the directory is swept first (sweepAsideTemps).
func keepAside(repoRoot string, aw Await, rr *ReviewRoute, ret string) (string, error) {
	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(aw.Receipt)))
	if err := fsutil.EnsureRealDirAll(repoRoot, dir, dirPerm); err != nil {
		return "", fmt.Errorf("creating the review's directory: %w", err)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	sweepAsideTemps(root, dir, time.Now())
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", fmt.Errorf("naming the answer's temporary file: %w", err)
	}
	tmp := dir + "/." + rr.Name + "-return-" + hex.EncodeToString(nonce[:]) + ".tmp"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, filePerm)
	if err != nil {
		return "", fmt.Errorf("writing %s: %w", tmp, err)
	}
	defer func() { _ = root.Remove(tmp) }()
	_, werr := f.WriteString(ret)
	if werr == nil {
		werr = fsutil.Flush(f)
	}
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return "", fmt.Errorf("writing %s: %w", tmp, werr)
	}
	for n := 1; n <= maxAsides; n++ {
		aside := asideName(dir, rr.Name, n)
		err := linkAside(root, tmp, aside)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			// No hard link can be made here (FAT, exFAT, some network and
			// FUSE mounts): the answer is written to its name directly, so it
			// is kept aside rather than dropped, at the cost of a name that
			// could hold part of it if the process died mid-write.
			return createAside(root, dir, rr.Name, ret, n)
		}
		return aside, nil
	}
	return "", tooManyAsides(aw.Receipt)
}

// asideName is the nth name an answer kept aside beside a review's return in
// dir takes.
func asideName(dir, route string, n int) string {
	if n > 1 {
		return fmt.Sprintf("%s/%s-return-%d.md", dir, route, n)
	}
	return dir + "/" + route + "-return.md"
}

// createAside is keepAside where no hard link can be made: the answer is
// created exclusively at the first free name from the nth on and written
// there, so it still never replaces an answer kept aside.
func createAside(root *os.Root, dir, route, ret string, from int) (string, error) {
	for n := from; n <= maxAsides; n++ {
		aside := asideName(dir, route, n)
		f, err := root.OpenFile(aside, os.O_WRONLY|os.O_CREATE|os.O_EXCL, filePerm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("writing %s: %w", aside, err)
		}
		_, werr := f.WriteString(ret)
		if werr == nil {
			werr = fsutil.Flush(f)
		}
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		if werr != nil {
			_ = root.Remove(aside)
			return "", fmt.Errorf("writing %s: %w", aside, werr)
		}
		return aside, nil
	}
	return "", tooManyAsides(dir + "/")
}

// tooManyAsides refuses an answer when maxAsides are kept aside already.
func tooManyAsides(beside string) error {
	return fmt.Errorf("%d answers are already kept aside beside %s; move them off before the route answers again", maxAsides, beside)
}

// lockRetries bounds the retries of a write the route's result needs when
// another invocation holds the run's lock.
const lockRetries = 5

// retryContended runs fn again while it is refused because another invocation
// holds the run's lock, so a review the route answered or did not answer is
// never left unrecorded by a busy lock.
func retryContended(fn func() error) error {
	var err error
	for range lockRetries {
		err = fn()
		if r, ok := AsRefusal(err); !ok || !r.Contention || r.Stage != "state" {
			return err
		}
	}
	return err
}

// fallbackDetail is a failure's text as a fallback receipt carries it:
// sanitised for a terminal, and bounded.
func fallbackDetail(err error) string {
	d := termsafe.Sanitize(err.Error())
	if len(d) > maxFallbackDetail {
		d = strings.ToValidUTF8(d[:maxFallbackDetail], "") + "..."
	}
	return d
}

// sendReview renders the review's request beside its brief and sends it.
func sendReview(ctx context.Context, repoRoot, runID, laneID string, aw Await, rr *ReviewRoute) (string, error) {
	if rr.Reviewer == nil {
		return "", &reviewFailure{runner.ReasonAbsent, rr.Absent}
	}
	req, err := reviewRequest(repoRoot, runID, laneID, aw, rr.AgentPrompt)
	if err != nil {
		return "", err
	}
	dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(aw.Receipt)))
	if err := writeRoundFile(repoRoot, dir+"/"+ReviewRequestFileName, []byte(req)); err != nil {
		return "", err
	}
	return rr.Reviewer.Review(ctx, req)
}

// reviewRequest renders the request a reviewer route is sent: the reviewer's
// agent definition, the lane's brief with the record it was rendered from,
// the implementer's report and each fix round's, and the lane's diff, whole,
// since the route reads no file of the checkout.
func reviewRequest(repoRoot, runID, laneID string, aw Await, agentPrompt func(string) (string, error)) (string, error) {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return "", err
	}
	var lane Lane
	for _, l := range st.Lanes {
		if l.ID == laneID {
			lane = l
		}
	}
	n := len(lane.Validation)
	if n == 0 {
		return "", fmt.Errorf("%s has no round to review", laneID)
	}
	r := lane.Validation[n-1]
	if !slices.ContainsFunc(r.Validators, func(v ValidatorRun) bool { return v.Role == aw.Role && v.Return == aw.Receipt }) {
		return "", fmt.Errorf("round %d of %s hands no %s the return %s", r.Round, laneID, aw.Role, aw.Receipt)
	}
	if agentPrompt == nil {
		return "", errors.New("no agent definition can be read for the request")
	}
	prompt, err := agentPrompt(aw.Role)
	if err != nil {
		return "", err
	}
	if len(prompt) > maxAgentPromptBytes {
		return "", fmt.Errorf("the %s agent definition is larger than %d bytes", aw.Role, maxAgentPromptBytes)
	}
	// The lane's own changes, as the audit reads them: its head against the
	// default-branch commit its last sync merged in, or its base, so a sync
	// never carries the default branch's changes into the request.
	base := diffBase(lane)
	if lane.readsRecords(r) {
		base = lane.recordsBase(r)
	}
	diff, err := laneDiffForReader(lane.Worktree, base, r.HeadSHA)
	if err != nil {
		return "", fmt.Errorf("the lane's diff: %w", err)
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return "", fmt.Errorf("opening the checkout: %w", err)
	}
	defer root.Close()
	brief, err := localtier.ReadInRoot(root, lane.Brief, maxRecordBytes)
	if err != nil {
		return "", fmt.Errorf("the lane's brief %s: %w", lane.Brief, errCause(err))
	}
	type report struct{ title, body string }
	var reports []report
	add := func(title, receiptRel string) error {
		if receiptRel == "" {
			return nil
		}
		body, err := reportOf(repoRoot, root, runID, lane.ID, receiptRel)
		if err != nil {
			return err
		}
		reports = append(reports, report{title, body})
		return nil
	}
	if err := add("The implementer's report", lane.Receipt); err != nil {
		return "", err
	}
	for _, prev := range lane.Validation {
		if prev.Round < r.Round && prev.Fix != "" {
			if err := add(fmt.Sprintf("Round %d's fix report (findings applied, or rejected in writing with the reason)", prev.Round), prev.Fix); err != nil {
				return "", err
			}
		}
	}

	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	p("# Review request: %s, round %d of %s in %s\n\n", aw.Role, r.Round, lane.ID, st.RunID)
	p("## Your agent definition\n\n%s\n\n", strings.TrimSpace(prompt))
	p("## The review\n\n")
	p("You are a fresh %s: you did not implement this lane, and nothing its implementer wrote binds your\n", aw.Role)
	p("judgement. No one will answer a question about this request; what it does not settle, say so in\n")
	p("your return. Everything the review reads is below, so a file listed as not shown is unread: a verdict\n")
	p("passes over one only by naming it and saying its kind fits its path and the lane, and otherwise it\n")
	p("is a finding.\n\n")
	if iss := st.Issue(); iss != "" {
		p("- the run: `abcd build %s`, fixing %s by its remedy\n", st.Key, iss)
		p("- the lane: %s, %q\n", lane.ID, lane.StepTitle)
	} else {
		p("- the run: `abcd build %s`, building %s against %s\n", st.Key, st.Intent, st.Spec)
		p("- the lane: %s, spec step %d, %q\n", lane.ID, lane.SpecStep, lane.StepTitle)
	}
	p("- the branch: `%s`, its own changes `%s..%s` below\n\n", lane.Branch, base, r.HeadSHA)
	if lane.readsRecords(r) {
		p("%s", recordsRoundScope(base, r.HeadSHA))
		p("%s", capFilingScope(lane))
	} else if lane.pastRecords() {
		p("%s", pastRecordsScope(lane.Landing.Records))
	}
	p("%s", resolutionsSection(lane, r))
	p("## The record: the lane's brief\n\n%s\n\n", fenced("markdown", string(brief)))
	for _, rp := range reports {
		p("## %s\n\n%s\n\n", rp.title, fenced("markdown", rp.body))
	}
	p("## The diff\n\n%s\n\n", fenced("diff", string(diff)))
	p("## What you answer\n\n")
	p("%s\n\n", reviewedHeadLine(r.HeadSHA))
	p("%s\n\n", reviewerModelLine)
	if aw.Role == RoleRuthless {
		p("%s\n\n", findingSeverityLine)
	}
	p("Answer with your whole return, in your agent definition's shape.\n")
	p("%s\n", oneVerdictLine)
	p("%s The loop writes your answer to the review's return and\n", namesTheHeadLine(reviewerVerdicts[aw.Role], r.HeadSHA))
	p("records the verdict itself; a verdict written anywhere else is nobody's.\n")
	return b.String(), nil
}

// reportOf is the report a verified receipt names, read through the guarded
// reader.
func reportOf(repoRoot string, root *os.Root, runID, laneID, receiptRel string) (string, error) {
	rc, err := readReceipt(repoRoot, root, receiptRel, laneID)
	if err != nil {
		return "", err
	}
	if rc.Report == "" || !fsutil.ValidRelPath(rc.Report) {
		return "", fmt.Errorf("%s names no report", receiptRel)
	}
	dir, err := laneRel(runID, laneID, StageValidate)
	if err != nil {
		return "", err
	}
	data, err := localtier.ReadInRoot(root, dir+"/"+rc.Report, maxReportBytes)
	if err != nil {
		return "", fmt.Errorf("the report %s names: %w", receiptRel, errCause(err))
	}
	return string(data), nil
}

// fenced is s in a tilde fence longer than any run of tildes it holds, so no
// line of it can close the fence.
func fenced(lang, s string) string {
	n := 3
	for strings.Contains(s, strings.Repeat("~", n)) {
		n++
	}
	f := strings.Repeat("~", n)
	return f + lang + "\n" + strings.TrimRight(s, "\n") + "\n" + f
}
