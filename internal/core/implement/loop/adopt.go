package loop

// adopt.go adopts a pull request opened outside the loop as a lane's landing
// (iss-2610261739363732). A lane whose work a person finished by hand, on the
// lane's own branch or from another, and opened or merged a pull request for,
// otherwise leaves its run waiting where the loop last left it: for an
// implementer's receipt that will never come, or for a preflight receipt at a
// head no one will push. Every drain move then says to drive it, and opens
// nothing more. A receipt handed back would run the validators again and open
// a second pull request, and a hand-back would discard the branch the pull
// request is built on.
//
// The adoption records the pull request as the lane's landing, once the forge
// says it is this repository's, into the default branch, open or merged, and
// carries the lane's head, and the records it lands hold the lane's work
// done: each issue the lane carries resolved (or won't-fixed) at its head, or,
// in an intent's lane, the loop's own records commit made. The lane then waits
// at its landing as one whose pull request is open: a drain reads it there and
// moves on, and the landing's next step (landMerged) cleans the lane up once
// the pull request has merged. The loop never arms, edits, syncs or pushes to
// a pull request it adopted: its merge is the person's, on the forge's gates.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// AdoptResult is an adoption's answer: the run and lane, and the pull request
// recorded as the lane's landing as the forge reported it.
type AdoptResult struct {
	RunID  string `json:"run_id"`
	Lane   string `json:"lane"`
	PR     int    `json:"pr"`
	URL    string `json:"url"`
	State  string `json:"state"`
	Branch string `json:"branch"`
	Head   string `json:"head"`
	Note   string `json:"note"`
}

// adoptFields are the fields the adoption reads of the pull request.
const adoptFields = "number,url,state,headRefName,headRefOid,baseRefName,isCrossRepository"

// adoptedPR is the pull request as the forge reports it to an adoption.
type adoptedPR struct {
	Number            int    `json:"number"`
	URL               string `json:"url"`
	State             string `json:"state"`
	HeadRefName       string `json:"headRefName"`
	HeadRefOid        string `json:"headRefOid"`
	BaseRefName       string `json:"baseRefName"`
	IsCrossRepository bool   `json:"isCrossRepository"`
}

// maxAdoptedBranch bounds the head branch name an adoption keeps.
const maxAdoptedBranch = 255

// adoptedMerge is what an adopted landing's Merge says.
func adoptedMerge(pr int) string {
	return fmt.Sprintf("adopted: pull request #%d was opened outside the loop and merges on the forge's own gates; the loop arms nothing", pr)
}

// Adopt records pull request pr as the landing of laneID in run runID ("" is
// the run's current lane). Only the run's current lane, not done, discarded or
// handed back, and not already landing through a pull request of the loop's
// own, is adopted; a refusal leaves the run as it was.
func Adopt(repoRoot, runID, laneID string, pr int, o Options) (AdoptResult, error) {
	if pr <= 0 {
		return AdoptResult{}, refuse(string(StageLand), "", laneID, "no pull request is named to adopt",
			"name the pull request with --pr <number>")
	}
	// A run a drive stopped on, or that a stop holds, or that something
	// still drives, is not moved under it: the adoption ends the lane's wait
	// as a receipt or a discard would, and is refused where they are.
	if err := driveStopRefusal(runID); err != nil {
		return AdoptResult{}, err
	}
	var res AdoptResult
	err := saveRun(repoRoot, runID, o, func(root *os.Root, st *State) (bool, error) {
		i, err := adoptLane(*st, laneID)
		if err != nil {
			return false, err
		}
		lane := st.Lanes[i]
		c := Context{RepoRoot: repoRoot, State: *st, Now: o.now()}
		again := "run `abcd implement adopt --run " + st.RunID + " --pr " + strconv.Itoa(pr) + "` again"
		if err := runLiveFor(repoRoot, root, *st, lane.ID, string(StageLand), again, o, c.Now); err != nil {
			return false, err
		}
		def, err := defaultBranch(c, lane)
		if err != nil {
			return false, err
		}
		n := strconv.Itoa(pr)
		out, err := forge(c, lane, "pr", "view", n, "--json", adoptFields)
		if err != nil {
			return false, err
		}
		var v adoptedPR
		if json.Unmarshal([]byte(out), &v) != nil {
			return false, refuse(string(StageLand), "", lane.ID, "the forge's view of pull request #"+n+" does not parse",
				"check the forge client (`gh --version`), then run the adoption again")
		}
		if err := judgeAdopted(c, lane, v, pr, def); err != nil {
			return false, err
		}
		now := o.now()
		ld := Landing{}
		if lane.Landing != nil {
			ld = *lane.Landing
		}
		ld.RecordsDone = true
		ld.Pushed, ld.PRURL, ld.BodyChecked = v.HeadRefOid, v.URL, true
		ld.Merge, ld.Armed, ld.AdoptedFrom = adoptedMerge(pr), false, v.HeadRefName
		ld.CheckWaitSince, ld.PreflightFailed = nil, nil
		lane.Landing = &ld
		lane.PR = pr
		lane.Stage = StageLand
		lane.Awaits, lane.Refused, lane.Hold = nil, nil, nil
		st.Lanes[i] = lane
		res = AdoptResult{RunID: st.RunID, Lane: lane.ID, PR: pr, URL: v.URL, State: v.State, Branch: v.HeadRefName, Head: v.HeadRefOid}
		res.Note = fmt.Sprintf("adopted pull request #%d (%s, %s at %s), opened outside the loop, as %s's landing; the loop arms nothing, and the lane's next step cleans it up once the pull request has merged",
			pr, strings.ToLower(v.State), v.HeadRefName, shortSHA(v.HeadRefOid), lane.ID)
		st.Record = append(st.Record, Entry{At: now, Lane: lane.ID, Stage: string(StageLand), Note: res.Note})
		st.UpdatedAt = now
		return true, nil
	})
	if err != nil {
		return AdoptResult{}, err
	}
	return res, nil
}

// adoptLane is the index of the lane an adoption names: laneID, or the run's
// current lane for "", refused unless it is the current lane and its work can
// still land through a pull request the loop did not open.
func adoptLane(st State, laneID string) (int, error) {
	cur := st.current()
	if cur < 0 {
		return -1, refuse(string(StageLand), "", laneID, "the run has no lane at work, so there is none to adopt a pull request for",
			"run `abcd implement status` to see where the run stands")
	}
	i := cur
	if laneID != "" {
		i = -1
		for j, l := range st.Lanes {
			if l.ID == laneID {
				i = j
			}
		}
		if i < 0 {
			return -1, refuse(string(StageLand), "", laneID, "the run has no lane "+strconv.Quote(laneID),
				"name one of the run's lanes, or leave --lane out for its current lane, "+st.Lanes[cur].ID)
		}
		if i != cur {
			return -1, refuse(string(StageLand), "", laneID, "a pull request is adopted only for the run's current lane, the first not yet done, which is "+st.Lanes[cur].ID,
				"adopt "+st.Lanes[cur].ID+"'s pull request, or end it, first")
		}
	}
	lane := st.Lanes[i]
	switch {
	case st.Trial:
		return -1, refuse(string(StageLand), "", lane.ID, "a trial run lands nothing, so it adopts no pull request", "end the trial run")
	case lane.HandBack != nil || lane.Stage == StageHandedBack:
		return -1, refuse(string(StageLand), "", lane.ID, lane.ID+" was handed back, so its run no longer lands it",
			"route the hand-back with `abcd drain`, or start the record's run again")
	case lane.Landing != nil && lane.Landing.Merge != "":
		return -1, refuse(string(StageLand), "", lane.ID, fmt.Sprintf("%s already lands through pull request #%d", lane.ID, lane.PR),
			"run `abcd implement step` to take its landing's next step")
	case lane.Landing != nil && lane.Landing.Pushed != "":
		return -1, refuse(string(StageLand), "", lane.ID, lane.ID+"'s landing pushed its own head "+shortSHA(lane.Landing.Pushed)+", and its next step opens or finds its pull request",
			"run `abcd implement step` to take that step")
	case !gitutil.IsFullSHA(lane.HeadSHA) || lane.Branch == "" || !strings.HasPrefix(lane.Branch, BranchPrefix) || lane.Worktree == "":
		return -1, refuse(string(StageLand), "", lane.ID, lane.ID+" has no branch, worktree and head of the loop's own yet, so no pull request can carry its work",
			"start the lane with `abcd implement step`, or end it with `abcd implement step --discard "+lane.ID+"`")
	}
	return i, nil
}

// judgeAdopted refuses a pull request that is not lane's landing: one from
// another repository, into a base other than the default branch def, closed
// without merging, whose head does not carry the lane's head, or whose head
// does not hold the lane's records done.
func judgeAdopted(c Context, lane Lane, v adoptedPR, pr int, def string) error {
	n := "#" + strconv.Itoa(pr)
	bad := func(reason, remedy string) error {
		return refuse(string(StageLand), "", lane.ID, "pull request "+n+" "+reason, remedy)
	}
	switch {
	case v.Number != pr:
		return bad(fmt.Sprintf("is reported by the forge as #%d", v.Number), "check the forge client, then run the adoption again")
	case v.IsCrossRepository:
		return bad("comes from another repository, so its head is not a branch of this one", "adopt a pull request opened from this repository")
	case v.BaseRefName != def:
		return bad("merges into "+strconv.Quote(v.BaseRefName)+", not the default branch "+def+", so it does not land the lane",
			"adopt the pull request that merges the lane's work into "+def)
	case v.State == "CLOSED":
		return bad("was closed without merging, so it lands nothing",
			"reopen it, or end the lane with `abcd implement step --discard "+lane.ID+"`")
	case v.State != "OPEN" && v.State != "MERGED":
		return bad("is in the state "+strconv.Quote(v.State)+", neither open nor merged", "check the forge client, then run the adoption again")
	case !gitutil.IsFullSHA(v.HeadRefOid):
		return bad("reports no head commit", "check the forge client, then run the adoption again")
	case v.HeadRefName == "" || len(v.HeadRefName) > maxAdoptedBranch || strings.ContainsFunc(v.HeadRefName, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }):
		return bad("reports no head branch the loop can keep", "check the forge client, then run the adoption again")
	}
	if err := haveCommit(c, lane, v.HeadRefOid, pr); err != nil {
		return err
	}
	carries, err := gitutil.IsAncestorAsStored(c.RepoRoot, lane.HeadSHA, v.HeadRefOid)
	if err != nil {
		return fmt.Errorf("placing %s's head %s in pull request %s's head %s: %v", lane.ID, shortSHA(lane.HeadSHA), n, shortSHA(v.HeadRefOid), err)
	}
	if !carries {
		return bad("has the head "+shortSHA(v.HeadRefOid)+", which does not carry "+lane.ID+"'s head "+shortSHA(lane.HeadSHA)+", so it is not built on the lane's work",
			"adopt the pull request built on "+lane.Branch+", or end the lane with `abcd implement step --discard "+lane.ID+"`")
	}
	// A lane whose head is still the base it was cut from (or the pick's
	// record-only commit on it) has no work of its own for a head to carry:
	// any pull request built on the default branch since carries that base.
	// Its work is then proved by the branch alone, the loop's own branch
	// for the lane, which only this run names.
	if !ownHead(lane) && v.HeadRefName != lane.Branch {
		return bad("comes from the branch "+strconv.Quote(v.HeadRefName)+", and "+lane.ID+" has no commit of its own yet for its head to carry, so only a pull request from the lane's own branch "+lane.Branch+" is its work",
			"adopt the pull request opened from "+lane.Branch+", or end the lane with `abcd implement step --discard "+lane.ID+"`")
	}
	// A merged pull request is adopted only where its head is on the default
	// branch, as the landing's last step proves a merge (landMerged); a squash
	// or a rebase leaves it off, and the lane could then never be cleaned up.
	if v.State == "MERGED" {
		tracking, on, err := landing.Landed(gitutil.Net, c.RepoRoot, def, v.HeadRefOid)
		if fe := (*landing.FetchError)(nil); errors.As(err, &fe) {
			return fetchRefusal(lane, def, fe.Err)
		} else if err != nil {
			return fmt.Errorf("placing %s on %s: %v", shortSHA(v.HeadRefOid), tracking, err)
		}
		if !on {
			return bad("merged, but its head "+shortSHA(v.HeadRefOid)+" is not on "+tracking+" (a squash or a rebase rewrote it), so the landing could never prove the merge and clean the lane up",
				"confirm the change is on "+def+", then end the lane with `abcd implement step --discard "+lane.ID+"`")
		}
	}
	if c.State.Issue() == "" {
		// An intent's lane lands the records its landing commits (the spec
		// step marked, the spec closed and the intent shipped), which the head
		// carries once the lane's head is that commit.
		if lane.Landing == nil || !lane.Landing.RecordsDone {
			return refuse(string(StageLand), "", lane.ID, lane.ID+" is an intent's lane whose landing has not made its records commit, so no pull request carries its records",
				"run `abcd implement step` until the lane's landing has made its records commit, then adopt a pull request built on it")
		}
		return nil
	}
	var open []string
	for _, id := range append([]string{c.State.carriedLead()}, c.State.members()...) {
		if id == "" {
			continue
		}
		done, err := issueClosedAt(c.RepoRoot, v.HeadRefOid, id)
		if err != nil {
			return err
		}
		if !done {
			open = append(open, id)
		}
	}
	if len(open) > 0 {
		return bad("does not resolve "+strings.Join(open, " and ")+" at its head "+shortSHA(v.HeadRefOid)+", so it does not land the lane's work",
			"resolve each in the pull request (`abcd capture resolve`), then run the adoption again")
	}
	return nil
}

// ownHead reports whether lane's head is a commit of the lane's own: neither
// the base it was cut from nor the pick's record-only commit on it.
func ownHead(lane Lane) bool {
	return lane.HeadSHA != lane.BaseSHA && lane.HeadSHA != lane.PickSHA
}

// haveCommit makes sure the checkout holds the pull request's head commit,
// fetching the forge's ref for it when it does not.
func haveCommit(c Context, lane Lane, sha string, pr int) error {
	if _, err := gitutil.Run(c.RepoRoot, "cat-file", "-e", sha+"^{commit}"); err == nil {
		return nil
	}
	ref := "refs/pull/" + strconv.Itoa(pr) + "/head"
	if _, err := gitutil.Net(c.RepoRoot, "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", Remote, ref); err != nil {
		if r := netFailure(StageLand, lane.ID, "git fetch "+Remote+" "+ref, err); r != nil {
			return r
		}
		return refuse(string(StageLand), "", lane.ID, "the pull request's head "+shortSHA(sha)+" is not in this checkout, and fetching "+ref+" from "+Remote+" failed",
			"fetch the pull request's branch from "+Remote+", then run the adoption again")
	}
	if _, err := gitutil.Run(c.RepoRoot, "cat-file", "-e", sha+"^{commit}"); err != nil {
		return refuse(string(StageLand), "", lane.ID, "the pull request's head "+shortSHA(sha)+" is not in this checkout, even after fetching "+ref+" from "+Remote,
			"fetch the pull request's branch from "+Remote+", then run the adoption again")
	}
	return nil
}

// maxIssueListing bounds one ledger folder's listing an adoption reads.
const maxIssueListing = 8 << 20

// issueClosedAt reports whether the commit at sha holds issue id's record in
// the ledger's resolved or wontfix folder.
func issueClosedAt(repoRoot, sha, id string) (bool, error) {
	for _, dir := range []string{".abcd/work/issues/resolved/", ".abcd/work/issues/wontfix/"} {
		out, err := gitutil.RunCappedAsStored(repoRoot, maxIssueListing, "ls-tree", "--name-only", sha, "--", dir)
		if err != nil {
			return false, fmt.Errorf("listing %s at %s: %v", dir, shortSHA(sha), err)
		}
		for _, name := range strings.Split(out, "\n") {
			base := strings.TrimPrefix(strings.TrimSpace(name), dir)
			if strings.HasPrefix(base, id+"-") && strings.HasSuffix(base, ".md") {
				return true, nil
			}
		}
	}
	return false, nil
}
