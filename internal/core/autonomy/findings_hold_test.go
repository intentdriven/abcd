package autonomy

import (
	"strings"
	"testing"
	"time"
)

// findings_hold_test.go — step 2 of spc-2611252115253843: the findings
// list's hold, joined with the away check's verdict as one answer.

var aHold = FindingsHold{Hold: true, Reason: "abcd findings: f-0123abcd (untested): the retry", Short: "abcd findings: 1 finding(s); `abcd capture owed`", Line: "abcd: 1 findings this session put are still on the list"}

// TestAFindingsHoldWhilePresentIsTheOnlyHold: while present the away check
// holds nothing, so the list's hold is the answer; its state is left as it was.
func TestAFindingsHoldWhilePresentIsTheOnlyHold(t *testing.T) {
	v := Verdict{SystemMessage: "work owed: feat/x"}
	got := JudgeFindings(v, aHold, StopInput{}, SessionState{}, false)
	if !got.Block || got.Reason != aHold.Reason || got.Save {
		t.Errorf("present, the list held: %+v", got)
	}
	// Not held: the line joins the person's own.
	got = JudgeFindings(v, FindingsHold{Line: aHold.Line}, StopInput{}, SessionState{}, false)
	if got.Block || !strings.Contains(got.SystemMessage, "work owed: feat/x") || !strings.Contains(got.SystemMessage, aHold.Line) {
		t.Errorf("present, not held: %+v", got)
	}
	if got := JudgeFindings(Verdict{}, FindingsHold{}, StopInput{}, SessionState{}, false); got.Block || got.SystemMessage != "" {
		t.Errorf("nothing owed: %+v", got)
	}
}

// TestAFindingsHoldJoinsTheAwayReasonAsOneAnswer: a block the away check
// made carries the list's hold in its reason, counted once; an allow it made
// becomes a hold counted toward the same cap, never past it.
func TestAFindingsHoldJoinsTheAwayReasonAsOneAnswer(t *testing.T) {
	away := Verdict{Block: true, Reason: "abcd: owed: feat/x", Row: 2, Save: true, State: SessionState{State: StateWorking, Blocks: 3}}
	got := JudgeFindings(away, aHold, StopInput{StopHookActive: true}, SessionState{Blocks: 2}, true)
	if !got.Block || !strings.HasPrefix(got.Reason, away.Reason) || !strings.Contains(got.Reason, aHold.Reason) || got.State.Blocks != 3 {
		t.Errorf("joined to an away block: %+v", got)
	}
	// Past 9,500 bytes together, the list's part is its count and command.
	long := away
	long.Reason = strings.Repeat("x", 9500-len(aHold.Reason))
	got = JudgeFindings(long, aHold, StopInput{}, SessionState{}, true)
	if !strings.HasSuffix(got.Reason, aHold.Short) || strings.Contains(got.Reason, aHold.Reason) {
		t.Errorf("joined past the bound: ...%s", got.Reason[len(got.Reason)-200:])
	}
	// An allow while away (a qualifying wake) becomes a hold, counted from
	// the state before this check.
	waiting := Verdict{Row: 3, Save: true, State: SessionState{State: StateWaiting, NextLook: time.Now(), Blocks: 0}}
	got = JudgeFindings(waiting, aHold, StopInput{StopHookActive: true}, SessionState{Blocks: 4}, true)
	if !got.Block || got.Reason != aHold.Reason || got.State.Blocks != 5 || got.State.State != StateWorking || !got.State.NextLook.IsZero() {
		t.Errorf("held over an away allow: %+v", got)
	}
	// At the cap, the allow stands, with the person's line.
	got = JudgeFindings(waiting, aHold, StopInput{StopHookActive: true}, SessionState{Blocks: DefaultBlockCap}, true)
	if got.Block || got.State.Blocks != 0 || !strings.Contains(got.SystemMessage, aHold.Line) {
		t.Errorf("held past the cap: %+v", got)
	}
	got = JudgeFindings(waiting, aHold, StopInput{StopHookActive: true, Cap: 12}, SessionState{Blocks: DefaultBlockCap}, true)
	if !got.Block {
		t.Errorf("a raised cap is the cap: %+v", got)
	}
	// An away block with nothing new for the list is left as it was.
	if got := JudgeFindings(away, FindingsHold{Line: aHold.Line}, StopInput{}, SessionState{}, true); got.Reason != away.Reason || !got.Block {
		t.Errorf("an away block, the list not holding: %+v", got)
	}
}

// TestAStopTheListHoldsIsNotRecordedAsAStop: an away allow that would record
// a stop (a check cut short) and that the list's hold turns into a block
// records none, for the session goes on; at the cap the allow and its stop
// stand.
func TestAStopTheListHoldsIsNotRecordedAsAStop(t *testing.T) {
	incomplete := Verdict{Save: true, State: SessionState{State: StateWaiting}, Stop: &Stop{Kind: StopCheckIncomplete}, SystemMessage: "abcd: the check was cut short"}
	if got := JudgeFindings(incomplete, aHold, StopInput{}, SessionState{}, true); !got.Block || got.Stop != nil {
		t.Errorf("held over an allow that recorded a stop: block %v, stop %+v", got.Block, got.Stop)
	}
	if got := JudgeFindings(incomplete, aHold, StopInput{StopHookActive: true}, SessionState{Blocks: DefaultBlockCap}, true); got.Block || got.Stop == nil {
		t.Errorf("at the cap, the allow and its stop: block %v, stop %+v", got.Block, got.Stop)
	}
}
