package loop

// reservation.go is the run's reservation on the shared remote
// (itd-2609091034175565, spc-2610031753359849 spec 2): the run's key reserved
// as `refs/heads/abcd/reserve/<key>` on origin, held for the copy the run
// lives in, renewed by `implement step` at half its lease, fenced before the
// landing arms a merge, and tombstoned once the run's last lane has landed. A
// run whose state records no reservation (ReservedAt nil: one started before
// reservations, or in a checkout with no remote named origin) is neither
// renewed, fenced nor tombstoned.
//
// Every act goes through internal/core/claim, which fetches, judges and makes
// one plain fast-forward push in abcd's own namespace; nothing here changes
// how the repository works.

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/issuerecord"
	"github.com/intentdriven/abcd/internal/core/issueschema"
	"github.com/intentdriven/abcd/internal/core/lease"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// The run record's stages for the run's reservation.
const (
	StageReservationRenewed     = "reservation_renewed"
	StageReservationRenewFailed = "reservation_renew_failed"
	// StageReservationReleased is a step's release of an issue run's
	// reservation when its lane is handed back.
	StageReservationReleased = "reservation_released"
	// StageReservationReleaseFailed is a step's release of an issue run's
	// reservation that could not push the tombstone: the drain routing the
	// hand-back tries it again.
	StageReservationReleaseFailed = "reservation_release_failed"
)

// StageReservation is the refusal stage, and the run record's stage, of a
// run's start that reserves its key; CheckReservation is the check a drain
// names when it passes over an issue another holds.
const (
	StageReservation = "reservation"
	CheckReservation = "reservation"
)

// holdsAny reports whether the run still holds an issue it carries on the
// shared remote: the lead's reservation, or, in a run with members, any
// member's (reservedIssues). A run with no members holds one exactly when its
// state records a reservation, as the gates that read ReservedAt alone judged
// it; a run whose lead was handed back alone, or taken up again after it was,
// holds its members still with the lead's reserved_at cleared or never set
// again (spc-2611201455051897 step 2).
func (s State) holdsAny() bool { return len(s.reservedIssues()) > 0 }

// aloneHandBack is one issue of a run with members handed back alone: the
// lead (LeadHandBack) or a member (Member.HandBack), and its hand-back.
type aloneHandBack struct {
	id string
	hb HandBack
}

// handedBackAlone is each issue of the run handed back alone whose
// reservation the run records, the lead first, then each member in order:
// what the release of a member's hand-back iterates. A run with no members
// has none.
func (s State) handedBackAlone() []aloneHandBack {
	var out []aloneHandBack
	if s.LeadHandBack != nil && s.ReservedAt != nil {
		out = append(out, aloneHandBack{id: s.Key, hb: *s.LeadHandBack})
	}
	for _, m := range s.Bundle {
		if m.HandBack != nil && m.ReservedAt != nil {
			out = append(out, aloneHandBack{id: m.Issue, hb: *m.HandBack})
		}
	}
	return out
}

// recordedHolds is every issue whose reservation the run records, held or
// handed back alone: what is left to release once every issue is accounted
// for. A run with no members is its key while it records a reservation.
func (s State) recordedHolds() []string {
	out := s.reservedIssues()
	for _, a := range s.handedBackAlone() {
		out = append(out, a.id)
	}
	return out
}

// claimReserve is claim.Reserve, a seam a test replaces to feed the release
// clause a refusal no git would write.
var claimReserve = claim.Reserve

// reserveFresh is claim.Reserve as reserveKey makes it, a seam a test replaces
// to give a reservation a refusal claim gives no record finished on origin's
// default branch (it backs off such a record before it judges any holder).
var reserveFresh = claim.Reserve

// claimOptions are the options a run's reservation act runs under: the step's
// clock, so a test's injected clock dates the commits too.
func claimOptions(now time.Time) claim.Options {
	return claim.Options{Now: func() time.Time { return now }}
}

// renewReservation renews the run's reservation before a stage, when the view
// (as last fetched; snap, or read here when nil) shows the run's own, from
// this copy and not released, half through its lease since its
// Abcd-Claimed-At: it fetches and pushes a renewal that keeps the tip's own
// term (claim.RenewalTerm), and logs reservation_renewed in the run record. Under
// half its lease nothing is pushed, except where an intent run's landed step
// leaves its reservation holding what no step still in flight needs: that
// renewal is due at once and narrows the hold (landedNarrowing). A renewal that fails is logged, once
// until one succeeds, and its note returned for the step's answer; the stage
// still runs, since the land fence is where a lost reservation stops the run.
// A view that shows the reservation held by another person or copy is said
// too, and logged once.
//
// A reservation that has lapsed is revived, judged for overlap like a new
// one (claim's crowding), but, once no spec step is pending and every lane is
// past all editing (pastEditing), against the same person's other copy only
// on the files the run's lanes' commits changed (revivalChangedFiles;
// iss-2610261837062463, dcn-2610291352512058, dcn-2610291925508286,
// dcn-2610292238191496), so that copy holding a file the lanes never touched
// stops nothing; the renewal's note names each such reservation it went ahead
// past. An issue run's revival at its landing narrows as its renewal there
// does (narrowedFootprint), so such a file lies outside it; only an intent
// run's keeps its whole footprint (dcn-2610300615451659). While any lane may yet hold uncommitted work, or where those files
// cannot be read, the whole footprint is judged, as before.
//
// A run with members renews each member's reservation the same way, at half
// its lease or lapsed, keeping its term, each line naming its issue
// (renewMembers); the lead's alone narrows, and a lead handed back alone is
// renewed no more, while each member it still holds is renewed whether or not
// the lead's reserved_at is set (holdsAny). A run with no members is renewed
// exactly as before.
func renewReservation(repoRoot string, st *State, now time.Time, snap *claim.Snapshot) string {
	if !st.holdsAny() || stopEndsRenewal(repoRoot, *st, now) {
		return ""
	}
	if snap == nil {
		s, err := claim.View(repoRoot, now)
		if err != nil {
			note := ""
			for _, id := range st.reservedIssues() {
				note = joinNext(note, renewFailedFor(st, id, now, err))
			}
			return note
		}
		snap = &s
	}
	note := ""
	if st.LeadHandBack == nil {
		note = renewLead(repoRoot, st, now, *snap)
	}
	return joinNext(note, renewMembers(repoRoot, st, now, *snap))
}

// renewLead is renewReservation of the lead's reservation, the run's key.
func renewLead(repoRoot string, st *State, now time.Time, snap claim.Snapshot) string {
	own, due, lost := renewalDue(*st, snap, now)
	if lost != "" {
		logOnceFor(st, st.Key, now, StageReservationLost, lost)
		return lost
	}
	// Once an intent run's step has landed, its reservation narrows to the
	// steps still in flight at the next renewal, which is due at once rather
	// than at half the lease (landedNarrowing, narrow.go).
	var landed []string
	if own != nil && (own.State == claim.StateLive || own.State == claim.StateExpired) {
		landed, _ = landedNarrowing(repoRoot, *st, *own)
	}
	if !due && landed == nil {
		return ""
	}
	req := claim.Request{Record: st.Key, Renew: true, Lease: claim.RenewalTerm(*own), Stage: renewalStage(*st)}
	// At its landing, an issue lane's renewal narrows its footprint to the
	// files its branch changed (narrow.go); a narrowing that was due and
	// could not be made is said in the renewal's note.
	var declined string
	if landed != nil {
		req.Narrow = landed
	} else {
		req.Narrow, _, declined = narrowedFootprint(repoRoot, *st, *own)
	}
	lapsed := own.State == claim.StateExpired
	if lapsed {
		req.OwnOverlapOn = revivalChangedFiles(repoRoot, *st)
	}
	res, err := reserveRenewal(repoRoot, req, claimOptions(now))
	if err != nil {
		return renewFailedFor(st, st.Key, now, err)
	}
	why := "half its lease having passed"
	switch {
	case lapsed:
		why = "its lease having lapsed"
	case !due:
		why = "a step of " + st.Spec + " having landed"
	}
	note := fmt.Sprintf("renewed the reservation on %s, %s, until %s", st.Key, why, stamp(res.ExpiresAt))
	if len(res.OwnOverlap) > 0 {
		past := make([]string, len(res.OwnOverlap))
		for i, o := range res.OwnOverlap {
			past[i] = o.Path + " (" + o.Record + ")"
		}
		note += "; revived past your other copy's reservation of " + strings.Join(past, ", ") +
			", which no commit of this run's lanes touched"
	}
	to := "the files its branch changed"
	if landed != nil {
		to = "what the steps still in flight need"
	}
	switch {
	case res.Narrowed:
		note += fmt.Sprintf("; its footprint narrowed from %s to %s: %s",
			strings.Join(own.Footprint, ", "), to, strings.Join(res.Footprint, ", "))
	case len(req.Narrow) > 0:
		declined = "the narrowing to " + to + " could not be written into the reservation"
	}
	if declined != "" {
		note += "; reservation kept at its full footprint: " + declined
	}
	st.Record = append(st.Record, Entry{At: now, Stage: StageReservationRenewed, Note: note, Issue: st.issueOn(st.Key)})
	st.UpdatedAt = now
	return ""
}

// renewMembers renews each member's reservation of a run with members, as
// renewLead renews the lead's: due at half its lease, or lapsed, keeping the
// tip's own term, a lapsed one judged against the same person's other copy as
// the lead's revival is, and one held by another person or copy said and
// logged once. Each line names its member. It returns the notes of the
// renewals that failed or were lost, "" when there is none.
func renewMembers(repoRoot string, st *State, now time.Time, snap claim.Snapshot) string {
	note := ""
	for _, m := range st.Bundle {
		if m.HandBack != nil || m.ReservedAt == nil {
			continue
		}
		own, due, lost := issueRenewalDue(m.Issue, snap, now)
		if lost != "" {
			logOnceFor(st, m.Issue, now, StageReservationLost, lost)
			note = joinNext(note, lost)
			continue
		}
		if !due {
			continue
		}
		req := claim.Request{Record: m.Issue, Renew: true, Lease: claim.RenewalTerm(*own), Stage: renewalStage(*st)}
		lapsed := own.State == claim.StateExpired
		if lapsed {
			req.OwnOverlapOn = revivalChangedFiles(repoRoot, *st)
		}
		res, err := reserveRenewal(repoRoot, req, claimOptions(now))
		if err != nil {
			note = joinNext(note, renewFailedFor(st, m.Issue, now, err))
			continue
		}
		why := "half its lease having passed"
		if lapsed {
			why = "its lease having lapsed"
		}
		line := fmt.Sprintf("renewed the reservation on %s, %s, until %s", m.Issue, why, stamp(res.ExpiresAt))
		st.Record = append(st.Record, Entry{At: now, Stage: StageReservationRenewed, Note: line, Issue: m.Issue})
		st.UpdatedAt = now
	}
	return note
}

// issueRenewalDue is renewalDue for the reservation on id.
func issueRenewalDue(id string, snap claim.Snapshot, now time.Time) (own *claim.Reservation, due bool, lost string) {
	return renewalDue(State{Key: id}, snap, now)
}

// renewalDueAny reports whether any reservation the run records is due for
// a renewal, or held by another person or copy, as renewalDue reads one: the
// lead's, then each member's.
func renewalDueAny(st State, snap claim.Snapshot, now time.Time) bool {
	for _, id := range st.reservedIssues() {
		if _, due, lost := issueRenewalDue(id, snap, now); due || lost != "" {
			return true
		}
	}
	return false
}

// reserveRenewal is claim.Reserve for a renewal of a run's reservation, a
// seam a test replaces to read the request each renewal makes.
var reserveRenewal = claim.Reserve

// renewalStage is the stage a renewal of st's reservation names, as its
// Abcd-Stage trailer (spc-2610161044461448 step 18; dcn-2610161040394970):
// the stage the run's current lane is in, spelled as the loop spells it,
// which claim.LaneStages lists; "" for a run with no lane left to perform
// (done, handed back, held or discarded), whose renewal names none.
func renewalStage(st State) string {
	i := st.current()
	if i < 0 {
		return ""
	}
	if s := string(st.Lanes[i].Stage); claim.ValidLaneStage(s) {
		return s
	}
	return ""
}

// renewalDue reads the run's reservation from snap: own is the tip, due
// whether it is this copy's, unreleased and half through its lease, and lost
// the note to give when the view shows it held by another person or copy.
func renewalDue(st State, snap claim.Snapshot, now time.Time) (own *claim.Reservation, due bool, lost string) {
	for i, r := range snap.Reservations {
		if recordid.SameID(r.Record, st.Key) {
			own = &snap.Reservations[i]
		}
	}
	if own == nil || (own.State != claim.StateLive && own.State != claim.StateExpired) {
		return own, false, ""
	}
	if own.Copy != claim.CopyThis {
		return own, false, fmt.Sprintf("the reservation on %s is held by %s from another copy, until %s, so the land fence will not arm this run's merge",
			st.Key, own.Holder, stamp(own.EffectiveExpiry))
	}
	return own, claim.HalfThrough(*own, now), ""
}

// renewFailedFor logs a failed renewal of the reservation on id in the run
// record, once until a renewal succeeds, and returns its note.
func renewFailedFor(st *State, id string, now time.Time, err error) string {
	note := "could not renew the reservation on " + id + ": " + err.Error()
	logOnceFor(st, id, now, StageReservationRenewFailed, note)
	return note
}

// logOnceFor appends an entry at stage about the reservation on id unless the
// run record's last entry about that reservation is already one at stage, so a
// condition that holds across many steps (origin unreachable, the reservation
// another's) is logged once until something else about the reservation is. In
// a run with members, the last entry about that issue's reservation decides,
// and the entry names it.
func logOnceFor(st *State, id string, now time.Time, stage, note string) {
	if last := lastReservationEntryFor(*st, id); last != nil && last.Stage == stage {
		return
	}
	st.Record = append(st.Record, Entry{At: now, Stage: stage, Note: note, Issue: st.issueOn(id)})
	st.UpdatedAt = now
}

// lastReservationEntry is the run record's last entry about its reservation,
// nil when there is none.
func lastReservationEntry(st State) *Entry {
	return lastReservationEntryFor(st, st.Key)
}

// lastReservationEntryFor is lastReservationEntry for the reservation on id:
// in a run with members, only the lines for id (lineIssue).
func lastReservationEntryFor(st State, id string) *Entry {
	for k := len(st.Record) - 1; k >= 0; k-- {
		if st.hasMembers() && !recordid.SameID(st.lineIssue(st.Record[k]), id) {
			continue
		}
		switch st.Record[k].Stage {
		case StageReservationRenewed, StageReservationRenewFailed, StageReservationLost, StageReservation:
			return &st.Record[k]
		}
	}
	return nil
}

// stamp renders a time as a reservation carries one: RFC 3339, UTC.
func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// fenceLease is the lease the land fence renews with: lease.Max, a day,
// mirror or not, because every landing the loop makes waits on a person. It
// arms a merge only behind a required approval (a review, or a code owner's)
// read from the ruleset mirror, and otherwise, a checkout with no mirror
// included, leaves the pull request open for a person to merge, and either
// can wait overnight. A day is also past any merge queue's check timeout and
// its margin (C43). The product thinker ruled the no-mirror case on
// 2026-10-15 ("Hold the sign a day", amending decision 29 and C44,
// iss-2610152020234609): a two-hour lapse let a colleague's drain redo work
// that was only waiting to merge. Past the fence, renewals keep the hold: a
// step's, a receipt's and every drain move's, each at half the lease and
// keeping its term.
const fenceLease = lease.Max

// fenceAct is the landing step a fence guards, as its refusals name it: the
// arming (fenceArm), or the push before it (fencePush).
type fenceAct struct {
	// not is what the lane does not do, after "so this lane does not".
	not string
	// none is what is left undone when origin did not answer, after "so",
	// or after "no release hold could be judged and".
	none string
	// stays is what a refusal over another person's hold, or a release
	// hold, leaves as it was.
	stays string
}

var (
	fenceArm  = fenceAct{not: "arm its merge", none: "the merge is not armed", stays: "the pull request stays open and unarmed"}
	fencePush = fenceAct{not: "push its branch", none: "nothing is pushed", stays: "nothing is pushed and no pull request is opened"}
)

// landFence is the land fence, at the top of the arming (fence, fenceArm),
// renewing the run's reservation with term, the fenceLease. It returns the
// renewed expiry, zero for a run that holds no reservation, and the notice
// naming each release dated ahead that the hold did not count
// (claim.MergeHold.Notice), "" when there is none.
func landFence(c Context, lane Lane, term time.Duration) (time.Time, string, error) {
	return fence(c, lane, term, fenceArm)
}

// pushFence is the fence before the landing's push (spc-2610161044461448
// step 7; dcn-2610161040374343): the land fence's check, made before the push
// as well as at the arming, so a reservation that lapsed and moved to another
// while the lane worked never becomes a duplicate pull request, and a release
// another session is cutting holds the push as `abcd land`'s own release hold
// does (C7). It renews a reservation that holds with the tip's own term
// (claim.RenewalTerm), so the push never cuts a lease; a hold that is now another
// person's, or released as finished on origin's default branch, cannot
// change, and a drain hands the lane back at once (stuck.go).
//
// In a run with members each member's hold is renewed with its own tip's
// term, read the same way.
func pushFence(c Context, lane Lane) (time.Time, string, error) {
	terms := map[string]time.Duration{}
	if c.State.holdsAny() {
		if snap, err := claim.View(c.RepoRoot, c.Now); err == nil {
			for _, id := range c.State.reservedIssues() {
				if r, ok := snap.Lookup(id); ok && r.Copy == claim.CopyThis {
					terms[id] = claim.RenewalTerm(r)
				}
			}
		}
	}
	return fenceWith(c, lane, func(id string) time.Duration {
		if term, ok := terms[id]; ok {
			return term
		}
		return lease.Default
	}, fencePush)
}

// fence is the land fence for act. It fetches the reservations from origin,
// then refuses, doing nothing of act, unless the run's own reservation is
// this person's from this copy and live (renewing it with term,
// renewIssueAtFence), and while a release another session is cutting holds every
// merge (releaseHold, C7). A run that holds no reservation fetches them all
// the same, for the hold (claim.FetchMergeHold, the judgement `abcd land`
// makes too). A fetch that fails is a wait by design either way
// (dcn-2610170116582725; fenceUnread). It returns the renewed expiry, zero
// for a run that holds no reservation, and the notice naming each release
// dated ahead that the hold did not count, "" when there is none. A hold that
// stands then answers for what the lane's branch changes (holdLaneChanges), so
// each path a landing carries is judged; the notice names a reservation that made.
//
// In a run with members, every issue the run still holds is fenced so, the
// lead's then each member's in Issues() order, and the first that does not
// hold refuses act naming it; the renewed expiry returned is the earliest.
func fence(c Context, lane Lane, term time.Duration, act fenceAct) (time.Time, string, error) {
	return fenceWith(c, lane, func(string) time.Duration { return term }, act)
}

// fenceWith is fence renewing the reservation on each issue id with term(id).
func fenceWith(c Context, lane Lane, term func(id string) time.Duration, act fenceAct) (time.Time, string, error) {
	// A run holding no issue it carries is judged as a run with no members
	// whose reservation is not recorded: by its stop's mark, then by whether
	// it ever reserved.
	if len(c.State.reservedIssues()) == 0 {
		// A stop's mark is what a take-over answers by reserving again.
		mark, err := runControl(c.RepoRoot, c.State.RunID)
		if err != nil {
			return time.Time{}, "", contend(string(StageLand), "", lane.ID,
				"the control record of run "+termsafe.Sanitize(c.State.RunID)+" cannot be read, so this lane does not "+act.not,
				"restore the run's control record")
		}
		if mark.Stop != nil && mark.Stop.HaltedAt != nil {
			return time.Time{}, "", contend(string(StageLand), "", lane.ID,
				"this run let its reservation on "+termsafe.Sanitize(c.State.Key)+" go and has not taken it again, so this lane does not "+act.not,
				"run `abcd implement resume --take "+c.State.RunID+"`, which reserves the work again before anything steps")
		}
		// A run that never reserved has nothing to hold. One that let its reservation go
		// holds it again only by reserving, which the renewal below reads.
		if !letItsReservationGo(c.State) {
			m, err := claim.FetchMergeHold(c.RepoRoot, c.Now, claimOptions(c.Now))
			var fe *claim.FetchError
			if r, ok := heldStopOf(err); ok {
				return time.Time{}, "", r
			}
			switch {
			case errors.As(err, &fe):
				return time.Time{}, "", fenceUnread(lane,
					"could not read the reservations from "+claim.Remote+": "+fe.Reason+", so no release hold could be judged and "+act.none,
					fe.Reason, "git fetch the reservations")
			case err != nil:
				return time.Time{}, "", refuse(string(StageLand), "", lane.ID, "the reservations could not be read at the land fence: "+err.Error(),
					"settle what it names, then run `abcd implement step` again")
			}
			notice := termsafe.Sanitize(m.Notice())
			if err := heldMerge(lane, m, act); err != nil {
				return time.Time{}, notice, err
			}
			return laneChangesHeld(c, lane, act, time.Time{}, notice)
		}
	}
	// Every issue the run carries is renewed, recorded as held or not: one let
	// go is refused by its renewal, as a run of its key alone is.
	var holds time.Time
	for _, id := range c.State.Issues() {
		until, err := renewIssueAtFence(c, lane, id, term(id), act)
		if err != nil {
			return time.Time{}, "", err
		}
		if holds.IsZero() || until.Before(holds) {
			holds = until
		}
	}
	notice, err := releaseHold(c, lane, act)
	if err != nil {
		return holds, notice, err
	}
	return laneChangesHeld(c, lane, act, holds, notice)
}

// laneChangesHeld ends the fence with holdLaneChanges, its clause beside notice.
func laneChangesHeld(c Context, lane Lane, act fenceAct, holds time.Time, notice string) (time.Time, string, error) {
	reserved, _, err := holdLaneChanges(c, lane, StageLand, act)
	if err != nil {
		return holds, notice, err
	}
	if notice != "" && reserved != "" {
		return holds, notice + "; " + reserved, nil
	}
	return holds, notice + reserved, nil
}

// letItsReservationGo reports whether a run with no reservation had one and let it go, which
// a run that never held one did not.
func letItsReservationGo(st State) bool {
	for i := len(st.Record) - 1; i >= 0; i-- {
		switch st.Record[i].Stage {
		case StageReservationReleased, StageReservationReleaseFailed, StageDriveReleased:
			return true
		case StageReservation, StageReservationRenewed:
			return false
		}
	}
	return false
}

// fenceUnread is the fence's wait on an origin it could not read: never a
// refusal a drain counts toward a stuck lane (stuck.go), whatever git says,
// since the drain's own read of origin at every move is what gives up on an
// origin that stays unread. A lost network also waits on the shared outage
// probe, as the push's own failure does (netFailure); what names the fetch.
func fenceUnread(lane Lane, reason, gitReason, what string) *Refusal {
	r := contend(string(StageLand), "", lane.ID, reason, "run abcd implement step again once origin answers")
	r.originUnread = true
	if implement.IsNetworkFailure(gitReason) {
		r.outage = &outageReport{service: implement.ServiceNetwork, kind: implement.OutageTool, lane: lane.ID, what: what}
	}
	return r
}

// releaseHold refuses act, as contention, while the reservations as the
// fence's renewal just fetched them show a release being cut that is not this
// copy's own (claim.MergeHolds, the judgement `abcd land` makes too, which
// keeps this copy's first sighting of a release dated ahead). It returns the
// notice naming each release dated ahead that the hold did not count.
func releaseHold(c Context, lane Lane, act fenceAct) (string, error) {
	m, err := claim.MergeHolds(c.RepoRoot, c.Now, claimOptions(c.Now))
	if err != nil {
		return "", refuse(string(StageLand), "", lane.ID, "the release holds could not be read at the land fence: "+err.Error(),
			"settle what it names, then run `abcd implement step` again")
	}
	return termsafe.Sanitize(m.Notice()), heldMerge(lane, m, act)
}

// heldMerge is the merge hold's refusal at the fence for act: every other
// session's lane, the same person's other copy included, leaves its pull
// request open (or its branch unpushed) for the cutting session to merge or
// hold. It names each release, its holder and until when.
func heldMerge(lane Lane, m claim.MergeHold, act fenceAct) error {
	if !m.Held() {
		return nil
	}
	r := contend(string(StageLand), "", lane.ID,
		termsafe.Sanitize(m.Reason()+", so this lane does not "+act.not),
		termsafe.Sanitize(act.stays+"; "+m.Waits()+", then run `abcd implement step` again"))
	r.releaseHeld = true
	return r
}

// renewIssueAtFence renews the run's own reservation at the fence for act: it
// fetches the reservations and refuses, doing nothing of act, unless the tip
// is this person's from this copy and live; when it holds, it renews it with
// term.
//
// It renews the reservation on id, the run's key or, in a run with members,
// any issue it holds, and a refusal names id.
func renewIssueAtFence(c Context, lane Lane, id string, term time.Duration, act fenceAct) (time.Time, error) {
	res, err := reserveRenewal(c.RepoRoot, claim.Request{Record: id, Renew: true, Live: true, Lease: term, Stage: renewalStage(c.State)},
		claimOptions(c.Now))
	if err == nil {
		return res.ExpiresAt, nil
	}
	stage := string(StageLand)
	again := "run `abcd implement step` again"
	reserveAgain := "reserve it again with abcd build " + id
	if c.State.ReservedAt == nil {
		reserveAgain = "reserve it again (`abcd reserve " + id + " --footprint <path>`, once per path the work changes) and run `abcd implement step` again, or discard the lane (`abcd implement step --run " + c.State.RunID + " --discard " + lane.ID + "`)"
	}
	not := ", so this lane does not " + act.not
	var fe *claim.FetchError
	var nh *claim.NotHeld
	if r, ok := heldStopOf(err); ok {
		return time.Time{}, r
	}
	switch {
	case errors.As(err, &fe):
		return time.Time{}, fenceUnread(lane,
			"could not read the reservation on "+id+" from "+claim.Remote+": "+fe.Reason+", so "+act.none,
			fe.Reason, "git fetch the reservation on "+id)
	case errors.As(err, &nh):
		switch nh.Why {
		case claim.NotHeldAnotherPerson:
			r := contend(stage, "", lane.ID,
				fmt.Sprintf("the reservation on %s is now %s's, until %s%s", id, nh.Holder, stamp(nh.Expiry), not),
				act.stays+"; take other work, or settle the record with "+nh.Holder+", then "+again)
			r.final = notThisLanes("the reservation on " + id + " is now " + nh.Holder + "'s")
			return time.Time{}, r
		case claim.NotHeldAnotherCopy:
			return time.Time{}, contend(stage, "", lane.ID,
				"the reservation on "+id+" moved to "+nh.YourCopy+not+" here",
				"carry the lane on from that copy, or take the reservation back here (`abcd reserve "+id+" --take-over --footprint <path>`), then "+again)
		case claim.NotHeldReleased:
			if nh.Derived {
				r := contend(stage, "", lane.ID,
					"the reservation on "+id+" was released: "+id+" is finished on "+claim.Remote+"'s default branch"+not,
					"confirm the record is finished on the default branch, and hand the lane back or close its pull request")
				r.final = notThisLanes(id + " is finished on " + claim.Remote + "'s default branch")
				return time.Time{}, r
			}
			return time.Time{}, contend(stage, "", lane.ID,
				"the reservation on "+id+" was released at "+stamp(nh.ReleasedAt)+not, reserveAgain)
		case claim.NotHeldAbsent:
			return time.Time{}, contend(stage, "", lane.ID,
				"the reservation on "+id+" is gone from "+claim.Remote+not, reserveAgain)
		case claim.NotHeldUnreadable:
			return time.Time{}, contend(stage, "", lane.ID,
				"the reservation on "+id+" is unreadable ("+nh.Unreadable+")"+not,
				"it can be taken over once its hold ends at "+stamp(nh.Expiry)+" and five minutes more; then "+reserveAgain)
		case claim.NotHeldLapsed:
			return time.Time{}, contend(stage, "", lane.ID,
				"your reservation on "+id+" lapsed at "+stamp(nh.Expiry)+not,
				again+": a step renews this copy's lapsed reservation before its stage")
		}
	case errors.Is(err, claim.ErrBackOff):
		return time.Time{}, contend(stage, "", lane.ID,
			"the reservation on "+id+" could not be renewed: "+err.Error()+"; so this lane does not "+act.not,
			"take it up with the holder it names, then "+again)
	}
	return time.Time{}, refuse(stage, "", lane.ID, "the reservation on "+id+" could not be renewed at the land fence: "+err.Error(),
		"settle what it names, then "+again)
}

// completesRun reports whether the lane laneID, landing, is the run's last:
// no step pending and every other lane done. Only that lane's landing ends
// the run's hold on its key; an earlier lane leaves the reservation holding
// for its siblings.
func completesRun(st State, laneID string) bool {
	if len(st.Pending) > 0 {
		return false
	}
	for _, l := range st.Lanes {
		if l.ID != laneID && l.Stage != StageDone {
			return false
		}
	}
	return true
}

// tidyReservation is the tidy-up after the merge: once the ancestor check has
// proved the run's last lane landed, the reservation has already stopped
// counting (the record is finished on the default branch), and a tombstone is
// pushed over it while it is still this person's from this copy. Another
// person's or another copy's is left as it stands and named. It returns the
// landing note's clause, "" for a run that holds no reservation or a lane that
// does not complete the run; a failure is named there and never undoes the
// landing. A run with members tombstones every issue it still holds, the
// lead's then each member's, and joins their clauses, whether or not the
// lead's reserved_at is set: a lead handed back alone was released with its
// own tombstone then, and its members are still held (holdsAny).
func tidyReservation(c Context, lane Lane) string {
	if !c.State.holdsAny() || !completesRun(c.State, lane.ID) {
		return ""
	}
	out := ""
	for _, id := range c.State.reservedIssues() {
		clause, failed := releaseReservation(c.RepoRoot, id, "", c.Now)
		if failed {
			clause += "; the landing stands, and the reservation counts as released while " + id + " is finished on the default branch"
		}
		out = joinNext(out, clause)
	}
	return out
}

// releaseReservation pushes a tombstone over the run's reservation on id
// while it is still this person's from this copy, and says what came of it:
// released, already released, left as it stands with its holder named, or a
// fetch or push that failed (failed is then true). It never refuses. The
// clause quotes a refusal and a holder, both derived from the remote, so it
// is returned terminal-safe and home-redacted for every caller.
//
// A kind other than "" publishes a hand-back (spc-2610161044461448 step 3):
// the tombstone names the kind and the blob id of the issue's record on
// origin's default branch, so no drain on any account takes the issue again
// until a person changes that record.
func releaseReservation(repoRoot, id, kind string, now time.Time) (clause string, failed bool) {
	return releaseReservationAt(repoRoot, id, "", kind, now)
}

// releaseReservationAt is releaseReservation of the one reservation commit
// tip names ("" for whichever the tip holds): one renewed or reserved again
// since is left as it stands.
func releaseReservationAt(repoRoot, id, tip, kind string, now time.Time) (clause string, failed bool) {
	out := releaseAt(repoRoot, id, tip, kind, "", now)
	return out.clause, out.failed
}

// released is what one release came to: the clause the caller writes, whether
// it failed (a fetch or a push that did not reach origin, or a refusal the
// tip gave for a reason of its own: the reservation still holds, so the
// release is due again), and, for a release asked to publish a hand-back,
// why the hand-back is not on origin and is still due ("" when it was
// published, or is no longer due: the record changed, origin holds no one
// record of it, the tombstone would pass the cap, or the tip already marks
// one). A default branch that could not be read keeps it due. published is
// true only when this release's push put the hand-back on origin.
type released struct {
	clause    string
	failed    bool
	pending   string
	published bool
}

// releaseAt is the one release the loop makes: claim's release of id, fenced
// on tip when it names one, publishing kind when it is not "", judged over
// blob when it is not "" (claim.Request.HandBackBlob). The clause quotes a
// refusal and a holder, both derived from the remote, so it is returned
// terminal-safe and home-redacted for every caller.
func releaseAt(repoRoot, id, tip, kind, blob string, now time.Time) released {
	return releaseWith(repoRoot, claim.Request{Record: id, Release: true, Tip: tip, HandBack: kind, HandBackBlob: blob}, now)
}

// releaseOverAbsent publishes the hand-back kind, judged over blob, on a
// branch origin no longer holds, as its first commit
// (claim.Request.OverAbsent), and reads the outcome as releaseAt does.
func releaseOverAbsent(repoRoot, id, kind, blob string, now time.Time) released {
	return releaseWith(repoRoot, claim.Request{Record: id, Release: true, HandBack: kind, HandBackBlob: blob, OverAbsent: true}, now)
}

// releaseWith makes the release req asks for and says what it came to.
func releaseWith(repoRoot string, req claim.Request, now time.Time) (out released) {
	id, kind := req.Record, req.HandBack
	defer func() {
		out.clause = termsafe.Sanitize(fsutil.RedactHome(out.clause))
		out.pending = termsafe.Sanitize(fsutil.RedactHome(out.pending))
	}()
	res, err := claimReserve(repoRoot, req, claimOptions(now))
	// A release over an absent branch finds no reservation to release: it
	// pushes a tombstone to the branch, or nothing.
	already, tombstone := "the reservation on "+id+" was already released", "released the reservation on "+id+" with a tombstone"
	if req.OverAbsent {
		already, tombstone = "nothing was pushed to "+id+"'s branch", "pushed a tombstone to "+id+"'s branch"
	}
	var nh *claim.NotHeld
	switch {
	case err == nil && res.Act == claim.ActAlreadyReleased && kind != "" && res.HandBackUnpublished != "":
		out = released{clause: already + "; " + res.HandBackUnpublished}
		if res.HandBackUnread {
			out.pending = out.clause
		}
		return out
	case err == nil && res.Act == claim.ActAlreadyReleased:
		return released{clause: already}
	case err == nil && kind != "" && res.HandBackUnpublished != "":
		out = released{clause: tombstone + " (" + shortSHA(res.Commit) + "); " + res.HandBackUnpublished}
		if res.HandBackUnread {
			out.pending = out.clause
		}
		return out
	case err == nil && kind != "":
		return released{published: true, clause: tombstone + " (" + shortSHA(res.Commit) + ") marking it handed back as " + kind +
			", so no drain takes it again until its record changes on " + claim.Remote + "'s default branch"}
	case err == nil && res.HandBackKept != nil:
		return released{clause: tombstone + " (" + shortSHA(res.Commit) + "); " + res.HandBackKept.KeptNote(id)}
	case err == nil:
		return released{clause: tombstone + " (" + shortSHA(res.Commit) + ")"}
	case errors.As(err, &nh) && nh.Why == claim.NotHeldAnotherPerson:
		out = released{clause: "left the reservation on " + id + " as it stands: it is " + nh.Holder + "'s"}
	case errors.As(err, &nh) && nh.Why == claim.NotHeldAnotherCopy:
		out = released{clause: "left the reservation on " + id + " as it stands: " + nh.YourCopy + " holds it"}
	case errors.As(err, &nh) && nh.Why == claim.NotHeldMoved && req.OverAbsent:
		out = released{clause: "left the reservation on " + id + " as it stands: it was reserved again since its branch was found absent"}
	case errors.As(err, &nh) && nh.Why == claim.NotHeldMoved:
		out = released{clause: "left the reservation on " + id + " as it stands: it was renewed or reserved again since the drain took it"}
	case errors.Is(err, claim.ErrRefused) && !isPushFailure(err):
		// A refusal of the tip's own (a message it may not write, a tip it
		// cannot read) leaves the reservation holding: it is never logged as
		// released, and the drain routing a hand-back tries it again.
		out = released{clause: "could not release the reservation on " + id + ": " + err.Error(), failed: true}
	default:
		out = released{clause: "could not push the tombstone over the reservation on " + id + ": " + err.Error(), failed: true}
	}
	if kind != "" {
		out.pending = out.clause
	}
	return out
}

// isPushFailure reports whether err is a reservation act that failed reaching
// origin, a fetch or a push, rather than a refusal judged on the tip.
func isPushFailure(err error) bool {
	var fe *claim.FetchError
	var pe *claim.PushError
	return errors.As(err, &fe) || errors.As(err, &pe)
}

// reserved is what a run's reservation act came to: when it was made, the
// run record's line for it, whether it was fresh (a reserve or a take-over)
// rather than a renewal of one this copy already held, so only a fresh one is
// released when the run is not created, and why it could not ask the forge
// whether origin is a fork ("" when it asked, or asked nothing). warnings
// are the act's warnings of a footprint path naming a directory
// (claim.DirectoryFootprint.Warning), which the start passes on.
type reserved struct {
	at            *time.Time
	note          string
	fresh         bool
	forkUnchecked string
	forkAllowed   string
	warnings      []string
}

// reserveKey reserves a run's key on origin for this copy with req's
// footprint (and its take-over and lease), and returns the run record's line
// for it. The caller has found a remote named origin. Another's hold is the
// back-off, contention at the reservation check; any other refusal stops the
// start.
func reserveKey(repoRoot, key string, req claim.Request, now time.Time) (reserved, error) {
	req.Record = key
	res, err := reserveFresh(repoRoot, req, claimOptions(now))
	return reservedNote(res, err, now)
}

// reserveForJudgement reserves id on origin for the judgement the drain is
// about to ask over it, with footprint (and --take-over), and returns the
// drain's hold: the reservation the act made. Every push it makes is the
// drain's, a renewal of this person's reservation that had lapsed included,
// so the drain records it and releases it; the one exception is a renewal of
// a reservation this person still held live from this copy (made by hand,
// which the move's view could not show it), which gives no hold (nil): it is
// never the drain's to release. Another's hold is contention, as for
// reserveKey.
//
// A drain move passes over every issue with a live run here before it
// reserves, so the act reaches an issue whose lane in this checkout holds it
// live only when a concurrent `abcd build` started that run after the move
// read the runs. For that case the request names the lane's stage: when the
// act renews the lane's own live hold, the renewal keeps the stage another
// account reads rather than clearing it (spc-2610161044461448 step 18,
// dcn-2610170809478944); a fresh or lapsed hold names none. Under
// --take-over the request names no stage at all: a take-over is never a
// renewal that may carry one, and claim refuses a stage beside it.
func reserveForJudgement(repoRoot, id string, footprint []string, takeOver bool, now time.Time) (*DrainHold, error) {
	stage := ""
	if runs, err := Runs(repoRoot); err == nil && !takeOver {
		if run, ok := liveRun(runs, id, true, false); ok {
			stage = renewalStage(run)
		}
	}
	res, err := claim.Reserve(repoRoot, claim.Request{Record: id, Footprint: footprint, TakeOver: takeOver, Drain: true, Stage: stage}, claimOptions(now))
	if _, err := reservedNote(res, err, now); err != nil {
		return nil, err
	}
	if res.Act == claim.ActRenewed && res.RenewedLive {
		return nil, nil
	}
	return &DrainHold{Commit: res.Commit, ClaimedAt: res.ClaimedAt, ExpiresAt: res.ExpiresAt,
		ForkUnchecked: res.ForkUnchecked, ForkAllowed: res.ForkAllowed}, nil
}

// reservedNote is reserveKey's reading of a reservation act's outcome: the
// run record's line for it, or the refusal. A fork check the act could not
// make is named in the line, as reserve names it, so the run record says so.
func reservedNote(res claim.Result, err error, now time.Time) (reserved, error) {
	if err != nil {
		if errors.Is(err, claim.ErrBackOff) {
			r := contend(StageReservation, CheckReservation, "", err.Error(),
				"take other work; `abcd peers --list` lists the reservations on "+claim.Remote)
			r.recordFinished = errors.Is(err, claim.ErrFinished)
			return reserved{}, r
		}
		if ce := (*claim.CapError)(nil); errors.As(err, &ce) {
			r := refuse(StageReservation, "", "", err.Error(), "wait for one of your pull requests to merge, which ends its reservation, then run the verb again")
			r.capped = slices.Clone(ce.Held)
			return reserved{}, r
		}
		r := refuse(StageReservation, "", "", err.Error(), "settle what it names, then run the verb again")
		r.originUnread = isPushFailure(err)
		r.overCap = errors.Is(err, claim.ErrOverCap)
		return reserved{}, r
	}
	verb := map[claim.Act]string{claim.ActReserved: "reserved", claim.ActRenewed: "renewed the reservation on",
		claim.ActTakenOver: "took over the reservation on"}[res.Act]
	note := fmt.Sprintf("%s %s on %s for this copy until %s, footprint: %s", verb, res.Record, claim.Remote,
		stamp(res.ExpiresAt), strings.Join(res.Footprint, ", "))
	// A person's own reservation over a hand-back goes ahead, and says so
	// (spc-2610161044461448 step 3); a drain's backed off above.
	if res.HandedBack != nil {
		note += "; " + res.HandedBack.Note(res.Record)
	}
	if res.ForkUnchecked != "" {
		note += "; " + claim.ForkUncheckedLine(res.ForkUnchecked)
	}
	if res.ForkAllowed != "" {
		note += "; " + claim.ForkAllowedLine(res.ForkAllowed)
	}
	t := now
	r := reserved{at: &t, note: note, fresh: res.Act != claim.ActRenewed,
		forkUnchecked: res.ForkUnchecked, forkAllowed: res.ForkAllowed}
	for _, d := range res.Directories {
		r.warnings = append(r.warnings, d.Warning())
	}
	return r, nil
}

// reserveStart is a new run's reservation, once its checks pass and before
// it is created: in a checkout with a remote named origin, the key is
// reserved with the footprint the caller read (the drain's, from the issue's
// found_at) or, when it named none, the one the run's record names
// (runFootprint), and --take-over passes through. A checkout with no remote
// named origin has nowhere to reserve, and reserves nothing (nil, "").
func reserveStart(repoRoot string, chk CheckResult, o Options) (reserved, error) {
	if o.noReserve || o.Trial {
		return reserved{}, nil
	}
	if o.held != nil {
		t := o.held.at
		return reserved{at: &t, note: o.held.note, forkUnchecked: o.held.forkUnchecked, forkAllowed: o.held.forkAllowed}, nil
	}
	ok, err := claim.HasOrigin(repoRoot)
	if err != nil || !ok {
		return reserved{}, err
	}
	fp := o.reserve
	if fp == nil {
		if fp, err = runFootprint(repoRoot, chk.Key, chk.Spec, nil, "nothing was started"); err != nil {
			return reserved{}, err
		}
	}
	return reserveKey(repoRoot, chk.Key, claim.Request{Footprint: fp, TakeOver: o.TakeOver, Drain: o.drain}, o.now())
}

// heldReservation is the reservation a drain took on an issue before it
// asked the judgement over it, as the move's view shows it: when it was
// claimed, the run record's line for it, and the fork check the reservation
// could not make or waived (DrainHold). The lane a no opens starts on it with
// no second push; it is not fresh, so a start that then fails leaves it to the
// drain, which releases it.
type heldReservation struct {
	at                         time.Time
	note                       string
	forkUnchecked, forkAllowed string
}

// reserveResumed is a resumed run's reservation: `abcd build` over a run in
// progress reserves its key again, with the footprint its record names, so a
// run started before reservations (or before its checkout had an origin)
// takes one, a reservation `build --release` released is taken again, one
// this copy holds live is renewed, keeping its footprint and term
// (reserveAgain), so a resume never cuts the day the land fence gave a pull
// request waiting on a person nor meets an overlap a race let in, and one
// whose footprint the record has since widened is reserved again with the
// widened footprint, judged for overlap. Only a run whose lane is at its
// landing can hold a narrowed tip, so only there is an issue's tip within its
// found_at renewed as it stands (reserveAgain's landing). A run
// handed back starts nothing further and reserves nothing. The run's state
// records the reservation, and tells again what a limit's release marked, in one write;
// a refusal leaves the run unchanged. Where the run let the issue go and its record
// has changed on origin's default branch since (recordMovedOn), a drain's act (o.drain)
// is refused before anything is pushed, and a person's goes ahead and says so.
func reserveResumed(repoRoot string, res *StartResult, o Options) error {
	return reserveTaken(repoRoot, res, o, true)
}

// reserveTaken is reserveResumed; a take-over passes retell false, since it restarts what
// the marks say has no agent, and a role told again would read as one that may have.
//
// A run with members holds each issue of Issues() again, in that order, each with its
// own footprint and the paths widened onto its hold, and compares every issue's record
// on origin's default branch before anything is pushed, so a drain's take-up whose
// member's record moved is refused as the lead's is, having pushed nothing. A take-up
// that has held some issues again and then meets a refusal on the next, another
// holder's back-off or any other, first releases plainly every reservation it made
// fresh in this call, then returns the refusal naming the issue it stopped at: the
// run is left holding nothing it took here and its state unchanged, as a refusal
// leaves a run with no members. A fresh hold whose release did not reach origin is
// named in the refusal with when its lease lapses.
func reserveTaken(repoRoot string, res *StartResult, o Options, retell bool) error {
	if o.noReserve || o.Trial {
		return nil
	}
	ok, err := claim.HasOrigin(repoRoot)
	if err != nil || !ok {
		return err
	}
	st, err := ReadState(repoRoot, res.RunID)
	if err != nil {
		return err
	}
	if st.handedBack() {
		return nil
	}
	// Compared first, since a record gone from the checkout as well as from origin
	// has no found_at left to read and is the same change.
	now := o.now()
	since := recordMovedOn(repoRoot, st, now)
	if o.drain {
		if since.moved != "" {
			rf := refuse(StageDrain, CheckReservation, "", since.moved+"; nothing was reserved", "take other work; a later drain takes the issue as its record now stands")
			rf.recordMoved = true
			// The issue whose record moved, in a run with members, which the
			// drop routes alone (spc-2611201455051897 step 5).
			rf.takeUpIssue = since.issue
			return rf
		}
		if since.unread != "" {
			rf := refuse(StageReservation, "", "", since.unread+"; nothing was reserved", "run the verb again once "+claim.Remote+" answers")
			rf.originUnread = true
			return rf
		}
	}
	var fp []string
	if ap := st.autoPlanLane(); ap != nil {
		// An auto-plan run has no spec yet: it reserves the draft's two
		// paths, as its start did (autoplan.go).
		fp = autoPlanFootprint(*ap)
	} else if fp, err = runFootprint(repoRoot, st.Key, st.Spec, st.builtSteps(), res.RunID+" is unchanged"); err != nil {
		return err
	} else {
		// A path only a landed step needed, the packages a step the spec does
		// not yet mark landed names, or a path a landed lane widened to, is
		// left out by the rule each landing's renewal narrows by
		// (inFlightFootprint), so a resume is never refused over a hold a peer
		// took on it once the step landed. While a lane is mid-edit, only
		// what this copy's tip still names of it is reserved again, below.
		fp = inFlightFootprint(repoRoot, st, heldWith(fp, widenedPathsFor(st, st.Key)), nil)
	}
	// A reservation the run could not record is released again, and peers would see the
	// issue flap on each retry, so the lock is looked at before anything is pushed, and so
	// is the judge of the save that records it: a run whose file states another version,
	// which this session may not save whole (mayWholeSave), is refused here, unreserved.
	// Both are read outside the lock the save takes, since the push cannot be made inside
	// it: that lock is every run's in the checkout, held for a few seconds at most, and a
	// push can outlast it. So a window remains: a lock taken, or a driver recorded over
	// this session's claim, between this judge and the save leaves the save refused after
	// the push, and a reservation this call made fresh is released again, as before.
	if err := withLock(repoRoot, func(*os.Root) error { return nil }); err != nil {
		return err
	}
	if left := wholeSaveLeft(repoRoot, res.RunID, o); left != nil {
		return left
	}
	i := st.current()
	landing := i >= 0 && st.Lanes[i].Stage == StageLand
	var made []heldAgain
	for _, id := range st.Issues() {
		ifp := fp
		if m := st.member(id); m >= 0 {
			ifp = heldWith(st.Bundle[m].Footprint, widenedPathsFor(st, id))
		}
		r, err := reserveAgain(repoRoot, id, ifp, o.TakeOver, o.drain, landing, renewalStage(st), now, func(tip []string) []string {
			return inFlightFootprint(repoRoot, st, tip, tip)
		})
		if err != nil {
			if !st.hasMembers() {
				return err
			}
			return stoppedTakeUp(repoRoot, st, id, err, made, now)
		}
		made = append(made, heldAgain{id: id, r: r})
	}
	// A person's own, as one over a hand-back is (claim's HandBack.Note).
	const own = "; this reservation is a person's own, so it was made"
	for k := range made {
		moved, unread := since.moved, since.unread
		if st.hasMembers() {
			moved, unread = since.of(made[k].id)
		}
		if moved != "" {
			made[k].r.note += "; " + moved + ", and the lane's brief reads it as it stood at the lane's base" + own
		}
		if unread != "" {
			made[k].r.note += "; " + unread + own
		}
	}
	if err := saveRun(repoRoot, res.RunID, o, func(_ *os.Root, st *State) (bool, error) {
		for _, h := range made {
			if m := st.member(h.id); m >= 0 {
				if st.Bundle[m].ReservedAt == nil {
					st.Bundle[m].ReservedAt = h.r.at
				}
			} else if st.ReservedAt == nil {
				st.ReservedAt = h.r.at
			}
			st.Record = append(st.Record, Entry{At: now, Stage: StageReservation, Note: h.r.note, Issue: st.issueOn(h.id)})
		}
		if retell {
			retellKept(st, limitKept, now)
		}
		st.UpdatedAt = now
		return true, nil
	}); err != nil {
		for _, h := range made {
			if h.r.fresh {
				releaseKey(repoRoot, h.id, now)
			}
		}
		return err
	}
	tellHeldAgain(res, st, made)
	return nil
}

// tellHeldAgain gives res what a take-up held again (made): the first hold's
// note and fork judgement, each member's note after it, and every hold's
// warnings. A take-up that held nothing again, which a run the state reader
// admits never is (bundleWritten), tells nothing.
func tellHeldAgain(res *StartResult, st State, made []heldAgain) {
	if len(made) == 0 {
		return
	}
	lead := made[0].r
	res.Reservation, res.ForkUnchecked, res.ForkAllowed = lead.note, lead.forkUnchecked, lead.forkAllowed
	res.ReservationWarnings = nil
	for _, h := range made {
		if st.hasMembers() && h.id != made[0].id {
			res.Reservation += "; " + h.r.note
		}
		res.ReservationWarnings = append(res.ReservationWarnings, h.r.warnings...)
	}
}

// takeUpHold is a hold a stopped take-up made fresh and could not release:
// the issue, when it was made, its reservation line and its failed release's.
type takeUpHold struct {
	id, held, failed string
	at               *time.Time
}

// heldAgain is one issue a take-up held again, and the act that held it.
type heldAgain struct {
	id string
	r  reserved
}

// stoppedTakeUp is a take-up of a run with members that met err holding id again:
// every reservation made fresh in the call (made) is released plainly first, and the
// refusal is then returned naming id, with every flag a caller routes it by kept. A
// fresh hold whose release did not reach origin is named with when its lease lapses, and
// carried on the refusal (takeUpLeft) for a drop to keep on the run.
func stoppedTakeUp(repoRoot string, st State, id string, err error, made []heldAgain, now time.Time) error {
	var released, left []string
	var kept []takeUpHold
	for _, h := range made {
		if !h.r.fresh {
			continue
		}
		clause, failed := releaseReservation(repoRoot, h.id, "", now)
		if failed {
			tail, _, _ := lapseTail(repoRoot, st.forIssue(h.id), now)
			left = append(left, clause+tail)
			kept = append(kept, takeUpHold{id: h.id, at: h.r.at, held: h.r.note, failed: clause + tail})
			continue
		}
		released = append(released, h.id)
	}
	rf, ok := AsRefusal(err)
	if !ok {
		rf = refuse(StageReservation, "", "", err.Error(), "settle what it names, then run the verb again")
	}
	out := *rf
	what := "having held nothing again before it"
	if len(released) > 0 {
		what = "having released plainly what it had held again (" + strings.Join(released, ", ") + ")"
	}
	out.Reason = fmt.Sprintf("the take-up of %s's run stopped at %s, %s: %s", st.Key, id, what, rf.Reason)
	out.takeUpIssue = id
	out.takeUpLeft = kept
	for _, l := range left {
		out.Reason += "; " + l
	}
	return &out
}

// reserveAgain is a resumed run's reservation act. Over this copy's own live
// reservation, as last fetched, whose footprint covers every path the
// record names now (fp), it is a renewal keeping the tip's footprint and
// term (claim.RenewalTerm), so a resume never cuts the fence's day and, as an act
// that widens nothing, is not judged for overlap: an overlap a race let in
// would otherwise refuse the resume while `implement step` renews the very
// same reservation. A record whose footprint widened since the tip was
// written (a spec's packages line that gained a path) is reserved with it,
// so the widening is published and judged for overlap like any reservation,
// with the tip's term, so a widening resume never cuts the fence's day either.
// An issue's tip, while its lane is at its landing (landing), is the
// narrowing of that landing (narrow.go) to the files the lane changed, a
// path the lane widened to beyond its found_at (widen.go) among
// them, renewed as it stands, never read as a widening: no implementer edits
// at the landing, and a lane leaving it for a fresh round reserves its
// found_at again (reserveOnLeavingLand). Anywhere short of the landing
// nothing has narrowed it, so a tip narrower than the found_at is a found_at
// widened mid-run, and is widened like an intent's.
// A renewal the fetched tip shows the view was stale for (the reservation
// gone, released by a tombstone, or moved to this person's other copy)
// falls back to the reservation any other resume makes: a reserve with the
// record's footprint, --take-over passed through. For a record whose tip
// this copy holds, live, lapsed or released, that footprint is the found_at, or
// the spec's packages, with the tip's paths beside it, so a path the lane
// widened to (widen.go) is never dropped by a widening, a revival or a
// fallback (iss-2611101316537446); a tip since deleted loses
// nothing, since the caller's fp already names what the run record says the lane
// widened to (widenedPaths). The tip's paths are first passed through
// inFlight, when it is set, so a tip still naming what only a landed step of
// an intent run needed (a landing the run stopped after, before the renewal
// that narrows it) gives those paths back rather than reserving them again,
// unless a lane is mid-edit, whose edits may lie under them: the tip, live,
// lapsed or released by a tombstone alike, is then kept as it names them, and
// a path it no longer names is never taken back (inFlightFootprint). A drain's act (drain) carries
// the drain's mark on every reservation it pushes, so a hand-back standing on the
// issue backs it off; a renewal of this copy's own live tip carries none, since
// that tip is no hand-back. A person's resume goes over a hand-back and says so.
func reserveAgain(repoRoot, key string, fp []string, takeOver, drain, landing bool, stage string, now time.Time, inFlight func(tip []string) []string) (reserved, error) {
	plain := claim.Request{Footprint: fp, TakeOver: takeOver, Drain: drain}
	snap, err := claim.View(repoRoot, now)
	if err != nil {
		return reserveKey(repoRoot, key, plain, now)
	}
	r, ok := snap.Lookup(key)
	// A tip this copy holds, live or lapsed, or released with a tombstone that
	// keeps its footprint, as a drive lets a lane go for a limit, names the
	// paths its lanes widened to beyond the found_at or the spec's packages
	// (widen.go), and the lanes' branches change them: a reservation made again
	// keeps them beside the record's footprint rather than dropping them.
	if ok && r.Copy == claim.CopyThis &&
		(r.State == claim.StateLive || r.State == claim.StateExpired || r.ReleasedBy == claim.ReleasedByTombstone) {
		tip := r.Footprint
		if inFlight != nil {
			tip = inFlight(tip)
		}
		fp = heldWith(fp, tip)
		plain.Footprint = fp
	}
	if !ok || r.Copy != claim.CopyThis || r.State != claim.StateLive {
		return reserveKey(repoRoot, key, plain, now)
	}
	// An issue run's tip, its lane at the landing, is the narrowing that
	// landing made (narrow.go), a path the lane widened to beyond the
	// record's footprint included, never a widening of the record: the
	// resume renews it as it stands, so it neither publishes the whole
	// found_at again nor is refused by an overlap the narrowing let in.
	narrowed := landing && validIssueKey(key)
	if !narrowed && !covers(r.Footprint, fp) {
		return widenReservation(repoRoot, key, fp, takeOver, drain, r, now)
	}
	res, err := reserveRenewal(repoRoot, claim.Request{Record: key, Renew: true, Lease: claim.RenewalTerm(r), Stage: stage}, claimOptions(now))
	var nh *claim.NotHeld
	if errors.As(err, &nh) && (nh.Why == claim.NotHeldAbsent || nh.Why == claim.NotHeldAnotherCopy ||
		(nh.Why == claim.NotHeldReleased && !nh.Derived)) {
		return reserveKey(repoRoot, key, plain, now)
	}
	return reservedNote(res, err, now)
}

// widenReservation reserves key again with fp, a footprint the tip own does
// not cover, keeping own's term: the widening is published and judged for
// overlap (and against the cap) like any reservation, so a widening never
// cuts the day a fence gave a pull request either.
func widenReservation(repoRoot, key string, fp []string, takeOver, drain bool, own claim.Reservation, now time.Time) (reserved, error) {
	return reserveKey(repoRoot, key, claim.Request{Footprint: fp, TakeOver: takeOver, Drain: drain, Lease: claim.RenewalTerm(own)}, now)
}

// reserveOnLeavingLand reserves an issue lane's whole found_at again when the
// lane leaves its landing for an earlier stage (a landing's sync sends it to
// a fresh round), before the lane goes on (dcn-2610170947246937, refining
// dcn-2610170919040486): the landing's renewal may have narrowed the
// reservation to the lane's changes, and the fix round that may follow can
// change any file of the found_at. The sync calls it once it knows it will
// merge and before it merges (mergeDefault; dcn-2610171009498218), so a
// refusal leaves the branch and the worktree at the judged head; the move
// calls it for any other way back from the landing (performMove), to is the
// stage the lane goes to. A tip the view shows lost is the land fence's to
// stop, and a run holding no reservation takes no act. The widening is the
// one a resume makes (widenReservation), judged for overlap and against the
// cap; a refusal of it refuses the step for a person, naming what it met,
// with nothing merged by the step and nothing pushed, and the lane stays at
// its landing. note is the run record's line for a widening made. In a run
// with members the hold judged is the one the lane's widened paths sit on
// (widenKey): the lead's while it is held, and otherwise the member's they
// were moved onto, whichever of the run's issues' reserved_at is set.
//
// A reservation that needs no widening, an intent run's or an issue run's
// already covering its found_at, is judged again for overlap with the same
// person's other copy on its whole footprint as the lane goes back to
// editing (to anything but held; iss-2610261837062463,
// dcn-2610300422481486): a lapsed revival with every lane past editing was
// judged against that copy only on the files the lanes had changed
// (revivalChangedFiles), and the fresh round's implementer may change any
// other. A hold is no fresh round and is not judged. The reservations are
// fetched first; an overlap, a fetch that fails but for a lost network, or a
// view that cannot be read after the fetch refuses the step as a widening's
// refusal does, a lost network waits on the shared outage probe as the
// default branch's fetch does (dcn-2610300615451659), and either way the lane
// stays at its landing.
func reserveOnLeavingLand(repoRoot string, st State, lane Lane, to Stage, now time.Time) (note string, err error) {
	if !st.holdsAny() {
		return "", nil
	}
	issue := st.Issue() != ""
	// key is the hold the lane's widened paths sit on (widenKey): the lead's,
	// or, once the lead was handed back alone, the member's they were moved
	// onto (widenOnto), which is judged in its place with its own footprint.
	key := widenKey(st)
	var fp []string
	if m := st.member(key); issue && m >= 0 {
		fp = slices.Clone(st.Bundle[m].Footprint)
	} else if issue {
		if fp, err = runFootprint(repoRoot, st.Key, st.Spec, st.builtSteps(), "the lane stays at its landing and nothing is pushed"); err != nil {
			return "", err
		}
	}
	snap, err := claim.View(repoRoot, now)
	if err != nil {
		return "", refuse(string(StageLand), "", lane.ID,
			"the lane leaves its landing for a fresh round, and its reservation on "+key+" cannot be read to judge it again: "+fsutil.RedactHome(err.Error())+"; the lane stays at its landing and nothing is pushed",
			"settle what it names, then run `abcd implement step` again")
	}
	own, ok := snap.Lookup(key)
	if !ok || own.Copy != claim.CopyThis || (own.State != claim.StateLive && own.State != claim.StateExpired) {
		return "", nil
	}
	if issue && !covers(own.Footprint, fp) {
		// The narrowed tip names the files the lane changed, a path it widened
		// to beyond the found_at among them (widen.go), and the fresh round
		// still changes those: they are kept beside the found_at.
		fp = heldWith(fp, own.Footprint)
		r, err := widenReservation(repoRoot, key, fp, false, false, own, now)
		if err != nil {
			reason := err.Error()
			if rf, ok := AsRefusal(err); ok {
				reason = rf.Reason
			}
			return "", refuse(string(StageLand), "", lane.ID,
				fmt.Sprintf("the lane leaves its landing for a fresh round, whose fix round may change any file of %s's found_at, but its reservation, narrowed to %s, cannot be widened back to %s: %s; the lane stays at its landing, its branch at the judged head %s, with nothing merged and nothing pushed",
					key, strings.Join(own.Footprint, ", "), strings.Join(fp, ", "), reason, shortSHA(lane.HeadSHA)),
				"wait for the reservation it names to end, or settle it with its holder, then run `abcd implement step` again; or hand the lane back so the issue is built again")
		}
		return r.note + ", widened again as the lane leaves its landing for a fresh round", nil
	}
	if to == StageHeld {
		return "", nil
	}
	// The step fetched no reservation unless a renewal was due, so the other
	// copy's are fetched now, as every act fetches before it judges. A lost
	// network is waited out on the shared probe, as the default branch's
	// fetch is (fetchRefusal); any other failed fetch, or a view that cannot
	// be read after a good one, refuses the step for a person. Either way the
	// lane stays at its landing with nothing merged and nothing pushed.
	if _, ferr := claim.Fetch(repoRoot, claimOptions(now)); errors.Is(ferr, claim.ErrNoOrigin) {
		return "", nil
	} else if r, ok := heldStopOf(ferr); ok {
		return "", r
	} else if ferr != nil {
		reason := ferr.Error()
		if fe := (*claim.FetchError)(nil); errors.As(ferr, &fe) {
			reason = fe.Reason
		}
		if r := netFailure(StageLand, lane.ID, "git fetch the reservations", errors.New(reason)); r != nil {
			return "", r
		}
		return "", refuse(string(StageLand), "", lane.ID,
			"the lane leaves its landing for a fresh round, and the reservations cannot be fetched to judge "+key+"'s again against your other copy: "+fsutil.RedactHome(reason)+"; the lane stays at its landing and nothing is pushed",
			"settle what it names, then run `abcd implement step` again")
	}
	if snap, err = leavingView(repoRoot, now); err != nil {
		return "", refuse(string(StageLand), "", lane.ID,
			"the lane leaves its landing for a fresh round, and the reservations, fetched, cannot be read to judge "+key+"'s again against your other copy: "+fsutil.RedactHome(err.Error())+"; the lane stays at its landing and nothing is pushed",
			"settle what it names, then run `abcd implement step` again")
	}
	if o, ok := snap.OtherCopyOverlap(key, own.Footprint, own.Holder, claim.ReaderSelf(repoRoot, claimOptions(now))); ok {
		// Only an issue run's lane can be handed back here, to be built again.
		remedy := "wait for that reservation to end, or release it from your other copy, then run `abcd implement step` again"
		if issue {
			remedy += "; or hand the lane back so the issue is built again"
		}
		return "", refuse(string(StageLand), "", lane.ID,
			fmt.Sprintf("the lane leaves its landing for a fresh round, whose fix round may change any file of %s's footprint, but %s is also in the footprint of %s, which you hold from your other copy until %s; the lane stays at its landing, its branch at the judged head %s, with nothing merged and nothing pushed",
				key, termsafe.Sanitize(o.Path), o.Record, stamp(o.Expiry), shortSHA(lane.HeadSHA)),
			remedy)
	}
	return "", nil
}

// leavingView reads the reservations reserveOnLeavingLand has just fetched;
// a test replaces it to fail that read after a good fetch.
var leavingView = claim.View

// covers reports whether every path of fp lies within held: equal to one of
// its paths or beneath one, segment by segment, the sense in which two
// footprints overlap.
func covers(held, fp []string) bool {
	for _, p := range fp {
		if !slices.ContainsFunc(held, func(h string) bool {
			h, p := path.Clean(h), path.Clean(p)
			return h == p || strings.HasPrefix(p, h+"/")
		}) {
			return false
		}
	}
	return true
}

// runFootprint is the footprint a run's record names to reserve its key
// with: an intent's spec's packages (specPackages: those of the step the run
// opens next and the steps it has opened lanes for, or the `## Footprint`
// packages line), each cleaned, and an issue's found_at path, read from
// whichever status folder holds the issue: a resume is not re-judged, and the
// run's own lane resolves its issue, so an issue that has left open/ mid-run
// still names its footprint. built is the spec steps the run has opened
// lanes for, nil for a start. A record that names none is refused at the
// reservation, its reason ending with outcome (what was not done).
func runFootprint(repoRoot, key, specID string, built []int, outcome string) ([]string, error) {
	if validIssueKey(key) {
		lr, err := capture.List(capture.ListRequest{RepoRoot: repoRoot, State: capture.StateAll})
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(lr.Issues, func(iss capture.Issue) bool { return recordid.SameID(iss.ID, key) })
		if i < 0 {
			fp, source, held, ok := originRecordFootprint(repoRoot, key)
			switch {
			case held && ok:
				return fp, nil
			case held:
				return nil, noFoundAtRefusal(key, outcome)
			}
			where := "this checkout's ledger,"
			if source != "" {
				where = "this checkout's ledger, nor of " + source + " as last fetched,"
			}
			rf := refuse(StageReservation, "", "", key+" is in no status folder of "+where+" so it names no found_at path to reserve it with; "+outcome,
				"restore the issue's record, or remove the run's directory if the issue is gone for good")
			rf.recordAbsent = true
			return nil, rf
		}
		if fp, ok := issueFootprint(repoRoot, lr.Issues[i]); ok {
			return fp, nil
		}
		return nil, noFoundAtRefusal(key, outcome)
	}
	fp, err := specPackages(repoRoot, specID, built)
	var entry *footprintEntryError
	if errors.As(err, &entry) {
		return nil, refuse(StageReservation, "", "", entry.Error()+", then run abcd build again; "+outcome,
			"name each package on the `- packages:` line of "+specID+"'s `## Footprint` section by its path alone; the reservation names those paths for every other participant")
	}
	if err != nil {
		return nil, err
	}
	if len(fp) == 0 {
		return nil, refuse(StageReservation, "", "", noFootprint(specID, key)+", then run abcd build again; "+outcome,
			"name the packages the build will change on the `- packages:` line of "+specID+"'s `## Footprint` section; the reservation names them for every other participant")
	}
	return fp, nil
}

// originRecordFootprint is runFootprint's read of issue key's found_at where this
// checkout's ledger holds no record of it: a run a build started for an issue
// only origin's default branch held (readIssueLedger) is resumed, leaves its
// landing and declares its walled stages with the found_at it was reserved
// with (iss-2611101316317556). The record is read out of origin's default
// branch as last fetched (lastFetchedOrigin, the ref the build judged it
// from), with no network act, from whichever status folder holds it, as the
// checkout's is, and judged as the ledger's reader judges one
// (issuerecord.JudgeText). source names the commit read, "" where this
// checkout names no default branch of origin; held reports whether that
// commit holds key's record in exactly one file the reader takes, and ok
// whether its found_at names a path (issueFootprint).
func originRecordFootprint(repoRoot, key string) (fp []string, source string, held, ok bool) {
	v, kind, _ := lastFetchedOrigin(repoRoot)
	if kind != "" {
		return nil, "", false, false
	}
	source = gitutil.ShortRef(v.ref) + " at " + shortSHA(v.commit)
	at := baseTree{root: repoRoot, sha: v.commit}
	found, err := at.record(recordid.IssuesRelDir, "iss", key)
	if err != nil || len(found) != 1 {
		return nil, source, false, false
	}
	text, err := at.blob(found[0], issueschema.RecordReadLimit)
	fm, _, refusal, claims := issuerecord.JudgeText(found[0].path, found[0].folder, string(text), err)
	if !claims || refusal != nil {
		return nil, source, false, false
	}
	foundAt, _ := fm["found_at"].(string)
	fp, ok = issueFootprint(repoRoot, capture.Issue{FoundAt: foundAt})
	return fp, source, true, ok
}

// noFoundAtRefusal refuses a build of issue key whose record names no
// found_at path to reserve it with; outcome says what the refusal left.
func noFoundAtRefusal(key, outcome string) *Refusal {
	return refuse(StageReservation, "", "", key+" has no found_at path to reserve it with; give it a found_at naming the file the fix changes, then run abcd build again; "+outcome,
		"give the issue's record a found_at naming the file the fix changes, which the build reserves it with")
}

// noFootprint says that specID names no footprint to reserve key with: the
// start's refusal at the reservation, and the pick's exclusion.
func noFootprint(specID, key string) string {
	return fmt.Sprintf("%s has no footprint under ## Footprint to reserve %s with; fill its packages line", specID, key)
}

// maxSpecBytes caps a spec read the loop makes for its footprint.
const maxSpecBytes = 1 << 20

// specPackages is the packages specID names for a build to reserve: those
// of the steps stepEntries picks from built, or, when the steps cannot say,
// its `## Footprint` packages line (footprintLine). Each entry is read as
// written when that names something in the tree and otherwise as its leading
// path alone, a trailing parenthetical note dropped, and cleaned (a trailing
// slash dropped), in the order written, each once; empty when the spec names
// none. A step entry that is still prose, holding whitespace and naming
// nothing in the tree, means the steps cannot say, so the Footprint line
// stands (iss-2611181755106054); a Footprint entry that is still prose is a
// *footprintEntryError rather than a path that shares nothing with the
// package it means (iss-2610241549334990).
func specPackages(repoRoot, specID string, built []int) ([]string, error) {
	return packagesOf(repoRoot, specID, func(content string) []string { return stepEntries(content, built) })
}

// stepPackages is the packages spec step n of specID names, read as
// specPackages reads them, or, when that step cannot say (it names none, an
// entry is still prose, or the steps cannot be read), the `## Footprint`
// packages line: what the loop widens a run's reservation to as the lane for
// step n opens (holdOpeningStep, widen.go).
func stepPackages(repoRoot, specID string, n int) ([]string, error) {
	return packagesOf(repoRoot, specID, func(content string) []string {
		steps, err := spec.ParseSteps(content)
		if err != nil {
			return nil
		}
		return stepsEntries(slices.DeleteFunc(steps, func(s spec.Step) bool { return s.Number != n }))
	})
}

// packagesOf is specPackages over the step entries entries reads from
// specID's content.
func packagesOf(repoRoot, specID string, entries func(content string) []string) ([]string, error) {
	content, err := specContent(repoRoot, specID)
	if err != nil {
		return nil, err
	}
	if e := entries(content); len(e) > 0 {
		if out, prose := packagePaths(repoRoot, e); prose == "" && len(out) > 0 {
			return out, nil
		}
	}
	return footprintLine(repoRoot, specID, content)
}

// footprintLine is the packages content's `## Footprint` packages line
// names, read as specPackages reads an entry; an entry that is still prose
// is a *footprintEntryError naming specID.
func footprintLine(repoRoot, specID, content string) ([]string, error) {
	out, prose := packagePaths(repoRoot, spec.ReadFootprint(content).Packages)
	if prose != "" {
		return nil, &footprintEntryError{Spec: specID, Entry: prose}
	}
	return out, nil
}

// specContent is specID's text, read from the spec store under maxSpecBytes.
func specContent(repoRoot, specID string) (string, error) {
	store, err := spec.Load(repoRoot)
	if err != nil {
		return "", err
	}
	sp, ok := store.Lookup(specID)
	if !ok {
		return "", fmt.Errorf("%s is not in the spec store", specID)
	}
	data, err := fsutil.ReadGuarded(filepath.Join(repoRoot, filepath.FromSlash(sp.Path)), maxSpecBytes)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// packagePaths is entries read as paths (specPackages says how), each once,
// or the first entry that is still prose, as written, with nothing else.
func packagePaths(repoRoot string, entries []string) ([]string, string) {
	var out []string
	for _, entry := range entries {
		p := strings.TrimSpace(entry)
		if !inTree(repoRoot, p) {
			p = leadingPath(p)
		}
		if strings.ContainsFunc(p, unicode.IsSpace) && !inTree(repoRoot, p) {
			return nil, entry
		}
		if p = path.Clean(p); p != "." && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out, ""
}

// stepEntries is the packages entries of a spec's content its steps say a
// build reserves, as written, in step order: those of the step the run opens
// next alone (iss-2611201418535169), since the build opens one step's lane at
// a time and the loop widens the reservation to each later step's packages as
// its lane opens (holdOpeningStep, widen.go). Of the steps still to build,
// those with no `- landed:` line (iss-2611181755106054), it is the ones the
// run has opened lanes for (built), so a resume reserves the lanes it has
// open and nothing ahead of them, or, where the run has opened none of them
// (a start, or a resume whose lanes are all on landed steps), the first, the
// step its next lane opens for. A package only a landed step touched, or only
// a step after the next touches, holds no one off. With every step landed,
// which a start refuses at the steps check and so only a resumed run meets,
// it is the steps the run built, so a resume reserves no wider than the run's
// start did and is never refused over a package only a step landed before the
// run touched. Nil when the steps cannot say, and the `## Footprint` packages
// line stands: a spec listing no steps or a steps section that cannot be read
// (the steps check is that refusal's place), a step it picks that names no
// packages, since its footprint is then unknown, or every step landed with
// none built by the run. specPackages adds a fourth: an entry that names no
// path.
func stepEntries(content string, built []int) []string {
	steps, err := spec.ParseSteps(content)
	if err != nil || len(steps) == 0 {
		return nil
	}
	return stepsEntries(reservedSteps(steps, built))
}

// reservedSteps is the steps of a spec stepEntries reserves, given the steps
// the run has opened lanes for (built).
func reservedSteps(steps []spec.Step, built []int) []spec.Step {
	in := func(s spec.Step) bool { return slices.Contains(built, s.Number) }
	rest := spec.Unlanded(steps)
	if len(rest) == 0 {
		return slices.DeleteFunc(steps, func(s spec.Step) bool { return !in(s) })
	}
	if open := slices.DeleteFunc(slices.Clone(rest), func(s spec.Step) bool { return !in(s) }); len(open) > 0 {
		return open
	}
	return rest[:1]
}

// stepsEntries is the union, in step order, of the `- packages:` entries of
// steps; nil when steps is empty or one of them names none.
func stepsEntries(steps []spec.Step) []string {
	var out []string
	for _, s := range steps {
		entries := s.PackageEntries()
		if len(entries) == 0 {
			return nil
		}
		out = append(out, entries...)
	}
	return out
}

// declaredPaths is the paths a walled stage of st is declared to change
// (runner.Request.Declared): an intent's spec's `## Footprint` packages line
// together with what the run reserves, the steps its lanes are open on, so
// the declaration is never narrower than the Footprint line it was before the
// reservation narrowed to the steps (iss-2611181755106054,
// iss-2611201418535169); an issue's
// found_at alone. Nil when the record names none.
func declaredPaths(repoRoot string, st State, outcome string) []string {
	fp, _ := runFootprint(repoRoot, st.Key, st.Spec, st.builtSteps(), outcome)
	if validIssueKey(st.Key) || st.Spec == "" {
		return fp
	}
	content, err := specContent(repoRoot, st.Spec)
	if err != nil {
		return fp
	}
	line, err := footprintLine(repoRoot, st.Spec, content)
	if err != nil {
		return fp
	}
	return heldWith(line, fp)
}

// leadingPath is a packages entry less a trailing parenthetical note, one
// set off from the path by whitespace: `internal/core/x (new)` is
// internal/core/x, while `app/(marketing)` is a path and stays whole. An
// entry that is all parenthetical is left as it is.
func leadingPath(entry string) string {
	e := strings.TrimSpace(entry)
	if !strings.HasSuffix(e, ")") {
		return e
	}
	depth := 0
	for i := len(e) - 1; i > 0; i-- {
		switch e[i] {
		case ')':
			depth++
		case '(':
			if depth--; depth == 0 {
				if lead := strings.TrimRightFunc(e[:i], unicode.IsSpace); len(lead) < i {
					return lead
				}
				return e
			}
		}
	}
	return e
}

// inTree reports whether p, a repository-relative path, names something in
// repoRoot's working tree; a path leaving the tree names nothing in it.
func inTree(repoRoot, p string) bool {
	rel := filepath.FromSlash(p)
	if !filepath.IsLocal(rel) {
		return false
	}
	_, err := os.Lstat(filepath.Join(repoRoot, rel))
	return err == nil
}

// footprintEntryError is a spec's packages entry that names no path: still
// prose once its trailing note is dropped, and nothing in the tree by that
// name. The start refuses at the reservation on it, and the pick excludes
// its intent at the check `footprint`.
type footprintEntryError struct{ Spec, Entry string }

func (e *footprintEntryError) Error() string {
	return fmt.Sprintf("%s's packages entry %q under ## Footprint names no path; write it as its path alone, any note in a trailing parenthetical", e.Spec, e.Entry)
}

// releaseKey releases a reservation a start took and then could not create
// its run for, best effort: a failure leaves it to lapse with its lease
// unless a load-gate waiter in this copy renews it (gateWaiterRenews).
func releaseKey(repoRoot, key string, now time.Time) {
	_, _ = claim.Reserve(repoRoot, claim.Request{Record: key, Release: true}, claimOptions(now))
}

// ReleaseReservation is `abcd build <id> --release`: it pushes a tombstone
// over this person's reservation on id from this copy, and changes nothing in
// any run's state; a later step of the run meets the release at the land
// fence (C36). A key that is not an intent or issue id is refused by name.
func ReleaseReservation(repoRoot, key string, o Options) (claim.Result, error) {
	if row, ok := keyCheck(key); !ok {
		return claim.Result{}, CheckResult{Key: key, Checks: []CheckRow{row}}.refusal()
	}
	return claim.Reserve(repoRoot, claim.Request{Record: key, Release: true}, claimOptions(o.now()))
}

// releaseOnHandBack releases an issue run's reservation as its lane is handed
// back (iss-2610142247197128): the issue is a person's again, so it is not
// left holding others off until it lapses, whether a drain routes the
// hand-back or the run was started by `abcd build <iss-N>`. The run record
// logs the outcome at reservation_released or, when the fetch or the push
// failed, at reservation_release_failed, which the drain routing the
// hand-back tries again (releaseHandedBack). An intent's run keeps its
// reservation: its held lanes may still land.
//
// A failed release's line ends by what the lease as this checkout last
// fetched it leaves (lapseTail): a lease still to run lapses unless a drain
// routing the hand-back releases it, or, where the view shows it live and this
// copy's, a load-gate waiter in this copy renews it; one already lapsed gets
// no waiter's clause, since the waiter renews only a live reservation of this
// copy's. It returns that lease's end and whether it has passed, "" and false
// where the release was made or that view does not show the reservation as
// this copy's.
//
// A run with members releases every issue it still holds so, the lead's then
// each member's, each with the hand-back's kind, each line naming its issue;
// it returns the first lease end a failed release left, and whether it has
// passed. Each issue handed back alone whose release the record does not hold
// yet is released first, with its own hand-back's kind (releaseAlone), and an
// issue whose release the record already holds is not released again
// (releasedThisHoldFor), so a lane whose every issue was handed back alone
// releases each once, by its own kind, and nothing more. The lead's
// reserved_at is not the gate: a lead handed back alone leaves its members
// held (spc-2611201455051897 step 2).
//
// A lane of a run with members handed back as a whole, its fix rounds spent,
// stuck or its receipt standing past a late writer, releases every issue it
// still holds plainly, with no tombstone (wholeLaneKind): the drain splits
// it and takes each issue up again on its own, so no other copy may read
// them as a person's (spc-2611201455051897 step 5). Only a pull request
// closed unmerged, a person's word on the whole lane, tombstones them.
func releaseOnHandBack(repoRoot string, st *State, hb HandBack, now time.Time) (until string, ended bool) {
	if st.Issue() == "" || len(st.recordedHolds()) == 0 {
		return "", false
	}
	until, ended = releaseAlone(repoRoot, st, now)
	first := until == ""
	for _, id := range st.reservedIssues() {
		if st.hasMembers() && releasedThisHoldFor(*st, id) {
			continue
		}
		u, e := releaseIssueOnHandBack(repoRoot, st, id, wholeLaneKind(*st, hb), now)
		if u != "" && first {
			until, ended, first = u, e, false
		}
	}
	return until, ended
}

// wholeLaneKind is the kind a lane's hand-back releases the issues its run
// still holds with: the hand-back's tombstone (tombstoneKind) for a run
// without members, and for a run with members whose pull request was closed
// unmerged; none, a plain release, for any other hand-back of a run with
// members as a whole, which the drain splits (spc-2611201455051897 step 5).
func wholeLaneKind(st State, hb HandBack) string {
	if st.hasMembers() && hb.Kind != HandBackClosed {
		return ""
	}
	return tombstoneKind(hb)
}

// releaseAlone releases each issue of a run with members handed back alone
// (handedBackAlone) whose release the run's record does not hold since its
// last reservation (releasedThisHoldFor), with its own hand-back's kind and
// a line naming it, through the release a lane's hand-back makes
// (releaseIssueOnHandBack): the issue is a person's again while the lane
// lands the rest. It returns the first lease end a failed release left, and
// whether it has passed. A run with no members releases nothing here.
func releaseAlone(repoRoot string, st *State, now time.Time) (until string, ended bool) {
	first := true
	for _, a := range st.handedBackAlone() {
		if releasedThisHoldFor(*st, a.id) {
			continue
		}
		u, e := releaseIssueOnHandBack(repoRoot, st, a.id, tombstoneKind(a.hb), now)
		if u != "" && first {
			until, ended, first = u, e, false
		}
	}
	return until, ended
}

// releaseIssueOnHandBack is releaseOnHandBack's release of the reservation on
// id with kind.
func releaseIssueOnHandBack(repoRoot string, st *State, id, kind string, now time.Time) (until string, ended bool) {
	clause, failed := releaseReservation(repoRoot, id, kind, now)
	stage := StageReservationReleased
	if failed {
		var tail string
		tail, until, ended = lapseTail(repoRoot, st.forIssue(id), now)
		clause += tail
		if !ended {
			clause += " or a drain routing the hand-back releases it"
		}
		stage = StageReservationReleaseFailed
	}
	st.Record = append(st.Record, Entry{At: now, Stage: stage, Note: clause, Issue: st.issueOn(id)})
	st.UpdatedAt = now
	return until, ended
}

// issueFootprint is the footprint a drain or a build reserves an issue with:
// the repository-relative path its found_at names in the checkout at
// repoRoot, a locator suffix dropped and a lone root file such as Makefile
// included (capture.FoundAtPathIn); ok is false when found_at names none.
func issueFootprint(repoRoot string, iss capture.Issue) ([]string, bool) {
	p, ok := capture.FoundAtPathIn(repoRoot, iss.FoundAt)
	if !ok {
		return nil, false
	}
	p = path.Clean(p)
	if !fsutil.ValidRelPath(p) {
		return nil, false
	}
	return []string{p}, true
}

// noFoundAtHandBack is the drain's hand-back of an issue it cannot reserve:
// its found_at names no path. It is a flag, routed home to the record.
func noFoundAtHandBack(issue string, now time.Time) DrainRoute {
	return DrainRoute{Issue: issue, From: DrainFromReservation, Kind: "no-found-at", Route: RouteHome,
		Home:   "the issue's record: give it a found_at naming the file the fix changes, which the drain reserves it with",
		Reason: issue + " has no found_at path to reserve it with; handed back", Wrote: "nothing: a flag in this summary", At: &now}
}

// releaseHandedBack releases the reservation of an issue run whose lane was
// handed back, as the drain routes the hand-back: the issue is a person's
// again, so it is not left holding others off until it lapses. A step that
// handed the lane back and released it (releaseOnHandBack) logged
// reservation_released, and that record's clause is returned; one whose
// fetch or push failed logged reservation_release_failed instead, and that
// run, like one handed back by an abcd before that step, is released here,
// and a release that succeeds is logged on the run at reservation_released.
// It returns the route's clause, "" for a run that holds no reservation.
//
// A run with members judges each issue by the lines naming it
// (releasedThisHoldFor), so a member released alone earlier is never
// released twice and its line is never read as another issue's release: each
// issue still held whose release the record does not hold is released here,
// by the kind the step would have used (wholeLaneKind; an issue handed back
// alone by its own), and logged naming it (spc-2611201455051897 step 5).
func releaseHandedBack(repoRoot string, run State, hb HandBack, now time.Time) string {
	if run.Issue() == "" {
		return ""
	}
	if run.hasMembers() {
		return releaseMembersHandedBack(repoRoot, run, hb, now)
	}
	if run.ReservedAt == nil {
		return ""
	}
	// A lane handed back with its pull request still armed keeps the
	// reservation until a step has withdrawn the arming (releaseAfterWrite);
	// a drain reads such a lane as in progress (laneOutcome) and routes it only
	// once the arming is gone, and its steps and the drain's moves renew the
	// reservation until then (handedBackIssue, renewInProgress).
	for _, l := range run.Lanes {
		if armingOwed(l) {
			return fmt.Sprintf("the reservation on %s is kept, and renewed by each step and drain move, while pull request #%d is armed: `abcd implement step --run %s` tries the withdrawal again and then releases it", run.Key, l.PR, run.RunID)
		}
	}
	// The step that handed the lane back has already released it, and its
	// record says how (releaseOnHandBack). A failed release is a different
	// stage, so it is never reused: the tombstone is pushed again below.
	for k := len(run.Record) - 1; k >= 0; k-- {
		if run.Record[k].Stage == StageReservationReleased {
			return run.Record[k].Note
		}
	}
	clause, failed := releaseReservation(repoRoot, run.Key, tombstoneKind(hb), now)
	if failed {
		tail, _, _ := lapseTail(repoRoot, run, now)
		return clause + tail
	}
	// The retry released it: the run's record says so (iss-2610150616434848),
	// so its last reservation entry is no longer the failure, and a later
	// routing over the run reuses this entry rather than pushing again. Best
	// effort: the release is on origin whether or not the record takes it. The
	// line is the record's alone (mutateReservation), so a run another version's
	// driver writes keeps its version.
	_ = mutateReservation(repoRoot, run.RunID, func(st *State) (bool, error) {
		for _, e := range st.Record {
			if e.Stage == StageReservationReleased {
				return false, nil
			}
		}
		st.Record = append(st.Record, Entry{At: now, Stage: StageReservationReleased, Note: clause})
		st.UpdatedAt = now
		return true, nil
	})
	return clause
}

// releaseMembersHandedBack is releaseHandedBack of a run with members: each
// issue whose reservation the run records, held or handed back alone, in
// order, its step's release line reused where the record holds one for it,
// and otherwise released here and the release logged on the run naming it.
// A lane still owing its arming's withdrawal keeps every reservation, as a
// lane of one issue does. It returns each issue's clause, joined.
func releaseMembersHandedBack(repoRoot string, run State, hb HandBack, now time.Time) string {
	holds := run.recordedHolds()
	if len(holds) == 0 {
		return ""
	}
	for _, l := range run.Lanes {
		if armingOwed(l) {
			return fmt.Sprintf("the reservations on %s are kept, and renewed by each step and drain move, while pull request #%d is armed: `abcd implement step --run %s` tries the withdrawal again and then releases them",
				strings.Join(holds, ", "), l.PR, run.RunID)
		}
	}
	alone := map[string]HandBack{}
	for _, a := range run.handedBackAlone() {
		alone[a.id] = a.hb
	}
	var clauses []string
	var made []Entry
	for _, id := range holds {
		if releasedThisHoldFor(run, id) {
			if note := releasedNoteFor(run, id); note != "" {
				clauses = append(clauses, note)
			}
			continue
		}
		kind := wholeLaneKind(run, hb)
		if a, ok := alone[id]; ok {
			kind = tombstoneKind(a)
		}
		clause, failed := releaseReservation(repoRoot, id, kind, now)
		if failed {
			tail, _, _ := lapseTail(repoRoot, run.forIssue(id), now)
			clauses = append(clauses, clause+tail)
			continue
		}
		clauses = append(clauses, clause)
		made = append(made, Entry{At: now, Stage: StageReservationReleased, Note: clause, Issue: id})
	}
	if len(made) > 0 {
		// Best effort, as for a lane of one issue: the releases are on origin
		// whether or not the record takes them; a line the record already
		// holds for an issue since its last reservation is not added again.
		_ = mutateReservation(repoRoot, run.RunID, func(st *State) (bool, error) {
			changed := false
			for _, e := range made {
				if releasedThisHoldFor(*st, e.Issue) {
					continue
				}
				st.Record = append(st.Record, e)
				changed = true
			}
			if changed {
				st.UpdatedAt = now
			}
			return changed, nil
		})
	}
	return strings.Join(clauses, "; ")
}

// releasedNoteFor is the note of the run record's last release line for id,
// "" where there is none.
func releasedNoteFor(run State, id string) string {
	for k := len(run.Record) - 1; k >= 0; k-- {
		if e := run.Record[k]; e.Stage == StageReservationReleased && recordid.SameID(run.lineIssue(e), id) {
			return e.Note
		}
	}
	return ""
}

// StageReservationLost is the run record's stage for a reservation the view
// shows held by another person or copy.
const StageReservationLost = "reservation_lost"

// autoPlanLane is the auto-plan run's lane record (autoplan.go), or nil for
// every other run.
func (s State) autoPlanLane() *AutoPlan {
	for _, l := range s.Lanes {
		if l.AutoPlan != nil {
			return l.AutoPlan
		}
	}
	return nil
}

// builtSteps is the spec steps s has opened a lane for, in lane order: what
// a resumed run reserves of the steps still to build, and what one whose
// every step has landed reserves (stepEntries).
func (s State) builtSteps() []int {
	var out []int
	for _, l := range s.Lanes {
		if l.AutoPlan == nil && l.SpecStep > 0 && !slices.Contains(out, l.SpecStep) {
			out = append(out, l.SpecStep)
		}
	}
	return out
}
