package loop

// drain_finish.go finishes merged lanes (spc-2609212015054359 step 3,
// iss-2610090936460789). A lane's worktree and branch are cleaned up only by
// the landing's last step, run once its pull request has merged, and nothing
// came back to run it: the land stage waits until the merge, the drain read the
// lane as its pull request and moved on, and a run paused by its window clock
// refused the step for hours. So every drain move, before its window clock is
// read, takes the landing's last step for each issue lane parked at land whose
// pushed head is on the default branch: the cleanup does no new work, so the
// pace does not hold it.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// DrainFinished is one merged lane a drain move took the landing's last step
// for: Done when its worktree and branch were removed and the lane marked
// done, otherwise Note says why the landing refused.
type DrainFinished struct {
	Issue string `json:"issue"`
	RunID string `json:"run_id"`
	PR    int    `json:"pr,omitempty"`
	// Bundle is the members the lane carried to its merge beside Issue, its
	// lead (spc-2611201455051897 step 4): each is done with the lane. A
	// member handed back alone before the merge is not among them, and stays
	// handed back. Empty for a lane of one issue. A lead handed back alone is
	// not finished either: Issue is then "", and the lane is named by its run
	// and Bundle.
	Bundle []string `json:"bundle,omitempty"`
	Done   bool     `json:"done"`
	Note   string   `json:"note"`
}

// DrainParked is one lane parked at land whose head is not on the default
// branch, as the move read its pull request (spc-2610161044461448 step 8).
type DrainParked struct {
	Issue string `json:"issue"`
	RunID string `json:"run_id"`
	PR    int    `json:"pr"`
	// Bundle is the members the run still carried beside Issue as the move
	// read it, a member handed back alone left out; a pull request closed
	// unmerged hands back each of them with the lead. Empty for a lane of one
	// issue. Issue is "" once the lead was handed back alone; for a closed
	// pull request both are as the hand-back's locked save read them.
	Bundle []string `json:"bundle,omitempty"`
	State  string   `json:"state"`
	Note   string   `json:"note"`
	// acted marks a Note that is the record's line of an act the move's watch
	// made on the lane (watchParked): an arming made again, a queuing, a toggle,
	// or an arming withdrawn at the merge gate's word; or the watch's report of
	// a lane that needs a person while its pull request is, or may still be, in
	// the queue (Refusal.sayWaiting). A drive says it once (terminal.sayParked),
	// as it says a dropped lane's report, and never the listing's ordinary
	// reading. It is not in the --json shape.
	acted bool
	// check is the failed check a dropped lane's watch read, "" for none
	// (Refusal.failedCheck). It is not in the --json shape.
	check string
}

// HandBackClosed is the kind a parked lane whose pull request was closed
// unmerged is handed back as; a lane's receipt cannot name it.
const HandBackClosed = claim.HandBackClosed

// What a move read a parked lane's pull request as.
const (
	ParkedWaiting     = "waiting"
	ParkedConflicting = "conflicting"
	ParkedClosed      = "closed"
	ParkedMerged      = "merged"
	ParkedUnread      = "unread"
	// ParkedSyncing: the pull request conflicts only on files origin's
	// default branch declares generated, or not at all as this checkout
	// merges, so the lane went back through its sync (step 13).
	ParkedSyncing = "syncing"
	// ParkedDropped: the armed pull request left the merge queue disarmed and
	// the watch did not arm it again (a removal not the queue's own, a
	// withdrawn arming, or the queue's removal past maxRearms at one head; the
	// failed check, the command that re-runs it and the one that arms it again
	// are named in the note), or its head moved under it, or the loop's own
	// toggle of its arming left it disarmed, or the loop took its stuck entry
	// out of the queue and the forge then refused to queue and to arm it (the
	// refusal, naming the command that re-arms it, is the note), so it will
	// not merge on its own
	// (iss-2610090642376032, itd-2611141610201875). Read as waiting instead: a
	// removal the watch armed again, a stuck entry handed back once its tries
	// are spent (its entry is in the queue yet), and a requeue cut off by the network
	// (Refusal.sayWaiting). A dropped one is still renewed: a person re-arms it, and a
	// release's hold, which withdraws armed merges and re-arms them after, reads
	// the same in the listing.
	ParkedDropped = "dropped"
	// ParkedStopHolds: a stop's mark stands on the run, so the move did nothing for it,
	// whatever its pull request says; the note says what takes it up.
	ParkedStopHolds = "stop-holds"
)

// parkedAtLand is the issue lane of run waiting on its pull request's merge:
// at land, its pull request armed or left open, its head pushed, and not yet
// cleaned up. It reports -1 for any other run.
func parkedAtLand(run State) int {
	if run.Issue() == "" {
		return -1
	}
	i := run.current()
	if i < 0 {
		return -1
	}
	l := run.Lanes[i]
	if l.Stage != StageLand || l.PR <= 0 || l.Landing == nil || l.Landing.Merge == "" || l.Landing.Merged != "" ||
		!gitutil.IsFullSHA(l.Landing.Pushed) {
		return -1
	}
	return i
}

// parkedListLimit is how many of the person's latest pull requests the one
// listing a move reads its parked lanes from asks for: one page of the
// forge's API. A parked lane's pull request older than that is read as
// unread, and kept held as it was.
const parkedListLimit = 100

// parkedFields are the listing's fields. gh's `pr list --json` names no
// merge-queue entry (ghcontract pins its list), so the arming
// (autoMergeRequest) stands for it.
const parkedFields = "number,headRefName,state,mergeable,mergeStateStatus,autoMergeRequest"

// listedPR is one pull request as the forge lists it.
type listedPR struct {
	Number           int             `json:"number"`
	HeadRefName      string          `json:"headRefName"`
	State            string          `json:"state"`
	Mergeable        string          `json:"mergeable"`
	MergeStateStatus string          `json:"mergeStateStatus"`
	AutoMergeRequest json.RawMessage `json:"autoMergeRequest"`
}

// armed reports whether the forge lists the pull request armed to merge.
func (p listedPR) armed() bool {
	return len(p.AutoMergeRequest) > 0 && string(p.AutoMergeRequest) != "null"
}

// listParked reads the person's latest pull requests, open, closed and
// merged, in one forge listing, by number; unread says why it could not.
func listParked(repoRoot string) (map[int]listedPR, string) {
	out, err := landing.GH(repoRoot, "pr", "list", "--state", "all", "--author", "@me",
		"--limit", strconv.Itoa(parkedListLimit), "--json", parkedFields)
	if errors.Is(err, landing.ErrNoForgeClient) {
		return nil, "the forge client `gh` is not installed"
	}
	if err != nil {
		return nil, termsafe.Sanitize(gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())))
	}
	var prs []listedPR
	if err := json.Unmarshal([]byte(out), &prs); err != nil {
		return nil, "the forge's listing of the pull requests does not parse"
	}
	byNumber := map[int]listedPR{}
	for _, p := range prs {
		if p.Number > 0 {
			byNumber[p.Number] = p
		}
	}
	return byNumber, ""
}

// withAdopted adds to listed each adopted pull request (adopt.go) of runs'
// parked lanes that the listing of the person's own does not show, one
// another account opened or one older than the listing reaches, viewed by its
// number alone, so the drain reads it closed or merged rather than keeping its
// lane held for good. A view that fails or does not parse adds nothing, and
// the lane is read as unread, as before.
func withAdopted(repoRoot string, runs []State, listed map[int]listedPR, unread string) map[int]listedPR {
	var lanes []Lane
	for _, run := range runs {
		if i := parkedAtLand(run); i >= 0 {
			lanes = append(lanes, run.Lanes[i])
		}
	}
	return withAdoptedLanes(repoRoot, lanes, listed, unread)
}

// withAdoptedLanes is withAdopted over lanes themselves: each adopted lane's
// pull request the listing does not show is viewed by its number. A take-over's
// view (resume.go) reads a run's lanes through it.
func withAdoptedLanes(repoRoot string, lanes []Lane, listed map[int]listedPR, unread string) map[int]listedPR {
	if unread != "" {
		return listed
	}
	for _, l := range lanes {
		if _, ok := listed[l.PR]; ok || l.PR <= 0 || !l.Landing.adopted() {
			continue
		}
		out, err := landing.GH(repoRoot, "pr", "view", strconv.Itoa(l.PR), "--json", parkedFields)
		if err != nil {
			continue
		}
		var p listedPR
		if json.Unmarshal([]byte(out), &p) != nil || p.Number != l.PR {
			continue
		}
		if listed == nil {
			listed = map[int]listedPR{}
		}
		listed[l.PR] = p
	}
	return listed
}

// readParked is what the listing says of run's parked lane: closed, merged
// (by a squash or rebase, its head not on the default branch), conflicting,
// waiting on its merge, or unread when the listing could not be read or does
// not show the lane's pull request, which keeps the lane held as before.
func readParked(run State, lane Lane, listed map[int]listedPR, unread string) DrainParked {
	p := DrainParked{Issue: run.carriedLead(), RunID: run.RunID, PR: lane.PR, Bundle: run.members()}
	n := "pull request #" + strconv.Itoa(lane.PR)
	if unread != "" {
		p.State, p.Note = ParkedUnread, n+" could not be read from the forge ("+unread+"), so its lane is kept held"
		return p
	}
	pr, ok := listed[lane.PR]
	if !ok || pr.State == "" || (pr.HeadRefName != "" && pr.HeadRefName != lane.prBranch()) {
		p.State, p.Note = ParkedUnread, fmt.Sprintf("%s is not among the forge's listing of your latest %d pull requests, so its lane is kept held", n, parkedListLimit)
		return p
	}
	status := termsafe.Sanitize(strings.ToLower(pr.MergeStateStatus))
	switch {
	case pr.State == "CLOSED":
		p.State, p.Note = ParkedClosed, n+" was closed without merging, so its lane is handed back as closed and its reservation released"
	case pr.State == "MERGED":
		p.State, p.Note = ParkedMerged, n+" merged, but the lane's head is not on the default branch (a squash or rebase rewrote it), so the loop cannot prove the lane landed and does not hold it longer: confirm the change is on the default branch, then remove the lane's worktree and branch yourself"
	case pr.Mergeable == MergeableConflicting:
		p.State, p.Note = ParkedConflicting, n+" conflicts with the default branch as the forge computes it (merge state "+status+"), so its lane is no longer renewed: a person merges the default branch into it, or closes it"
	case pr.armed():
		p.State, p.Note = ParkedWaiting, n+" is open and armed, waiting on its merge (merge state "+status+"), so its lane is kept held"
	default:
		p.State, p.Note = ParkedWaiting, n+" is open, waiting on a person's merge (merge state "+status+"), so its lane is kept held"
	}
	return p
}

// held reports whether a parked lane read as p is still renewed: one waiting
// on its merge, one dropped from the merge queue (ParkedDropped), or one
// whose pull request could not be read.
func (p DrainParked) held() bool {
	return p.State == ParkedWaiting || p.State == ParkedUnread || p.State == ParkedDropped
}

// afterParkedFetch runs once a move has read the forge and fetched the default branch; a test
// sets a stop's mark there.
var afterParkedFetch = func() {}

// parkedStages are the stages a parked lane's landing step runs from
// (finishMerged, resyncParked, watchParked): DefaultStages, a seam a test
// replaces to make that step hand the lane back.
var parkedStages = DefaultStages

// finishMerged takes the landing's last step for every issue lane in the
// checkout parked at land whose pushed head is on the default branch as the
// remote holds it, whatever the drain's or the run's window clock says, and
// reads every other parked lane from its pull request
// (spc-2610161044461448 step 8; dcn-2610161040380948). The forge lists the
// pull requests once, and the default branch is fetched once, both only when
// a lane is parked. A lane whose pull request is open, or could not be read,
// is renewed and named as waiting; a conflicting one is not renewed, and is
// named; a closed one is handed back as closed with its reservation released
// (handBackClosed), which the drain then routes. A lane the landing refuses
// to finish (a branch moved past what landed, a worktree with changes) is
// named, not fatal: the drain's own move goes on. A run a stop's mark stands on
// is not among them, whatever the forge says of it: it is named as what the mark
// waits for, and the mark on a parked run is taken up only where this session may save
// the run whole (parkedStopNote). Only its renewal stands, which decides for itself (stopEndsRenewal), and only
// where this code is reached: under a stop in force the move refuses first (drainStop), so
// only a drive still in an agent's call or a preflight renews the claim of a run with work a
// save could not take, and otherwise it lapses at its lease, unless a load-gate waiter in this
// copy renews it (gateWaiterRenews), with the lane's work still on its branch and in its worktree.
// The landing's last step below, resyncParked, watchParked and handBackClosed each save the
// run's whole state, so each is judged before it acts (mayWholeSave, through laneSave): a
// parked run whose file states another version, this drain's lane or an earlier drain's,
// is claimed first (claimToSave), so a drain run by a newer abcd finishes what a gone
// driver left, and a run another live session drives is left as its file stands, named
// with why among what the move finished or read. A run that is not one of the drain's
// lanes is claimed for each save alone, the claim let go once the save is done
// (passingSave). A run whose lane the drive passed over this run (passed,
// DrainOptions.PassedLanes) is not read at all: nothing is saved or claimed over it.
func finishMerged(repoRoot string, lanes []DrainLane, now time.Time, o Options, passed []string) ([]DrainFinished, []DrainParked, error) {
	runs, err := Runs(repoRoot)
	if err != nil {
		return nil, nil, err
	}
	var parked, marked []State
	out, reads := []DrainFinished{}, []DrainParked{}
	for _, run := range runs {
		if slices.Contains(passed, run.RunID) {
			continue
		}
		// What a run a drive stopped on says is not known to be its driver's, so nothing
		// is done on its word, whatever it reads as: it is named.
		if driveStopped(run.RunID) {
			if i := parkedAtLand(run); i >= 0 {
				out = append(out, DrainFinished{Issue: run.carriedLead(), RunID: run.RunID, PR: run.Lanes[i].PR, Bundle: run.members(),
					Note: fsutil.RedactHome("a drive stopped on " + run.RunID + ", so it is left as it stands: " + driveStopRemedy(run.RunID))})
			}
			continue
		}
		i := parkedAtLand(run)
		if i < 0 {
			continue
		}
		note, err := parkedStopNote(repoRoot, run.RunID, drainsRun(lanes, run.RunID), o)
		if err != nil {
			return nil, nil, err
		}
		if note != "" {
			marked = append(marked, run)
			reads = append(reads, DrainParked{Issue: run.carriedLead(), RunID: run.RunID, PR: run.Lanes[i].PR, Bundle: run.members(), State: ParkedStopHolds, Note: fsutil.RedactHome(note)})
			continue
		}
		parked = append(parked, run)
	}
	if len(parked)+len(marked) == 0 {
		return out, reads, nil
	}
	var listed map[int]listedPR
	var unread string
	if len(parked) > 0 {
		listed, unread = listParked(repoRoot)
		listed = withAdopted(repoRoot, parked, listed, unread)
	}
	read := make(map[string]DrainParked, len(parked))
	renewing := slices.Clone(marked)
	for _, run := range parked {
		read[run.RunID] = readParked(run, run.Lanes[parkedAtLand(run)], listed, unread)
		if read[run.RunID].held() {
			renewing = append(renewing, run)
		}
	}
	// Every drain move keeps its parked lanes held (spc-2610031753359849): a
	// pull request waiting on a person's merge can wait overnight, and
	// nothing else steps the run, so each parked run's reservation is renewed
	// here at half its lease, logged in the run's record. A lane whose pull
	// request is closed, merged or conflicting is not: it waits on nothing
	// that will come.
	// The view is read once, from disk, outside the run lock, and only a run
	// it shows due (or held by another) is locked and renewed; the renewal's
	// own fetch and push are made for that run alone.
	if snap, err := claim.View(repoRoot, now); err == nil {
		for _, run := range renewing {
			// A run with members holds its members whether or not the lead's
			// reserved_at is set, and is due when any issue it holds is
			// (parkedDue).
			if !run.holdsAny() || !parkedDue(run, snap, now) {
				continue
			}
			// The save is the reservation's alone (mutateReservation): a parked run in this
			// checkout may be another driver's, at another version, and is not raised.
			if err := mutateReservation(repoRoot, run.RunID, func(st *State) (bool, error) {
				if parkedAtLand(*st) < 0 {
					return false, nil
				}
				logged, updated := len(st.Record), st.UpdatedAt
				renewReservation(repoRoot, st, now, &snap)
				return len(st.Record) != logged || !st.UpdatedAt.Equal(updated), nil
			}); err != nil {
				if _, ok := AsRefusal(err); !ok {
					return nil, nil, err
				}
			}
		}
	}
	if len(parked) == 0 {
		return out, reads, nil
	}
	refused := func(run State, r *Refusal) DrainFinished {
		return DrainFinished{Issue: run.carriedLead(), RunID: run.RunID, PR: run.Lanes[parkedAtLand(run)].PR, Bundle: run.members(),
			Note: fsutil.RedactHome(r.Reason + "; " + r.Remedy)}
	}
	first := parked[0].Lanes[parkedAtLand(parked[0])]
	def, err := defaultBranch(Context{RepoRoot: repoRoot}, first)
	if err != nil {
		r, ok := AsRefusal(err)
		if !ok {
			return nil, nil, err
		}
		for _, run := range parked {
			out = append(out, refused(run, r))
		}
		return out, reads, nil
	}
	tracking, err := landing.FetchDefault(gitutil.Net, repoRoot, def)
	if err != nil {
		r := refuse(StageDrain, "", "", "git could not fetch "+def+" from "+Remote+" to find the merged lanes: "+errors.Unwrap(err).Error(),
			"the next `abcd drain` looks again")
		for _, run := range parked {
			out = append(out, refused(run, r))
		}
		return out, reads, nil
	}
	afterParkedFetch()
	for _, run := range parked {
		lane := run.Lanes[parkedAtLand(run)]
		// A run that is not one of the drain's lanes is the drain's for each save alone
		// (passingSave), so the person's own step on it is not refused after the move.
		save := o.laneSave(true)
		if !drainsRun(lanes, run.RunID) {
			save = o.passingSave()
		}
		f := DrainFinished{Issue: run.carriedLead(), RunID: run.RunID, PR: lane.PR, Bundle: run.members()}
		// A stop can reach the run while the forge is read and the default branch fetched.
		if note := stopMarkNoteTo(repoRoot, run.RunID, o.driverIsSelf); note != "" {
			p := read[run.RunID]
			p.State, p.Note = ParkedStopHolds, fsutil.RedactHome(note)
			reads = append(reads, p)
			continue
		}
		on, err := gitutil.IsAncestorAsStored(repoRoot, lane.Landing.Pushed, tracking)
		if err != nil {
			// git could not answer, which is not a no: the lane is named, so
			// an unreadable pushed head does not drop it from finished.
			f.Note = fsutil.RedactHome("git could not place " + shortSHA(lane.Landing.Pushed) + " on " + tracking + ": " + err.Error() +
				"; settle what git reports, then run `abcd drain` again")
			out = append(out, f)
			continue
		}
		if !on {
			p := read[run.RunID]
			if p.State == ParkedConflicting && !lane.Landing.adopted() && syncable(repoRoot, tracking, lane.Landing.Pushed) {
				// A conflict confined to declared generated files, or one
				// this checkout cannot reproduce, goes back through the
				// lane's sync (sync.go, step 13): the run's own step takes it.
				// A pull request adopted from outside the loop (adopt.go) is
				// the person's to sync, never the loop's.
				note, moved, err := resyncParked(repoRoot, run.RunID, now, save)
				if err != nil {
					return nil, nil, err
				}
				if moved {
					p.State, p.Note = ParkedSyncing, note
				} else if note != "" {
					// The step that would enter the sync refused, or did
					// not move the lane: what it said is named, not
					// dropped behind the forge's reading.
					p.Note += "; its sync was not entered: " + note
				}
			}
			if p.State == ParkedWaiting && lane.Landing.Armed && outOfQueue(listed[lane.PR]) {
				// An armed pull request the listing shows disarmed, or CLEAN
				// where the listing cannot say whether it is queued, is
				// watched in the merge queue by the lane's own landing step
				// (queue.go): queued, or reported dropped with the failed
				// check (iss-2610090642376032).
				w, err := watchParkedLane(repoRoot, run.RunID, now, save)
				if err != nil {
					return nil, nil, err
				}
				note, dropped, done := w.note, w.dropped, w.finished
				if done {
					// The pull request merged after the move's fetch, and
					// the watch's own step finished the lane: it is named
					// in finished, as the merged lanes above are.
					f.Done, f.Note = true, fsutil.RedactHome(note)
					out = append(out, f)
					continue
				}
				if dropped {
					p.State, p.check = ParkedDropped, w.check
				}
				if note != "" {
					p.Note, p.acted = note, w.acted
				}
			}
			if p.State == ParkedClosed {
				if p.Note, err = handBackClosed(repoRoot, run.RunID, now, save, &p); err != nil {
					return nil, nil, err
				}
				if p.Note == "" {
					continue
				}
			}
			p.Note = fsutil.RedactHome(p.Note)
			reads = append(reads, p)
			continue
		}
		// release is what the release of a lane the landing's step hands back
		// came to, made once the save wrote it (releaseAfterWrite).
		var release *handBackRelease
		err = save(repoRoot, run.RunID, func(_ *os.Root, st *State) (bool, error) {
			release = nil
			i := parkedAtLand(*st)
			if i < 0 {
				return false, nil
			}
			w := laneWant(*st, i)
			if w.kind != wantBinary || w.hold {
				return false, nil
			}
			// The issues the lane carries to its merge are those the save
			// reads, an issue handed back alone since the listing left out.
			f.Issue, f.Bundle = st.carriedLead(), st.members()
			// No remote identity: a lane parked at its landing (parkedAtLand) moves
			// only through the land stage, never the worktree stage that checks it.
			res, err := performMove(repoRoot, st, parkedStages(), w, now, nil, nil, nil, nil)
			if err != nil {
				return false, err
			}
			release = res.release
			if st.Lanes[i].Stage != StageDone {
				// The landing's step completed something short of the cleanup;
				// what it wrote is kept, and the lane is not claimed done. One
				// it handed back with its pull request still armed is not
				// finished either: the drain drives it again (owedArming).
				f.Note = res.Next
				return true, nil
			}
			f.Done = true
			f.Note = st.Record[len(st.Record)-1].Note
			return true, nil
		})
		if err != nil {
			r, ok := AsRefusal(err)
			if !ok {
				return nil, nil, err
			}
			out = append(out, refused(run, r))
			continue
		}
		f.Note = joinNext(f.Note, release.next())
		if f.Done || f.Note != "" {
			out = append(out, f)
		}
	}
	return out, reads, nil
}

// owedArming is the pull request of run's lane in hand when that lane was
// handed back with it still armed (armingOwed), 0 otherwise. Such a lane is not
// finished, by the landing's step or a drain: the drain reads it as in
// progress (laneOutcome), takes a lane it read at its pull request back to
// that, and routes its hand-back only once the forge reports no arming.
func owedArming(run State) int {
	i := run.current()
	if i < 0 || !armingOwed(run.Lanes[i]) {
		return 0
	}
	return run.Lanes[i].PR
}

// syncable reports whether a parked lane whose pull request the forge lists
// conflicting goes back through its sync: a merge of tracking and its pushed
// head, as the forge merges, conflicts in no file, or only in files origin's
// default branch declares generated. Every misreading answers no, which
// leaves the lane a person's.
func syncable(repoRoot, tracking, pushed string) bool {
	f := localConflict(repoRoot, tracking, pushed)
	if f.err != nil {
		return false
	}
	gen, _ := claim.GeneratedFiles(repoRoot)
	return len(undeclared(f.paths, gen)) == 0
}

// resyncParked takes the run's own landing step for its parked lane, under
// the run's lock, which enters the lane's sync again over its conflicting
// pull request (resyncLane). moved is true when the lane left its merge wait
// for the sync; note is the record's line, or why the step refused, a run save
// leaves as its file stands (mayWholeSave) among them.
func resyncParked(repoRoot, runID string, now time.Time, save saveFrame) (note string, moved bool, err error) {
	var release *handBackRelease
	err = save(repoRoot, runID, func(_ *os.Root, st *State) (bool, error) {
		release = nil
		i := parkedAtLand(*st)
		if i < 0 {
			return false, nil
		}
		w := laneWant(*st, i)
		if w.kind != wantBinary || w.hold {
			return false, nil
		}
		// No remote identity: a lane parked at its landing (parkedAtLand) moves
		// only through the land stage, never the worktree stage that checks it.
		res, err := performMove(repoRoot, st, parkedStages(), w, now, nil, nil, nil, nil)
		if err != nil {
			return false, err
		}
		release = res.release
		moved = parkedAtLand(*st) < 0
		note = res.Next
		if n := len(st.Record); n > 0 {
			note = st.Record[n-1].Note
		}
		return true, nil
	})
	if r, ok := AsRefusal(err); ok {
		return fsutil.RedactHome(r.Reason + "; " + r.Remedy), false, nil
	}
	if err == nil {
		note = release.said(note)
	}
	return note, moved, err
}

// outOfQueue reports whether the listing shows an open, unconflicted pull
// request that may sit outside the merge queue: disarmed, or armed and CLEAN,
// which is how one the forge never queued reads (the listing names no queue
// entry, so the watch asks).
func outOfQueue(pr listedPR) bool {
	return pr.State == "OPEN" && pr.Mergeable != MergeableConflicting && (!pr.armed() || pr.MergeStateStatus == "CLEAN")
}

// watchParked takes the run's own landing step for its parked lane, under the
// run's lock, whose wait watches the pull request in the merge queue
// (watchQueue): it queues one left unqueued at CLEAN, toggling the arming
// where the forge refuses that past the grace, and reports one dropped from
// the queue, naming the failed check, or left disarmed by the loop's own
// toggle. note is the record's line after an act, or the report; dropped is
// set by the report. finished is set when the step itself took the landing's
// last step, the pull request having merged since the move fetched the
// default branch: the lane is then done, not parked. A run save leaves as its
// file stands (mayWholeSave) is named in note. A wait, or a step that refused for
// any other reason, leaves the listing's reading as it was.
func watchParked(repoRoot, runID string, now time.Time, save saveFrame) (note string, dropped, finished bool, err error) {
	w, err := watchParkedLane(repoRoot, runID, now, save)
	return w.note, w.dropped, w.finished, err
}

// parkedWatch is what watchParkedLane read: watchParked's note, dropped and
// finished, and acted, set when note is the record's line of an act the step
// made (it wrote a line and neither finished the lane nor refused).
type parkedWatch struct {
	note                     string
	dropped, acted, finished bool
	check                    string
}

// watchParkedLane is watchParked, saying too whether its note is an act's.
func watchParkedLane(repoRoot, runID string, now time.Time, save saveFrame) (parkedWatch, error) {
	var note string
	var finished, acted bool
	var release *handBackRelease
	err := save(repoRoot, runID, func(_ *os.Root, st *State) (bool, error) {
		release = nil
		i := parkedAtLand(*st)
		if i < 0 {
			return false, nil
		}
		w := laneWant(*st, i)
		if w.kind != wantBinary || w.hold {
			return false, nil
		}
		logged := len(st.Record)
		// No remote identity: a lane parked at its landing (parkedAtLand) moves
		// only through the land stage, never the worktree stage that checks it.
		res, err := performMove(repoRoot, st, parkedStages(), w, now, nil, nil, nil, nil)
		if err != nil {
			return false, err
		}
		release = res.release
		note, acted = "", false
		if n := len(st.Record); n > logged {
			note, acted = st.Record[n-1].Note, true
		}
		finished = st.Lanes[i].Stage == StageDone
		return true, nil
	})
	if r, ok := AsRefusal(err); ok {
		switch {
		case r.outOfQueue:
			return parkedWatch{note: fsutil.RedactHome(r.Reason + "; " + r.Remedy), dropped: true, check: r.failedCheck}, nil
		case r.sayWaiting:
			return parkedWatch{note: fsutil.RedactHome(r.Reason + "; " + r.Remedy), acted: true}, nil
		case r.leftAtVersion:
			return parkedWatch{note: fsutil.RedactHome(r.Reason + "; " + r.Remedy)}, nil
		}
		return parkedWatch{}, nil
	}
	if err != nil {
		return parkedWatch{}, err
	}
	// A step that handed the lane back says the release instead of its line,
	// which is the hand-back's to say, not an act of the watch's.
	said := release.said(note)
	return parkedWatch{note: said, acted: acted && !finished && release == nil, finished: finished}, nil
}

// handBackClosed hands run's parked lane back as closed, its pull request
// closed without merging, and releases the issue's reservation with the
// hand-back's tombstone once the save has written the hand-back, under the same
// lock (releaseAfterWrite). A closed pull request is a person's word on the
// whole lane, never a split (spc-2611201455051897 step 4): in a run with
// members the one hand-back covers every issue still held, the record's line
// names each, and the release tombstones each once with the closed kind,
// leaving a member handed back alone before with its own (releaseOnHandBack).
// The issues it hands back are those the save reads under the run's lock, so
// read's Issue and Bundle are set from them, not from the listing read before
// the lock, which a hand-back made meanwhile may have left behind. It returns
// the record's line, "" when the lane is no longer parked (a step running at
// the same time moved it), or why save left the run as its file stands
// (mayWholeSave), nothing handed back and nothing released.
func handBackClosed(repoRoot, runID string, now time.Time, save saveFrame, read *DrainParked) (string, error) {
	note := ""
	var release *handBackRelease
	err := save(repoRoot, runID, func(_ *os.Root, st *State) (bool, error) {
		release = nil
		i := parkedAtLand(*st)
		if i < 0 {
			return false, nil
		}
		lane := st.Lanes[i]
		read.Issue, read.Bundle = st.carriedLead(), st.members()
		hb := HandBack{Kind: HandBackClosed, Reason: "pull request #" + strconv.Itoa(lane.PR) + " was closed without merging",
			Home: "a person: the issue stays open, and the lane's run " + st.RunID + " keeps its worktree and branch until `abcd implement step --run " +
				st.RunID + " --discard " + lane.ID + "` discards them"}
		handBackLane(st, &lane, hb, closedSummary(*st, hb), now)
		st.Lanes[i] = lane
		st.UpdatedAt = now
		note = st.Record[len(st.Record)-1].Note
		release = releaseAfterWrite(repoRoot, st, lane.ID, now)
		return true, nil
	})
	if r, ok := leftAtVersion(err); ok {
		return fsutil.RedactHome(r.Reason + "; " + r.Remedy), nil
	}
	if err == nil && release != nil && release.made {
		note += "; " + release.clause + release.unwrittenNote("say so")
	}
	return note, err
}

// closedSummary is the record's line for a run with members handed back as
// closed: every issue the run still holds, the reason and the home; "" for a
// run without members, which handBackLane words as before.
func closedSummary(st State, hb HandBack) string {
	if !st.hasMembers() {
		return ""
	}
	issues := st.Issues()
	verb := "are"
	if len(issues) == 1 {
		verb = "is"
	}
	return fmt.Sprintf("%s %s handed back as %s: %s; the home of each: %s", andList(issues), verb, hb.Kind, hb.Reason, hb.Home)
}

// carriedLead is the issue a parked or finished lane is named by: the run's
// issue while the run still carries it, "" for an intent's run and for a run
// whose lead was handed back alone, which the lane no longer finishes or holds
// (members then names what it still carries).
func (s State) carriedLead() string {
	if s.LeadHandBack != nil {
		return ""
	}
	return s.Issue()
}

// members is each member a run still carries beside its lead, in order, one
// handed back alone left out: what a parked or finished lane names besides
// its issue. Nil for a run without members.
func (s State) members() []string {
	var out []string
	for _, id := range s.Issues() {
		if !recordid.SameID(id, s.Key) {
			out = append(out, id)
		}
	}
	return out
}

// laneIssues names a lane's issue and, for a bundle, its members, as the
// move's notes name a lane: "iss-A's run R" for a lane of one, as before,
// "iss-A's run R with its member(s) iss-B and iss-C" for a bundle, and "run R
// with its member(s) iss-B and iss-C" for one whose lead was handed back alone.
func laneIssues(issue, runID string, bundle []string) string {
	s := fmt.Sprintf("%s's run %s", issue, runID)
	if issue == "" {
		s = "run " + runID
	}
	if len(bundle) > 0 {
		s += " with its member(s) " + andList(bundle)
	}
	return s
}

// parkedNote names, before a drain move's next move, the parked lanes it read from their
// pull requests, those it could not read and those a stop's mark left it to do nothing for.
func parkedNote(ps []DrainParked) string {
	var read, unread, held []string
	for _, p := range ps {
		part := laneIssues(p.Issue, p.RunID, p.Bundle) + ": " + p.Note
		switch p.State {
		case ParkedUnread:
			unread = append(unread, part)
		case ParkedStopHolds:
			held = append(held, part)
		default:
			read = append(read, part)
		}
	}
	var clauses []string
	if len(read) > 0 {
		clauses = append(clauses, fmt.Sprintf("read %d parked lane(s) from their pull requests: %s", len(read), strings.Join(read, "; ")))
	}
	if len(unread) > 0 {
		clauses = append(clauses, fmt.Sprintf("could not read the pull requests of %d parked lane(s): %s", len(unread), strings.Join(unread, "; ")))
	}
	if len(held) > 0 {
		clauses = append(clauses, fmt.Sprintf("left %d parked lane(s) as a stop's mark holds them: %s", len(held), strings.Join(held, "; ")))
	}
	return strings.Join(clauses, ". ")
}

// finishedNote names, before a drain move's next move, the merged lanes it
// finished and those it could not.
func finishedNote(fs []DrainFinished) string {
	var done, not []string
	for _, f := range fs {
		pr := ""
		if f.PR > 0 {
			pr = ", pull request #" + strconv.Itoa(f.PR)
		}
		if f.Done {
			done = append(done, laneIssues(f.Issue, f.RunID, f.Bundle)+pr)
		} else {
			not = append(not, fmt.Sprintf("%s%s (%s)", laneIssues(f.Issue, f.RunID, f.Bundle), pr, f.Note))
		}
	}
	var parts []string
	if len(done) > 0 {
		parts = append(parts, fmt.Sprintf("finished %d merged lane(s), each worktree and branch removed and the lane done: %s",
			len(done), strings.Join(done, "; ")))
	}
	if len(not) > 0 {
		parts = append(parts, fmt.Sprintf("could not finish %d merged lane(s): %s", len(not), strings.Join(not, "; ")))
	}
	return strings.Join(parts, "; ")
}
