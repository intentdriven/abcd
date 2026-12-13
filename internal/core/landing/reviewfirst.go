package landing

// reviewfirst.go asks for the review pair before the push
// (iss-2612130843513687). In facilitator.mode auto the merge gate arms only a
// head a standing review receipt names, and it was asked only at the enqueue
// step, after the push: the v0.19.0 release pull request was pushed, left
// unarmed for want of a receipt, reviewed, and landed a second time. The
// receipt is read here first, with the gate's own reader, and a head that
// lacks one is refused before anything is announced or pushed.
//
// It refuses only where the gate would certainly ask for the receipt, so no
// landing that works today is held up: land.push and land.enqueue both on;
// auto declared by the repository layer at the default branch's tip (a
// person's own machine-wide auto judges a pull request it does not know to be
// theirs as human does, which only the forge can say, at the arming); a
// checkout that is not a drive lane's (the gate reads no receipt there); a
// head that leaves the facilitator.mode line alone (one that changes it is
// never armed, judged under the merge rule the mirror names at the tip, as
// the gate judges it); receipts the gate could read; a pull request into the
// default branch (one into another branch is left to a person); and a push
// that would move the head origin and the forge show (a head origin already
// holds, or one the forge already lists the branch's pull request at, is
// decided at the withdraw and enqueue steps, as before). Anything it cannot
// read lets the landing go on to the gate, which says what it found.
//
// It needs nothing the preflight makes, so it runs before the preflight: an
// unreviewed head is refused without waiting out a whole preflight first.

import (
	"encoding/json"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// reviewBeforePush refuses, before the push, a head the merge gate would
// leave unarmed for want of a review receipt. tracking is origin's default
// branch as just fetched.
func reviewBeforePush(res *Result, o Options, dir, tracking string) error {
	if !res.Push.On || !res.Enqueue.On || fromDriveLane(dir, o.from) != "" {
		return nil
	}
	tip, err := gitutil.Run(dir, "rev-parse", "--verify", "--quiet", tracking+"^{commit}", "--")
	if err != nil || !gitutil.IsFullSHA(tip) {
		return nil
	}
	tipName := Remote + "/" + res.Default
	mode, err := readFacilitatorAt(o.Roots, dir, tip, tipName)
	if err != nil || mode.Mode != ModeAuto || mode.Layer != layered.Repo.String() {
		return nil
	}
	// The mode line is judged as the gate judges it, under the merge rule
	// the ruleset mirror names at the tip; a mirror that cannot be read is
	// judged as the gate judges an unknown method, and the gate refuses it
	// at the arming in any case.
	method, known := "", false
	if rule, err := ReadMergeRule(dir, tip, res.Default, tipName); err == nil {
		method, known = rule.Method, true
	}
	if why, _ := modeLineChange(dir, tip, tipName, res.Head, method, known); why != "" {
		return nil
	}
	proof := readReviewProof(dir, res.Head, tip)
	if proof.reviewed || proof.unread {
		return nil
	}
	if remote, err := RemoteTip(o.Git, dir, res.Branch); err == nil && remote == res.Head {
		return nil
	}
	if forgeHoldsHead(res, o, dir) {
		return nil
	}
	why := "no review receipt names " + short(res.Head)
	switch {
	case proof.deltaWhy != "":
		why = "the delta review recorded for " + short(res.Head) + " does not stand (" + proof.deltaWhy + ")"
	case proof.unreadable != "":
		why = "no review receipt for " + short(res.Head) + " stands (" + proof.unreadable + ")"
	}
	return refuse(modeText(mode)+", and "+why+": the merge gate arms only a head a recorded review pair passed, so land pushes nothing until the pair is recorded with abcd land --record-review",
		"run the review pair over "+short(res.Head)+" (abcd land --review-brief prints the return each reviewer writes), record both returns with abcd land --record-review <return> --record-review <return>, then run abcd land again; or push without arming with abcd land --no-enqueue; nothing was pushed")
}

// forgeHoldsHead reports whether the forge lists an open pull request from
// this repository's branch at the local head, so the push moves nothing the
// forge shows, or lists own pull requests only into another branch than the
// default, whose merge the enqueue step leaves to a person without asking the
// gate: either way the withdraw and enqueue steps decide as before. One own
// pull request into the default branch keeps the head asked for its pair,
// whatever the others' bases. A listing that cannot be read, or that fills
// its page, reads as no.
func forgeHoldsHead(res *Result, o Options, dir string) bool {
	out, err := forge(o, dir, openPRArgs(res.Branch)...)
	if err != nil {
		return false
	}
	var listed []openPR
	if json.Unmarshal([]byte(out), &listed) != nil {
		return false
	}
	// The listing is capped at maxListedPRs: a full page may leave one into
	// the default branch off it, so it reads as unread.
	if len(listed) >= maxListedPRs {
		return false
	}
	own, elsewhere := 0, 0
	for _, pr := range listed {
		if pr.IsCrossRepository {
			continue
		}
		if pr.HeadRefOid == res.Head {
			return true
		}
		own++
		if pr.BaseRefName != res.Default {
			elsewhere++
		}
	}
	return own > 0 && elsewhere == own
}
