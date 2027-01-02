package loop

// land.go is the landing (spec piece 9; criterion 6). After a lane's validators
// pass, the land stage takes the lane to the default branch one step per
// invocation, each recorded in the lane's `landing` as it completes, so a
// killed process resumes at the step that did not:
//
//  1. prepare: the lane's worktree holds no change beside the lane's own spec
//     record, which the records commit then carries, and its branch is at the head
//     the validators judged; the landing decides whether it closes the spec (the
//     lane that took the fidelity audit) and what it records.
//  2. records: in the lane's worktree, the lane's step marked landed on the
//     open spec (its `- landed:` line, naming the judged head), `spec close`
//     (intent.Reconcile) when the lane closes the spec, with the verdict of the audit the lane took
//     ingested into the parked receipt rather than asked for again, and
//     `capture resolve` for every capture the lane's receipts declared fixed,
//     each with the lane's commit that fixed it. The loop commits them on the
//     lane's branch with `Delivers:` (when the close ships the intent) and
//     `Resolves:` trailers, so RS001 and RS005 find the records in the change,
//     and an `Assisted-by:` naming the model the lane's receipts reported (the
//     records carry its prose), with the repository's hooks running.
//  3. push: refused unless the repository's preflight receipt names the lane's
//     head (the pre-push hook's gate, checked before any connection opens) and
//     the run's reservation is still this person's from this copy and no
//     release another session is cutting holds it (the push fence, the land
//     fence's check), then "merging <the lane's record>" announced on the
//     person's status branch (claim.AnnounceBeforePush, the code `abcd
//     announce` runs), the push refused when it cannot be, then a plain
//     `git push` of the lane's
//     branch from the checkout the run lives in, its hooks running: the loop
//     never skips a hook and never forces.
//  4. pull request: through the forge client the repository already uses
//     (`gh`), with a body built from the records and passed through the
//     outbound scrub; after creating it the loop re-reads the body the forge
//     holds and strips a session URL or a tool footer the harness appended.
//  5. arm: the merge gate `abcd land` asks (landing.DecideMerge, which
//     replaced ruling AM1): the facilitator mode at the default branch's
//     fetched tip, the author's permission, the approvals of the pushed head
//     and, in auto, a review receipt naming it, which the loop records itself
//     from a pair that read that head (recordOwnReview): in auto a records commit
//     goes to a round of its own (recordsRoundWanted) before the push. Where it allows, the merge is
//     armed by the ruleset mirror's queue method, or as auto-merge with no
//     queue; otherwise the pull request is left open, saying why, and each
//     later step asks again. A pull request the forge reports CONFLICTING
//     is refused instead of armed (conflict.go). Nothing is pushed to the lane
//     after this step.
//  6. merged: the lane's pushed head must be an ancestor of the default
//     branch as the remote holds it; until it is the step waits, and only then
//     is the lane's worktree removed and its branch deleted, and the lane done.
//     An open pull request the forge reports CONFLICTING never merges on its
//     own, so it is refused for a person rather than waited on. An armed one
//     a merge queue gates is watched in the queue while it waits (queue.go,
//     iss-2610090642376032): queued when it sits CLEAN outside it, and
//     refused for a person, naming the failed merge-group check, when it
//     left the queue and its arming with it.
//
// Every git and forge argument is derived from the state and the record: the
// branch from the run and lane ids, the pull request from the forge's own
// listing, the body and title from the records, through the scrub.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/assistedby"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/core/frontmatter"
	"github.com/intentdriven/abcd/internal/core/grounds"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/issuemention"
	"github.com/intentdriven/abcd/internal/core/issuerecord"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/landings"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/relink"
	"github.com/intentdriven/abcd/internal/core/reviewsheet"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/core/spotcheck"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Landing is the land stage's progress on one lane.
type Landing struct {
	// Closes is whether this lane's landing closes the spec (and ships the
	// intent): the lane that took the fidelity audit.
	Closes bool `json:"closes"`
	// MarkStep is the spec step whose `- landed:` line the records write on
	// the open spec (iss-2610110918418459): the lane's step, on an intent lane
	// of a spec that lists its steps; 0 when there is none to mark.
	MarkStep int `json:"mark_step,omitempty"`
	// Records is the loop's records commit on the lane's branch, and
	// RecordsDone is set once it is made, or once there was nothing to record.
	Records     string `json:"records,omitempty"`
	RecordsDone bool   `json:"records_done"`
	// SpecSettled says the first step took an uncommitted change to the lane's own
	// spec record, so the records commit has that to carry whatever else it holds.
	SpecSettled bool `json:"spec_settled,omitempty"`
	// PreflightReceipt is the preflight receipt that named the pushed head,
	// home-redacted, and Pushed the head the loop pushed.
	PreflightReceipt string `json:"preflight_receipt,omitempty"`
	Pushed           string `json:"pushed,omitempty"`
	// Body is the pull request's body as the loop composed it, relative to the
	// checkout root; PRURL is the pull request, and BodyChecked is set once the
	// body the forge holds was re-read and found clean.
	Body        string `json:"body,omitempty"`
	PRURL       string `json:"pr_url,omitempty"`
	BodyChecked bool   `json:"body_checked"`
	// Merge is the merge rule the ruleset gave, and Armed whether auto-merge
	// was armed by it. Nothing is pushed to the lane once Merge is set.
	Merge string `json:"merge,omitempty"`
	Armed bool   `json:"armed"`
	// Toggles counts how many times the watch toggled the arming at the pushed
	// head, which maxToggles bounds.
	Toggles int `json:"toggles,omitempty"`
	// Rearms counts how many times the watch armed the pull request again at
	// the pushed head after the merge queue removed it, which maxRearms bounds;
	// RearmedRemoval is the forge's time of the removal it last armed again
	// for, and ArmedAt the run's time of the loop's own last arming of the
	// pushed head (the landing's, a toggle's or a re-arm's). A removal is armed
	// again only when it is later than both (rearmDropped).
	Rearms         int        `json:"rearms,omitempty"`
	RearmedRemoval *time.Time `json:"rearmed_removal,omitempty"`
	ArmedAt        *time.Time `json:"armed_at,omitempty"`
	// Merged is the default branch's tip, as the remote held it, that carried
	// the pushed head when the landing cleaned the lane up.
	Merged string `json:"merged,omitempty"`
	// GateUnreadSince is when the merge gate first could not read what it asks at
	// the arming; set by the call that finds it, and cleared once it reads.
	GateUnreadSince *time.Time `json:"gate_unread_since,omitempty"`
	// CheckWaitSince is when the landing began waiting for its full check: the
	// preflight receipt naming the head it pushes (ruling DR6d-2). It is set
	// by the first call that finds no receipt, kept until the push, and
	// cleared by it.
	CheckWaitSince *time.Time `json:"check_wait_since,omitempty"`
	// PreflightFailed is a preflight noted failed at the landing head
	// (NotePreflightFailed), set until the landing's next step opens its fix
	// round (openPreflightFix) or finds the head moved past it.
	PreflightFailed *PreflightFailure `json:"preflight_failed,omitempty"`
	// AdoptedFrom is set when the landing is a pull request opened outside
	// the loop and adopted as the lane's (adopt.go): the pull request's head
	// branch, which may be another than the lane's. Pushed is then its head
	// as the forge reported it, and the loop never arms, syncs, holds or
	// pushes to it.
	AdoptedFrom string `json:"adopted_from,omitempty"`
	// QueueStuck is the merge-queue watch's mark of an entry it saw
	// UNMERGEABLE, and its count of tries to queue one again (queue.go).
	QueueStuck *QueueStuck `json:"queue_stuck,omitempty"`
}

// QueueStuck is the watch's mark of an UNMERGEABLE merge-queue entry. It
// counts for the pushed head it names and reads as none at another: pushing a
// new head resets it.
type QueueStuck struct {
	Head string `json:"head"`
	// Entry is the queue entry's node id and Since the run's time a step first
	// saw it UNMERGEABLE; both empty once it no longer is.
	Entry string     `json:"entry,omitempty"`
	Since *time.Time `json:"since,omitempty"`
	// Tries counts the kept tries to take the pull request out of the queue at
	// Head, which maxRequeues bounds: a step that ends in a refusal keeps none.
	Tries int `json:"tries,omitempty"`
}

// adopted reports whether the landing is a pull request adopted from outside
// the loop (AdoptedFrom).
func (ld *Landing) adopted() bool { return ld != nil && ld.AdoptedFrom != "" }

// prBranch is the head branch of lane's pull request: the adopted one's, or
// the lane's own.
func (l Lane) prBranch() string {
	if l.Landing.adopted() {
		return l.Landing.AdoptedFrom
	}
	return l.Branch
}

// The landing's fixed names.
const (
	// Remote is the remote a lane lands through: the one the default branch
	// is read from.
	Remote = "origin"
	// LandDirName is the lane's directory the landing writes into.
	LandDirName = "land"
	// PRBodyFileName is the pull request's body as the loop composed it, and
	// PRStrippedFileName the body re-read from the forge and stripped.
	PRBodyFileName     = "pr-body.md"
	PRStrippedFileName = "pr-body.stripped.md"
)

// landSubject is the records commit's subject.
func landSubject(st State, lane Lane) string {
	return "chore(record): land " + lane.ID + " of " + st.RunID
}

// recordsMessage is the records commit's message: its subject, one line saying
// what the landing did, and its trailers, one to a line. A run with members
// (itd-2611201450052326) says it is the landing of a bundle and names its
// lead and every member, resolved or handed back alone, in prose and never as
// a trailer (bundleProse); a run without members writes what it wrote before.
func recordsMessage(st State, lane Lane, done, trailers []string) string {
	what := fmt.Sprintf("%s (%s, step %d)", st.Intent, st.Spec, lane.SpecStep)
	if iss := st.Issue(); iss != "" {
		what = iss
	}
	if st.hasMembers() {
		what = "the bundle led by " + st.Key
	}
	return landSubject(st, lane) + "\n\n" +
		fmt.Sprintf("The implement loop's landing for %s: %s.\n\n", what, strings.Join(done, "; ")) +
		bundleProse(st) +
		strings.Join(trailers, "\n") + "\n"
}

// bundleProse is the records commit's paragraph on a run with members: that it
// is the landing of a bundle, its lead, its members, and each issue handed
// back alone, which it does not resolve. "" for a run without members.
func bundleProse(st State) string {
	if !st.hasMembers() {
		return ""
	}
	members := make([]string, len(st.Bundle))
	for i, m := range st.Bundle {
		members[i] = m.Issue
	}
	s := fmt.Sprintf("This is the landing of a bundle of %d issues of one kind in one place: its lead is %s, and its members are %s.",
		len(st.Bundle)+1, st.Key, andList(members))
	switch alone := aloneIDs(st); {
	case len(alone) == 1:
		s += " " + alone[0] + " was handed back alone and is not resolved here."
	case len(alone) > 1:
		s += " " + andList(alone) + " were handed back alone and are not resolved here."
	}
	return s + "\n\n"
}

// aloneIDs is each issue of a run with members handed back alone, the lead
// first, then each member in order.
func aloneIDs(st State) []string {
	var out []string
	if st.LeadHandBack != nil {
		out = append(out, st.Key)
	}
	for _, m := range st.Bundle {
		if m.HandBack != nil {
			out = append(out, m.Issue)
		}
	}
	return out
}

// resolutionTrailers are the records commit's and the pull request's lines
// after its delivery: a `Resolves:` for each resolution the lane carries, a
// `Refs:` for each issue of a run with members handed back alone
// (aloneRefs), and the admission's lines.
func resolutionTrailers(st State, lane Lane) []string {
	var out []string
	for _, r := range lane.Resolves {
		out = append(out, "Resolves: "+r.Issue)
	}
	var admitted []string
	if st.Admitted != nil {
		admitted = admittedTrailers(*st.Admitted, lane.Resolves)
	}
	return append(append(out, aloneRefs(st, admitted)...), admitted...)
}

// aloneRefs is a `Refs:` line for each issue of a run with members handed
// back alone, so every record id the landing's text names carries a trailer,
// leaving out one the admission's lines (admitted) already declare. A run
// without members has none.
func aloneRefs(st State, admitted []string) []string {
	var out []string
	for _, id := range aloneIDs(st) {
		if line := "Refs: " + id; !slices.Contains(admitted, line) {
			out = append(out, line)
		}
	}
	return out
}

// composedRecordsMessage is the whole message of a records commit under abcd's
// own label, which the run's state alone decides: the step's mark, or the
// admission alone when the landing moves no record.
func composedRecordsMessage(st State, lane Lane) string {
	var done []string
	if ld := lane.Landing; ld != nil {
		if ld.MarkStep > 0 {
			done = append(done, fmt.Sprintf("marked step %d landed at %s", ld.MarkStep, shortSHA(lane.HeadSHA)))
		}
		if recordsOnlyAdmission(*ld, lane) {
			done = append(done, recordsOnlyTheAdmission)
		}
	}
	var trailers []string
	if st.Admitted != nil {
		trailers = admittedTrailers(*st.Admitted, lane.Resolves)
	}
	trailers = append(aloneRefs(st, trailers), trailers...)
	return recordsMessage(st, lane, done, append(trailers, composedAssistedBy()))
}

// recordsOnlyTheAdmission is the records commit's prose when the landing moves no
// record: the commit is made to carry the admission alone.
const recordsOnlyTheAdmission = "records only the admission"

// recordsOnlyAdmission reports whether the landing moves no record: it marks no
// step, closes nothing, resolves no capture and carries no change to the spec.
func recordsOnlyAdmission(ld Landing, lane Lane) bool {
	return !ld.Closes && ld.MarkStep == 0 && len(lane.Resolves) == 0 && !ld.SpecSettled
}

// admittedTrailers are the records commit's and the pull request's lines for the
// admission: its `Admitted-by:` trailer, and, when it names an issue the
// resolutions do not, a `Refs:` line declaring it, since RS004 refuses a message
// naming an issue no `Resolves:` or `Refs:` line declares.
func admittedTrailers(a Admitted, resolves []Resolution) []string {
	out := []string{a.Trailer()}
	if strings.HasPrefix(a.Record, "iss-") && !slices.ContainsFunc(resolves, func(r Resolution) bool { return r.Issue == a.Record }) {
		out = append(out, "Refs: "+a.Record)
	}
	return out
}

// landStage is the land stage's body: it performs the landing's next step.
func landStage(c Context, lane *Lane) (Outcome, error) {
	if c.State.Trial {
		// A trial lands nothing (trial.go), whatever its lane holds.
		return Outcome{Note: trialLandNote}, nil
	}
	if !gitutil.IsFullSHA(lane.BaseSHA) || !gitutil.IsFullSHA(lane.HeadSHA) || lane.Worktree == "" || lane.Branch == "" {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "the lane records no branch, worktree, base and head to land",
			"the earlier stages record them; restore the run's state file")
	}
	if err := loopWorktree(c, *lane, string(StageLand)); err != nil {
		return Outcome{}, err
	}
	// The landing pushes the lane's branch and, once it has landed, deletes it;
	// a branch outside the loop's prefix, which only a hand-written state file
	// names, is refused here as the discards refuse it, so a state naming
	// `main` neither pushes nor deletes the default branch
	// (iss-2610090821552801).
	if !strings.HasPrefix(lane.Branch, BranchPrefix) {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "the lane's branch is not one the loop made, so it is not the loop's to push or delete",
			"restore the run's state file")
	}
	if lane.Landing == nil {
		// A sibling lane of the run that landed since this lane's base is
		// merged in first, and a fresh round judges the merge head.
		if out, synced, err := syncLane(c, lane); err != nil || synced {
			return out, err
		}
		return landPrepare(c, lane)
	}
	ld := *lane.Landing
	lane.Landing = &ld
	switch {
	case !ld.RecordsDone:
		return landRecords(c, lane)
	case ld.Pushed == "" && ld.PreflightFailed != nil:
		// A preflight noted failed at the landing head opens a fix round on
		// the lane before anything is pushed (preflightfix.go).
		return openPreflightFix(c, lane)
	case ld.Pushed == "" && lane.capRound() != nil:
		// A records commit that files what the fix-round cap left goes to a round
		// of its own in every facilitator mode, and is pushed only once that round
		// passed: a filed record never reaches the forge unread.
		if r := lane.Validation[len(lane.Validation)-1]; lane.readsRecords(r) &&
			slices.ContainsFunc(r.Validators, func(v ValidatorRun) bool { return v.Verdict != "" && !v.Pass }) {
			return capHandBackOutcome(c.State, r, fmt.Sprintf("round %d read the landing's records commit, which files what the fix-round cap left, and did not pass, so nothing is pushed", r.Round)), nil
		}
		if lane.recordsRoundDue() {
			if why := recordsParked(c, *lane); why != "" {
				return capHandBackOutcome(c.State, *lane.capRound(), "the landing's records commit files what the fix-round cap left, and it would go to a person's pull request unread: "+why), nil
			}
			return Outcome{Goto: StageValidate, LandLeft: true, Note: "the landing's records commit " + shortSHA(lane.HeadSHA) + " files what the fix-round cap left, so it goes to a review round of its own, before anything is pushed"}, nil
		}
		return landPush(c, lane)
	case ld.Pushed == "":
		due, err := recordsRoundWanted(c, *lane)
		if err != nil {
			return Outcome{}, err
		}
		if due {
			if recordsParked(c, *lane) == "" {
				// The round can take no fix round, so it needs no wider reservation.
				return Outcome{Goto: StageValidate, LandLeft: true, Note: "the landing's records commit " + shortSHA(lane.HeadSHA) + " goes to a review round of its own, before anything is pushed"}, nil
			}
		}
		return landPush(c, lane)
	case lane.PR == 0 || !ld.BodyChecked:
		return landPullRequest(c, lane)
	case ld.Merge == "":
		return landArm(c, lane)
	}
	return landMerged(c, lane)
}

// defaultBranch is the name of the default branch on the remote the lane lands
// through, refused when the repository has no such remote-tracking branch.
func defaultBranch(c Context, lane Lane) (string, error) {
	ref := gitutil.DefaultRef(c.RepoRoot)
	name, ok := strings.CutPrefix(ref, "refs/remotes/"+Remote+"/")
	if !ok || name == "" || name == "HEAD" {
		return "", refuse(string(StageLand), "", lane.ID, "the repository has no default branch on the remote "+Remote+" to land the lane on",
			"add the remote and fetch it (`git fetch "+Remote+"`), then run `abcd implement step` again")
	}
	return name, nil
}

// branchTip is the lane branch's tip.
func branchTip(c Context, lane Lane) (string, error) {
	tip, err := gitutil.RunCappedAsStored(c.RepoRoot, maxGitOutput, "rev-parse", "--verify", "--quiet", "refs/heads/"+lane.Branch+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(tip) {
		return "", refuse(string(StageLand), "", lane.ID, "the lane's branch "+lane.Branch+" cannot be read",
			"restore the branch at the lane's head, then run `abcd implement step` again")
	}
	return tip, nil
}

// passingAudit is the return of the intent-auditor the lane's passing round
// recorded, relative to the checkout root, or "" when the round took none.
func passingAudit(lane Lane) string {
	v, _ := passingAuditor(lane)
	return v.Return
}

// passingAuditor is the intent-auditor the lane's passing round recorded, and
// whether the round took one.
func passingAuditor(lane Lane) (ValidatorRun, bool) {
	if n := len(lane.Validation); n > 0 {
		for _, v := range lane.Validation[n-1].Validators {
			if v.Role == RoleAuditor && v.Pass {
				return v, true
			}
		}
	}
	return ValidatorRun{}, false
}

// passingVerdict is the verdict of the intent-auditor the lane's passing round
// recorded, as the bytes the loop recorded it from (recordedReturn).
func passingVerdict(c Context, lane Lane) ([]byte, error) {
	v, ok := passingAuditor(lane)
	if !ok {
		return nil, refuse(string(StageLand), "", lane.ID, "this lane closes the spec, and its passing round recorded no fidelity audit to ingest at the close",
			"restore the run's state file; the validate stage records the audit on the lane that closes the spec")
	}
	return recordedReturn(c.RepoRoot, lane, v)
}

// landPrepare is the landing's first step.
func landPrepare(c Context, lane *Lane) (Outcome, error) {
	tip, err := branchTip(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if tip != lane.HeadSHA {
		return Outcome{}, refuse(string(StageLand), "", lane.ID,
			fmt.Sprintf("%s is at %s, not at the head %s its validators judged", lane.Branch, shortSHA(tip), shortSHA(lane.HeadSHA)),
			"restore the branch to the judged head (the landing lands only what was validated), then run `abcd implement step` again")
	}
	ownSpec := ""
	if c.State.Issue() == "" {
		ownSpec = c.State.Spec
	}
	dirty, settled, err := worktreeChanges(lane.Worktree, ownSpec)
	if err != nil {
		return Outcome{}, fmt.Errorf("reading the lane's worktree: %w", err)
	}
	if dirty {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "the lane's worktree holds uncommitted changes, and the landing commits only what it writes",
			"remove them from the lane's worktree (the landing lands only what was validated, and a commit moves the branch off that head), then run `abcd implement step` again")
	}
	if settled {
		if err := refuseChangedCloseRecords(c, *lane, false); err != nil {
			return Outcome{}, err
		}
	}
	closes, err := auditsHere(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if closes && passingAudit(*lane) == "" {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "this lane closes the spec, and its passing round recorded no fidelity audit to ingest at the close",
			"restore the run's state file; the validate stage records the audit on the lane that closes the spec")
	}
	mark, err := stepToMark(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	ld := &Landing{Closes: closes, MarkStep: mark, SpecSettled: settled}
	var does []string
	if settled {
		does = append(does, "carries the change to "+c.State.Spec+" left in the lane's worktree")
	}
	if mark > 0 {
		does = append(does, fmt.Sprintf("marks step %d landed", mark))
	}
	if closes {
		does = append(does, "closes "+c.State.Spec+" and ships "+c.State.Intent)
	}
	for _, r := range lane.Resolves {
		does = append(does, "resolves "+r.Issue)
	}
	filing, why, err := capLanding(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if why != "" {
		return capHandBackOutcome(c.State, *lane.capRound(), why), nil
	}
	if filing != nil {
		does = append(does, "files "+filedPhrase(len(filing.findings))+" left below major at the fix-round cap as open issues")
	}
	if len(does) == 0 {
		// The records commit is made on every lane, so the rule the lane was
		// admitted under rides it into history (itd-2610301850454860).
		does = append(does, recordsOnlyTheAdmission+" (the lane marks no step, neither closes the spec nor fixed a capture)")
	}
	lane.Landing = ld
	return Outcome{Stay: true, Note: "landing prepared at " + shortSHA(lane.HeadSHA) + ": it " + strings.Join(does, ", ")}, nil
}

// stepToMark is the spec step the landing marks landed: the lane's own, on an
// intent lane whose spec lists its steps on the lane's branch and does not
// already mark it; 0 for an issue lane, an unstepped spec (its one implicit
// step names the spec) or a step marked already. A branch whose spec is not
// open, or lists the lane's step under another title, is refused, as the
// brief refuses it (laneSteps).
func stepToMark(c Context, lane Lane) (int, error) {
	st := c.State
	if st.Issue() != "" || lane.SpecStep < 1 {
		return 0, nil
	}
	store, err := spec.Load(lane.Worktree)
	if err != nil {
		return 0, fmt.Errorf("reading the spec store in the lane's worktree: %w", err)
	}
	sp, ok := store.Lookup(st.Spec)
	if !ok || sp.Status != spec.StatusOpen {
		return 0, refuse(string(StageLand), "", lane.ID, "the lane's branch holds no open "+st.Spec+" to mark its step landed on",
			"restore "+st.Spec+" in the open specs in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
	}
	steps, err := spec.ReadSteps(lane.Worktree, sp)
	if err != nil {
		return 0, refuse(string(StageLand), "", lane.ID, fmt.Sprintf("%s's steps cannot be read on the lane's branch: %s", st.Spec, fsutil.RedactHome(err.Error())),
			"rewrite "+spec.StepsHeading+" as `abcd intent ready "+st.Intent+"` describes in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
	}
	if len(steps) == 0 {
		return 0, nil
	}
	n := lane.SpecStep
	if n > len(steps) || steps[n-1].Title != lane.StepTitle {
		return 0, refuse(string(StageLand), "", lane.ID, fmt.Sprintf("%s on the lane's branch does not list step %d as %q, the step this lane was opened for", st.Spec, n, lane.StepTitle),
			"restore "+st.Spec+"'s steps as the run started from them in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
	}
	if steps[n-1].Landed != "" {
		return 0, nil
	}
	return n, nil
}

// landRecords makes the landing's records in the lane's worktree and commits
// them on the lane's branch, or finds the commit a killed call made.
func landRecords(c Context, lane *Lane) (Outcome, error) {
	st := c.State
	ld := lane.Landing
	// The trailer is written from the run's state and never guessed, so a run that
	// recorded no admission is refused before anything is read or written.
	if st.Admitted == nil {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "the run's state names no `admitted`, the rule its lanes were admitted under, so its records commit cannot carry its "+landings.TrailerKey+": trailer",
			"resume the run with this abcd, which records the admission its start would have: `abcd build "+st.Key+"` for a run `abcd build` started, or `abcd drain` for a drain's lane (under the rule the drain began under); then run `abcd implement step` again")
	}
	if st.Issue() == "" {
		if why, err := ownSpecTwice(c, *lane); err != nil {
			return Outcome{}, err
		} else if why != "" {
			return closeHandBack(c, *lane, why), nil
		}
	}
	tip, err := branchTip(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if tip != lane.HeadSHA {
		// A call killed after its commit and before its state write: found.
		// The repoint that call made on its resolutions is made again, against
		// the judged head, before the commit is judged, so each resolved record
		// it holds must name the commit the lane's resolution now does
		// (foundCommitLacks).
		if err := repointResolutions(st.RunID, lane); err != nil {
			return Outcome{}, err
		}
		if err := refuseNotTheRecords(c, *lane, tip, "found"); err != nil {
			return Outcome{}, err
		}
		said := openCaptureNotes(c, *lane).Lines
		ld.Records, ld.RecordsDone, lane.HeadSHA = tip, true, tip
		note := strings.Join(append([]string{"found the landing's records commit " + shortSHA(tip) + " on " + lane.Branch}, said...), "; ")
		// The cap mark is written where the commit is made; a call killed before it
		// wrote it is written here, as written once more is the same mark.
		if f, _, err := capLanding(c, *lane); err == nil {
			if line := sheetCapLanded(c, *lane, f); line != "" {
				note += "; " + line
			}
		}
		return Outcome{Stay: true, Note: note}, nil
	}
	// What the lane left at the fix-round cap, filed below as open issues.
	filing, why, err := capLanding(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if why != "" {
		return capHandBackOutcome(st, *lane.capRound(), why), nil
	}

	if why, err := strayChanges(st, *lane, filing); err != nil {
		return Outcome{}, fmt.Errorf("reading the lane's worktree: %w", err)
	} else if why != "" {
		return Outcome{}, strayRefusal(*lane, why)
	}

	// What a close ships and what holds it back stay as the judged head has them,
	// whatever markdown the worktree holds; a lane with no close moves no intent or spec.
	if err := refuseChangedCloseRecords(c, *lane, ld.Closes); err != nil {
		return Outcome{}, err
	}
	if st.Issue() == "" {
		if why, err := ownSpecUnresolved(*lane, st.Spec); err != nil {
			return Outcome{}, err
		} else if why != "" {
			return closeHandBack(c, *lane, why), nil
		}
	}
	if ld.Closes {
		if why, err := ownIntentUnresolved(*lane, st.Intent); err != nil {
			return Outcome{}, err
		} else if why != "" {
			return closeHandBack(c, *lane, why), nil
		}
	}
	// A landing prepared over a change to the spec holds it no longer once it is put
	// back: nothing is written yet, so the first step runs again on the tree as it stands.
	if ld.SpecSettled {
		_, settled, err := worktreeChanges(lane.Worktree, st.Spec)
		if err != nil {
			return Outcome{}, fmt.Errorf("reading the lane's worktree: %w", err)
		}
		if !settled {
			lane.Landing = nil
			return Outcome{Stay: true, Note: "the change to " + st.Spec + " the landing's first step took is gone from the lane's worktree, so that step runs again"}, nil
		}
	}

	// The disclosure is settled before any record is written where the landing
	// writes a model's text, so a lane with no model to disclose is refused with its
	// worktree untouched. A records commit that only marks the step carries no
	// model's prose, only the mark abcd computed from the run's state, so it declares
	// abcd's label instead (composed_attribution.go); what is staged settles that
	// below, after the mark is written, and a refusal there leaves the mark in the
	// worktree for the next call.
	if note, hb := rereadModels(c, lane); hb != nil {
		return Outcome{HandBack: hb, Note: note}, nil
	} else if note != "" {
		return Outcome{Stay: true, Note: note}, nil
	}
	assisted := []string{composedAssistedBy()}
	composed := true
	if ld.Closes || len(lane.Resolves) > 0 || ld.SpecSettled || filing != nil {
		composed = false
		var gap string
		if assisted, gap = landingAssisted(*lane, filing); gap != "" {
			return Outcome{}, modelGap(*lane, "the landing's records commit carries text the lane's implementer composed", gap)
		}
	}

	// Each resolution names a commit the judged head reaches before anything is
	// written, so `capture resolve` stamps one RS003 accepts.
	if err := repointResolutions(st.RunID, lane); err != nil {
		return Outcome{}, err
	}

	wt := lane.Worktree
	// Each finding the round left at the cap becomes an open issue, through the
	// ledger's capture, in the records this commit carries. It is filed before the
	// landing writes anything else, so a capture that will refuse again hands the
	// lane back with nothing else moved.
	filedLine, said := "", openCaptureNotes(c, *lane)
	if filing != nil {
		got, err := fileAtCap(st, *lane, filing)
		if err == nil || !capRefusalFinal(err) {
			// Records that stay are found filed by a later call, which the
			// capture tells nothing.
			if err := said.add(got.notes...); err != nil {
				return Outcome{}, err
			}
		}
		if err != nil {
			why := "the ledger's capture refused a finding left at the fix-round cap in the lane's worktree: " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
			if capRefusalFinal(err) {
				for _, path := range got.paths {
					if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
						return Outcome{}, fmt.Errorf("taking back a record filed at the fix-round cap: %w", err)
					}
				}
				return capHandBackOutcome(st, filing.round, why), nil
			}
			return Outcome{}, refuse(string(StageLand), "", lane.ID, why,
				"settle what the capture store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		filedLine = fmt.Sprintf("filed %s left below major at the fix-round cap (round %d at %s) as open issues", filedPhrase(got.filed+got.found), filing.round.Round, shortSHA(filing.round.HeadSHA))
		if got.found > 0 {
			filedLine += fmt.Sprintf(", %d of them found filed already", got.found)
		}
	}
	var trailers, done []string
	if ld.SpecSettled {
		done = append(done, "carried the change to "+st.Spec+" left in the lane's worktree")
	}
	wrote := false
	// The verdict the close ingests is read once, before anything in the worktree
	// moves, as the bytes the loop recorded the audit from.
	var verdict []byte
	if ld.Closes {
		var err error
		if verdict, err = passingVerdict(c, *lane); err != nil {
			return Outcome{}, err
		}
	}
	// The step is marked before the close moves the spec, since only an open spec takes
	// a mark, so a closed spec carries every step's mark. A close refused on what the
	// judged head holds takes the mark back with it: the hand-back leaves the worktree
	// as the call found it.
	takeBackMark := func() {}
	if ld.MarkStep > 0 {
		if ld.Closes {
			takeBackMark = ownSpecRestorer(wt, st.Spec)
		}
		mark := shortSHA(lane.HeadSHA)
		if _, err := spec.MarkLanded(wt, st.Spec, ld.MarkStep, mark); err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, fmt.Sprintf("step %d of %s could not be marked landed in the lane's worktree: %s", ld.MarkStep, st.Spec, fsutil.RedactHome(err.Error())),
				"settle what the spec store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		done = append(done, fmt.Sprintf("marked step %d landed at %s", ld.MarkStep, mark))
	}
	// Before any dry run of this step is drawn: the worktree's place is judged,
	// since `capture resolve` asks whether HEAD reaches the fix, and the links a
	// call cut off after a resolve left behind are repointed.
	if err := landingHeadOff(*lane); err != nil {
		return Outcome{}, err
	}
	if err := repointLeft(*lane); err != nil {
		return Outcome{}, err
	}
	// The resolutions are readied once, before the first record moves: the dry
	// run of each is drawn, and one that cannot be had refuses the step with no
	// record moved (landshown.go).
	var resolving *shownResolves
	ready := func() error {
		resolving = showResolves(*lane)
		if issue, err := resolving.undrawn(*lane); err != nil {
			return resolveRefusal(*lane, issue, err)
		}
		return nil
	}
	if ld.Closes {
		// The close's audit emit parks its receipt under the worktree's local
		// tier; the lane's worktree is the loop's own, so the tier is made there.
		if err := fsutil.EnsureRealDirAll(wt, TierRelDir, dirPerm); err != nil {
			return Outcome{}, fmt.Errorf("making the local tier in the lane's worktree: %w", err)
		}
		// The close's dry run is drawn before what it is judged by is read, and it
		// is made only if it draws the same again (landshown.go).
		closing := showClose(wt, st.Spec)
		// The close ships, so it meets what `spec close` meets: an issue the
		// intent names and leaves unresolved. This lane's own resolutions land in
		// this commit, just below, so they are not refused here. The remedy keeps
		// the settled link uncommitted: a commit moves the branch off the judged
		// head, which refuses above, and this commit carries a markdown change.
		store, err := spec.Load(wt)
		if err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the spec store could not be read to judge what `spec close "+st.Spec+"` ships: "+fsutil.RedactHome(err.Error()),
				"settle what the spec store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		var ships []string
		if sp, ok := store.Lookup(st.Spec); ok {
			ships = store.Ships(sp)
		}
		links, err := capture.UnresolvedLinks(wt, ships)
		if err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the issue ledger could not be read to judge what `spec close "+st.Spec+"` ships: "+fsutil.RedactHome(err.Error()),
				"settle what the capture store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		for _, l := range links {
			if !laneResolves(*lane, l.Issue) {
				return Outcome{}, refuse(string(StageLand), "", lane.ID, "`spec close "+st.Spec+"` would ship: "+l.String(),
					"settle the link in the lane's worktree and leave it uncommitted, then run `abcd implement step` again; the landing commits it with its records")
			}
		}
		// A close whose own dry run could not be had is refused by run, before it
		// moves anything.
		if closing.shown.Undrawn() == nil {
			if err := ready(); err != nil {
				return Outcome{}, err
			}
		}
		res, err := closing.run()
		var fact *intent.CloseFactError
		if errors.As(err, &fact) {
			// The worktree says what the judged head says of these, so only a new head
			// could change the answer.
			takeBackMark()
			return closeHandBack(c, *lane, "`spec close "+st.Spec+"` refused what the judged head holds: "+termsafe.Sanitize(fsutil.RedactHome(err.Error()))), nil
		}
		if err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "`spec close "+st.Spec+"` refused in the lane's worktree: "+fsutil.RedactHome(err.Error()),
				"settle what the close names in the lane's worktree and leave it uncommitted (an intent ships only with an impact:), then run `abcd implement step` again")
		}
		// The records stand moved, so the next call's close finds them and repoints again.
		if res.RelinkError != "" {
			return Outcome{}, relinkRefusal(*lane, st.Spec+" and "+st.Intent, res.RelinkError)
		}
		if res.AuditEmitError != "" {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the close parked no fidelity receipt for the audit to answer: "+fsutil.RedactHome(res.AuditEmitError),
				"settle what the emit names, then run `abcd implement step` again")
		}
		ingesting := drawIngest(wt, verdict)
		ing, err := intent.IngestVerdictBytes(context.Background(), wt, verdict)
		if err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the audit's verdict did not ingest at the close: "+fsutil.RedactHome(err.Error()),
				ingestRemedy(err))
		}
		resolving.made = append(resolving.made, closing.shown, ingesting)
		if ing.Status != "ingested" && ing.Status != "noop" {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the audit's verdict was "+ing.Status+" at the close, not ingested: "+fsutil.RedactHome(ing.Reason),
				"the landing ships only an intent whose audit is on its record; settle the verdict, then run `abcd implement step` again")
		}
		done = append(done, fmt.Sprintf("closed %s (%s %s -> %s), audit %s %s", st.Spec, st.Intent, res.From, res.To, ing.ReceiptID, ing.Status))
		if res.To == intent.BucketShipped {
			trailers = append(trailers, "Delivers: "+st.Intent)
		}
	}
	if resolving == nil {
		if err := ready(); err != nil {
			return Outcome{}, err
		}
	}
	if err := incidentalHeldAtLanding(c, *lane); err != nil {
		return Outcome{}, err
	}
	for _, r := range lane.Resolves {
		if resolvedIn(wt, r.Issue) {
			done = append(done, "found "+r.Issue+" resolved")
		} else {
			moved, err := resolving.run(r.Issue)
			if err != nil {
				return Outcome{}, resolveRefusal(*lane, r.Issue, err)
			}
			if moved.Redacted > 0 {
				// For the run's record alone, with what the filing said. The
				// record is written whatever follows.
				if err := said.add("resolving " + r.Issue + redactedNote(moved.Redacted)); err != nil {
					return Outcome{}, err
				}
			}
			if moved.RelinkError != "" {
				return Outcome{}, relinkRefusal(*lane, r.Issue, moved.RelinkError)
			}
			wrote = true
			done = append(done, "resolved "+r.Issue+" with "+shortSHA(r.Commit))
		}
	}
	if filedLine != "" {
		done = append(done, filedLine)
	}
	trailers = append(trailers, resolutionTrailers(st, *lane)...)
	if beforeLandingStage != nil {
		beforeLandingStage(wt)
	}
	// The commit below takes the worktree's HEAD as its parent and moves the branch HEAD
	// names, so it is made only from the lane's branch at the judged head.
	if err := landingHeadOff(*lane); err != nil {
		return Outcome{}, err
	}
	if _, err := addAllGit(wt, "."); err != nil {
		return Outcome{}, fmt.Errorf("staging the landing's records: %w", err)
	}
	// The local tier holds the close's review request and the preflight's
	// receipts; it is never part of the change, even in a repository that does
	// not ignore it. The reset takes back only what the add staged there.
	if _, err := pickGit(wt, "reset", "-q", "--", TierRelDir); err != nil {
		return Outcome{}, fmt.Errorf("keeping the local tier out of the landing's records: %w", err)
	}
	// What the commit would hold is judged as staged, so a write during the close meets
	// the rule the top of the call read. Both reads of the index take the judged head's
	// tree as its commit stores it (pickGitAsStored).
	raw, err := pickGitAsStored(wt, stagedRawArgs(lane.HeadSHA)...)
	if err != nil {
		return Outcome{}, fmt.Errorf("reading the landing's staged records: %w", err)
	}
	if why, err := judgeLandingDiff(wt, st, *lane, raw, filing); err != nil {
		return Outcome{}, err
	} else if why != "" {
		return Outcome{}, strayRefusal(*lane, why)
	}
	staged, err := pickGitAsStored(wt, "diff", "--cached", "--no-renames", "--ignore-submodules=none", "--name-only", "-z", lane.HeadSHA, "--")
	if err != nil {
		return Outcome{}, fmt.Errorf("reading the landing's staged records: %w", err)
	}
	commit := []string{"commit", "-q"}
	if staged == "" {
		// A resolution written on this call that stages nothing is one the branch
		// already holds byte for byte, and a landing with nothing to move has nothing
		// to stage: either still makes the records commit, changing no file, so the
		// admission rides it.
		switch {
		case recordsOnlyAdmission(*ld, *lane):
			done = append(done, recordsOnlyTheAdmission)
		case wrote:
			done = append(done, "the branch already held the records, so the commit changes no file")
		default:
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the landing's records changed nothing on the lane's branch",
				"the close and the resolutions should move records; put back anything the branch already moved, or the spec left for the landing to carry, in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		commit = append(commit, "--allow-empty")
	}
	// abcd's label covers the mark it computed and nothing else, so it is chosen from
	// what is staged: anything beside the mark names the lane's model.
	if composed && staged != "" {
		only, err := stagedOnlyTheMark(wt, st.Spec, staged, lane.HeadSHA, shortSHA(lane.HeadSHA))
		if err != nil {
			return Outcome{}, fmt.Errorf("reading the landing's staged records: %w", err)
		}
		// A mark is abcd's only when this landing writes it.
		if !only || ld.MarkStep == 0 {
			var gap string
			if assisted, gap = landingAssisted(*lane, filing); gap != "" {
				return Outcome{}, modelGap(*lane, "the landing's records commit carries text abcd did not compose", gap)
			}
			done = append(done, "carried what else was left in the lane's worktree")
		}
	}
	// Unlike the pick commit (pickcommit.go), whose text abcd computes and
	// which declares `Assisted-by: abcd:<version>`, this commit's diff carries prose a
	// model composed: the receipt's resolution note and grounds, and the
	// audit's verdict ingested into the intent. So it names that model, and
	// it is made with the repository's hooks running (never through pickGit's
	// hooks-off configuration), so the commit-msg outbound gate judges it.
	msg := recordsMessage(st, *lane, done, append(trailers, assisted...))
	judged := lane.HeadSHA
	// gitutil.LocalGit runs a local git command under the developer's own
	// configuration with the repository's hooks running, and none of the
	// networked runner's settings.
	if _, err := gitutil.LocalGit(wt, append(commit, "-m", msg)...); err != nil {
		return Outcome{}, refuse(string(StageLand), "", lane.ID,
			"git could not commit the landing's records (a repository hook refused it, or no git identity is configured): "+fsutil.RedactHome(err.Error()),
			"settle what git or the hook reports (the records stay staged in the lane's worktree), then run `abcd implement step` again; the loop never skips a hook")
	}
	// The commit is adopted only as a commit found would be: on the branch, with the
	// worktree's HEAD on that branch at it, the judged head its one parent and what was
	// judged its change. refuseNotTheRecords holds a found commit to all of it, so a
	// refusal here, which leaves RecordsDone false, holds the next call to the same.
	head, err := branchTip(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if head == judged {
		return Outcome{}, refuse(string(StageLand), "", lane.ID,
			"git committed the landing's records, but "+lane.Branch+" still stands at the judged head "+shortSHA(judged)+", so the commit is not on the lane's branch",
			"put the lane's worktree back on its branch "+lane.Branch+" at the judged head "+shortSHA(judged)+", then run `abcd implement step` again; the landing makes its records itself")
	}
	if err := refuseNotTheRecords(c, *lane, head, "made"); err != nil {
		return Outcome{}, err
	}
	ld.Records, ld.RecordsDone, lane.HeadSHA = head, true, head
	// What the capture said of the records it filed reaches the run's record, never
	// the commit: a note may name what it could not redact.
	note := "committed the landing's records as " + shortSHA(head) + ": " + strings.Join(append(done, said.Lines...), "; ")
	// A lane that lands at the fix-round cap says so on its sheet, with the
	// findings its records commit filed (sheet.go); a sheet that cannot be
	// written stops nothing.
	if line := sheetCapLanded(c, *lane, filing); line != "" {
		note += "; " + line
	}
	return Outcome{Stay: true, Note: note}, nil
}

// refuseNotTheRecords holds a commit at the lane branch's tip to what the landing's
// records commit is: its one parent the judged head (lane.HeadSHA, not yet moved), its
// subject the landing's, and its change against that head what the landing judges and
// holding each of the landing's own records, and the lane's worktree's HEAD on the
// lane's branch at it. which says how the commit came ("found", from a killed call, or
// "made", by this call), so both are held to the same checks. Everything is read as
// stored: what stands in for the commit, its parents or its objects says nothing of
// what it holds.
func refuseNotTheRecords(c Context, lane Lane, tip, which string) error {
	st := c.State
	parents, _ := gitutil.RunCappedAsStored(c.RepoRoot, maxGitOutput, "log", "-1", "--format=%P", tip, "--")
	subject, _ := gitutil.RunCappedAsStored(c.RepoRoot, maxGitOutput, "log", "-1", "--format=%s", tip, "--")
	if parents != lane.HeadSHA || subject != landSubject(st, lane) {
		return refuse(string(StageLand), "", lane.ID,
			fmt.Sprintf("%s moved to %s, which is not the landing's records commit on the judged head %s", lane.Branch, shortSHA(tip), shortSHA(lane.HeadSHA)),
			"restore the branch to the judged head, then run `abcd implement step` again")
	}
	raw, err := gitutil.RunCappedAsStored(c.RepoRoot, maxBaseListing, "diff-tree", "-r", "--raw", "--no-renames", "--no-abbrev", "--ignore-submodules=none", "-z", lane.HeadSHA, tip, "--")
	if err != nil {
		return fmt.Errorf("reading what %s changes: %w", shortSHA(tip), err)
	}
	filing, err := capFilingOf(c, lane)
	if err != nil {
		return err
	}
	if why, err := judgeLandingDiff(c.RepoRoot, st, lane, raw, filing); err != nil {
		return err
	} else if why != "" {
		return refuse(string(StageLand), "", lane.ID, shortSHA(tip)+", the commit "+which+" on the judged head "+shortSHA(lane.HeadSHA)+", holds "+why+", and "+strayRule,
			"restore the branch to the judged head, then run `abcd implement step` again")
	}
	if err := refuseFoundCloseRecords(c, lane, tip, which, lane.Landing.Closes); err != nil {
		return err
	}
	if lacks, err := foundCommitLacks(c, lane, tip, raw, filing); err != nil {
		return err
	} else if lacks != "" {
		return refuse(string(StageLand), "", lane.ID, shortSHA(tip)+", the commit "+which+" on the judged head "+shortSHA(lane.HeadSHA)+", lacks "+lacks+", so it is not the landing's records",
			"restore the branch to the judged head, then run `abcd implement step` again; the landing makes its records itself")
	}
	// The worktree's HEAD is where the landing's later stages stand, so a commit is
	// adopted only with HEAD on the lane's branch at it, found or made.
	if off, err := worktreeHeadOff(lane, tip); err != nil {
		return err
	} else if off != "" {
		return refuse(string(StageLand), "", lane.ID,
			"the lane's worktree has HEAD "+off+", not on refs/heads/"+lane.Branch+" at "+shortSHA(tip)+", the commit "+which+" on the judged head "+shortSHA(lane.HeadSHA),
			"put the lane's worktree back on its branch "+lane.Branch+" at "+shortSHA(tip)+", or restore the branch to the judged head "+shortSHA(lane.HeadSHA)+" with the lane's worktree on it, then run `abcd implement step` again")
	}
	return nil
}

// landingHeadOff refuses the landing when the lane's worktree is not on the lane's
// branch at the judged head, nil when it is.
func landingHeadOff(lane Lane) error {
	off, err := worktreeHeadOff(lane, lane.HeadSHA)
	if err != nil {
		return err
	}
	if off == "" {
		return nil
	}
	return refuse(string(StageLand), "", lane.ID,
		"the lane's worktree has HEAD "+off+", not on refs/heads/"+lane.Branch+" at the judged head "+shortSHA(lane.HeadSHA)+", so the landing's records commit would not sit on the judged head",
		"put the lane's worktree back on its branch "+lane.Branch+" at the judged head "+shortSHA(lane.HeadSHA)+", then run `abcd implement step` again")
}

// repointBudget bounds the reads repointResolutions makes for one landing, and
// repointCap each read's output.
const (
	repointBudget = 2 * time.Minute
	repointCap    = 32 << 20
)

// repointResolutions makes each resolution the lane carries name one of the
// lane's own commits, in its diff base to its judged head, by its full name
// (iss-2610080243358597). A fix round that rebased or amended the lane's
// branch, and whose receipt did not name the resolution afresh, leaves an
// earlier receipt's commit off the branch: it is repointed at the commit the
// lane's own range holds with the same change, by patch id with white space
// kept, the newest when more than one does. One with no such commit is
// refused naming the stale commit, since `capture resolve` would stamp a
// commit RS003 refuses, and so is a commit the head reaches from before the
// lane's base, which is no fix the lane made. A name set by hand in the state
// may be abbreviated; it is taken at the full name of the commit it names. A
// commit the repository no longer stores is refused as that, and a read that
// fails (git, the output cap, the budget) as a read that failed, never as a
// change no commit carries. Every read is bounded by the budget and the cap.
// The repoint is kept on the lane, so the records and the pull request name
// the commit the branch carries; a call that finds the records commit a
// killed call made repoints first and holds that commit's records to it
// (landRecords, foundCommitLacks).
func repointResolutions(runID string, lane *Lane) error {
	ctx, cancel := context.WithTimeout(context.Background(), repointBudget)
	defer cancel()
	base := diffBase(*lane)
	if !gitutil.IsFullSHA(base) {
		return refuse(string(StageLand), "", lane.ID,
			"the lane's diff base, its last sync's merged commit or its base, is "+termsafe.DescribeRefused(base)+", not a full commit name, so the lane's own commits cannot be read to check its resolutions",
			"restore "+StateRelPath(runID)+" so the lane's base_sha and each sync's merged name a commit, then run `abcd implement step` again")
	}
	ancestor := func(a, d string) (bool, error) {
		_, no, err := gitutil.RunCappedExitOneAsStoredContext(ctx, lane.Worktree, maxCommitName, "merge-base", "--is-ancestor", a, d)
		return err == nil && !no, err
	}
	for i, r := range lane.Resolves {
		name := shortSHA(r.Commit)
		if !commitNameRe.MatchString(r.Commit) {
			name = termsafe.DescribeRefused(r.Commit)
		}
		held := fmt.Sprintf("the lane's receipt resolves %s with %s", r.Issue, name)
		correct := "set lanes[].resolves[].commit for " + r.Issue + " in " + StateRelPath(runID) + " to the name of the commit on " + lane.Branch + " that fixed it, then run `abcd implement step` again"
		unread := func(err error) error {
			return refuse(string(StageLand), "", lane.ID,
				fmt.Sprintf("%s, and the lane's commits since %s could not be read to find it on %s: %s", held, shortSHA(base), lane.Branch, termsafe.Sanitize(fsutil.RedactHome(err.Error()))),
				fmt.Sprintf("settle what git names (each read is capped at %d MiB and all of them at %s), then run `abcd implement step` again", repointCap>>20, repointBudget))
		}
		if !commitNameRe.MatchString(r.Commit) {
			return refuse(string(StageLand), "", lane.ID, held+", which is not a commit's name, so `capture resolve` would stamp nothing RS003 accepts", correct)
		}
		out, missing, err := gitutil.RunCappedExitOneAsStoredContext(ctx, lane.Worktree, maxCommitName, "rev-parse", "--verify", "-q", r.Commit+"^{commit}")
		if err != nil {
			return unread(err)
		}
		full := strings.TrimSpace(string(out))
		if missing || !gitutil.IsFullSHA(full) || !strings.HasPrefix(full, r.Commit) {
			return refuse(string(StageLand), "", lane.ID, held+", which names no commit this repository stores, so `capture resolve` would stamp a commit RS003 refuses", correct)
		}
		lane.Resolves[i].Commit = full
		on, err := ancestor(full, lane.HeadSHA)
		if err != nil {
			return unread(err)
		}
		if on {
			before, err := ancestor(full, base)
			if err != nil {
				return unread(err)
			}
			if before {
				return refuse(string(StageLand), "", lane.ID,
					fmt.Sprintf("%s, which the lane's diff base %s already reaches, so it is no commit of the lane's own and no fix the lane made", held, shortSHA(base)), correct)
			}
			continue
		}
		now, err := samePatchOnLane(ctx, *lane, base, full)
		if err != nil {
			return unread(err)
		}
		if now == "" {
			return refuse(string(StageLand), "", lane.ID,
				fmt.Sprintf("%s, which the judged head %s does not reach (a fix round rebased or amended %s), and no commit of the lane's since %s carries the same change, so `capture resolve` would stamp a commit RS003 refuses",
					held, shortSHA(lane.HeadSHA), lane.Branch, shortSHA(base)), correct)
		}
		lane.Resolves[i].Commit = now
	}
	return nil
}

// resolvedByCommit is the resolved_by.commit an issue record's text stamps,
// "" when it stamps none or does not parse.
func resolvedByCommit(text string) string {
	fm, _, err := issuerecord.Parse(text)
	if err != nil {
		return ""
	}
	by, _ := fm["resolved_by"].(map[string]any)
	commit, _ := by["commit"].(string)
	return commit
}

// maxCommitName bounds git's answer naming one commit.
const maxCommitName = 1 << 10

// commitNameRe is the shape of a commit's name, full or abbreviated, the
// shape `capture resolve --commit` takes.
var commitNameRe = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// samePatchOnLane is the newest commit of the lane's own range, base to its
// judged head, whose patch id is stale's, "" when none is. The id is taken
// with --verbatim, so a commit that differs from stale in white space alone
// (indentation, a tab in a Makefile) is not the same change. A read that
// fails is returned as its error.
func samePatchOnLane(ctx context.Context, lane Lane, base, stale string) (string, error) {
	read := func(stdin string, args ...string) (string, error) {
		out, err := gitutil.RunCappedBytesAsStoredContext(ctx, lane.Worktree, stdin, repointCap, args...)
		return string(out), err
	}
	ids := func(args ...string) ([][2]string, error) {
		p, err := read("", args...)
		if err != nil || p == "" {
			return nil, err
		}
		got, err := read(p, "patch-id", "--verbatim")
		if err != nil {
			return nil, err
		}
		var out [][2]string
		for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
			if id, sha, ok := strings.Cut(line, " "); ok && id != "" && gitutil.IsFullSHA(sha) {
				out = append(out, [2]string{id, sha})
			}
		}
		return out, nil
	}
	want, err := ids("show", "--no-ext-diff", "--no-textconv", "--no-color", "--format=commit %H", stale+"^{commit}", "--")
	if err != nil || len(want) != 1 {
		return "", err
	}
	have, err := ids("log", "-p", "--no-merges", "--no-decorate", "--no-ext-diff", "--no-textconv", "--no-color", "--format=commit %H",
		base+".."+lane.HeadSHA, "--")
	if err != nil {
		return "", err
	}
	for _, c := range have {
		if c[0] == want[0][0] {
			return c[1], nil
		}
	}
	return "", nil
}

// worktreeHeadOff says where the lane's worktree's HEAD stands when it is not the lane's
// branch at want, "" when it is. Both reads are as stored, so no replace ref or graft
// stands in for the commit HEAD names.
func worktreeHeadOff(lane Lane, want string) (string, error) {
	if !gitutil.IsFullSHA(want) {
		return "", fmt.Errorf("the commit %q the lane's worktree should stand at is not a full commit name", want)
	}
	ref, refErr := pickGitAsStored(lane.Worktree, "symbolic-ref", "-q", "HEAD")
	ref = strings.TrimSpace(ref)
	at, atErr := pickGitAsStored(lane.Worktree, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	at = strings.TrimSpace(at)
	if refErr == nil && atErr == nil && ref == "refs/heads/"+lane.Branch && at == want {
		return "", nil
	}
	on := "naming no branch"
	if refErr == nil && ref != "" {
		on = "on " + strconv.Quote(termsafe.Sanitize(ref))
	}
	if atErr != nil {
		at = ""
	}
	return on + " at " + describeCommit(at), nil
}

// describeCommit names a commit read from git for a refusal: its short name, or that
// it names none.
func describeCommit(sha string) string {
	if !gitutil.IsFullSHA(sha) {
		return "no commit"
	}
	return shortSHA(sha)
}

// relinkRefusal stops a call whose moves stand with links not repointed: a commit made
// now would carry links that resolve to nothing, and the next call repoints them.
func relinkRefusal(lane Lane, records, why string) error {
	return refuse(string(StageLand), "", lane.ID, "the links to "+records+" could not be repointed in the lane's worktree: "+fsutil.RedactHome(why),
		"settle what it names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
}

// resolveRefusal refuses a step whose resolution of issue, or its dry run, was
// refused.
func resolveRefusal(lane Lane, issue string, err error) error {
	return refuse(string(StageLand), "", lane.ID, "`capture resolve "+issue+"` refused in the lane's worktree: "+fsutil.RedactHome(err.Error()),
		"the resolution is the lane receipt's; settle what the capture store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
}

// stagedOnlyTheMark reports whether what is staged is the lane's own spec record with
// its mode unchanged, and its blob the judged head's plus the one `- landed:` line
// naming mark. staged is the NUL-separated list of staged paths.
func stagedOnlyTheMark(worktree, specID, staged, head, mark string) (bool, error) {
	path, rest, _ := strings.Cut(staged, "\x00")
	if strings.Trim(rest, "\x00") != "" || !isSpecRecordOf(path, specID) {
		return false, nil
	}
	was, err := pickGit(worktree, "--no-replace-objects", "ls-tree", head, "--", path)
	if err != nil {
		return false, err
	}
	now, err := pickGit(worktree, "ls-files", "--stage", "--", ":(literal)"+path)
	if err != nil {
		return false, err
	}
	before, after := strings.Fields(was), strings.Fields(now) // <mode> blob <object> <path>, <mode> <object> <stage> <path>
	if len(before) < 3 || len(after) < 3 || before[0] != after[0] {
		return false, nil
	}
	return addsOnlyTheMark(worktree, before[2], after[1], mark)
}

// addsOnlyTheMark reports whether the second blob is the first plus the one `- landed:`
// line naming mark.
func addsOnlyTheMark(repo, was, now, mark string) (bool, error) {
	blobs, err := gitutil.CatFileBatch(repo, []string{was, now}, 2*(maxSpecRecordBytes+256))
	if err != nil {
		return false, err
	}
	lines := strings.SplitAfter(blobs[1].Content, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "- landed: "+mark && strings.Join(lines[:i], "")+strings.Join(lines[i+1:], "") == blobs[0].Content {
			return true, nil
		}
	}
	return false, nil
}

// worktreeChanges reads the lane's worktree for the first step. settled is an
// uncommitted change to the lane's own spec record, in any bucket: stepToMark reads
// the record there, and a record the judged head leaves unfit is settled only that
// way, since a commit moves the branch off that head. The records commit carries it
// (Landing.SpecSettled), for the round to read. dirty is any other change. ownSpec
// is "" on a lane with no spec, which has no such record.
func worktreeChanges(worktree, ownSpec string) (dirty, settled bool, err error) {
	paths, err := statusPaths(worktree)
	if err != nil {
		return false, false, err
	}
	for _, path := range paths {
		if ownSpec != "" && isSpecRecordOf(path, ownSpec) {
			settled = true
			continue
		}
		dirty = true
	}
	return dirty, settled, nil
}

// statusPaths is every path the worktree's status lists, staged, unstaged or
// untracked, each on its own.
func statusPaths(worktree string) ([]string, error) {
	out, err := pickGit(worktree, gitutil.StatusArgs("--porcelain", "-z", "--untracked-files=all", "--no-renames")...)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) >= 4 {
			paths = append(paths, entry[3:])
		}
	}
	return paths, nil
}

// isSpecRecordOf reports whether the repository-relative path is a record of the
// spec, directly inside one of the store's buckets.
func isSpecRecordOf(path, specID string) bool {
	rest, ok := strings.CutPrefix(path, spec.SpecsRelDir+"/")
	if !ok {
		return false
	}
	bucket, name, ok := strings.Cut(rest, "/")
	if !ok || (bucket != spec.StatusOpen && bucket != spec.StatusClosed) || strings.Contains(name, "/") {
		return false
	}
	id, ok := spec.RecordFileID(name)
	return ok && recordid.SameID(id, specID)
}

// maxSpecRecordBytes bounds the read of a spec record, as the spec store bounds its own.
const maxSpecRecordBytes = 256 * 1024

// closeFields are the frontmatter fields of each store a close decides by: what a spec
// realises, and what an intent's id, back-link, bundle and hold say. Anything else in a
// record is the worktree's to settle, an intent's related_issues among them, and its
// impact where the judged head declares none.
var (
	specCloseFields   = []string{"id", "intent", "intents", "bundle"}
	intentCloseFields = []string{"id", "spec_id", "bundle", "held"}
)

// closeRecord is one record of a store's bucket, under a name the store reads.
type closeRecord struct {
	rel, bucket, name, content string
}

// field is the record's frontmatter value for key.
func (r closeRecord) field(key string) string {
	return frontmatter.Fields(strings.Split(r.content, "\n"))[key].Value
}

// closeFacts is what the record says in fields, each present or absent.
func (r closeRecord) closeFacts(fields []string) string {
	read := frontmatter.Fields(strings.Split(r.content, "\n"))
	var out []string
	for _, key := range fields {
		f, ok := read[key]
		switch {
		case !ok:
			out = append(out, "")
		case key == "intents":
			out = append(out, "="+strings.Join(frontmatter.StringList(f.Value), ","))
		default:
			out = append(out, "="+f.Value)
		}
	}
	return strings.Join(out, "\x00")
}

// realises reports whether a spec record names the intent.
func (r closeRecord) realises(id string) bool {
	if recordid.SameID(r.field("intent"), id) {
		return true
	}
	return slices.ContainsFunc(frontmatter.StringList(r.field("intents")), func(m string) bool { return recordid.SameID(m, id) })
}

// closeMembers are the intent records a close of this spec moves or finds moved, in the
// close's own order: the one intent: names, or for a bundle each member it does not pass
// over (intent.BundleMemberPassedOver).
func (r closeRecord) closeMembers(intents []closeRecord) []closeRecord {
	bundle, listed := r.bundleName(), frontmatter.StringList(r.field("intents"))
	names := []string{r.field("intent")}
	inBundle := bundle != "" && len(listed) > 0
	if inBundle {
		names = append(names, listed...)
	}
	var out []closeRecord
	for _, name := range names {
		for _, i := range intents {
			if !recordid.SameID(i.field("id"), name) || slices.ContainsFunc(out, func(o closeRecord) bool { return o.rel == i.rel }) {
				continue
			}
			if !inBundle || !intent.BundleMemberPassedOver(i.bucket, i.bundleName(), bundle) {
				out = append(out, i)
			}
		}
	}
	return out
}

// bundleName is the record's bundle: "" when it names none.
func (r closeRecord) bundleName() string {
	if b := r.field("bundle"); !frontmatter.IsNull(b) {
		return b
	}
	return ""
}

// closeStore is one store as the close reads it: where it lives, its buckets, the cap
// on a record and the file names it reads.
type closeStore struct {
	rel     string
	buckets []string
	limit   int64
	reads   func(name string) bool
}

var (
	specCloseStore = closeStore{spec.SpecsRelDir, []string{spec.StatusOpen, spec.StatusClosed}, maxSpecRecordBytes, func(name string) bool {
		_, ok := spec.RecordFileID(name)
		return ok
	}}
	intentCloseStore = closeStore{intent.IntentsRelDir, intent.Buckets, intent.MaxFileBytes, intent.IsRecordFile}
	issueStore       = closeStore{capture.LedgerRelPath, issueschema.StatusDirs, 0, func(name string) bool {
		return strings.HasSuffix(name, ".md") && issueFileRe.MatchString(name)
	}}
	issueFileRe = recordid.FilenameNumRe("iss")
)

// treeRecords reads a store's records out of a commit.
func treeRecords(at baseTree, store closeStore) ([]closeRecord, error) {
	entries, err := at.list(store.rel+"/", true)
	if err != nil {
		return nil, fmt.Errorf("reading %s at %s: %w", store.rel, shortSHA(at.sha), err)
	}
	var records []closeRecord
	var objects []string
	budget := 0
	for _, e := range entries {
		bucket, name, ok := strings.Cut(strings.TrimPrefix(e.path, store.rel+"/"), "/")
		if !ok || strings.Contains(name, "/") || !store.reads(name) || !slices.Contains(store.buckets, bucket) {
			continue
		}
		if err := at.readable(e, store.limit); err != nil {
			return nil, fmt.Errorf("reading %s at %s: %w", e.path, shortSHA(at.sha), err)
		}
		records = append(records, closeRecord{rel: e.path, bucket: bucket, name: name})
		objects = append(objects, e.object)
		budget += len(e.object) + 32 + int(e.size)
	}
	got, err := gitutil.CatFileBatch(at.root, objects, budget)
	if err != nil {
		return nil, fmt.Errorf("reading %s at %s: %w", store.rel, shortSHA(at.sha), err)
	}
	for i := range records {
		if got[i].Missing || got[i].Type != "blob" {
			return nil, fmt.Errorf("reading %s at %s: it holds no blob there", records[i].rel, shortSHA(at.sha))
		}
		records[i].content = got[i].Content
	}
	return records, nil
}

// worktreeRecords reads a store's records from the lane's worktree, as the close will.
// odd names one the close could not read.
func worktreeRecords(worktree string, store closeStore) (records []closeRecord, odd string, err error) {
	for _, bucket := range store.buckets {
		dir := filepath.Join(worktree, filepath.FromSlash(store.rel), bucket)
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, "", fmt.Errorf("reading %s/%s in the lane's worktree: %w", store.rel, bucket, err)
		}
		if !info.IsDir() {
			return nil, store.rel + "/" + bucket, nil
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, "", fmt.Errorf("reading %s/%s in the lane's worktree: %w", store.rel, bucket, err)
		}
		for _, e := range entries {
			if e.IsDir() || !store.reads(e.Name()) {
				continue
			}
			rel := store.rel + "/" + bucket + "/" + e.Name()
			info, err := e.Info()
			if err != nil {
				return nil, "", fmt.Errorf("reading %s in the lane's worktree: %w", rel, err)
			}
			if !info.Mode().IsRegular() || info.Size() > store.limit {
				return nil, rel, nil
			}
			body, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				return nil, "", fmt.Errorf("reading %s in the lane's worktree: %w", rel, err)
			}
			records = append(records, closeRecord{rel: rel, bucket: bucket, name: e.Name(), content: string(body)})
		}
	}
	return records, "", nil
}

// closeRefusal says what differs from the judged head, and where.
type closeRefusal func(rel, how string) error

// refuseChangedCloseRecords holds the lane's worktree to the judged head.
func refuseChangedCloseRecords(c Context, lane Lane, closes bool) error {
	refused := func(rel, how string) error {
		return refuse(string(StageLand), "", lane.ID, strconv.Quote(termsafe.Sanitize(rel))+" "+how+" in the lane's worktree, and "+headDecides(c.State),
			"put it back as the judged head has it, removing it if the head holds no such record, in the lane's worktree, then run `abcd implement step` again")
	}
	return judgeCloseRecords(c, lane, closes, refused, func(store closeStore) ([]closeRecord, error) {
		records, odd, err := worktreeRecords(lane.Worktree, store)
		if err == nil && odd != "" {
			return nil, refused(odd, "is not a regular file within its cap")
		}
		return records, err
	})
}

// refuseFoundCloseRecords holds a commit on the judged head to it, one found ("found")
// or one this call made ("made").
func refuseFoundCloseRecords(c Context, lane Lane, tip, which string, closes bool) error {
	refused := func(rel, how string) error {
		return refuse(string(StageLand), "", lane.ID, strconv.Quote(termsafe.Sanitize(rel))+" "+how+" in "+shortSHA(tip)+", the commit "+which+" on the judged head "+shortSHA(lane.HeadSHA)+", and "+headDecides(c.State),
			"restore the branch to the judged head, then run `abcd implement step` again")
	}
	return judgeCloseRecords(c, lane, closes, refused, func(store closeStore) ([]closeRecord, error) {
		return treeRecords(baseTree{root: c.RepoRoot, sha: tip}, store)
	})
}

// headDecides says what the comparison holds to the judged head.
func headDecides(st State) string {
	if st.Issue() != "" {
		return "the judged head decides what the spec and intent stores hold, and an issue's landing moves neither"
	}
	return "the judged head decides what the close ships and what holds it"
}

// judgeCloseRecords reads the spec and intent stores as the judged head and read each
// hold them and refuses any difference a close decides by, so nothing uncommitted
// chooses what it ships or lifts what holds it back. The lane's own spec record may
// stand in either bucket. A closing lane's own intent may stand in planned or shipped,
// where a call a hook refused left it, but in shipped only as the close would have
// moved it: the head holds no hold and no other open spec naming it, and the record
// carries a valid impact. A head holding no record of the spec links only the run's own
// intent. An issue's run has no spec of its own, so every record stands as the head has it.
func judgeCloseRecords(c Context, lane Lane, closes bool, refused closeRefusal, read func(closeStore) ([]closeRecord, error)) error {
	st := c.State
	at := baseTree{root: c.RepoRoot, sha: lane.HeadSHA}
	headSpecs, err := treeRecords(at, specCloseStore)
	if err != nil {
		return err
	}
	workSpecs, err := read(specCloseStore)
	if err != nil {
		return err
	}
	var own []closeRecord
	for _, r := range workSpecs {
		if isSpecRecordOf(r.rel, st.Spec) {
			own = append(own, r)
		}
	}
	want := closeRecord{content: "---\nid: " + st.Spec + "\nintent: " + st.Intent + "\n---\n"}
	var otherSpecs []closeRecord
	for _, r := range headSpecs {
		if isSpecRecordOf(r.rel, st.Spec) {
			want = r
			continue
		}
		otherSpecs = append(otherSpecs, r)
	}
	if st.Spec != "" {
		ownChanged := refused(st.Spec, "changes what it links (its record, or its id:, intent:, intents: or bundle:)")
		if len(own) != 1 || want.closeFacts(specCloseFields) != own[0].closeFacts(specCloseFields) {
			return ownChanged
		}
	}
	others := slices.DeleteFunc(slices.Clone(workSpecs), func(r closeRecord) bool { return isSpecRecordOf(r.rel, st.Spec) })
	if err := refuseRecordDifferences(otherSpecs, others, specCloseFields, nil, nil, refused); err != nil {
		return err
	}

	headIntents, err := treeRecords(at, intentCloseStore)
	if err != nil {
		return err
	}
	workIntents, err := read(intentCloseStore)
	if err != nil {
		return err
	}
	moves := func(r, w closeRecord) bool {
		id := r.field("id")
		if !closes || len(own) != 1 || !own[0].realises(id) || !isCloseBucket(r.bucket) || !isCloseBucket(w.bucket) {
			return false
		}
		if w.bucket != intent.BucketShipped {
			return true
		}
		if _, held := frontmatter.Fields(strings.Split(r.content, "\n"))["held"]; held {
			return false
		}
		if slices.ContainsFunc(otherSpecs, func(o closeRecord) bool { return o.bucket == spec.StatusOpen && o.realises(id) }) {
			return false
		}
		return intent.ShipImpactValid(w.content)
	}
	impact := func(r, w closeRecord) string {
		if intent.ShipImpactValid(r.content) && w.field("impact") != r.field("impact") {
			return "changes the impact: the judged head declares"
		}
		return ""
	}
	return refuseRecordDifferences(headIntents, workIntents, intentCloseFields, moves, impact, refused)
}

// isCloseBucket reports whether a close may find a record of its own in the bucket.
func isCloseBucket(bucket string) bool {
	return bucket == intent.BucketPlanned || bucket == intent.BucketShipped
}

// refuseRecordDifferences holds the records read to the judged head's, by file name:
// none new, none gone, none in another bucket unless moves allows it, each saying the
// same in fields, and none differing as also says.
func refuseRecordDifferences(head, work []closeRecord, fields []string, moves func(r, w closeRecord) bool, also func(r, w closeRecord) string, refused closeRefusal) error {
	at := map[string]closeRecord{}
	for _, r := range work {
		if _, twice := at[r.name]; twice {
			return refused(r.rel, "stands in two buckets")
		}
		at[r.name] = r
	}
	held := map[string]bool{}
	for _, r := range head {
		held[r.name] = true
		w, ok := at[r.name]
		switch {
		case !ok:
			return refused(r.rel, "is gone")
		case w.bucket != r.bucket && (moves == nil || !moves(r, w)):
			return refused(r.rel, "moved to "+w.bucket+"/")
		case w.closeFacts(fields) != r.closeFacts(fields):
			return refused(w.rel, "changes its "+strings.Join(fields, ":, ")+":")
		}
		if also != nil {
			if how := also(r, w); how != "" {
				return refused(w.rel, how)
			}
		}
	}
	for _, r := range work {
		if !held[r.name] {
			return refused(r.rel, "is new")
		}
	}
	return nil
}

// ownSpecUnresolved reads the spec store as the close does, once the worktree agrees
// with the judged head, and says why the head leaves the close no way to read the lane's
// own record: "" when it reads it. What the worktree changed in the store, it settles.
func ownSpecUnresolved(lane Lane, specID string) (string, error) {
	store, err := spec.Load(lane.Worktree)
	if err != nil {
		changed, gerr := pickGit(lane.Worktree, gitutil.StatusArgs("--porcelain", "--", spec.SpecsRelDir)...)
		if gerr != nil {
			return "", fmt.Errorf("reading the lane's worktree: %w", gerr)
		}
		if changed != "" {
			return "", refuse(string(StageLand), "", lane.ID, "the spec store in the lane's worktree could not be read: "+fsutil.RedactHome(err.Error()),
				"settle what the spec store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		return "the spec store cannot be read at the judged head: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())), nil
	}
	if sp, ok := store.Lookup(specID); ok && !isSpecRecordOf(filepath.ToSlash(sp.Path), specID) {
		return strconv.Quote(termsafe.Sanitize(filepath.ToSlash(sp.Path))) + " carries the id of " + specID + " at the judged head, and the close would read it in place of the lane's own record", nil
	}
	return "", nil
}

// ownSpecTwice says why the judged head leaves the lane no one record under its spec's
// number, "" when it has one: which of them stands is no choice for the worktree.
func ownSpecTwice(c Context, lane Lane) (string, error) {
	records, err := treeRecords(baseTree{root: c.RepoRoot, sha: lane.HeadSHA}, specCloseStore)
	if err != nil {
		return "", err
	}
	var holding []string
	for _, r := range records {
		if isSpecRecordOf(r.rel, c.State.Spec) {
			holding = append(holding, strconv.Quote(termsafe.Sanitize(r.rel)))
		}
	}
	if len(holding) > 1 {
		return strings.Join(holding, " and ") + " stand under the number of " + c.State.Spec + " at the judged head, and the close reads only one of them", nil
	}
	return "", nil
}

// ownSpecRestorer returns what writes the lane's own spec record back as it stands now.
// What cannot be read is left: the hand-back's way out names any change it leaves.
func ownSpecRestorer(worktree, specID string) func() {
	nothing := func() {}
	store, err := spec.Load(worktree)
	if err != nil {
		return nothing
	}
	sp, ok := store.Lookup(specID)
	if !ok {
		return nothing
	}
	abs := filepath.Join(worktree, sp.Path)
	before, err := os.ReadFile(abs)
	if err != nil {
		return nothing
	}
	return func() { _ = fsutil.WriteFileAtomicPreserveMode(abs, before) }
}

// ownIntentUnresolved reads the intent store as the close does, once the worktree agrees
// with the judged head, and says why the head leaves the close no one record to read for
// the run's intent: "" when it has one.
func ownIntentUnresolved(lane Lane, id string) (string, error) {
	corpus, err := intent.Load(lane.Worktree)
	if err != nil {
		changed, gerr := pickGit(lane.Worktree, gitutil.StatusArgs("--porcelain", "--", intent.IntentsRelDir)...)
		if gerr != nil {
			return "", fmt.Errorf("reading the lane's worktree: %w", gerr)
		}
		if changed != "" {
			return "", refuse(string(StageLand), "", lane.ID, "the intent store in the lane's worktree could not be read: "+fsutil.RedactHome(err.Error()),
				"settle what the intent store names in the lane's worktree and leave it uncommitted, then run `abcd implement step` again")
		}
		return "the intent store cannot be read at the judged head: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())), nil
	}
	var holding []string
	for _, it := range corpus.Intents {
		if recordid.SameID(it.ID, id) {
			holding = append(holding, strconv.Quote(termsafe.Sanitize(filepath.ToSlash(it.Path))))
		}
	}
	if len(holding) > 1 {
		return strings.Join(holding, " and ") + " carry the id of " + id + " at the judged head, and the close reads only one of them", nil
	}
	return "", nil
}

// closeHandBack hands the lane back for what the judged head holds against its close:
// no edit in the worktree may settle that, and a lane takes a new head only from a
// sibling's landing.
func closeHandBack(c Context, lane Lane, why string) Outcome {
	st := c.State
	var others []string
	for _, l := range st.Lanes {
		if l.ID != lane.ID && l.Stage != StageDone && l.Stage != StageHandedBack && l.Stage != StageDiscarded {
			others = append(others, l.ID)
		}
	}
	if !ValidRunID(st.RunID) || !ValidLaneID(lane.ID) {
		return Outcome{HandBack: &HandBack{Kind: HandBackStuck, Reason: why,
			Home: "a person: the judged head holds this, and the run's state names a lane the loop did not open, so restore the run's state file"}}
	}
	then := "remove the run's directory " + runRel(st.RunID)
	if len(others) > 0 {
		then = "once `abcd implement status` shows " + strings.Join(others, ", ") + " finished or decided, " + then
	}
	// What a person pastes comes from the ids the loop validates, as the lane's branch did.
	name := st.RunID + "-" + lane.ID
	branch := BranchPrefix + name
	return Outcome{HandBack: &HandBack{Kind: HandBackStuck, Reason: why,
		Home: "a person: the judged head holds this, and this lane takes no new head from the default branch. To keep the lane's commits, save its branch " + branch + " first with `git tag saved-" + name + " " + branch +
			"`: the discard deletes that branch and every commit on it not pushed, and removing the run's directory deletes the record naming them. Then settle it on the default branch, put back anything `git status` shows uncommitted in the lane's worktree, discard the lane with `abcd implement step --run " +
			st.RunID + " --discard " + lane.ID + "`, and " + then + " and build " + st.Intent + " again"}}
}

// recordStores are the stores whose records the landing moves, and where its remedies
// ask for an uncommitted edit.
var recordStores = []closeStore{specCloseStore, intentCloseStore, issueStore}

// storeRecord places a repository-relative path as a record a store reads, directly in
// one of its buckets.
func storeRecord(path string) (store closeStore, bucket, name string, ok bool) {
	for _, st := range recordStores {
		rest, in := strings.CutPrefix(path, st.rel+"/")
		if !in {
			continue
		}
		b, n, in := strings.Cut(rest, "/")
		if in && !strings.Contains(n, "/") && slices.Contains(st.buckets, b) && st.reads(n) {
			return st, b, n, true
		}
	}
	return closeStore{}, "", "", false
}

// strayRule is what the landing commits, in the record stores' modes and outside them.
const strayRule = "the landing commits a record a store reads only with the mode its writes give it, an issue record it does not resolve only as the repoint of its own moves rewrites it or as resolved from open/ when an intent it ships names it in related_issues, and outside the record stores only the links its own moves repointed"

// strayRefusal names a change the landing does not commit, and how to take it out.
func strayRefusal(lane Lane, why string) error {
	return refuse(string(StageLand), "", lane.ID, "the lane's worktree holds the uncommitted "+why+", and "+strayRule,
		"remove it, or put it back as the judged head has it, in the lane's worktree (the landing repoints its own links itself, lands only what was validated, and a commit moves the branch off that head), then run `abcd implement step` again")
}

// stagedRawArgs is git's list of what the index changes against head, one form for
// every judgement to read. Each caller runs it through pickGitAsStored or
// pickGitIndexAsStored, so head's tree is the one its commit stores.
func stagedRawArgs(head string) []string {
	return []string{"diff", "--cached", "--raw", "--no-renames", "--no-abbrev", "--no-ext-diff", "--ignore-submodules=none", "-z", head, "--"}
}

// strayChanges judges the lane's worktree as `git add` would stage it, on a copy of the
// lane's index, so the lane's own index and its flags stay as they are and the person's
// filters and ignore files read the tree. "" when nothing in it stops the landing.
func strayChanges(st State, lane Lane, filing *capFiling) (string, error) {
	wt := lane.Worktree
	own, err := pickGit(wt, "rev-parse", "--git-path", "index")
	if err != nil {
		return "", err
	}
	own = strings.TrimRight(own, "\n")
	if !filepath.IsAbs(own) {
		own = filepath.Join(wt, own)
	}
	data, err := os.ReadFile(own)
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "abcd-land-index-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	index := filepath.Join(tmp, "index")
	if err := os.WriteFile(index, data, 0o600); err != nil {
		return "", err
	}
	if _, err := addAllGitIndex(wt, index, "."); err != nil {
		return "", err
	}
	if _, err := pickGitIndex(wt, index, "reset", "-q", "--", TierRelDir); err != nil {
		return "", err
	}
	raw, err := pickGitIndexAsStored(wt, index, stagedRawArgs(lane.HeadSHA)...)
	if err != nil {
		return "", err
	}
	return judgeLandingDiff(wt, st, lane, raw, filing)
}

// parseRawDiff reads git's raw NUL-separated list of changes.
func parseRawDiff(raw string) ([]rawEntry, error) {
	if raw == "" {
		return nil, nil
	}
	fields := strings.Split(strings.TrimSuffix(raw, "\x00"), "\x00")
	if len(fields)%2 != 0 {
		return nil, fmt.Errorf("git's list of what the landing changes does not parse")
	}
	var entries []rawEntry
	for i := 0; i < len(fields); i += 2 {
		f := strings.Fields(fields[i])
		if len(f) != 5 {
			return nil, fmt.Errorf("git's list of what the landing changes does not parse")
		}
		entries = append(entries, rawEntry{oldMode: strings.TrimPrefix(f[0], ":"), newMode: f[1], oldObject: f[2], newObject: f[3], status: f[4], path: fields[i+1]})
	}
	return entries, nil
}

// landingDiff reads what the landing would commit: the moves of the landing's own records
// the list holds, each entry to be held to the repoint's rewrite (one outside what a store
// reads, or a change to an issue record the landing does not resolve), and the first entry
// the landing does not write, "" when none is. That is a record whose mode no write of the
// landing's gives it, or an issue record the landing does not resolve that is added,
// removed or moved, unless it moves from open/ to resolved/ and named lists it: the issues
// an intent the close ships names in related_issues at the judged head, which the close's
// check on what it ships lets the lane's worktree resolve for the landing to commit. Each
// such resolution is returned as its pair of entries, the record leaving open/ and the
// record standing in resolved/, for the caller to hold to what a resolve writes
// (resolvedAsWritten).
func landingDiff(st State, lane Lane, raw string, named []string) ([]relink.Move, []rawEntry, [][2]rawEntry, []rawEntry, string, error) {
	entries, err := parseRawDiff(raw)
	if err != nil {
		return nil, nil, nil, nil, "", err
	}
	from, to, left := map[string]string{}, map[string]string{}, map[string]string{}
	resolvedFrom, resolvedTo := map[string]rawEntry{}, map[string]rawEntry{}
	var resolutions [][2]rawEntry
	var outside, adds []rawEntry
	for _, e := range entries {
		store, bucket, name, ok := storeRecord(e.path)
		if !ok {
			outside = append(outside, e)
			continue
		}
		key := store.rel + "/" + name
		if e.status == "D" {
			left[key] = e.oldMode
		}
		if !ownMovedRecord(st, lane, store, name) {
			if store.rel != issueStore.rel {
				continue
			}
			switch {
			case e.status == "M":
				outside = append(outside, e)
			case e.status == "D" && bucket == string(capture.StateOpen) && namesIssueRecord(named, name):
				resolvedFrom[key] = e
			case e.status == "A" && bucket == string(capture.StateResolved) && namesIssueRecord(named, name):
				resolvedTo[key] = e
			case e.status == "A" && bucket == string(capture.StateOpen):
				// A record new to open/: one the landing files for a finding left at the
				// fix-round cap, as the caller judges (filedAdds), unless it moved there.
				adds = append(adds, e)
			default:
				return nil, nil, nil, nil, e.path, nil
			}
			continue
		}
		switch e.status {
		case "D":
			from[key] = e.path
		case "A":
			to[key] = e.path
		}
	}
	for _, e := range adds {
		if _, _, name, _ := storeRecord(e.path); left[issueStore.rel+"/"+name] != "" {
			return nil, nil, nil, nil, e.path, nil
		}
	}
	// A resolution the lane's worktree made is one move: its record leaves open/ and
	// stands in resolved/, so either half alone is no resolution. The list's order picks
	// which path a refusal names.
	for _, e := range entries {
		store, _, name, ok := storeRecord(e.path)
		if !ok || store.rel != issueStore.rel {
			continue
		}
		key := store.rel + "/" + name
		was, gone := resolvedFrom[key]
		reached, came := resolvedTo[key]
		switch {
		case !gone && !came:
			continue
		case !gone || !came:
			return nil, nil, nil, nil, e.path, nil
		}
		if _, seen := from[key]; !seen {
			resolutions = append(resolutions, [2]rawEntry{was, reached})
		}
		from[key], to[key] = was.path, reached.path
	}
	for _, e := range entries {
		store, _, name, ok := storeRecord(e.path)
		if !ok || e.status == "D" {
			continue
		}
		had := e.oldMode
		if e.status == "A" {
			had = left[store.rel+"/"+name]
		}
		if !recordModeHolds(e.newMode, had) {
			return nil, nil, nil, nil, e.path, nil
		}
	}
	var moves []relink.Move
	for key, was := range from {
		if reached, ok := to[key]; ok {
			moves = append(moves, relink.Move{From: was, To: reached})
		}
	}
	return moves, outside, resolutions, adds, "", nil
}

// resolveFields are the frontmatter keys a resolve sets (capture.Resolve): its note, the
// impact, the release that already carried the work, its provenance, and the production
// mode it restamps.
var resolveFields = map[string]bool{"resolution": true, "impact": true, "shipped_in": true, "resolved_by": true, "production_mode": true}

// resolvedAsWritten reports whether added, the record a resolution stands at addedRel in
// resolved/, is what a resolve writes over removed, the record it took out of open/ at
// removedRel, with the repoint of moves replayed over it: a record valid for resolved/
// whose frontmatter is the open record's line for line but for the keys a resolve sets,
// and whose body is the open record's, or that body with one grounds entry appended as a
// resolve appends its grounds.
func resolvedAsWritten(removedRel, removed, addedRel, added string, moves []relink.Move) bool {
	fm, _, err := issuerecord.Parse(added)
	if err != nil || issuerecord.ValidateStrict(fm) != nil ||
		issuerecord.ValidateInvariants(fm, string(capture.StateResolved), addedRel) != nil {
		return false
	}
	want := relink.Rewritten(removedRel, removed, moves)
	wantHead, wantBody := frontmatter.Split(want)
	head, body := frontmatter.Split(added)
	if wantHead == "" || !slices.Equal(unresolvedLines(wantHead), unresolvedLines(head)) {
		return false
	}
	if body == wantBody {
		return true
	}
	entries := grounds.ParseSection(added)
	if len(entries) != len(grounds.ParseSection(want))+1 {
		return false
	}
	appended, err := grounds.AppendToRecord(want, entries[len(entries)-1])
	if err != nil {
		return false
	}
	_, appendedBody := frontmatter.Split(appended)
	return body == appendedBody
}

// unresolvedLines are a record's frontmatter lines less each top-level key a resolve sets
// (resolveFields) and the indented lines that continue it.
func unresolvedLines(head string) []string {
	var out []string
	skipping := false
	for _, ln := range strings.SplitAfter(head, "\n") {
		if strings.HasPrefix(ln, " ") || strings.HasPrefix(ln, "\t") {
			if !skipping {
				out = append(out, ln)
			}
			continue
		}
		key, _, found := strings.Cut(ln, ":")
		skipping = found && resolveFields[strings.TrimSpace(key)]
		if !skipping {
			out = append(out, ln)
		}
	}
	return out
}

// recordModeHolds reports whether a record's mode is one a store's write gives it: an
// ordinary file, or the executable bit it already had, which a move and a write that
// preserves the mode both keep.
func recordModeHolds(mode, had string) bool {
	return mode == "100644" || (mode == "100755" && had == "100755")
}

// standingMoves are the moves the judged head already holds of the records this landing
// repoints for: a close and a resolution repoint for a record standing moved, whichever
// commit moved it. A move whose source the head still holds is none, as a repoint reads it.
func standingMoves(repo string, st State, lane Lane) ([]relink.Move, error) {
	at := baseTree{root: repo, sha: lane.HeadSHA}
	var moves []relink.Move
	add := func(from, to string) error {
		held, err := at.list(from, false)
		if err != nil {
			return err
		}
		if len(held) == 0 {
			moves = append(moves, relink.Move{From: from, To: to})
		}
		return nil
	}
	if lane.Landing != nil && lane.Landing.Closes {
		specs, err := treeRecords(at, specCloseStore)
		if err != nil {
			return nil, err
		}
		for _, r := range specs {
			if !isSpecRecordOf(r.rel, st.Spec) {
				continue
			}
			if r.bucket == spec.StatusClosed {
				if err := add(spec.SpecsRelDir+"/"+spec.StatusOpen+"/"+r.name, r.rel); err != nil {
					return nil, err
				}
			}
			intents, err := treeRecords(at, intentCloseStore)
			if err != nil {
				return nil, err
			}
			for _, m := range r.closeMembers(intents) {
				if m.bucket != intent.BucketShipped {
					continue
				}
				if err := add(intent.IntentsRelDir+"/"+intent.BucketPlanned+"/"+m.name, m.rel); err != nil {
					return nil, err
				}
			}
		}
	}
	if len(lane.Resolves) > 0 {
		resolved, err := at.list(capture.LedgerRelPath+"/"+string(capture.StateResolved)+"/", false)
		if err != nil {
			return nil, err
		}
		for _, e := range resolved {
			name := e.path[strings.LastIndex(e.path, "/")+1:]
			if !slices.ContainsFunc(lane.Resolves, func(r Resolution) bool { return strings.HasPrefix(name, r.Issue+"-") }) {
				continue
			}
			if err := add(capture.LedgerRelPath+"/"+string(capture.StateOpen)+"/"+name, e.path); err != nil {
				return nil, err
			}
		}
	}
	return moves, nil
}

// rawEntry is one line of git's raw diff.
type rawEntry struct {
	oldMode, newMode, oldObject, newObject, status, path string
}

// judgeLandingDiff judges one list of what the landing would commit against the judged
// head: a record a store reads is the reader's in what it says and keeps a mode its writes
// give it, and any other path must keep its mode and hold exactly what the repoint of the
// landing's own moves writes over the head's file, those in this same list and those the
// head already holds. It says which path fails, "" when none does. Everything it needs is
// in the list and the object store, so a call after a refusal or a kill reads the same
// answer.
func judgeLandingDiff(repo string, st State, lane Lane, raw string, filing *capFiling) (string, error) {
	named, err := shippedIssues(repo, st, lane)
	if err != nil {
		return "", err
	}
	moves, outside, resolutions, adds, odd, err := landingDiff(st, lane, raw, named)
	if err != nil {
		return "", err
	}
	if odd != "" {
		return strconv.Quote(termsafe.Sanitize(odd)), nil
	}
	// A record new to open/ is the landing's only as the filing of a finding the lane
	// left at the fix-round cap (capdefer.go).
	if _, odd, err := filedAdds(repo, filing, adds); err != nil {
		return "", err
	} else if odd != "" {
		return strconv.Quote(termsafe.Sanitize(odd)), nil
	}
	if len(outside) > 0 || len(resolutions) > 0 {
		standing, err := standingMoves(repo, st, lane)
		if err != nil {
			return "", err
		}
		moves = append(moves, standing...)
	}
	for _, e := range outside {
		says := strconv.Quote(termsafe.Sanitize(e.path))
		if e.status != "M" || e.oldMode != e.newMode || (e.newMode != "100644" && e.newMode != "100755") {
			return says, nil
		}
		blobs, err := gitutil.CatFileBatch(repo, []string{e.oldObject, e.newObject}, 2*(maxRepointedBytes+256))
		if err != nil || len(blobs) != 2 || blobs[0].Missing || blobs[1].Missing {
			return says, nil
		}
		if blobs[1].Content != relink.Rewritten(e.path, blobs[0].Content, moves) {
			return says, nil
		}
	}
	// A resolution the lane's worktree made of an issue a shipped intent names is held to
	// what a resolve writes over the record it took out of open/.
	for _, r := range resolutions {
		says := strconv.Quote(termsafe.Sanitize(r[1].path))
		blobs, err := gitutil.CatFileBatch(repo, []string{r[0].oldObject, r[1].newObject}, 2*(maxRepointedBytes+256))
		if err != nil || len(blobs) != 2 || blobs[0].Missing || blobs[1].Missing {
			return says, nil
		}
		if !resolvedAsWritten(r[0].path, blobs[0].Content, r[1].path, blobs[1].Content, moves) {
			return says, nil
		}
	}
	return "", nil
}

// foundCommitLacks says what of the landing's own a commit found on its judged head does
// not hold, "" when it holds it all: the lane's moves, its step's mark, the audit on the
// intent's record and the trailers the landing writes. Such a commit is the landing's
// records, and any other leaves its close and resolutions unrun. raw is git's list of what
// it changes.
func foundCommitLacks(c Context, lane Lane, tip, raw string, filing *capFiling) (string, error) {
	st, ld := c.State, lane.Landing
	// Only a landing that moves no spec record may change no file: one with nothing to
	// move, or one whose resolutions the branch already held, each checked below.
	if raw == "" && (ld.Closes || ld.MarkStep > 0 || ld.SpecSettled) {
		return "any change", nil
	}
	at := baseTree{root: c.RepoRoot, sha: tip}
	specs, err := treeRecords(at, specCloseStore)
	if err != nil {
		return "", err
	}
	var own *closeRecord
	for i := range specs {
		if isSpecRecordOf(specs[i].rel, st.Spec) {
			own = &specs[i]
		}
	}
	if (ld.Closes || ld.MarkStep > 0) && own == nil {
		return "the record of " + st.Spec, nil
	}
	if ld.Closes && own.bucket != spec.StatusClosed {
		return "the close of " + st.Spec, nil
	}
	if ld.MarkStep > 0 {
		steps, err := spec.ParseSteps(own.content)
		if err != nil || ld.MarkStep > len(steps) || steps[ld.MarkStep-1].Landed != shortSHA(lane.HeadSHA) {
			return fmt.Sprintf("the mark of step %d", ld.MarkStep), nil
		}
	}
	delivers := false
	if ld.Closes {
		intents, err := treeRecords(at, intentCloseStore)
		if err != nil {
			return "", err
		}
		members := own.closeMembers(intents)
		for _, r := range members {
			id := r.field("id")
			kept := slices.ContainsFunc(specs, func(o closeRecord) bool { return o.bucket == spec.StatusOpen && o.realises(id) })
			if !kept && r.bucket != intent.BucketShipped {
				return "the move of " + termsafe.Sanitize(id) + " to shipped/", nil
			}
		}
		delivers = len(members) > 0 && members[0].bucket == intent.BucketShipped
		verdict, err := passingVerdict(c, lane)
		if err != nil {
			return "the audit on the record of " + st.Intent + ", whose verdict cannot be read as the loop recorded it", nil
		}
		holds := false
		for _, r := range intents {
			if !recordid.SameID(r.field("id"), st.Intent) {
				continue
			}
			on, err := intent.VerdictOnRecord(lane.Worktree, st.Intent, r.content, verdict)
			if err != nil {
				return "", fmt.Errorf("reading the audit on %s: %w", st.Intent, err)
			}
			holds = holds || on
		}
		if !holds {
			return "the audit on the record of " + st.Intent, nil
		}
	}
	if len(lane.Resolves) > 0 {
		resolved, err := at.list(capture.LedgerRelPath+"/"+string(capture.StateResolved)+"/", false)
		if err != nil {
			return "", err
		}
		judged := baseTree{root: c.RepoRoot, sha: lane.HeadSHA}
		for _, r := range lane.Resolves {
			i := slices.IndexFunc(resolved, func(e baseEntry) bool {
				name := e.path[strings.LastIndex(e.path, "/")+1:]
				return strings.HasPrefix(name, r.Issue+"-") || name == r.Issue+".md"
			})
			if i < 0 {
				return "the issue " + r.Issue + " resolved", nil
			}
			// A record the commit resolves, rather than one the judged head held
			// resolved already, names the commit the lane's resolution does.
			if was, ok, err := judged.file(resolved[i].path); err != nil {
				return "", err
			} else if ok && was.object == resolved[i].object {
				continue
			}
			text, err := at.blob(resolved[i], issueschema.RecordReadLimit)
			if err != nil {
				return "", err
			}
			if resolvedByCommit(string(text)) != r.Commit {
				return "the stamp of " + shortSHA(r.Commit) + ", the lane's fix, on the record of " + r.Issue, nil
			}
		}
	}
	if lacks, err := filingLacks(c.RepoRoot, filing, raw); err != nil || lacks != "" {
		return lacks, err
	}
	return foundTrailersLack(c, lane, tip, raw, delivers, filing)
}

// foundTrailersLack says which trailers a commit found on the judged head lacks, "" when
// the ones it carries are the ones the landing writes: its delivery, each resolution and
// its disclosure, which is abcd's only on a commit of the mark alone.
func foundTrailersLack(c Context, lane Lane, tip, raw string, delivers bool, filing *capFiling) (string, error) {
	st, ld := c.State, lane.Landing
	var want []string
	if delivers {
		want = append(want, "Delivers: "+st.Intent)
	}
	want = append(want, resolutionTrailers(st, lane)...)
	composed := !ld.Closes && len(lane.Resolves) == 0 && !ld.SpecSettled && filing == nil
	if composed && raw != "" {
		only, err := rawOnlyTheMark(c.RepoRoot, st.Spec, raw, shortSHA(lane.HeadSHA))
		if err != nil {
			return "", err
		}
		// As landRecords judges it: a mark is abcd's only when the landing writes it.
		composed = only && ld.MarkStep > 0
	}
	if composed {
		want = append(want, composedAssistedBy())
	} else {
		assisted, gap := landingAssisted(lane, filing)
		if gap != "" {
			return "a model to disclose: " + gap, nil
		}
		want = append(want, assisted...)
	}
	slices.Sort(want)
	want = slices.Compact(want)
	msg, err := gitutil.RunCappedAsStored(c.RepoRoot, maxGitOutput, "log", "-1", "--format=%B", tip, "--")
	if err != nil {
		return "", fmt.Errorf("reading the message of %s: %w", shortSHA(tip), err)
	}
	if !slices.Equal(landingTrailers(msg), want) {
		return "the landing's trailers (" + termsafe.Sanitize(strings.Join(want, ", ")) + ")", nil
	}
	// landingTrailers reads a line wherever it stands; the admission counts only
	// in the trailer block, read through the grammar that wrote it.
	if a := st.Admitted; a != nil {
		if got, ok := landings.ParseAdmitted(msg); !ok || got.Kind != a.Kind || got.Record != a.Record {
			return "its admission (" + termsafe.Sanitize(a.Trailer()) + ") in its trailer block", nil
		}
	}
	// A commit under abcd's label carries text abcd composed and nothing else, so
	// its whole message is the one the run's state decides, not its trailers alone.
	if composed {
		norm := func(s string) string { return strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n") }
		if norm(msg) != norm(composedRecordsMessage(st, lane)) {
			return "the message abcd composes for it under its own label", nil
		}
	}
	return "", nil
}

// landingTrailerRe is a line git or a gate could read as one of the trailers the landing
// writes.
var landingTrailerRe = regexp.MustCompile(`(?i)^(admitted-by|assisted-by|delivers|refs|resolves)\s*:`)

// landingTrailers lists a commit message's lines of those trailers, wherever in it they
// stand and with a folded value unfolded, sorted and without repeats.
func landingTrailers(msg string) []string {
	var out []string
	folding := false
	for line := range strings.SplitSeq(msg, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case landingTrailerRe.MatchString(trimmed):
			out = append(out, trimmed)
			folding = true
		case folding && trimmed != "" && (line[0] == ' ' || line[0] == '\t'):
			out[len(out)-1] += " " + trimmed
		default:
			folding = false
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// rawOnlyTheMark is stagedOnlyTheMark over git's raw list of what a commit changes.
func rawOnlyTheMark(repo, specID, raw, mark string) (bool, error) {
	entries, err := parseRawDiff(raw)
	if err != nil {
		return false, err
	}
	if len(entries) != 1 || entries[0].status != "M" || entries[0].oldMode != entries[0].newMode || !isSpecRecordOf(entries[0].path, specID) {
		return false, nil
	}
	return addsOnlyTheMark(repo, entries[0].oldObject, entries[0].newObject, mark)
}

// maxRepointedBytes bounds the read of a file the landing's moves repointed; a repoint
// reads no larger a file.
const maxRepointedBytes = 4 << 20

// ownMovedRecord reports whether the landing moves this record of the store: its own
// spec, an intent a close ships (the comparison holds which), or an issue it resolves.
func ownMovedRecord(st State, lane Lane, store closeStore, name string) bool {
	switch store.rel {
	case spec.SpecsRelDir:
		id, ok := spec.RecordFileID(name)
		return ok && recordid.SameID(id, st.Spec)
	case intent.IntentsRelDir:
		return lane.Landing != nil && lane.Landing.Closes
	default:
		return slices.ContainsFunc(lane.Resolves, func(r Resolution) bool {
			return strings.HasPrefix(name, r.Issue+"-") || name == r.Issue+".md"
		})
	}
}

// namesIssueRecord reports whether an issue store's file name is the record of one of
// ids, read by the id its name carries.
func namesIssueRecord(ids []string, name string) bool {
	id, _, ok := recordid.SplitRecordFilename("iss", name)
	return ok && slices.ContainsFunc(ids, func(n string) bool { return recordid.SameID(n, id) })
}

// shippedIssues are the issues the intents a closing lane's close ships name in
// related_issues, as the judged head holds them: the close's own spec record's members,
// or the run's intent where the head holds no record of the spec. A lane that does not
// close ships none.
func shippedIssues(repo string, st State, lane Lane) ([]string, error) {
	if lane.Landing == nil || !lane.Landing.Closes {
		return nil, nil
	}
	at := baseTree{root: repo, sha: lane.HeadSHA}
	specs, err := treeRecords(at, specCloseStore)
	if err != nil {
		return nil, err
	}
	intents, err := treeRecords(at, intentCloseStore)
	if err != nil {
		return nil, err
	}
	var members []closeRecord
	ownSpec := false
	for _, r := range specs {
		if isSpecRecordOf(r.rel, st.Spec) {
			ownSpec = true
			members = append(members, r.closeMembers(intents)...)
		}
	}
	if !ownSpec {
		for _, r := range intents {
			if recordid.SameID(r.field("id"), st.Intent) {
				members = append(members, r)
			}
		}
	}
	var named []string
	for _, m := range members {
		if v := m.field(intent.RelatedIssuesKey); !frontmatter.IsNull(v) {
			named = append(named, frontmatter.StringList(v)...)
		}
	}
	return named, nil
}

// recordsRoundWanted reports whether the lane's head is a records commit no round has
// read and the mode is auto, where the receipt that arms a head rests on a pair that
// read it. It reads the default branch as last fetched and opens no connection: the
// push's own fence says what a lost origin means, and a mode changed since is read at
// the arming, where a head no pair read is left open.
func recordsRoundWanted(c Context, lane Lane) (bool, error) {
	if !lane.recordsRoundDue() {
		return false, nil
	}
	def, err := defaultBranch(c, lane)
	if err != nil {
		return false, err
	}
	tip, err := gitutil.Run(c.RepoRoot, "rev-parse", "--verify", "--quiet", Remote+"/"+def+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(tip) {
		return false, nil
	}
	roots, _ := layered.RootsFor(c.RepoRoot)
	return landing.AutoAt(roots, c.RepoRoot, tip, Remote+"/"+def), nil
}

// recordsParked says why the lane's records commit goes to a person rather than to a
// round, "" when it does not: it moves an issue's record the full round was not told of,
// as that round's own state keeps what it was shown, or it holds more than records
// (landing.RecordsCommitShape). It holds only on the lane's head.
func recordsParked(c Context, lane Lane) string {
	if lane.Landing == nil || lane.Landing.Records == "" || lane.Landing.Records != lane.HeadSHA || len(lane.Validation) == 0 {
		return ""
	}
	last := lane.Validation[len(lane.Validation)-1]
	if last.HeadSHA == lane.HeadSHA {
		return ""
	}
	// The records the landing filed for the findings left at the fix-round cap are its
	// own, as the resolutions the full round was shown are.
	issues := last.ResolvesShown
	filing, err := capFilingOf(c, lane)
	if err == nil && filing != nil {
		var filed []string
		if filed, err = filedIDs(c.RepoRoot, filing, last.HeadSHA, lane.HeadSHA); err == nil {
			issues = append(slices.Clone(issues), filed...)
		}
	}
	if err != nil {
		return termsafe.Sanitize(fsutil.RedactHome(err.Error()))
	}
	why, err := landing.RecordsCommitShape(c.RepoRoot, last.HeadSHA, lane.HeadSHA, issues)
	if err != nil {
		return termsafe.Sanitize(fsutil.RedactHome(err.Error()))
	}
	return termsafe.Sanitize(why)
}

// recordsRoundDue reports whether the lane's head is the landing's records commit and
// its latest round read another head.
func (l Lane) recordsRoundDue() bool {
	n := len(l.Validation)
	return n > 0 && l.Landing != nil && l.Landing.Records != "" && l.Landing.Records == l.HeadSHA && l.Validation[n-1].HeadSHA != l.HeadSHA
}

// pastRecords reports whether the landing's records commit is made on the lane, so
// its head is the records commit or a head past it.
func (l Lane) pastRecords() bool {
	return l.Landing != nil && l.Landing.RecordsDone && l.Landing.Records != ""
}

// readsRecords reports whether r is the round that reads the landing's records commit.
func (l Lane) readsRecords(r ValidationRound) bool {
	return l.Landing != nil && l.Landing.Records != "" && r.HeadSHA == l.Landing.Records
}

// recordsBase is the head the round before the records commit judged.
func (l Lane) recordsBase(r ValidationRound) string {
	for i := len(l.Validation) - 1; i >= 0; i-- {
		if h := l.Validation[i].HeadSHA; h != r.HeadSHA {
			return h
		}
	}
	return diffBase(l)
}

// What a full round is told of the resolutions its lane declares: the heading,
// and abcd's own sentence on how to judge them.
const (
	resolutionsHeading = "## What the landing will record as resolved"
	resolutionsAsk     = "The lane's receipts declare each of these fixed, and the landing may resolve these and no others. Judge each: a commit that does not fix its issue is a finding, whoever's record it is."
)

// resolutionsList is each issue the lane's receipts declare fixed, by which
// commit and in the implementer's words. "" for a lane that declares none, and
// for the records round.
func resolutionsList(lane Lane, r ValidationRound) string {
	if len(lane.Resolves) == 0 || lane.readsRecords(r) {
		return ""
	}
	var b strings.Builder
	for _, res := range lane.Resolves {
		fmt.Fprintf(&b, "- %s, by %s: %s\n", res.Issue, shortSHA(res.Commit), termsafe.Sanitize(res.Note))
	}
	return b.String()
}

// resolutionsSection is the part of a full round's brief that asks it to judge
// resolutionsList, which the landing then records as resolved. "" where the
// list is.
func resolutionsSection(lane Lane, r ValidationRound) string {
	list := resolutionsList(lane, r)
	if list == "" {
		return ""
	}
	return resolutionsHeading + "\n\n" + resolutionsAsk + "\n\n" + fenced("text", list) + "\n\n"
}

// recordsRoundScope is what a round over the records commit is told to read.
func recordsRoundScope(base, head string) string {
	return fmt.Sprintf("## This round reads the landing's records commit alone\n\n"+
		"The lane's own change passed its full round at `%s`, which judged each resolution its receipt declared. Read only `%s..%s` (`git "+readerDiff+" %s..%s`), the commit the landing added on it; this should take a couple of minutes, so do not read the lane again or judge the fix again. "+
		"Judge the records' text against what the lane says it did: each resolution's note, impact and grounds, and the folder each record lands in. "+
		"This commit normally holds records and link rewrites, and anything else in it is a finding. "+
		"It can also carry a change to the lane's own spec, left in its worktree for the landing: a change to that spec beyond its `- landed:` line and its folder must be named and justified in your verdict, or it is a finding. "+
		"A verdict that does not pass parks the lane for a person; no fix round follows.\n\n", base, base, head, base, head)
}

// pastRecordsScope tells a reviewer of a head past the landing's records
// commit (a preflight's fix round, and every round after it) what that commit
// already settles and what the round takes no audit for: the records commit
// ships the intent or resolves the issues it names, so no auditor judges the
// delivery again, and the reviewers are what stands between the fix and a
// delivery it quietly weakens.
func pastRecordsScope(records string) string {
	return fmt.Sprintf("## This round reads a head past the landing's records commit\n\n"+
		"The lane's head is past the landing's records commit `%s`, which records the delivery (the intent shipped, or the issues resolved) and must stay below every commit on top of it. "+
		"This round takes no intent audit, since the records commit already records what was delivered; so a change on top of it that removes or weakens delivered behaviour, or a test of it, is a finding, "+
		"and so is any change to the records commit itself or to the records it files.\n\n", records)
}

// bareClaudeRe is a bare Claude model id, which takes the Claude vendor prefix.
// A value already in the vendor form the attribution gate takes is judged by
// assistedby.IsModelValue, the gate's TRAILER_RE in its one Go home.
var bareClaudeRe = regexp.MustCompile(`^claude-[A-Za-z0-9._-]+(\[[A-Za-z0-9._-]+\])?$`)

// assistedByTrailers are the records commit's Assisted-by: trailers, one per
// distinct model the lane's receipts reported, in the order first reported.
// Every receipt's runner may have composed text the commit carries, so a
// receipt that reports no model, or one in no form the trailer takes, is a gap
// named in the returned description, and no trailers are returned; a lane with
// no receipt at all is a gap too. So is a receipt naming abcd as its model: the
// abcd label says abcd composed the text from record facts (ruling PC1), which
// is never true of a runner's prose. The model is the runner's report, which the
// binary cannot verify: a refused value is described, never quoted.
func assistedByTrailers(rs []ReceiptRecord) ([]string, string) {
	if len(rs) == 0 {
		return nil, "the lane has no implementer's receipt to report a model"
	}
	var out []string
	for i, r := range rs {
		v, problem := modelTrailer(r.Model)
		if problem != "" {
			return nil, fmt.Sprintf("receipt %d (%s) %s", i+1, r.Receipt, problem)
		}
		if t := "Assisted-by: " + v; !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out, ""
}

// modelTrailer is the Assisted-by: value a receipt's model names, or, when it
// names none, what is wrong with it: no model, abcd's own label, or a value in
// no form the trailer takes (described, never quoted).
func modelTrailer(model string) (string, string) {
	switch {
	case model == "":
		return "", "reports no model"
	case assistedby.NamesAbcd(model):
		return "", "reports abcd as its model, a label reserved for text abcd composes from record facts"
	case bareClaudeRe.MatchString(model):
		return "Claude:" + model, ""
	case assistedby.IsModelValue(model):
		return model, ""
	}
	return "", "reports a model in no form the trailer takes (" + termsafe.DescribeRefused(model) + ")"
}

// nameable reports whether model is one the trailer can name.
func nameable(model string) bool {
	_, problem := modelTrailer(model)
	return problem == ""
}

// rereadModels replaces the model of each receipt the lane recorded with none
// the trailer can name (iss-2611012309408370): with the model the runner that
// ran it reported, when that one is nameable, else with the model the receipt
// file the record points at reports, read again, when that one is nameable and
// differs. So a receipt corrected after it verified reaches the landing without
// anyone editing the run's state. Only the model is taken from the file;
// everything else stays as it verified. It returns the run log's note naming
// each receipt it changed, "" when it changed none; a receipt it could not
// mend is still refused by assistedByTrailers.
//
// A model taken so is a writer of the lane as its trailer names it, and is
// held to the lane's reviewers as one learned late (resettleWriters): the
// writers each reviewer records are recomputed in the same change, and where
// a reviewer is no longer another model than every writer, its review no
// longer counts and the lane is handed back as stuck, hb carrying why.
func rereadModels(c Context, lane *Lane) (string, *HandBack) {
	before := *lane
	lane.Receipts = slices.Clone(lane.Receipts)
	var filled []string
	var root *os.Root
	defer func() {
		if root != nil {
			root.Close()
		}
	}()
	for i := range lane.Receipts {
		r := &lane.Receipts[i]
		if nameable(r.Model) {
			continue
		}
		if r.Route != nil && r.Route.Model != "" && plainWritten(r.Route.Model) && nameable(r.Route.Model) {
			r.Named = keptName(*r)
			r.Model = r.Route.Model
			filled = append(filled, r.Receipt+" from the route that ran it")
			continue
		}
		if root == nil {
			var err error
			if root, err = os.OpenRoot(c.RepoRoot); err != nil {
				break
			}
		}
		rc, err := readReceipt(c.RepoRoot, root, r.Receipt, lane.ID)
		if err != nil || rc.Model == r.Model || !plainWritten(rc.Model) || !nameable(rc.Model) || !writerKnown(rc.Model) {
			continue
		}
		r.Named = keptName(*r)
		r.Model = rc.Model
		filled = append(filled, r.Receipt+" from its file, read again")
	}
	if len(filled) == 0 {
		return "", nil
	}
	note := "took the model of " + strings.Join(filled, "; ") + ", since the receipt verified with none the trailer can name"
	if withdrawn, _ := resettleWriters(c.State, before, lane); len(withdrawn) > 0 {
		return note + "; " + withdrawnNote(withdrawn, false), lateWriterHandBack(c.State, *lane, withdrawn)
	}
	return note, nil
}

// keptName is the name a receipt record keeps as the one its receipt named
// when its model is replaced: the one it kept from an earlier replacement,
// else its model, so the lane's writers read the same before and after
// (laneWriters). Only a name the comparison reads is kept (writerKnown): any
// other, an overlong or malformed one included, is kept as nothing, since it
// was never a writer, and a stored name is bounded where it is stored.
func keptName(r ReceiptRecord) string {
	if r.Named != "" {
		return r.Named
	}
	if writerKnown(r.Model) {
		return r.Model
	}
	return ""
}

// modelGap is the refusal of a landing step whose text must name the models
// the lane's receipts reported, when gap (assistedByTrailers') says one cannot
// be named. what says why the step's text discloses a model.
func modelGap(lane Lane, what, gap string) error {
	return refuse(string(StageLand), "", lane.ID,
		what+", and "+gap+", so its Assisted-by: trailer cannot name the model",
		"have the implementer's receipt report the model its harness runs (\"model\": \"<vendor>:<model-id>\", or a bare claude-* id), "+
			"correct the receipt file so it reports the model (the landing reads a receipt's model again from its file), then run `abcd implement step` again; the loop never claims no assistance for a model's text")
}

// laneResolves reports whether the lane's receipts declared issue fixed, so the
// landing resolves it in the commit that closes the spec.
func laneResolves(lane Lane, issue string) bool {
	for _, r := range lane.Resolves {
		if r.Issue == issue {
			return true
		}
	}
	return false
}

// incidentalHeldAtLanding refuses the landing's resolutions when a capture
// the lane fixed beside its own issue is one another holder has reserved
// since the receipt: it is that holder's to resolve, so nothing is resolved,
// and the refusal names it (incidentalGaps judged it at the receipt).
func incidentalHeldAtLanding(c Context, lane Lane) error {
	st := c.State
	if st.hasMembers() {
		return nil
	}
	for _, r := range lane.Resolves {
		if st.covers(r.Issue) || resolvedIn(lane.Worktree, r.Issue) {
			continue
		}
		if held := incidentalHeld(c.RepoRoot, r.Issue, c.Now); held != "" {
			return refuse(string(StageLand), "", lane.ID, "the lane's receipt resolves "+r.Issue+", which is not the run's issue and which another holder reserves ("+held+"), so the landing resolves nothing",
				"the issue is that holder's to resolve: wait for that reservation to end and run `abcd implement step` again, or end the lane with `abcd implement step --run "+st.RunID+" --discard "+lane.ID+"`")
		}
	}
	return nil
}

// resolvedIn reports whether issue is already in the worktree's resolved/.
func resolvedIn(wt, issue string) bool {
	m, _ := filepath.Glob(filepath.Join(wt, ".abcd", "work", "issues", "resolved", issue+"-*.md"))
	return len(m) > 0
}

// landingReportHome is the home a lane's landing keeps its report under
// (landing.KeepReport): the account's own, as `abcd land` reads it, or "" when
// it has none it may write in, which keeps nothing. The package's tests point
// it at a fixture home.
var landingReportHome = func() string {
	r, _ := layered.HomeRoots()
	return r.Home
}

// landPush pushes the lane's branch once the preflight receipt names its head.
func landPush(c Context, lane *Lane) (Outcome, error) {
	ld := lane.Landing
	if ld.Armed || ld.Merge != "" {
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "the lane's merge is already armed, and nothing is pushed to a lane after arming",
			"restore the run's state file")
	}
	if _, err := defaultBranch(c, *lane); err != nil {
		return Outcome{}, err
	}
	tip, err := branchTip(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if tip != lane.HeadSHA {
		return Outcome{}, refuse(string(StageLand), "", lane.ID,
			fmt.Sprintf("%s is at %s, not at the head %s the landing lands", lane.Branch, shortSHA(tip), shortSHA(lane.HeadSHA)),
			"restore the branch to that head, then run `abcd implement step` again; a preflight that failed there is fixed through `abcd implement step --preflight-failed <log>`, which opens a fix round on the lane, never by a commit on the branch")
	}
	// A head past the records commit (a preflight's fix round, or a round
	// after it) lands only while that commit stays below it: the records it
	// files reach the default branch with the work or not at all.
	if lane.pastRecords() && lane.HeadSHA != ld.Records {
		on, err := gitutil.IsAncestorAsStored(c.RepoRoot, ld.Records, lane.HeadSHA)
		if err != nil {
			return Outcome{}, fmt.Errorf("placing the records commit %s below %s: %v", shortSHA(ld.Records), shortSHA(lane.HeadSHA), err)
		}
		if !on {
			return Outcome{}, refuse(string(StageLand), "", lane.ID,
				fmt.Sprintf("the head %s no longer carries the landing's records commit %s: a rewrite dropped it, and with it the records the landing files", shortSHA(lane.HeadSHA), shortSHA(ld.Records)),
				fmt.Sprintf("in the lane's worktree, rebuild %s as %s followed by the fix's own commits (e.g. `git reset --hard %s`, then cherry-pick them onto it), then hand the lane back to the person: the run's recorded head is not one the loop moved", lane.Branch, ld.Records, ld.Records))
		}
	}
	rcp, err := landing.Receipt(c.RepoRoot, lane.HeadSHA)
	if rf := tierRefusal(string(StageLand), lane.ID, err); rf != nil {
		return Outcome{}, rf
	}
	if err != nil {
		return Outcome{}, err
	}
	if rcp != "" && c.receiptOwn != nil && !c.receiptOwn(lane.HeadSHA) {
		rcp = ""
	}
	if rcp == "" {
		// The lane waits for its full check as a landing waits on the forge's
		// merge (ruling DR6d-2): a contention that holds only this lane, from
		// the time the first call found it.
		since := c.Now
		if ld.CheckWaitSince != nil {
			since = *ld.CheckWaitSince
		}
		r := contend(string(StageLand), "", lane.ID,
			checkWaitText(since)+": no preflight receipt names the lane's head "+lane.HeadSHA+", so the pre-push gate would refuse its push",
			"run the repository's preflight (`make preflight`) on a clean tree in the lane's worktree "+fsutil.RedactHome(lane.Worktree)+
				", which mints the receipt, then run `abcd implement step` again; the loop never bypasses the receipt. A preflight that fails there opens a fix round with `abcd implement step --preflight-failed <its output file>`")
		r.checkWait = since
		return Outcome{}, r
	}
	// The reservation is checked before the push as well as at the arming
	// (spc-2610161044461448 step 7): one that moved to another while the
	// lane worked pushes nothing, so it never becomes a duplicate pull
	// request; and a release another session is cutting holds the push, as
	// it holds `abcd land`'s (C7).
	holds, notice, err := pushFence(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	// Before the push, "merging <the lane's record>" is posted on the
	// person's status branch, through the code `abcd announce` runs, and the
	// push waits for it to reach origin (iss-2610161645224876,
	// dcn-2610170655202547); one that cannot be published refuses the push,
	// nothing pushed (dcn-2610170704189712), and the next step tries again.
	// A record not yet public is passed over, and the note says so.
	notices, err := announceBeforePush(c.RepoRoot, claim.PushItems([]string{lane.Key}), announceOptions(c.Now))
	if err != nil {
		return Outcome{}, refuse(string(StageLand), "", lane.ID,
			gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error()))+", so "+lane.Branch+" was not pushed: the landing announces before it pushes",
			"settle what it names, then run `abcd implement step` again; the branch was not pushed, and an announcement already sent stands")
	}
	if _, err := gitutil.Net(c.RepoRoot, landPushArgs(lane.HeadSHA, lane.Branch)...); err != nil {
		if r, ok := heldStopOf(err); ok {
			return Outcome{}, r
		}
		if r := netFailure(StageLand, lane.ID, "git push "+lane.Branch, err); r != nil {
			return Outcome{}, r
		}
		return Outcome{}, refuse(string(StageLand), "", lane.ID, "git could not push "+lane.Branch+" to "+Remote+": "+gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())),
			"settle what git or the pre-push hook reports, then run `abcd implement step` again")
	}
	note := "pushed " + lane.Branch + " at " + shortSHA(lane.HeadSHA) + " to " + Remote + " on its preflight receipt"
	// The receipt the push stood on is kept as the landing's report, as
	// `abcd land` keeps it, through the one writer of that store; a report not
	// kept is said in the note and never holds the landing.
	if kept := landing.KeepReport(landingReportHome(), c.RepoRoot, lane.HeadSHA, rcp); kept != "" {
		note += "; " + kept
	}
	if ld.CheckWaitSince != nil {
		note += fmt.Sprintf(", after waiting %d minute(s) for its full check", int(c.Now.Sub(*ld.CheckWaitSince)/time.Minute))
	}
	if !holds.IsZero() {
		note += "; the reservation on " + c.State.Key + " holds until " + stamp(holds)
	}
	if notice != "" {
		note += "; " + notice
	}
	for _, n := range notices {
		note += "; " + n.Line()
	}
	ld.PreflightReceipt, ld.Pushed, ld.CheckWaitSince = fsutil.RedactHome(rcp), lane.HeadSHA, nil
	return Outcome{Stay: true, Note: note}, nil
}

// landPushArgs is the landing push of a lane's head to its branch on
// origin. The head the receipt names is pushed by its commit id, not the
// branch's ref, so a branch that moves after the check cannot change what is
// pushed. In a drive (claim.DriveMarked, which RunTerminal sets) it passes
// --no-follow-tags, which overrides push.followTags (git-config(1)), so an
// annotated tag a lane made that points into the branch's history is never
// sent with it. A person's `abcd build` or `abcd implement step`, and `abcd
// land`, push as before.
func landPushArgs(head, branch string) []string {
	if claim.DriveMarked() {
		return []string{"push", "--porcelain", "--no-follow-tags", Remote, head + ":refs/heads/" + branch}
	}
	return []string{"push", "--porcelain", Remote, head + ":refs/heads/" + branch}
}

// announceBeforePush is claim.AnnounceBeforePush, the one path abcd's pushes
// announce by; a seam the package's tests replace, since most of them land
// with no status branch to post to.
var announceBeforePush = claim.AnnounceBeforePush

// announceOptions are the options the announcement before a lane's push is
// made with: the step's clock, and the embargo check `abcd announce` holds an
// announcement to.
func announceOptions(now time.Time) claim.Options {
	o := claimOptions(now)
	o.Embargo = embargo.AnnouncementCheck
	return o
}

// forge runs the forge client with args from the checkout the run lives in
// (landing.GH), refused when the client is not installed.
func forge(c Context, lane Lane, args ...string) (string, error) {
	out, err := landing.GH(c.RepoRoot, args...)
	if err != nil {
		return "", forgeRefusal(lane, args, err)
	}
	return out, nil
}

// forgeRefusal is a forge client failure as the loop refuses it.
func forgeRefusal(lane Lane, args []string, err error) error {
	if errors.Is(err, landing.ErrNoForgeClient) {
		return refuse(string(StageLand), "", lane.ID, "the forge client `gh` is not installed, and the landing opens the pull request through it",
			"install gh and sign in with your own identity (`gh auth login`), then run `abcd implement step` again")
	}
	if err != nil {
		what := "gh " + strings.Join(args[:min(2, len(args))], " ")
		if r := netFailure(StageLand, lane.ID, what, err); r != nil {
			return r
		}
		return refuse(string(StageLand), "", lane.ID, gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())),
			"settle what the forge client reports, then run `abcd implement step` again")
	}
	return nil
}

// openPR is the lane branch's open pull request as the forge lists it.
type openPR struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
}

// findPR lists the lane branch's open pull requests: none, or the one.
func findPR(c Context, lane Lane) (*openPR, error) {
	out, err := forge(c, lane, "pr", "list", "--head", lane.Branch, "--state", "open", "--json", "number,url", "--limit", "2")
	if err != nil {
		return nil, err
	}
	var prs []openPR
	if err := json.Unmarshal([]byte(out), &prs); err != nil {
		return nil, refuse(string(StageLand), "", lane.ID, "the forge's listing of "+lane.Branch+"'s pull requests does not parse", "check the forge client (`gh --version`), then run `abcd implement step` again")
	}
	switch len(prs) {
	case 0:
		return nil, nil
	case 1:
		if prs[0].Number <= 0 {
			return nil, refuse(string(StageLand), "", lane.ID, "the forge lists a pull request for "+lane.Branch+" with no number", "check the forge client, then run `abcd implement step` again")
		}
		return &prs[0], nil
	}
	return nil, refuse(string(StageLand), "", lane.ID, "the forge lists more than one open pull request for "+lane.Branch,
		"close all but one, then run `abcd implement step` again")
}

// prTitle and prBody are the pull request's title and body, built from the run's
// records. The body ends with its trailers: the Delivers: and Resolves: lines
// the records commit carries, then the abcd label (abcd composed the text from
// record facts, as it does the pick commit's), then assisted, the Assisted-by:
// lines assistedByTrailers derives from the lane's receipts, since the change
// the body describes carries those models' work and a squash merge may adopt
// the body as its message (ruling R4, the technical facilitator, 2026-10-02).
//
// The title is a conventional prefix with no scope and names no record
// (iss-2610080546203039): `fix:` for an issue's run, `feat:` for an intent's,
// then the step's or the issue's title with no record id left in it
// (withoutRecordIDs). The body names the records, and declares each issue it
// names (titleRefs).
func prTitle(st State, lane Lane) string {
	if st.hasMembers() {
		return bundleTitle(st, lane)
	}
	prefix := "feat: "
	if st.Issue() != "" {
		prefix = "fix: "
	}
	words := withoutRecordIDs(lane.StepTitle)
	if words == "" {
		words = "the lane's change"
	}
	return prefix + words
}

// bundleTitle is the pull request's title for a run with members: how many
// issues it resolves, then its area, for example
// `fix: 4 issues in .abcd/development/brief/04-surfaces`. The issues
// themselves are named in the body, each on its own `Resolves:` line.
func bundleTitle(st State, lane Lane) string {
	where := ""
	if area := bundleArea(st, lane.Worktree); area != "." && withoutRecordIDs(area) == area {
		where = " in " + area
	}
	switch n := len(resolvedIDs(st, lane)); n {
	case 0:
		return "fix: a bundle of issues" + where
	case 1:
		return "fix: 1 issue" + where
	default:
		return fmt.Sprintf("fix: %d issues%s", n, where)
	}
}

// titleRecordIDRe finds a record id written in a title: a family the record
// mints a numbered id in (recordid's handle families) or a build run's, as a
// whole token, with a possessive after it.
var titleRecordIDRe = regexp.MustCompile(`(?i)\b(adr|itd|spc|iss|dcn|rdi|rdg|dsp|adm|srp|rfm|cond|mem|run)-[0-9]+('s)?\b`)

// titleBracketRe is a parenthesis or a square bracket holding no other.
var titleBracketRe = regexp.MustCompile(`\s*(?:\([^()\[\]]*\)|\[[^()\[\]]*\])`)

// titleFamilyNoun is the noun a record id becomes in a title, by family; a
// family not named is "a record".
var titleFamilyNoun = map[string]string{"iss": "an issue", "itd": "an intent", "spc": "a spec", "adr": "a decision", "dcn": "a decision", "run": "a run"}

// titlePointers are the words that only point at a record: a bracket or a
// title holding nothing but these and record ids says nothing of its own.
var titlePointers = map[string]bool{"after": true, "also": true, "and": true, "as": true, "by": true, "cf": true, "fixed": true, "fixes": true,
	"for": true, "from": true, "in": true, "of": true, "or": true, "per": true, "refs": true, "resolved": true, "resolves": true, "see": true, "to": true, "via": true}

// titleDeterminers are the words before an id that take its noun bare: "the
// iss-N fix" is "the issue fix".
var titleDeterminers = map[string]bool{"a": true, "an": true, "the": true, "this": true, "that": true}

// pointsOnly reports whether s, its record ids aside, holds only words that
// point at a record.
func pointsOnly(s string) bool {
	words := strings.FieldsFunc(titleRecordIDRe.ReplaceAllString(s, " "), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return !slices.ContainsFunc(words, func(w string) bool { return !titlePointers[strings.ToLower(w)] })
}

// titleOrdinals name the third and later distinct records of one family a
// title names; past them each is "further".
var titleOrdinals = []string{"third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth"}

// withoutRecordIDs is s with no record id left in it (iss-2610080546203039).
// A parenthesis or square bracket holding only ids and the words that point
// at them goes whole, innermost first, so `(see [iss-N])` goes too; one that
// says more keeps its words. Any other id becomes its family's noun, the
// whole token it sits in with it when it is part of a slug or a path
// (`spc-N-a-slug`, `drafts/itd-N-x.md`): the first of a family "an issue",
// the second "another issue", then "a third issue", and an id named again
// "that issue", so a title about which records it names keeps them apart.
// After a determiner the noun is bare ("the iss-N fix" reads "the issue
// fix"). A title that says nothing but ids is "".
func withoutRecordIDs(s string) string {
	s = withoutPointingBrackets(s)
	if pointsOnly(s) {
		return ""
	}
	var out strings.Builder
	seen := map[string]bool{}
	count := map[string]int{}
	last := 0
	for _, m := range titleRecordIDRe.FindAllStringSubmatchIndex(s, -1) {
		if m[0] < last {
			continue // inside a token already taken whole
		}
		start, end, idEnd := m[0], m[1], m[1]
		possessive := m[4] >= 0
		if possessive {
			idEnd = m[4]
		} else {
			for start > last && !strings.ContainsRune(" ([\"'`", rune(s[start-1])) {
				start--
			}
			for end < len(s) && titleTokenGoesOn(s, end) {
				end++
			}
		}
		family := strings.ToLower(s[m[2]:m[3]])
		kind, ok := titleFamilyNoun[family]
		if !ok {
			kind = "a record"
		}
		article, bare, _ := strings.Cut(kind, " ")
		before := strings.Fields(out.String() + s[last:start])
		determined := len(before) > 0 && titleDeterminers[strings.ToLower(before[len(before)-1])]
		var noun string
		switch id := strings.ToLower(s[m[0]:idEnd]); {
		case seen[id] && determined:
			noun = bare
		case seen[id]:
			noun = "that " + bare
		default:
			seen[id] = true
			count[family]++
			switch n := count[family]; {
			case n == 1 && determined:
				noun = bare
			case n == 1:
				noun = article + " " + bare
			case n == 2 && determined:
				noun = "other " + bare
			case n == 2:
				noun = "another " + bare
			default:
				ord := "further"
				if n-3 < len(titleOrdinals) {
					ord = titleOrdinals[n-3]
				}
				noun = ord + " " + bare
				if !determined {
					noun = "a " + noun
				}
			}
		}
		if possessive {
			noun += "'s"
		}
		out.WriteString(s[last:start])
		out.WriteString(noun)
		last = end
	}
	out.WriteString(s[last:])
	t := strings.Join(strings.Fields(out.String()), " ")
	t = strings.ReplaceAll(t, " ,", ",")
	t = strings.ReplaceAll(t, " .", ".")
	return strings.Trim(t, " ,;:-")
}

// titleTokenGoesOn reports whether the token an id sits in goes on at s[j]:
// a slug's hyphen, a path's slash or an extension's dot does; a space, a
// closing bracket or quote, or punctuation that ends a clause does not.
func titleTokenGoesOn(s string, j int) bool {
	switch c := s[j]; {
	case c == ' ' || strings.ContainsRune(")]\"'`,;:!?", rune(c)):
		return false
	case c == '.':
		return j+1 < len(s) && s[j+1] != ' '
	}
	return true
}

// withoutPointingBrackets takes out each bracket that holds only record ids
// and the words that point at them, innermost first. One nested in another
// bracket leaves an id of its family in its place, so the bracket around it
// is judged with it: `(see [iss-N])` goes whole, and `(on a list, see
// [iss-N])` keeps its words and reads "see an issue".
func withoutPointingBrackets(s string) string {
	for n := 0; ; n++ {
		m := slices.IndexFunc(titleBracketRe.FindAllStringIndex(s, -1), func(m []int) bool {
			b := s[m[0]:m[1]]
			return titleRecordIDRe.MatchString(b) && pointsOnly(b)
		})
		if m < 0 {
			return s
		}
		loc := titleBracketRe.FindAllStringIndex(s, -1)[m]
		b := s[loc[0]:loc[1]]
		in := ""
		if depth := strings.Count(s[:loc[0]], "(") + strings.Count(s[:loc[0]], "[") - strings.Count(s[:loc[0]], ")") - strings.Count(s[:loc[0]], "]"); depth > 0 {
			family := titleRecordIDRe.FindStringSubmatch(b)[1]
			in = " " + family + "-" + strings.Repeat("0", n+1)
		}
		s = s[:loc[0]] + in + s[loc[1]:]
	}
}

// titleRefs is a `Refs:` line for each issue the pull request's title or
// body names that none of its lines declares, so RS004 passes the text the
// landing wrote with no edit by hand (iss-2610080546203039): an issue's or a
// step's title quoted in the body may name another issue.
func titleRefs(title, body string) []string {
	var out []string
	for _, id := range issuemention.Undeclared(title, body) {
		out = append(out, "Refs: "+id)
	}
	return out
}

// resolvedIDs is each issue of the run the lane resolves, in the run's order:
// the lead first, then each member.
func resolvedIDs(st State, lane Lane) []string {
	var out []string
	for _, id := range append([]string{st.Key}, memberIDs(st)...) {
		if slices.ContainsFunc(lane.Resolves, func(r Resolution) bool { return r.Issue == id }) {
			out = append(out, id)
		}
	}
	return out
}

// memberIDs is each member's issue, in the run's order.
func memberIDs(st State) []string {
	out := make([]string, len(st.Bundle))
	for i, m := range st.Bundle {
		out[i] = m.Issue
	}
	return out
}

// bundleArea is the place a run with members fixes: the deepest directory
// the areas of its members' footprints share, each read in the checkout at
// root as the rule for who joins reads an issue's area (footprintArea): a
// directory there is its own area, a file's is its directory. The drain
// bundles issues of one area (spc-2611201455051897 decision 2).
func bundleArea(st State, root string) string {
	var dirs [][]string
	for _, m := range st.Bundle {
		for _, p := range m.Footprint {
			dirs = append(dirs, strings.Split(footprintArea(root, path.Clean(p)), "/"))
		}
	}
	if len(dirs) == 0 {
		return st.Key
	}
	common := dirs[0]
	for _, d := range dirs[1:] {
		n := 0
		for n < len(common) && n < len(d) && common[n] == d[n] {
			n++
		}
		common = common[:n]
	}
	if len(common) == 0 || (len(common) == 1 && common[0] == ".") {
		return "."
	}
	return strings.Join(common, "/")
}

func prBody(st State, lane Lane, assisted []string) string {
	return prBodyParked(st, lane, assisted, false)
}

// prBodyParked is prBody, saying the lane is parked for a person when no round read its
// records commit. What it was parked over stays in the run's own record.
func prBodyParked(st State, lane Lane, assisted []string, parked bool) string {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	if st.hasMembers() {
		p("This pull request fixes the bundle led by %s, %d issues of one kind in %s, each by its own remedy. The implement loop built it in run %s as %s, and wrote this text from the run's records.\n\n",
			st.Key, len(st.Bundle)+1, bundleArea(st, lane.Worktree), st.RunID, lane.ID)
	} else if iss := st.Issue(); iss != "" {
		p("This pull request fixes %s (%q) by its remedy. The implement loop built it in run %s as %s, and wrote this text from the run's records.\n\n",
			iss, lane.StepTitle, st.RunID, lane.ID)
	} else {
		p("This pull request lands step %d of %s (%q) for %s. The implement loop built it in run %s as %s, and wrote this text from the run's records.\n\n",
			lane.SpecStep, st.Spec, lane.StepTitle, st.Intent, st.RunID, lane.ID)
	}
	p("- Branch `%s`, from %s to %s.\n", lane.Branch, shortSHA(lane.BaseSHA), shortSHA(lane.HeadSHA))
	if n := len(lane.Validation); n > 0 {
		r := lane.Validation[n-1]
		capped := lane.capRound()
		if capped != nil {
			p("- Validation round %d at %s did not pass (%s) after the run's fix rounds, and every finding it left is minor or nitpick, so the records commit files each as an open issue and the lane lands.\n",
				capped.Round, shortSHA(capped.HeadSHA), verdictsLine(*capped))
		}
		switch {
		case capped != nil && capped.Round == r.Round:
		case slices.ContainsFunc(r.Validators, func(v ValidatorRun) bool { return !v.Pass }):
			p("- Validation round %d at %s did not pass (%s), so the lane is parked at this pull request for a person.\n", r.Round, shortSHA(r.HeadSHA), verdictsLine(r))
		default:
			p("- Validation round %d at %s passed: %s.\n", r.Round, shortSHA(r.HeadSHA), verdictsLine(r))
		}
		for _, v := range r.Validators {
			if m := v.models(); m != "" {
				who := v.Role
				if v.Class != "" {
					who += fmt.Sprintf(", reviewer %d", v.Reviewer)
				}
				p("- %s: %s.\n", who, m)
			}
		}
		if parked {
			p("- No round read its records commit %s, so the lane is parked at this pull request for a person.\n", shortSHA(lane.HeadSHA))
		}
	}
	var trailers []string
	if lane.Landing != nil && lane.Landing.Closes {
		p("- It closes %s and ships %s; the fidelity audit's verdict is on the intent's record.\n", st.Spec, st.Intent)
		trailers = append(trailers, "Delivers: "+st.Intent)
	}
	for _, r := range lane.Resolves {
		p("- It resolves %s, fixed by %s.\n", r.Issue, shortSHA(r.Commit))
	}
	for _, id := range aloneIDs(st) {
		p("- %s was handed back alone by the lane, for a person; it is not resolved here.\n", id)
	}
	trailers = append(trailers, resolutionTrailers(st, lane)...)
	trailers = append(trailers, titleRefs(prTitle(st, lane), b.String()+"\n"+strings.Join(trailers, "\n"))...)
	trailers = append(append(trailers, composedAssistedBy()), assisted...)
	p("\n%s\n", strings.Join(trailers, "\n"))
	return b.String()
}

// landPullRequest opens the lane's pull request, or finds the one a killed
// call opened, and re-reads the body the forge holds.
func landPullRequest(c Context, lane *Lane) (Outcome, error) {
	ld := lane.Landing
	def, err := defaultBranch(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	pr, err := findPR(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	verb := "found"
	if pr == nil {
		// The disclosure is settled before the forge is called. The records
		// commit settled it already on a lane that records something; a lane
		// that records nothing made no records commit, so it is settled here.
		if note, hb := rereadModels(c, lane); hb != nil {
			return Outcome{HandBack: hb, Note: note}, nil
		} else if note != "" {
			return Outcome{Stay: true, Note: note}, nil
		}
		filing, err := capFilingOf(c, *lane)
		if err != nil {
			return Outcome{}, err
		}
		assisted, gap := landingAssisted(*lane, filing)
		if gap != "" {
			return Outcome{}, modelGap(*lane, "the pull request's body describes a change carrying text the lane's implementer composed", gap)
		}
		due, err := recordsRoundWanted(c, *lane)
		if err != nil {
			return Outcome{}, err
		}
		body, _, err := scanner.ScrubOutbound(c.RepoRoot, prBodyParked(c.State, *lane, assisted, due && recordsParked(c, *lane) != ""), "the pull request's body")
		if err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, fsutil.RedactHome(err.Error()), "settle what the scrub names, then run `abcd implement step` again")
		}
		title, _, err := scanner.ScrubOutbound(c.RepoRoot, prTitle(c.State, *lane), "the pull request's title")
		if err != nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, fsutil.RedactHome(err.Error()), "settle what the scrub names, then run `abcd implement step` again")
		}
		rel, err := laneFile(c.State.RunID, lane.ID, StageLand, LandDirName+"/"+PRBodyFileName)
		if err != nil {
			return Outcome{}, err
		}
		if err := writeRoundFile(c.RepoRoot, rel, []byte(body)); err != nil {
			return Outcome{}, err
		}
		ld.Body = rel
		// Values that come from the record ride in the flag's own argument
		// (--flag=value), so none can be read as a flag of its own.
		if _, err := forge(c, *lane, "pr", "create", "--base", def, "--head", lane.Branch,
			"--title="+strings.TrimSpace(title), "--body-file="+abs(c.RepoRoot, rel)); err != nil {
			return Outcome{}, err
		}
		if pr, err = findPR(c, *lane); err != nil {
			return Outcome{}, err
		}
		if pr == nil {
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "the forge lists no pull request for "+lane.Branch+" after creating one",
				"check the forge, then run `abcd implement step` again; the next step finds a pull request it opened")
		}
		verb = "opened"
	}
	lane.PR, ld.PRURL = pr.Number, pr.URL
	stripped, err := recheckBody(c, lane)
	if err != nil {
		return Outcome{}, err
	}
	ld.BodyChecked = true
	note := fmt.Sprintf("%s pull request #%d for %s into %s; its body re-read clean", verb, pr.Number, lane.Branch, def)
	if stripped {
		note = fmt.Sprintf("%s pull request #%d for %s into %s; its body arrived carrying what the outbound policy bans, and was stripped and re-read clean", verb, pr.Number, lane.Branch, def)
	}
	return Outcome{Stay: true, Note: note}, nil
}

// recheckBody re-reads the body the forge holds and, when it carries a session
// URL or a tool footer the loop did not write, strips it and reads it again. It
// reports whether it stripped, and refuses a body still dirty.
func recheckBody(c Context, lane *Lane) (bool, error) {
	n := strconv.Itoa(lane.PR)
	held, err := forge(c, *lane, "pr", "view", n, "--json", "body", "--jq", ".body")
	if err != nil {
		return false, err
	}
	if _, err := scanner.CheckOutbound(c.RepoRoot, held, "pull request #"+n); err == nil {
		return false, nil
	}
	clean, _, err := scanner.ScrubOutbound(c.RepoRoot, held, "pull request #"+n)
	if err != nil {
		return false, refuse(string(StageLand), "", lane.ID, fsutil.RedactHome(err.Error()), "strip the pull request's body by hand, then run `abcd implement step` again")
	}
	rel, err := laneFile(c.State.RunID, lane.ID, StageLand, LandDirName+"/"+PRStrippedFileName)
	if err != nil {
		return false, err
	}
	if err := writeRoundFile(c.RepoRoot, rel, []byte(clean)); err != nil {
		return false, err
	}
	if _, err := forge(c, *lane, "pr", "edit", n, "--body-file="+abs(c.RepoRoot, rel)); err != nil {
		return false, err
	}
	again, err := forge(c, *lane, "pr", "view", n, "--json", "body", "--jq", ".body")
	if err != nil {
		return false, err
	}
	if _, err := scanner.CheckOutbound(c.RepoRoot, again, "pull request #"+n); err != nil {
		return false, refuse(string(StageLand), "", lane.ID, "pull request #"+n+"'s body still carries what the outbound policy bans after the strip",
			"strip it by hand on the forge, then run `abcd implement step` again")
	}
	return true, nil
}

// readMergeRule reads the ruleset mirror at the lane's base through the
// landing's one reader of the mirror (landing.ReadMergeRule), its refusals
// worded for the loop: the merge queue's method ("" when none gates the
// default branch), whether an active ruleset on the default branch requires a
// person's approval (ruling AM1), and whether a mirror exists at all, which
// decides the land fence's lease. A missing mirror requires nothing. The base
// is the default branch the lane was cut from, so the lane's own commits
// cannot change the rule it lands by.
func readMergeRule(c Context, lane Lane, def string) (landing.MergeRule, error) {
	return readMergeRuleAt(c, lane, def, lane.BaseSHA, "the lane's base")
}

// readMergeRuleAt is readMergeRule at commit, named at in its refusals.
func readMergeRuleAt(c Context, lane Lane, def, commit, at string) (landing.MergeRule, error) {
	r, err := landing.ReadMergeRule(c.RepoRoot, commit, def, at)
	var le *landing.ListError
	var me *landing.MirrorError
	switch {
	case errors.As(err, &le):
		return landing.MergeRule{}, fmt.Errorf("listing the ruleset mirror at %s: %v", at, le.Err)
	case errors.As(err, &me):
		return landing.MergeRule{}, refuse(string(StageLand), "", lane.ID, me.Reason, me.Fix+", then run `abcd implement step` again")
	case err != nil:
		return landing.MergeRule{}, err
	}
	return r, nil
}

// gateUnreadBound is how long a merge gate that cannot read what it asks is asked
// again before its lane is left open.
const gateUnreadBound = 30 * time.Minute

// landArm asks the merge gate (landing.DecideMerge, the one decision `abcd
// land` asks too, spc-2610161609350616 step 4) whether to arm the lane's pull
// request, and arms it by the method the gate names, or leaves it open with
// the gate's reason: a contributor's pull request until a maintainer's
// approval of its head counts, a maintainer's in human mode until the
// technical facilitator's does, and in auto until a review receipt names it,
// which the loop records from a pair that read that head (recordOwnReview). A gate
// that could not read what it asks leaves the lane at this step, to ask again.
// A lane left open is parked: landMerged asks the gate again on each step, so
// an approval given later arms it. A pull request the forge reports
// conflicting is refused, unarmed.
func landArm(c Context, lane *Lane) (Outcome, error) {
	// No lane is armed here, or its merge gate asked, while a runner has not
	// said which model ran one of its implementers; one armed before that wait
	// existed has its arming withdrawn by landMerged (land_runner_wait.go).
	if out, waits, err := awaitRunnerReport(c, *lane); waits {
		return out, err
	}
	ld := lane.Landing
	def, err := defaultBranch(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	rule, err := readMergeRule(c, *lane, def)
	if err != nil {
		return Outcome{}, err
	}
	// The land fence (spc-2610031753359849 spec 2): before the rule decides,
	// the run's reservation must still be this person's from this copy, and
	// it is renewed for fenceLease, a day.
	holds, notice, err := landFence(c, *lane, fenceLease)
	if err != nil {
		return Outcome{}, err
	}
	held := ""
	if !holds.IsZero() {
		held = "; the reservation on " + c.State.Key + " holds until " + stamp(holds)
	}
	if notice != "" {
		held += "; " + notice
	}
	n := strconv.Itoa(lane.PR)
	// A pull request the forge already reports conflicting never enters the
	// queue, and nothing is pushed to a lane after arming: it is refused here,
	// unarmed, naming what conflicts (iss-2610110908443341). A verdict the
	// forge has not computed yet arms as before; the merged check reads it.
	m, err := prMergeability(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	if m.conflicting() {
		tracking, err := fetchDefault(c, *lane, def)
		if err != nil {
			return Outcome{}, err
		}
		// An issue lane enters its sync again (sync.go, step 13).
		if c.State.Issue() != "" {
			return resyncLane(c, lane, def, tracking, m)
		}
		return Outcome{}, conflictRefusal(c, *lane, def, tracking, m)
	}
	d, err := askMergeGate(c, *lane, def)
	if err != nil {
		return Outcome{}, err
	}
	if d.Unread && (ld.GateUnreadSince == nil || c.Now.Sub(*ld.GateUnreadSince) < gateUnreadBound) {
		// What the gate could not read says nothing of the lane: it stays at this
		// step, and a later turn asks again, where a left-open lane would be
		// stepped only when a person acts. An answer that cannot change is passed
		// over once the bound has run out, as a lane left open.
		r := contend(string(StageLand), "", lane.ID,
			"the merge gate could not read what it asks of pull request #"+n+": "+d.Why, "run `abcd implement step` again once the forge answers")
		r.gateUnread = true
		return Outcome{}, r
	}
	ld.GateUnreadSince = nil
	if !d.Arm {
		ld.Merge = "left open: " + d.Why
		return Outcome{Stay: true, Note: "pull request #" + n + " " + ld.Merge + "; the loop asks again on each step, and it lands when it is armed or a person merges it" + held}, nil
	}
	return armLane(c, lane, def, rule, d, held)
}

// recordLaneGate is landing.RecordMergeGate, the seam a test turns the
// record off through to compare what the lane does without it.
var recordLaneGate = landing.RecordMergeGate

// askMergeGate asks the merge gate about the lane's pull request: the mode as
// the default branch's tip just fetched and the machine layer declare it,
// never the lane's checkout (dcn-2610230058333177), with the ruleset mirror's
// rule at that same tip. A mode that cannot be read is refused, masked,
// and nothing is armed.
func askMergeGate(c Context, lane Lane, def string) (landing.MergeDecision, error) {
	tip, err := defaultTip(c, lane, def)
	if err != nil {
		return landing.MergeDecision{}, err
	}
	// The merge rule is read at the tip the mode is read at, as abcd land
	// reads it, so the method the gate arms by and whether it reads the
	// commits a rebase would replay are the default branch's now.
	rule, err := readMergeRuleAt(c, lane, def, tip, Remote+"/"+def)
	if err != nil {
		return landing.MergeDecision{}, err
	}
	roots, _ := layered.RootsFor(c.RepoRoot)
	unrecorded := recordOwnReview(c, lane, roots, tip, Remote+"/"+def)
	d, err := landing.DecideMerge(landing.MergeQuery{RepoRoot: c.RepoRoot, Roots: roots, Tip: tip, TipName: Remote + "/" + def, Default: def,
		Rule: rule, RuleRead: true, Repo: "{owner}/{repo}", PR: strconv.Itoa(lane.PR), Head: lane.Landing.Pushed, Forge: gateForge(c, lane)})
	if err == nil {
		// The spot-check's record of the decision, made from the decision
		// alone: a record that cannot be written changes nothing but the
		// reason, which says so.
		if note := recordLaneGate(c.RepoRoot, spotcheck.SiteLane, strconv.Itoa(lane.PR), lane.Landing.Pushed, d); note != "" {
			d.Why += "; " + note
		}
	}
	if err != nil {
		r := refuse(string(StageLand), "", lane.ID, termsafe.Sanitize(fsutil.RedactHome(err.Error()))+" at "+Remote+"/"+def+", so nothing was armed",
			"correct the file it names, then run `abcd implement step` again")
		r.modeUnread = true
		return landing.MergeDecision{}, r
	}
	if !d.Arm && unrecorded != "" {
		d.Why += "; the loop did not record its own review: " + unrecorded
	}
	return d, nil
}

// defaultTip is the default branch's tip, just fetched.
func defaultTip(c Context, lane Lane, def string) (string, error) {
	tracking, err := fetchDefault(c, lane, def)
	if err != nil {
		return "", err
	}
	tip, err := gitutil.Run(c.RepoRoot, "rev-parse", "--verify", "--quiet", tracking+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(tip) {
		return "", fmt.Errorf("resolving %s: %v", tracking, err)
	}
	return tip, nil
}

// recordOwnReview writes the review receipt of a pair that read the pushed head,
// where the mode at the default branch's tip is auto, so a lane whose reviewers passed
// needs nobody to say so: in process, through landing.WriteReviewReceipt and no
// round-recording call, from the returns of the lane's latest round. It says why
// when it does not; the merge gate then reads the
// receipts as it finds them, a person's among them.
func recordOwnReview(c Context, lane Lane, roots layered.Roots, tip, tipName string) string {
	if !landing.AutoAt(roots, c.RepoRoot, tip, tipName) {
		return ""
	}
	if driveStopped(c.State.RunID) {
		return "a drive stopped on this run because its state changed in an agent's call"
	}
	n := len(lane.Validation)
	if n == 0 {
		return "the lane records no review round"
	}
	round := lane.Validation[n-1]
	head := lane.Landing.Pushed
	if round.HeadSHA != head {
		if why := recordsParked(c, lane); why != "" {
			return "the records commit goes to a person before any round: " + why
		}
		return fmt.Sprintf("its latest round read %s, not the pushed head %s", shortSHA(round.HeadSHA), shortSHA(head))
	}
	var returns []landing.ReviewReturn
	for _, v := range round.Validators {
		if v.Role == RoleAuditor {
			continue
		}
		text, err := recordedReturn(c.RepoRoot, lane, v)
		if err != nil {
			return termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		}
		if !v.Pass {
			return fmt.Sprintf("round %d's %s said %s at %s (%s)%s", round.Round, v.Role, v.Verdict, shortSHA(head), v.Return, firstFinding(string(text)))
		}
		returns = append(returns, landing.ReviewReturn{Name: v.Return, Text: string(text)})
	}
	if _, err := landing.WriteReviewReceipt(c.RepoRoot, head, returns); err != nil {
		return termsafe.Sanitize(fsutil.RedactHome(err.Error()))
	}
	return ""
}

// failedRecordsRound says which verdict the round that read the lane's records commit
// gave, "" when that round passed or there was none. Its first finding is
// quoted from the return as the loop recorded the verdict from it
// (recordedReturn); a return changed since is not quoted.
func failedRecordsRound(c Context, lane Lane) string {
	n := len(lane.Validation)
	if n == 0 || !lane.readsRecords(lane.Validation[n-1]) {
		return ""
	}
	r := lane.Validation[n-1]
	for _, v := range r.Validators {
		if !v.Pass {
			text, err := recordedReturn(c.RepoRoot, lane, v)
			finding := ""
			if err == nil {
				finding = firstFinding(string(text))
			}
			return fmt.Sprintf("round %d's %s said %s of the landing's records (%s)%s", r.Round, v.Role, v.Verdict, v.Return, finding)
		}
	}
	return ""
}

// firstFinding is the first item of a return's findings, as a clause for a note, ""
// when it lists none the loop can read.
func firstFinding(text string) string {
	at := findingsHeading.FindStringIndex(text)
	if at == nil {
		return ""
	}
	for _, line := range strings.Split(text[at[1]:], "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			return ""
		}
		if item, ok := strings.CutPrefix(strings.TrimSpace(line), "- "); ok {
			if r := []rune(item); len(r) > maxFindingRunes {
				item = string(r[:maxFindingRunes]) + "..."
			}
			return ": " + termsafe.Sanitize(fsutil.RedactHome(item))
		}
	}
	return ""
}

// findingsHeading is a return's Findings heading, at any depth.
var findingsHeading = reviewsheet.FindingsHeading

// maxFindingRunes bounds what a note quotes of a finding.
const maxFindingRunes = 200

// gateForge is the forge client as the merge gate reads through it: run from
// the checkout the run lives in (gh resolves {owner}/{repo} there, as it does
// for the loop's pull request), its failures returned as they are, so the gate
// can tell a 404 from a read it could not make.
func gateForge(c Context, lane Lane) landing.ForgeCall {
	return func(args ...string) (string, error) { return landing.GH(c.RepoRoot, args...) }
}

// armLane arms the lane's pull request by the gate's method, pinned to the
// pushed head: the forge refuses it when the pull request's head is another
// commit. With no queue the arming is the forge's auto-merge, which a
// repository can leave switched off: that refusal is said, naming it.
func armLane(c Context, lane *Lane, def string, rule landing.MergeRule, d landing.MergeDecision, held string) (Outcome, error) {
	ld := lane.Landing
	n := strconv.Itoa(lane.PR)
	args := []string{"pr", "merge", n, "--auto", d.Method, "--match-head-commit=" + ld.Pushed}
	if _, err := landing.GH(c.RepoRoot, args...); err != nil {
		if rule.Method == "" && !errors.Is(err, landing.ErrNoForgeClient) {
			return Outcome{}, refuse(string(StageLand), "", lane.ID,
				"no merge queue gates "+def+", and the forge refused to arm pull request #"+n+"'s auto-merge: "+gitutil.ScrubURLCredentials(termsafe.Sanitize(fsutil.RedactHome(err.Error()))),
				"allow auto-merge in the repository's settings, or merge it yourself, then run `abcd implement step` again")
		}
		return Outcome{}, forgeRefusal(*lane, args, err)
	}
	now := c.Now
	ld.Armed, ld.ArmedAt = true, &now
	ld.Merge = d.Why
	return Outcome{Stay: true, Note: "pull request #" + n + ": " + ld.Merge + "; nothing is pushed to the lane after this" + held}, nil
}

// landMerged waits for the pushed head to be an ancestor of the default branch
// as the remote holds it, then removes the lane's worktree and branch. An open
// pull request the forge reports conflicting is refused, not waited on.
func landMerged(c Context, lane *Lane) (Outcome, error) {
	ld := lane.Landing
	def, err := defaultBranch(c, *lane)
	if err != nil {
		return Outcome{}, err
	}
	tracking, on, err := landing.Landed(gitutil.Net, c.RepoRoot, def, ld.Pushed)
	if fe := (*landing.FetchError)(nil); errors.As(err, &fe) {
		return Outcome{}, fetchRefusal(*lane, def, fe.Err)
	} else if err != nil {
		return Outcome{}, fmt.Errorf("placing %s on %s: %v", shortSHA(ld.Pushed), tracking, err)
	}
	n := strconv.Itoa(lane.PR)
	if !on {
		state, err := forge(c, *lane, "pr", "view", n, "--json", "state", "--jq", ".state")
		if err != nil {
			return Outcome{}, err
		}
		switch strings.TrimSpace(state) {
		case "MERGED":
			return Outcome{}, refuse(string(StageLand), "", lane.ID,
				"pull request #"+n+" merged, but the lane's head "+shortSHA(ld.Pushed)+" is not on "+Remote+"/"+def+" (a squash or rebase rewrote it), so the ancestor check cannot prove the lane landed",
				"confirm the change is on "+def+", then remove the lane's worktree and branch yourself; the loop cleans up only what the ancestor check proves")
		case "CLOSED":
			return Outcome{}, refuse(string(StageLand), "", lane.ID, "pull request #"+n+" was closed without merging",
				"reopen it, or hand the lane back; the loop cleans up nothing that did not land")
		}
		// A pull request adopted from outside the loop (adopt.go) merges on
		// the forge's own gates: the loop never arms, syncs or pushes to it,
		// and waits for its merge.
		if ld.adopted() {
			return Outcome{}, contend(string(StageLand), "", lane.ID,
				"pull request #"+n+", adopted from outside the loop, is not merged yet: "+shortSHA(ld.Pushed)+" is not on "+Remote+"/"+def,
				"run `abcd implement step` again once it has merged; the loop arms nothing of it")
		}
		// An open pull request the forge reports conflicting never merges on
		// its own: it is refused for a person, not waited on
		// (iss-2610110908443341). Any other verdict, UNKNOWN included (the
		// forge computes it lazily), is the merge's ordinary wait.
		m, err := prMergeability(c, *lane)
		if err != nil {
			return Outcome{}, err
		}
		if m.conflicting() {
			// An issue lane enters its sync again (sync.go, step 13).
			if c.State.Issue() != "" {
				return resyncLane(c, lane, def, tracking, m)
			}
			return Outcome{}, conflictRefusal(c, *lane, def, tracking, m)
		}
		// An armed lane whose runner has not reported is not asked, recorded
		// or armed again: its arming is withdrawn once the step's save has
		// written, so a refused save leaves the forge as it was, and from the
		// next step it waits at its arming as an unarmed lane does
		// (withdrawAfterWrite, land_runner_wait.go).
		if r, unreported := unreportedRunner(*lane); unreported && ld.Armed {
			return Outcome{Stay: true, withdraw: &landWithdrawal{
				why:  "the runner that ran the implementer whose receipt is " + r.Receipt + " has not said which model ran it",
				then: "the lane waits at its arming for that report, and is handed back as stuck if it has not come within the stuck bound's minutes"}}, nil
		}
		// A pull request left open is asked about again: an approval of its
		// head, or a review receipt naming it, given since arms it now, and
		// the reason it waits is brought up to date otherwise.
		if !ld.Armed {
			if out, waits, err := awaitRunnerReport(c, *lane); waits {
				return out, err
			}
			rule, err := readMergeRule(c, *lane, def)
			if err != nil {
				return Outcome{}, err
			}
			d, err := askMergeGate(c, *lane, def)
			if err != nil {
				return Outcome{}, err
			}
			if d.Arm {
				return armLane(c, lane, def, rule, d, "")
			}
			ld.Merge = "left open: " + d.Why
		}
		// An armed pull request a merge queue gates is watched in the queue
		// (queue.go): queued when it sits CLEAN outside it, and reported,
		// naming the failed check, when it left it disarmed.
		queued := ""
		if ld.Armed {
			rule, err := readMergeRule(c, *lane, def)
			if err != nil {
				return Outcome{}, err
			}
			if rule.Method != "" {
				out, wait, err := watchQueue(c, lane, def, rule)
				if err != nil {
					return Outcome{}, err
				}
				if out != nil {
					return *out, nil
				}
				queued = wait
			} else {
				wait, err := watchAutoMerge(c, *lane)
				if err != nil {
					return Outcome{}, err
				}
				queued = wait
			}
		}
		return Outcome{}, contend(string(StageLand), "", lane.ID,
			"pull request #"+n+" is not merged yet: "+shortSHA(ld.Pushed)+" is not on "+Remote+"/"+def+" ("+m.note()+")"+queued,
			"run `abcd implement step` again once it has merged; "+ld.Merge)
	}
	merged, err := gitutil.Run(c.RepoRoot, "rev-parse", "--verify", "--quiet", tracking+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(merged) {
		return Outcome{}, fmt.Errorf("resolving %s: %v", tracking, err)
	}
	retired, err := retireLanded(context.Background(), c, *lane, merged, string(StageLand), "run `abcd implement step` again")
	if err != nil {
		return Outcome{}, err
	}
	ld.Merged = merged
	note := fmt.Sprintf("pull request #%s landed: %s is on %s/%s at %s; removed the lane's worktree and branch %s (%s)",
		n, shortSHA(ld.Pushed), Remote, def, shortSHA(merged), lane.Branch, retired.note())
	if retired.Kept != "" {
		note = fmt.Sprintf("pull request #%s landed: %s is on %s/%s at %s; the lane %s",
			n, shortSHA(ld.Pushed), Remote, def, shortSHA(merged), retired.note())
	}
	// The run's reservation is tidied once its last lane has landed
	// (reservation.go); the lane branch removal above touches only build/.
	if tidy := tidyReservation(c, *lane); tidy != "" {
		note += "; " + tidy
	}
	// The spot-check observes the landing just proved; its note is the
	// run's to read, and nothing of the landing waits on it.
	if sc := observeLanding(context.Background(), spotcheck.Observed{Root: c.RepoRoot, Default: def, Site: spotcheck.SiteLane}); sc != "" {
		note += "; " + sc
	}
	return Outcome{Note: note}, nil
}

// observeLanding is spotcheck.AfterLanding, the seam a test counts the
// observations through.
var observeLanding = spotcheck.AfterLanding

// retireLanded removes a landed lane's worktree and branch once merged, the
// default branch's commit the landing was proved on, holds what the lane
// pushed. The branch is deleted only at a tip merged holds as stored (no
// replace ref, graft or commit-graph gives either commit other parents): a commit added
// after the push is work that did not land, and is refused, as a branch another
// checkout or a stopped rebase or bisect holds is, and a worktree git will not
// remove (it refuses one with changes). Nothing is removed before every refusal
// has been asked. The land stage's last step retires a lane this way
// (landMerged), with no deadline, and so does a build that resumes a run whose
// lane merged (closeMergedLanes), whose ctx bounds each ref read and ancestry
// check, the worktree listing and the derivation of the lane's worktree. A ctx
// that ends before the worktree's removal answers an error wrapping ctx's own
// (errors.Is), never a refusal of the lane, and nothing of the lane is removed.
// Once the removal has begun nothing is cut off: git killed part-way through
// deleting a worktree leaves it half removed, which no rerun settles, so the
// removal is never bound to ctx, and the branch's deletion that follows it
// runs under context.WithoutCancel(ctx). stage labels each refusal and again
// says what to run once it is settled.
//
// The removal's dry run is drawn first, before anything is asked or removed
// (showRemoval), and the worktree is removed only as it showed it: one that
// changed since, or whose row cannot be drawn, is kept, and the branch with
// it, and the answer says why (laneRetired.Kept) rather than refusing, since
// the lane did land (iss-2611281623098395). So is one git will not remove
// although nothing in it is uncommitted (cleanRefusal).
func retireLanded(ctx context.Context, c Context, lane Lane, merged, stage, again string) (laneRetired, error) {
	shown := showRemoval(ctx, c.RepoRoot, lane.Worktree)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return laneRetired{}, fmt.Errorf("drawing the removal's dry run: %w", ctxErr)
	}
	afterRemovalShown(ctx, lane.Worktree)
	ref := "refs/heads/" + lane.Branch
	// A branch git does not name a commit for is gone, as the land step has
	// always read it: there is nothing of it to delete. The tip is read as
	// stored, so a refs/replace entry standing another object in for it does
	// not make a standing branch read as gone and skip the gates below.
	out, _, tipErr := gitutil.RunCappedExitOneAsStoredContext(ctx, c.RepoRoot, 4096, "rev-parse", "--verify", "--quiet", ref+"^{commit}", "--")
	tip := strings.TrimSpace(string(out))
	if tipErr != nil || !gitutil.IsFullSHA(tip) {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return laneRetired{}, fmt.Errorf("resolving the lane branch %s: %w", lane.Branch, ctxErr)
		}
		tip = ""
	}
	if tip != "" {
		_, notOn, err := gitutil.RunCappedExitOneAsStoredContext(ctx, c.RepoRoot, 4096, "merge-base", "--is-ancestor", tip, merged)
		if ctxErr := ctx.Err(); err != nil && ctxErr != nil {
			return laneRetired{}, fmt.Errorf("reading whether %s is on %s: %w", lane.Branch, shortSHA(merged), ctxErr)
		}
		if err != nil || notOn {
			pushed := ""
			if lane.Landing != nil {
				pushed = lane.Landing.Pushed
			}
			return laneRetired{}, refuse(stage, "", lane.ID,
				lane.Branch+" carries "+shortSHA(tip)+", past what landed, and the loop never deletes work that did not land",
				"land or move that work, reset the branch to "+shortSHA(pushed)+", then "+again)
		}
		if err := branchCheckedOutElsewhereContext(ctx, c, lane, stage, again); err != nil {
			if _, refused := AsRefusal(err); !refused && ctx.Err() != nil {
				return laneRetired{}, fmt.Errorf("reading where %s is checked out: %w", lane.Branch, ctx.Err())
			}
			return laneRetired{}, err
		}
	}
	kept, err := removeLaneWorktreeAt(ctx, c, lane, shown, stage, again)
	var clean *cleanRefusal
	if errors.As(err, &clean) {
		kept, err = clean.Error(), nil
	}
	if err != nil {
		return laneRetired{}, err
	}
	if kept != "" {
		// The kept worktree has the branch checked out, so it stays too.
		return laneRetired{Kept: kept, Shown: shown}, nil
	}
	afterLaneRemoved(ctx)
	if tip != "" {
		if _, err := gitutil.RunCappedContext(context.WithoutCancel(ctx), c.RepoRoot, 4096, "update-ref", "-d", ref, tip); err != nil {
			return laneRetired{}, errAfterRemoval(refuse(stage, "", lane.ID, "git could not delete "+lane.Branch+": "+fsutil.RedactHome(err.Error()),
				"settle what git reports, then "+again), shown)
		}
	}
	return laneRetired{Shown: shown}, nil
}

// fetchDefault fetches the default branch def from the remote into its
// remote-tracking ref (landing.FetchDefault), and returns the ref.
func fetchDefault(c Context, lane Lane, def string) (string, error) {
	tracking, err := landing.FetchDefault(gitutil.Net, c.RepoRoot, def)
	if fe := (*landing.FetchError)(nil); errors.As(err, &fe) {
		return "", fetchRefusal(lane, def, fe.Err)
	}
	return tracking, err
}

// fetchRefusal is a fetch of the default branch def that git refused: a lost
// network waited out on the shared probe, anything else a refusal.
func fetchRefusal(lane Lane, def string, err error) error {
	if r, ok := heldStopOf(err); ok {
		return r
	}
	if r := netFailure(StageLand, lane.ID, "git fetch "+def, err); r != nil {
		return r
	}
	return refuse(string(StageLand), "", lane.ID, "git could not fetch "+def+" from "+Remote+": "+gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())),
		"settle what git reports, then run `abcd implement step` again")
}

// branchCheckedOutElsewhere refuses, before anything is removed, when git
// lists a worktree other than the lane's own on the lane's branch, naming it.
// The branch is deleted with `git update-ref -d`, which does not ask, as `git
// branch -d` does, whether a checkout stands on it: deleting it there would
// leave that checkout's HEAD naming nothing (the main checkout after a person
// removed the clean lane worktree and checked the branch out, or a second
// worktree a person added on it), or under a rebase or bisect stopped in any
// worktree, the lane's own included, which git lists detached
// (gitutil.HeldBranches; a state file it cannot read refuses too, since the
// branch it names is unknown). The landing, the held discard and the
// hand-back discard each delete the branch that way, so each asks first; stage
// names the refusing stage and again what to run once the checkout is moved.
func branchCheckedOutElsewhere(c Context, lane Lane, stage, again string) error {
	return branchCheckedOutElsewhereContext(context.Background(), c, lane, stage, again)
}

// branchCheckedOutElsewhereContext is branchCheckedOutElsewhere with its git
// bound to ctx.
func branchCheckedOutElsewhereContext(ctx context.Context, c Context, lane Lane, stage, again string) error {
	wts, err := gitutil.ListWorktreesContext(ctx, c.RepoRoot, gitutil.MaxWorktreeListing)
	if err != nil {
		return fmt.Errorf("listing the repository's worktrees: %w", err)
	}
	own := fsutil.RealExistingPath(lane.Worktree)
	for _, wt := range wts {
		if !sameBranchRef(wt.Branch, lane.Branch) || fsutil.RealExistingPath(wt.Path) == own {
			continue
		}
		at := termsafe.Sanitize(fsutil.RedactHome(wt.Path))
		return refuse(stage, "", lane.ID,
			lane.Branch+" is checked out in "+at+", a checkout the loop did not make for this lane, and deleting the branch would leave its HEAD naming nothing",
			"check out another branch in "+at+" (or remove that worktree), then "+again)
	}
	// git lists a worktree whose rebase or bisect stopped as detached, yet
	// counts the branch it started from, and each branch a rebase's
	// --update-refs will rewrite, as in use there: deleted under it, the
	// person's `rebase --continue` cannot write the branch back.
	common, err := gitutil.CommonDirContext(ctx, c.RepoRoot)
	if err != nil {
		return fmt.Errorf("naming the repository's common dir: %w", err)
	}
	held := gitutil.HeldBranches(common)
	if held.Unreadable != "" {
		at := termsafe.Sanitize(fsutil.RedactHome(held.Unreadable))
		return refuse(stage, "", lane.ID,
			"a rebase or bisect state file at "+at+" could not be read, so whether "+lane.Branch+" is checked out under a stopped rebase or bisect is unknown",
			"finish or abort that rebase or bisect (or remove the file if git did not write it), then "+again)
	}
	// Each names the checkout (gitutil.Held.Checkout), never git's admin dir
	// for it, whose id need not be the checkout's folder name.
	for b, dir := range held.Branches {
		if sameBranchRef("refs/heads/"+b, lane.Branch) {
			at := fsutil.RedactHome(held.Checkout(dir, wts))
			return refuse(stage, "", lane.ID,
				lane.Branch+" is checked out in "+at+", where a rebase or bisect stopped on it, and deleting the branch would leave that rebase or bisect unable to write it back",
				"finish or abort the rebase or bisect in that checkout, then "+again)
		}
	}
	for b, dir := range held.Rewrites {
		if sameBranchRef("refs/heads/"+b, lane.Branch) {
			at := fsutil.RedactHome(held.Checkout(dir, wts))
			return refuse(stage, "", lane.ID,
				"a rebase stopped in "+at+" will rewrite "+lane.Branch+" (its --update-refs list names the branch), and deleting the branch would leave that rebase unable to write it back",
				"finish or abort the rebase in that checkout, then "+again)
		}
	}
	return nil
}

// removeLaneWorktree removes the lane's worktree when git lists it at the lane's
// path on the lane's branch; a worktree with changes is refused, and the loop
// forces no removal of one (removeLaneTree). git judges the changes as the person's own git does
// (pickGit), through the filters and ignore files their global config names
// (iss-2610111729375108). Its dry run is drawn first (showRemoval), and a
// worktree that is not as it showed it is refused, nothing removed. The dry run
// is returned, so the caller can name what went with the worktree.
func removeLaneWorktree(c Context, lane Lane, again string) (removalRow, error) {
	ctx := context.Background()
	shown := showRemoval(ctx, c.RepoRoot, lane.Worktree)
	afterRemovalShown(ctx, lane.Worktree)
	kept, err := removeLaneWorktreeAt(ctx, c, lane, shown, string(StageLand), again)
	var clean *cleanRefusal
	if errors.As(err, &clean) {
		return shown, refuse(string(StageLand), "", lane.ID, clean.Error(), cleanRemedy(lane.Worktree)+", then "+again)
	}
	if err == nil && kept != "" {
		settle := again
		if shown.TooLarge {
			// Only a person's discard comes here, and its lane did not land.
			settle = tooLargeDiscard(discardCommand(c.State.RunID, lane.ID))
		}
		err = refuse(string(StageLand), "", lane.ID, kept+"; nothing was removed", settle)
	}
	return shown, err
}

// gitRemoveWorktree is git's plain removal of the worktree at path; a test
// stands a failure in for it.
var gitRemoveWorktree = func(repoRoot, path string) error {
	// git reads the status itself before it removes, and the person's
	// status.showUntrackedFiles=no would hide an untracked file from it.
	_, err := pickGit(repoRoot, "-c", "status.showUntrackedFiles=all", "worktree", "remove", "--", path)
	return err
}

// removeLaneTree removes the lane's worktree at path by git's plain removal, as
// the person's own git makes it but for listing untracked files, and forces
// none. Where git refuses although the worktree's status, read again, lists
// nothing, the error is a *cleanRefusal: git keeps there what a status does not
// show, such as commits made in a submodule checked out in it. Where the status
// lists something, or cannot be read, git's own refusal is the error. So it is
// where the worktree no longer reads as its dry run, shown, drew it, and gone
// is then what the report adds (partGone).
func removeLaneTree(repoRoot, path string, shown removalRow) (gone string, err error) {
	refused := gitRemoveWorktree(repoRoot, path)
	if refused == nil {
		return "", nil
	}
	if gone = partGone(context.Background(), repoRoot, shown); gone != "" {
		return gone, refused
	}
	if left, err := statusPaths(path); err != nil || len(left) > 0 {
		return "", refused
	}
	return "", &cleanRefusal{said: refused}
}

// cleanRefusal is git refusing to remove a worktree in which nothing is
// uncommitted. A landing and a hand-back then keep the worktree and its branch;
// a person's discard is refused (cleanRemedy).
type cleanRefusal struct{ said error }

func (e *cleanRefusal) Error() string {
	return "git will not remove the lane's worktree, though nothing in it is uncommitted: " + gitSaid(e.said)
}

// cleanRemedy is what the person does about a cleanRefusal of the worktree at
// path before the same discard again.
func cleanRemedy(path string) string {
	return "settle what git reports; where it names submodules, commits made in one may exist nowhere else: fetch what you want to keep " +
		"into a repository of your own, running no git inside the lane's worktree, then remove the worktree yourself with " +
		"`git worktree remove --force " + fsutil.RedactHome(path) + "`"
}

// afterLaneRemoved runs once retireLanded has removed a lane's worktree and
// before it deletes the branch; a test acts there.
var afterLaneRemoved = func(context.Context) {}

// removeLaneWorktreeAt is removeLaneWorktree with each refusal labelled stage
// and the derivation of the lane's worktree and the worktree listing bound to
// ctx; either cut off by ctx answers an error wrapping ctx's own, with nothing
// removed. The removal itself is not bound: it runs as the land stage has
// always run it, to its end, since git killed part-way through deleting a
// worktree leaves a half-removed one that reads as one with changes.
//
// shown is the removal's dry run (showRemoval), drawn before anything of the
// lane was asked or removed. Immediately before git is asked to remove the
// worktree the row is drawn again, judged the same way; when the two differ,
// or either could not be drawn, nothing is removed and kept says why.
func removeLaneWorktreeAt(ctx context.Context, c Context, lane Lane, shown removalRow, stage, again string) (kept string, err error) {
	if err := loopWorktreeContext(ctx, c, lane, stage); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", fmt.Errorf("deriving the lane's worktree: %w", ctxErr)
		}
		return "", err
	}
	wts, err := gitutil.ListWorktreesContext(ctx, c.RepoRoot, gitutil.MaxWorktreeListing)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", fmt.Errorf("listing the repository's worktrees: %w", ctxErr)
		}
		return "", fmt.Errorf("listing the repository's worktrees: %w", err)
	}
	want := fsutil.RealExistingPath(lane.Worktree)
	for _, wt := range wts {
		if fsutil.RealExistingPath(wt.Path) != want {
			continue
		}
		if wt.Branch != "refs/heads/"+lane.Branch {
			return "", refuse(stage, "", lane.ID, "git lists a worktree at the lane's path on another branch, and the loop removes only what it made",
				"remove it yourself, then "+again)
		}
		if changed := showRemoval(ctx, c.RepoRoot, lane.Worktree).changedSince(shown); changed != "" {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return "", fmt.Errorf("drawing the removal's row again: %w", ctxErr)
			}
			return keptRemoval(changed), nil
		}
		if gone, err := removeLaneTree(c.RepoRoot, wt.Path, shown); err != nil {
			var clean *cleanRefusal
			if errors.As(err, &clean) {
				return "", clean
			}
			r := refuse(stage, "", lane.ID, "git could not remove the lane's worktree: "+gitSaid(err)+gone,
				"settle what git reports (it refuses a worktree with changes), then "+again)
			if gone != "" {
				r.Wrote = wrotePartGone
			}
			return "", r
		}
		return "", nil
	}
	if _, err := os.Lstat(lane.Worktree); err == nil {
		return "", refuse(stage, "", lane.ID, fsutil.RedactHome(lane.Worktree)+" stands where git lists no worktree, and the loop removes only what it made",
			"move it aside, then "+again)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("checking the lane's worktree: %w", err)
	}
	return "", nil
}

// caseFoldingRefs reports whether the platform's filesystem folds case, held
// as a var so a test can provoke either answer on any host.
var caseFoldingRefs = fsutil.CaseFoldingFS

// sameBranchRef reports whether listed, a full ref git lists for a worktree,
// names the branch branch. On a filesystem that folds case and Unicode
// normalisation, git resolves a loose ref however it is spelled, so a state
// naming build/Lane-1, an NFD spelling of an NFC name, or build/strasse for
// build/stra\u00dfe reads and deletes the branch. Such a filesystem (APFS) folds
// with full Unicode case folding over normalised text, which a simple
// lower-case misses, so the names are compared through refFold there.
func sameBranchRef(listed, branch string) bool {
	want := "refs/heads/" + branch
	if !caseFoldingRefs() {
		return listed == want
	}
	return refFold(listed) == refFold(want)
}

// refFold is a ref name's key on a filesystem that folds case: full Unicode
// case folding, then NFC. A Caser is not safe to share, so each call makes
// its own.
func refFold(s string) string {
	return norm.NFC.String(cases.Fold().String(norm.NFC.String(s)))
}

// beforeLandingStage is a test seam, nil outside tests: called just before the landing
// stages what it wrote, so a test can change the worktree during the close.
var beforeLandingStage func(worktree string)
