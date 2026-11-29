package autonomy

import (
	"strings"
	"time"
)

// findings_hold.go — the findings list's hold joined with the stop verdict
// (step 2 of spc-2611252115253843, itd-2611251831138387). The list's own
// reading and its mark are the front door's; this is the one function that
// folds the hold the list asks for into what Judge and JudgeChecklist
// decided, so the session reads one answer and the away check's own holds
// are unchanged.

// maxJoinedReasonBytes is the most a block's reason carries with the list's
// hold joined to it; past it the list's part is its count and command.
const maxJoinedReasonBytes = 9500

// FindingsHold is what the findings list asks of a stop: Hold, the list
// gained an entry of this session not yet held for, with Reason the words
// naming each entry and Short the count and the command, said in its place
// beside an away reason too long to join; Line, the person's line on a stop
// the list does not hold, or "".
type FindingsHold struct {
	Hold   bool
	Reason string
	Short  string
	Line   string
}

// JudgeFindings folds the list's hold h into the verdict v that Judge (and
// JudgeChecklist) returned over st, the session's state before this check.
//
// Not holding, v is unchanged but for the person's line, added to its own on
// a stop it allows. Holding, a block v already makes carries the list's words
// after its own reason, one answer counted once; a stop v allows is held for
// the list alone, and the stop it would have recorded is not. While away (a verdict that saves the session's state) that
// hold is counted toward the host's continuation cap as every block is, from
// the state before this check, and never past it: at the cap the stop is
// allowed with the line.
func JudgeFindings(v Verdict, h FindingsHold, in StopInput, st SessionState, away bool) Verdict {
	if !h.Hold {
		if h.Line != "" && !v.Block {
			v.SystemMessage = joinLine(v.SystemMessage, h.Line)
		}
		return v
	}
	if v.Block {
		if len(v.Reason)+1+len(h.Reason) > maxJoinedReasonBytes {
			v.Reason += "\n" + h.Short
		} else {
			v.Reason += "\n" + h.Reason
		}
		return v
	}
	if away && v.Save {
		blocks := 1
		if in.StopHookActive {
			blocks = st.Blocks + 1
		}
		limit := in.Cap
		if limit <= 0 {
			limit = DefaultBlockCap
		}
		if blocks > limit {
			v.SystemMessage = joinLine(v.SystemMessage, h.Line)
			return v
		}
		v.State.State, v.State.NextLook, v.State.Blocks = StateWorking, time.Time{}, blocks
	}
	// A held stop is no stop: the session goes on, so the stop the allow
	// would have recorded is not.
	v.Block, v.Reason, v.Stop = true, h.Reason, nil
	return v
}

// joinLine is the person's line a with b after it.
func joinLine(a, b string) string {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	switch {
	case a == "":
		return b
	case b == "":
		return a
	}
	return a + " · " + b
}
