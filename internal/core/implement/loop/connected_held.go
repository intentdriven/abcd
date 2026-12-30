package loop

import (
	"fmt"

	"github.com/intentdriven/abcd/internal/core/oracle"
)

// connected_held.go is what moves a connected review that waits or is held
// (spc-2612281014127771 step 5; dcn-2612261027362564).
//
// A review waits when nothing was sent and nothing charged, and what stops it
// lies outside the change: every ordinary step judges it again. It is held when
// it will not move on its own: a request went out, or a try was charged though
// nothing reached the model, and brought back no usable review, or nothing can
// go because of the change itself. A place held after a request or a charge
// keeps when it went out (SentAt), and only the step that names it, a setting
// that takes it away or names another model, or a rule that keeps the change at
// home moves it. A place held with nothing sent keeps none, and is judged again
// by every ordinary step, which sends it once its cause is gone.

// connectedWays is what moves the place of lane that stands at status: sent
// says whether what stands there went out or was charged.
func connectedWays(runID, lane, status string, sent bool) string {
	step := "`abcd implement step --run " + runID + "`"
	discard := fmt.Sprintf("`abcd implement step --run %s --discard %s` ends the lane", runID, lane)
	switch {
	case status == ConnectedWaiting:
		return "every " + step + " judges it again and sends it once that is gone, and a change to your settings is followed at the next one"
	case status != ConnectedHeld:
		return ""
	case sent:
		return fmt.Sprintf("no ordinary step sends it: `abcd implement step --run %s --ask-again %s` asks the model once more, a new paid call; "+
			"taking the place away or naming another model in your settings is followed at the next %s; or %s", runID, lane, step, discard)
	}
	return "remove the cause, or take the place away or name another model in your settings, and the next " + step + " follows; or " + discard
}

// heldMoves reports whether an ordinary step judges a held place again: a hold
// nothing was sent for follows its cause, and any hold follows a setting that
// takes the place away or names another model, or a rule that keeps the change
// at home. The send that follows decides what becomes of it.
func (p *placeCall) heldMoves(lane Lane, r ValidationRound, vi int, place ConnectedPlace) bool {
	if place.SentAt == nil {
		return true
	}
	if home, _ := reviewsKeptHome(p.cr.Roots, r.Validators[vi].Role, diffBase(lane)); home != "" {
		return true
	}
	return movedBySettings(p.o.Connected, r.Validators, vi, place)
}

// movedBySettings reports whether the person's settings s now take the place
// of validator i of vs away from the model it holds, or name another. Settings
// that do not say which place they name move nothing.
func movedBySettings(s *oracle.Connected, vs []ValidatorRun, i int, place ConnectedPlace) bool {
	named, unclear := connectedNames(s, vs, i)
	return unclear == "" && (!named || s.Provider != place.Provider || s.Model != place.Model)
}

// CheckAskAgain refuses `implement step --ask-again` for a lane that has no
// held connected review, before anything is done.
func CheckAskAgain(repoRoot, runID, lane string) error {
	st, err := ReadState(repoRoot, runID)
	if err != nil {
		return err
	}
	for _, at := range openConnectedPlaces(st) {
		if at.lane != lane {
			continue
		}
		if li, vi, ok := at.find(&st); ok && st.Lanes[li].Validation[len(st.Lanes[li].Validation)-1].Validators[vi].Connected.Status == ConnectedHeld {
			return nil
		}
	}
	return refuse(string(StageValidate), "", "", fmt.Sprintf("--ask-again names %q, and run %s has no held connected review on that lane", lane, runID),
		"`abcd implement status` names a held connected review and its lane; nothing was changed")
}
