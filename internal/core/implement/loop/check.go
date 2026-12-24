package loop

// check.go is the pre-start checks (spec piece 4; criteria 1 and 2): the
// readiness gate, the open-question count, the claim sections, the hold, the
// blockers, the spec's steps, the kept decisions the plan still cites, and the
// peers. Every check reads; none writes. A run starts
// only when every row passes, and a refusal carries every row, so the caller
// sees the whole picture rather than the first failure.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy/worktree"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/peers"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// Check names, in the fixed order Check reports them.
const (
	CheckKey           = "key"
	CheckReady         = "ready"
	CheckOpenQuestions = intent.StartCheckOpenQuestions
	CheckClaimSections = intent.StartCheckClaimSections
	CheckHold          = intent.StartCheckHold
	CheckBlocked       = intent.StartCheckBlocked
	CheckSteps         = intent.StartCheckSteps
	CheckKeptDecisions = intent.StartCheckKeptDecisions
	CheckPeers         = "peers"
	// CheckEligible is an issue key's row: the drained repository's own rule
	// takes the issue (itd-82 scope 2; decision 10 on the parent).
	CheckEligible = "eligible"
)

// CheckRow is one pre-start check's verdict.
type CheckRow struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
	Remedy string `json:"remedy,omitempty"`
	// contention marks a failure that is a peer's hold, not the record's fault.
	contention bool
	// unjudged is each peer the peers check could not read, which it counted
	// as a holder; the drain stops its move on them (unreadableRefusal).
	unjudged []peers.Peer
}

// CheckResult is every pre-start check for one key.
type CheckResult struct {
	Key    string     `json:"key"`
	Intent string     `json:"intent,omitempty"`
	Spec   string     `json:"spec,omitempty"`
	OK     bool       `json:"ok"`
	Checks []CheckRow `json:"checks"`

	// steps are the unlanded spec steps a run opens lanes for, in order.
	steps []PendingStep
	// autoPlan is the auto-plan lane's record when the result is an
	// auto-plan's and every row passed (autoplan.go); nil otherwise.
	autoPlan *AutoPlan
}

// record is the record a run built from the result delivers: the intent, or
// the issue an issue key names.
func (r CheckResult) record() string {
	if r.Intent != "" {
		return r.Intent
	}
	return r.Key
}

// refusal renders a failed result as the refusal Start returns: the first
// failing row names the check, and every row rides along.
func (r CheckResult) refusal() *Refusal {
	for _, c := range r.Checks {
		if c.OK {
			continue
		}
		ref := refuse("check", c.Name, "", c.Detail, c.Remedy)
		ref.Contention = c.contention
		ref.unjudged = c.unjudged
		ref.Checks = r.Checks
		return ref
	}
	return nil
}

// maxIntentBytes caps an intent read the loop makes.
const maxIntentBytes = 256 * 1024

// Check runs the pre-start checks for key against the checkout at repoRoot. It
// returns an error only for a fault in reading this checkout (the store will
// not load, git will not answer); a record that may not start is a result with
// OK false.
//
// The rows, in order:
//
//   - key: an intent id, or an issue id (decision 10's key). An issue key
//     takes two rows after it and no others: eligible (the drained
//     repository's own rule takes the issue, as `abcd drain` reads it) and
//     peers (no peer holds it out of open/, and no session claims it).
//   - ready: the implement-readiness gate (intent.Ready) — planned, criteria,
//     the spec linked and written, and the spec not saying it is not ready
//     (spec.Unsettled, iss-2611101318042398). Its advisory rows stay advisory
//     here.
//   - open_questions: no open question under `## Open Questions`
//     (intent.StartChecksIn: every list item, less the settled markers).
//   - claim_sections: no unanswered claim section — the mechanism prompt
//     answered or the section absent, the scope conditions recorded.
//   - hold: no `held:` on the record (iss-2609200830076665).
//   - blocked: nothing the record or its open spec names in `blocked_by` is
//     unshipped
//     (itd-2609211116005482: an intent with an unshipped blocker is not one
//     a run may take); a superseded blocker is followed along
//     `superseded_by` to its replacement, transitively (ruling BZ2 of
//     2026-09-29).
//   - steps: the spec's `## Steps` reads, and leaves a step to build.
//   - kept_decisions: neither the intent nor its open spec cites, as in
//     force, a decision the person's review kept (iss-2612162232239900); a
//     mention written `<dcn-id> (kept)` is reconciled.
//   - peers: no peer holds the record — no sibling worktree or local branch
//     holds it in another bucket having changed it since its merge-base with
//     this checkout (a branch no worktree has checked out holding nothing,
//     iss-2611090125008163), no session holds a live claim on it, and,
//     for an intent, no other copy holds a reservation on it on origin as
//     this checkout last fetched them (read from disk alone).
func Check(repoRoot, key string) (CheckResult, error) { return check(repoRoot, key, "", nil) }

// check is Check on behalf of session: a live claim session itself holds on the
// record is its own, not a peer's. An empty session owns no claim. snap is the
// peers and claims read once for many keys (the pick's candidate set); nil
// reads them for this key alone.
func check(repoRoot, key, session string, snap *peerSnapshot) (CheckResult, error) {
	res := CheckResult{Key: key}
	if row, ok := keyCheck(key); !ok {
		res.Checks = append(res.Checks, row)
		return res, nil
	} else {
		res.Checks = append(res.Checks, row)
	}
	if validIssueKey(key) {
		return issueCheck(repoRoot, res, session, snap)
	}

	ready, err := intent.Ready(repoRoot, key)
	if err != nil {
		// A malformed or unknown id: the gate cannot judge it, and nothing below
		// has a record to read.
		res.Checks = append(res.Checks, CheckRow{Name: CheckReady, Detail: err.Error(),
			Remedy: "name a planned intent: `abcd intent` lists them"})
		return res, nil
	}
	res.Intent, res.Spec = ready.IntentID, ready.SpecID
	res.Checks = append(res.Checks, readyRow(ready))

	corpus, err := intent.Load(repoRoot)
	if err != nil {
		return res, err
	}
	store, err := spec.Load(repoRoot)
	if err != nil {
		return res, err
	}
	// The record-only checks are intent.StartChecksIn's, the one statement of
	// them the status board's "next up" reads too (iss-2609291803334904).
	record, err := intent.StartChecksIn(repoRoot, corpus, store, ready)
	if err != nil {
		return res, err
	}
	for _, r := range record.Rows {
		res.Checks = append(res.Checks, CheckRow{Name: r.Name, OK: r.OK, Detail: r.Detail, Remedy: r.Remedy})
	}
	for _, st := range record.Steps {
		// The step's needs, resolved: its `- needs:` line, or every earlier
		// step (ruling DR6b).
		res.steps = append(res.steps, PendingStep{Number: st.Number, Title: st.Title, Needs: st.Requires()})
	}

	if snap == nil {
		if snap, err = readPeers(repoRoot, time.Now()); err != nil {
			return res, err
		}
	}
	peersRow := peersCheck(ready.IntentID, ready.Bucket, session, snap, true)
	res.Checks = append(res.Checks, peersRow)

	res.OK = true
	for _, c := range res.Checks {
		if !c.OK {
			res.OK = false
		}
	}
	return res, nil
}

// checkMembers is check for a run with members (itd-2611201450052326,
// spc-2611201455051897 step 1): the lead's rows as check gives them, then, for
// each member, the open-issue and peers checks an issue key takes
// (issueCheck), each row naming the member, so a member that is not eligible,
// or that a peer holds, refuses the start as the lead would. The ledger and
// the peers are read once for them all. With no members it is check.
func checkMembers(repoRoot, key string, members []string, session string, snap *peerSnapshot) (CheckResult, error) {
	res, err := check(repoRoot, key, session, snap)
	if err != nil || len(members) == 0 || !validIssueKey(key) {
		return res, err
	}
	shared := snap
	if shared == nil {
		if shared, err = readPeers(repoRoot, time.Now()); err != nil {
			return res, err
		}
	}
	if shared.plan == nil {
		plan, err := capture.PlanDrain(capture.DrainPlanRequest{RepoRoot: repoRoot})
		if err != nil && !drainRuleRefusal(err) {
			return res, err
		}
		if err == nil {
			copied := *shared
			copied.plan = &plan
			shared = &copied
		}
	}
	for _, m := range members {
		row, ok := keyCheck(m)
		if !ok || !validIssueKey(m) {
			row.OK = false
			row.Detail = "a member of the run is not an issue id; it is not repeated here"
			res.Checks = append(res.Checks, row)
			continue
		}
		one, err := issueCheck(repoRoot, CheckResult{Key: m}, session, shared)
		if err != nil {
			return res, err
		}
		res.Checks = append(res.Checks, one.Checks...)
	}
	res.OK = true
	for _, c := range res.Checks {
		if !c.OK {
			res.OK = false
		}
	}
	return res, nil
}

// validIssueKey reports whether key is an issue id by shape (`iss-` and
// digits): the only issue key a run is built from, so no path is ever made of
// anything else.
func validIssueKey(key string) bool { return issueIDRe.MatchString(key) }

// keyCheck admits an intent id or an issue id and refuses everything else by
// the form it takes, never repeating the refused key: the row reaches the
// --json refusal document, which the error boundary's pass does not read.
func keyCheck(key string) (CheckRow, bool) {
	row := CheckRow{Name: CheckKey}
	switch {
	case recordid.ValidIntentID(key):
		row.OK = true
		row.Detail = key + " is an intent"
		return row, true
	case validIssueKey(key):
		row.OK = true
		row.Detail = key + " is an issue"
		return row, true
	default:
		row.Detail = "the record id given is not one this verb builds (itd-N or iss-N); it is not repeated here"
		row.Remedy = "name a planned intent (`abcd build <itd-N>`) or an open issue the drain rule takes (`abcd build <iss-N>`)"
	}
	return row, false
}

// issueCheck is the pre-start checks for an issue key (decision 10 on the
// parent): the drained repository's own rule, read as the drain reads it, takes
// the issue, and no peer holds it. The run then has one lane, for the issue.
// One hand-back is let through, with a note naming the intents: promoted, an
// issue linked to an intent, which a drain never takes alone and a person's
// own build may, but only when promoted is the only reason it would be handed
// back. The rule is asked again with promoted set aside, and an issue another
// rule still holds (security, category, severity, "Waits on", a deferral, no
// remedy) is refused with that rule's reason, as it would be without the link
// (refining dcn-2610161428244461). The drain opens lanes for eligible issues
// alone, so it never reaches this case.
func issueCheck(repoRoot string, res CheckResult, session string, snap *peerSnapshot) (CheckResult, error) {
	row := CheckRow{Name: CheckEligible}
	var plan capture.DrainPlan
	var err error
	if snap != nil && snap.plan != nil {
		// The drain's move read the ledger from origin's default branch, and
		// the start judges the issue by that same snapshot.
		plan = *snap.plan
	} else {
		plan, err = capture.PlanDrain(capture.DrainPlanRequest{RepoRoot: repoRoot})
	}
	if err != nil {
		if !drainRuleRefusal(err) {
			return res, err
		}
		row.Detail = fsutil.RedactHome(err.Error())
		row.Remedy = "record the repository's drain rule (`abcd ahoy install` offers it); an issue is built only under it"
		res.Checks = append(res.Checks, row)
		return res, nil
	}
	i := slices.IndexFunc(plan.Dispositions, func(v capture.DrainVerdict) bool { return recordid.SameID(v.ID, res.Key) })
	openThere := i >= 0
	if i >= 0 && plan.Dispositions[i].Rule == capture.RulePromoted {
		var aside capture.DrainPlan
		if snap != nil && snap.plan != nil && snap.aside != nil {
			aside, err = snap.aside()
		} else {
			aside, err = capture.PlanDrain(capture.DrainPlanRequest{RepoRoot: repoRoot, SetAsidePromoted: true})
		}
		if err != nil {
			return res, err
		}
		// Another rule holds it, or the ledger moved and it is gone: the
		// verdict without the link decides, so the refusal names that rule.
		j := slices.IndexFunc(aside.Dispositions, func(v capture.DrainVerdict) bool { return recordid.SameID(v.ID, res.Key) })
		if j < 0 || aside.Dispositions[j].Outcome != capture.DrainEligible {
			plan, i = aside, j
		}
	}
	switch {
	case i < 0 && plan.Source != "":
		row.Detail = res.Key + " is not an open issue on " + plan.Source
		row.Remedy = "name an open issue: `abcd drain --dry-run` lists every one with its disposition"
	case i < 0:
		row.Detail = res.Key + " is not an open issue in this checkout's ledger"
		row.Remedy = "name an open issue: `abcd drain --dry-run` lists every one with its disposition"
	case plan.Dispositions[i].Rule == capture.RulePromoted:
		// A person's own build is let through a hand-back, with a note
		// (dcn-2610161040365515): a drain hands an issue linked to an intent
		// back, and this is the lane route that leaves it, an after-merge
		// audit's owed check among them (ruling DQ1a). Only promoted is let
		// through, and only when no other rule would hand the issue back:
		// every other hand-back is a decision the rule's record keeps a
		// person's.
		v := plan.Dispositions[i]
		row.OK = true
		row.Detail = fmt.Sprintf("%s: a drain hands it back under %s (promoted), and a person's own build takes it; %s", v.ID, plan.Record, v.Reason)
		res.steps = []PendingStep{{Number: 1, Title: issueStepTitle(v)}}
	case plan.Dispositions[i].Outcome != capture.DrainEligible:
		v := plan.Dispositions[i]
		row.Detail = fmt.Sprintf("%s is %s under %s (%s): %s", v.ID, v.Outcome, plan.Record, v.Rule, v.Reason)
		row.Remedy = "the issue is a person's; `abcd drain --dry-run` shows where each open issue goes"
	default:
		v := plan.Dispositions[i]
		row.OK = true
		row.Detail = fmt.Sprintf("%s is eligible under %s: %s", v.ID, plan.Record, v.Reason)
		res.steps = []PendingStep{{Number: 1, Title: issueStepTitle(v)}}
	}
	if snap != nil {
		row.Detail += snap.ledgerNote(repoRoot, res.Key, openThere, i >= 0 && plan.Source != "")
	}
	res.Checks = append(res.Checks, row)
	if !row.OK {
		return res, nil
	}
	if snap == nil {
		if snap, err = readPeers(repoRoot, time.Now()); err != nil {
			return res, err
		}
	}
	// An issue's reservation is judged by the reservation its run takes,
	// fetched fresh at the start, not by the view as last fetched.
	res.Checks = append(res.Checks, peersCheck(res.Key, string(capture.StateOpen), session, snap, false))
	res.OK = true
	for _, c := range res.Checks {
		if !c.OK {
			res.OK = false
		}
	}
	return res, nil
}

// ledgerNote is what key's eligible row adds about the ledger it was judged
// from (iss-2611101316317556). A plan read from a commit (one of origin's,
// the drain's or a build's) is named when the row does not already name it
// (named). A build that read origin's default branch (snap.origin) says,
// when this checkout's own ledger disagrees about whether key is open
// (openThere is origin's answer), that the checkout is behind and by how
// many commits, or, where origin holds key neither open nor finished, that
// the record has not reached origin; a build that could not read origin says
// why, and that the checkout's own ledger was judged. "" when there is
// nothing to add.
func (snap *peerSnapshot) ledgerNote(repoRoot, key string, openThere, named bool) string {
	var note string
	if named && snap.plan != nil && snap.plan.Source != "" {
		note += "; read from " + snap.plan.Source
	}
	if snap.originUnread != "" {
		note += "; " + snap.originUnread + ", so it is judged from this checkout's own ledger, which may be behind " + claim.Remote
	}
	if o := snap.origin; o != nil {
		_, openHereToo := slices.BinarySearch(openHere(repoRoot), recordid.CanonCitedID(key))
		if openHereToo != openThere {
			held := "does not hold " + key + " open"
			if openHereToo {
				held = "still holds " + key + " open"
			}
			switch {
			case o.Behind > 0 && openHereToo && !slices.Contains(o.Finished, recordid.CanonCitedID(key)):
				// Origin holds key neither open nor finished, so being
				// behind it does not explain the disagreement: the
				// record has not reached origin.
				note += fmt.Sprintf("; %s holds %s neither open nor finished, while this checkout's own ledger holds it open: the record has not reached %s, so land it there first (this checkout is also %d commit(s) behind %s)", o.Ref, key, o.Ref, o.Behind, o.Ref)
			case o.Behind > 0:
				note += fmt.Sprintf("; this checkout is %d commit(s) behind %s, and its own ledger %s", o.Behind, o.Ref, held)
			default:
				note += fmt.Sprintf("; this checkout is not behind %s, but its own ledger %s", o.Ref, strings.Replace(held, "still holds", "holds", 1))
			}
		}
	}
	return note
}

// judgedHere is the run record's line for a build of key that could not read
// origin's default branch (snap.originUnread), and so judged key from this
// checkout's own ledger: the eligible row says so and is not stored, so the
// run's record says so for a later reader. "" when origin was read, or not
// asked.
func (snap *peerSnapshot) judgedHere(key string) string {
	if snap.originUnread == "" {
		return ""
	}
	return key + " was judged from this checkout's own ledger, which may be behind " + claim.Remote + ": " + snap.originUnread
}

// readIssueLedger is the ledger a person's `abcd build <iss-N>` judges the
// issue by (iss-2611101316317556), read as the drain's own move reads its
// plan (movePlan): in a checkout with a remote named origin, after a fetch
// bounded as the move's is (claim.Fetch, under gitutil.NetTimeout), one
// snapshot of the ledger out of origin's default branch (lastFetchedOrigin:
// gitutil.DefaultRef, the ref the lane's worktree is cut from). snap.plan,
// snap.aside and snap.origin are set from it. A build is a person's act, not
// an unattended move, so where origin cannot be read (the fetch fails or runs
// out of time, it could not read the default branch, or this checkout names
// none) it does not wait as the drain does: snap.originUnread says why, and
// the check judges the checkout's own ledger, as a build always did. A
// checkout with no remote named origin, or with no drain rule the plan can be
// read under (the check refuses it naming the rule), is left as it is. ctx
// bounds the plan's release-tag listing and the view's read of when origin
// was fetched (originViewOf). A build's start check passes none
// (context.Background), so there the start bound alone holds them.
func readIssueLedger(ctx context.Context, repoRoot string, snap *peerSnapshot) error {
	has, err := claim.HasOrigin(repoRoot)
	if err != nil || !has {
		return err
	}
	if _, err := drainrule.Load(repoRoot); err != nil {
		if drainRuleRefusal(err) {
			return nil
		}
		return err
	}
	now := snap.now
	gap, ferr := claim.Fetch(repoRoot, claim.Options{Now: func() time.Time { return now }})
	v, kind, unread := lastFetchedOrigin(repoRoot)
	switch {
	case ferr != nil:
		snap.originUnread = "could not fetch " + claim.Remote + ": " + termsafe.Sanitize(fsutil.RedactHome(ferr.Error()))
		return nil
	case gap != "":
		snap.originUnread = "could not read " + claim.Remote + "'s default branch: " + termsafe.Sanitize(gap)
		return nil
	case kind != "":
		snap.originUnread = unread
		return nil
	}
	ledger, err := treeLedger(repoRoot, v)
	if err != nil {
		return err
	}
	req := capture.DrainPlanRequest{RepoRoot: repoRoot, Ledger: ledger, Files: treeFiles(repoRoot, v)}
	plan, err := capture.PlanDrainContext(ctx, req)
	if err != nil {
		return err
	}
	snap.plan, snap.origin = &plan, originViewOf(ctx, repoRoot, v, ledger, now)
	snap.aside = func() (capture.DrainPlan, error) {
		r := req
		r.SetAsidePromoted = true
		return capture.PlanDrain(r)
	}
	return nil
}

// maxIssueTitle caps the issue's title a lane carries as its step title.
const maxIssueTitle = 120

// titleCutSlack is how far back from the cap the cut looks for a space.
const titleCutSlack = 20

// issueStepTitle is the lane's title for an issue: the record's one-line
// summary, sanitised and capped, or its id when it has none. The cap falls at
// a space within titleCutSlack runes of it, else at the cap itself, so a title
// written without spaces keeps its length; and a record id the cut would
// split goes whole, so the title never ends in part of one, which the landing
// would quote and declare as an issue that does not exist.
func issueStepTitle(v capture.DrainVerdict) string {
	t := strings.Join(strings.Fields(termsafe.Sanitize(v.Title)), " ")
	if r := []rune(t); len(r) > maxIssueTitle {
		cut := maxIssueTitle
		for i := cut; r[cut] != ' ' && i > 0 && i >= maxIssueTitle-titleCutSlack; i-- {
			if r[i-1] == ' ' {
				cut = i - 1
				break
			}
		}
		for _, m := range titleRecordIDRe.FindAllStringIndex(t, -1) {
			if start, end := len([]rune(t[:m[0]])), len([]rune(t[:m[1]])); start < cut && cut < end {
				cut = start
			}
		}
		t = strings.TrimRight(string(r[:cut]), " ")
		if t != "" {
			t += "…"
		}
	}
	if t == "" {
		return v.ID
	}
	return t
}

// drainRuleRefusal reports whether err is the drain rule's load refusing.
func drainRuleRefusal(err error) bool {
	for _, s := range []error{drainrule.ErrUnrecorded, drainrule.ErrMalformed, drainrule.ErrAmbiguous, drainrule.ErrUnreadable} {
		if errors.Is(err, s) {
			return true
		}
	}
	return false
}

// readyRow folds the readiness gate into one row: the first failing gating
// check names why, with its own remedy.
func readyRow(r intent.ReadyResult) CheckRow {
	row := CheckRow{Name: CheckReady}
	if r.Ready {
		row.OK = true
		row.Detail = r.IntentID + " is READY (planned, criteria written, " + r.SpecID + " linked and written)"
		return row
	}
	for _, c := range r.Checks {
		if c.OK || c.Advisory {
			continue
		}
		row.Detail = c.Name + ": " + c.Detail
		row.Remedy = c.Remedy
		break
	}
	if row.Remedy == "" {
		row.Remedy = "run `abcd intent ready " + r.IntentID + "` and settle what it reports"
	}
	return row
}

// peerSnapshot is what the peers check reads: the peer listing, the run's
// claims and the reservations as last fetched, read once and judged for any
// number of records.
type peerSnapshot struct {
	rep peers.Report
	// root is the checkout the listing was read from, which a peer's not-read
	// reason is shown relative to (peers.Peer.NotReadShown).
	root   string
	claims []implement.ClaimState
	// reserved is the reservations on origin as this checkout last fetched
	// them, read from disk alone (claim.View): no fetch and no push. It is nil
	// in a checkout with no remote named origin, where there are none.
	reserved *claim.Snapshot
	// reservedErr is why the reservations could not be read; the check then
	// fails closed on every intent, as it does on a peer it cannot read.
	reservedErr string
	// reader is whose holds are the person's own (claim.ReaderSelf), read
	// only when a live reservation is in the view; the zero Self when it
	// cannot be told, and every other copy's reservation is then named by
	// its holder, and every one of this copy's holds off what it shares
	// (claim.Reservation.OwnHere), as the start's reservation backs off.
	reader claim.Self
	// now is when the reservations are judged.
	now time.Time
	// plan is the drain plan an issue's check reads (Options.plan, or the
	// build's from origin, readIssueLedger); nil reads the checkout's ledger.
	plan *capture.DrainPlan
	// aside asks plan's ledger again with promoted set aside (issueCheck);
	// nil asks the checkout's.
	aside func() (capture.DrainPlan, error)
	// origin is the view of origin's default branch a build read plan from;
	// nil when plan is the drain's or the checkout's ledger is read.
	origin *DrainOrigin
	// originUnread is why a build could not read origin's default branch,
	// and so judges the issue from the checkout's own ledger; "" otherwise.
	originUnread string
	// takeOver is a start's --take-over: this person's own live reservation
	// from another copy is then no holder, since the start's reservation
	// moves it to this copy.
	takeOver bool
}

// readPeers reads the peer listing, the shared run's claims when the
// checkout has a root commit, and the reservations as last fetched, judged at
// now, when it has a remote named origin.
func readPeers(repoRoot string, now time.Time) (*peerSnapshot, error) {
	rep, _, err := scanPeers(repoRoot)
	if err != nil {
		return nil, err
	}
	snap := &peerSnapshot{rep: rep, root: repoRoot, now: now}
	if err := snap.readReservations(repoRoot); err != nil {
		return nil, err
	}
	sha, err := gitutil.RootCommit(repoRoot)
	if err != nil {
		// Without the root commit the shared run's claims cannot be read,
		// and a snapshot without them would show a claimed record as free.
		return nil, fmt.Errorf("reading the repository's root commit to find the shared run's claims: %w", err)
	}
	if gitutil.IsFullSHA(sha) {
		run, err := implement.Peek(sha)
		if err != nil {
			return nil, err
		}
		if snap.claims, err = run.Claims(); err != nil {
			return nil, err
		}
	}
	return snap, nil
}

// scanPeers is peers.Scan without the worktrees of this checkout's own lanes
// that nobody is left to work in (leftByAll), so what such a lane's branch moved
// holds nothing. A worktree is left out by its own path, a second one on the
// same branch staying a peer, and a branch read as a peer of its own by name.
// passed are those left out that could not be read.
func scanPeers(repoRoot string) (rep peers.Report, passed []peers.Peer, err error) {
	if rep, err = peers.Scan(repoRoot); err != nil {
		return rep, nil, err
	}
	ended, seen := endedLanes(repoRoot), map[string]bool{}
	at, on := map[string]bool{}, map[string]bool{} // the paths and branches left
	mark := func(src peers.Source, path, branch string) {
		if src == peers.SourceWorktree && branch != "" && ended[lanePath(path)] == branch {
			at[path], on[branch] = true, true
		}
	}
	// A worktree git will not answer for, or one that is gone, has its branch
	// read as a peer of its own, so the branch goes with its worktree.
	for _, p := range rep.Peers {
		mark(p.Source, p.Path, p.Branch)
	}
	for _, s := range rep.Skipped {
		mark(s.Source, s.Path, s.Branch)
	}
	left := func(p peers.Peer) bool {
		if p.Source == peers.SourceWorktree {
			return at[p.Path]
		}
		return on[p.Branch]
	}
	for _, p := range rep.Unjudged() {
		if left(p) && !seen[p.Branch] {
			passed, seen[p.Branch] = append(passed, p), true
		}
	}
	rep.Peers = slices.DeleteFunc(rep.Peers, left)
	return rep, passed, nil
}

// endedLanes maps the worktree path of every lane of this checkout's runs that
// nobody is left to work in (leftByAll) to its branch, both derived from the run
// and lane ids. A run whose state cannot be read adds none, so its lanes stay
// peers.
func endedLanes(repoRoot string) map[string]string {
	store, err := worktree.LaneFor(repoRoot)
	if err != nil {
		return nil
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return nil
	}
	defer root.Close()
	ids, err := runIDs(root)
	if err != nil {
		return nil
	}
	ended := map[string]string{}
	for _, id := range ids {
		st, err := readListedState(root, id)
		if err != nil {
			continue
		}
		for _, l := range st.Lanes {
			if !leftByAll(st, l) {
				continue
			}
			if name, err := laneName(id, l.ID); err == nil {
				ended[lanePath(store.Path(name))] = BranchPrefix + name
			}
		}
	}
	return ended
}

// leftByAll reports whether nobody is left to work in the worktree of l, a lane
// of st: it is done or discarded, or handed back with nothing still to come of
// it. Something is to come where its pull request or pushed branch can still
// merge (leftOpenNote), and where it was handed back as stuck or closed, whose
// ask is that a person finish the work there (laneActs), unless the drain has
// split the run and taken its issues up again.
func leftByAll(st State, l Lane) bool {
	switch l.Stage {
	case StageDone, StageDiscarded:
		return true
	case StageHandedBack:
		return leftOpenNote(l) == "" && (!stuckLane(l) || st.split())
	}
	return false
}

// readReservations reads the reservations as last fetched into snap, from
// disk alone, when the checkout has a remote named origin.
func (snap *peerSnapshot) readReservations(repoRoot string) error {
	ok, err := claim.HasOrigin(repoRoot)
	if err != nil || !ok {
		return err
	}
	view, err := claim.View(repoRoot, snap.now)
	if err != nil {
		snap.reservedErr = fsutil.RedactHome(err.Error())
		return nil
	}
	snap.reserved = &view
	// The reader is read for this copy's live reservations too: one made
	// under a holder id the reader no longer owns holds the start off
	// (overlapHeld, iss-2611190011141331).
	for _, r := range view.Reservations {
		if r.State == claim.StateLive {
			snap.reader = claim.ReaderSelf(repoRoot, claim.Options{})
			break
		}
	}
	return nil
}

// reservationHolder names the reservation another copy holds on id in the
// view as last fetched, with the view's age: another person's, this person's
// on another computer, or an unreadable one within its hold. This copy's own
// is never a holder, nor this person's other copy under --take-over. "" when
// nothing but this copy holds it. yours is true when the holder is this
// person's other copy, which --take-over moves here; never for another
// person's.
func (snap *peerSnapshot) reservationHolder(id string) (holder string, yours bool) {
	if snap.reservedErr != "" {
		return "the reservations as last fetched could not be read, so whether another copy reserved it is unknown (" + snap.reservedErr + ")", false
	}
	if snap.reserved == nil {
		return "", false
	}
	r, ok := snap.reserved.Lookup(id)
	if ok && r.State == claim.StateLive && r.Copy != claim.CopyThis && snap.reader.Owns(r.Holder) {
		if snap.takeOver {
			return "", false
		}
		return fmt.Sprintf("%s reserved it until %s, %s; to continue here, run `abcd build %s --take-over`",
			r.YourCopy(snap.root), stamp(r.EffectiveExpiry), snap.reserved.AsOf(snap.now), id), true
	}
	return snap.reserved.HeldBy(id, snap.now), false
}

// peersCheck refuses a record a peer holds, from the places a holding is
// visible from this checkout: the peer listing (a sibling worktree or a local
// branch holding the intent in another bucket than this checkout's — a lane
// that shipped or re-drafted it), the run's claim store (a session holding
// a live claim on it), and, when reservations is true, the reservations on
// origin as last fetched (another copy's reservation on it). A peer holding
// the record in the same bucket holds a copy, not the record: every branch
// cut from the default branch does; so does one holding it unchanged since its
// merge-base with this checkout, a branch cut before the record moved here
// (peers.Report.Holders, iss-2610222008081888). A live claim held by
// session — the one the build is started for — is its own, and so is this
// copy's reservation.
//
// A local branch no worktree has checked out holds nothing here
// (peers.Peer.CheckedOut, iss-2611090125008163). Checked out is as git counts
// it: a worktree's branch, and the branch a rebase or a bisect stopped in a
// worktree started from, though git lists that worktree detached. A session
// works in a checkout, so a branch git counts checked out nowhere carries no
// work in progress there; a lane's branch keeps its worktree until
// `abcd ahoy worktree prune` reclaims it merged, and a session's own hold is
// its claim and its reservation, read below. A session can still check such
// a branch out later; until it does, the branch is named in the row's detail,
// passing, so what it holds is never hidden.
func peersCheck(id, bucket, session string, snap *peerSnapshot, reservations bool) CheckRow {
	row := CheckRow{Name: CheckPeers}
	var holders, idle []string
	for _, l := range snap.rep.Holders(id, bucket) {
		h := peerName(l.Source, l.Branch, l.Path) + " holds it in " + l.Folder + "/"
		if !l.CheckedOut() {
			idle = append(idle, h)
			continue
		}
		holders = append(holders, h)
	}
	// A peer the listing names and cannot read may hold the record; the check
	// fails closed on it, as it does on an unreadable claim below, unless it is
	// a branch checked out nowhere.
	for _, p := range snap.rep.Unjudged() {
		h := peerName(p.Source, p.Branch, p.Path) + " could not be read, so what it holds is unknown (" + notReadSaid(snap.root, p) + ")"
		if !p.CheckedOut() {
			idle = append(idle, h)
			continue
		}
		row.unjudged = append(row.unjudged, p)
		holders = append(holders, h)
	}
	for _, c := range snap.claims {
		if (c.Live || c.Unreadable) && recordid.SameID(c.Record, id) {
			if session != "" && !c.Unreadable && c.Session == session {
				continue
			}
			if c.Unreadable {
				holders = append(holders, "an unreadable claim file holds it")
				continue
			}
			holders = append(holders, fmt.Sprintf("session %s claims it for lane %s", c.Session, c.Lane))
		}
	}
	yours := false
	if reservations {
		if h, mine := snap.reservationHolder(id); h != "" {
			holders = append(holders, h)
			yours = mine
		}
	}
	if len(holders) == 0 {
		row.OK = true
		row.Detail = "no peer holds " + id
		if len(idle) > 0 {
			row.Detail += "; not counted, as no worktree has it checked out: " + strings.Join(idle, "; ")
		}
		return row
	}
	row.contention = true
	row.Detail = id + " is held by a peer: " + strings.Join(holders, "; ")
	row.Remedy = "take other work, or coordinate with the peer; `abcd peers --list` and `abcd implement` show what each holds, and name why a peer is not read"
	if yours {
		row.Remedy = "take other work, or, when the work is to move to this copy, `abcd build " + id + " --take-over`; " +
			"`abcd peers --list` and `abcd implement` show what each holds, and name why a peer is not read"
	}
	return row
}

// peerName names a peer for a refusal, a worktree by fsutil.DisplayPath so one
// outside HOME is its directory name, not an absolute local path
// (iss-2609281329007423).
func peerName(src peers.Source, branch, path string) string {
	if src != peers.SourceWorktree {
		return "branch " + branch
	}
	who := "the worktree at " + fsutil.DisplayPath(path)
	if branch != "" {
		who += " (branch " + branch + ")"
	}
	return who
}
