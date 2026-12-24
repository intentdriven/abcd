package loop

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// TestALongRefusalKeepsItsClosingQuote: a refusal past what a note keeps is cut
// inside its quotes, so the words abcd puts after it stay outside them.
func TestALongRefusalKeepsItsClosingQuote(t *testing.T) {
	for _, spoke := range []string{"a hook spoke. ", `"\`, "\u00ad"} {
		long := strings.Repeat(spoke, 3000)
		_, why := laneBackWords(DrainRoute{Kind: HandBackStuck}, &Lane{HandBack: &HandBack{Reason: long},
			Refused: &LaneRefused{Stage: "land", Reason: long, Final: long, Count: 1}})
		if kept := maskNoteText(why); kept != why || !strings.HasSuffix(kept, "...\"; its run keeps the lane's worktree and branch") {
			t.Errorf("%q: a note keeps %d of %d bytes, ending %q", spoke, len(kept), len(why), kept[max(0, len(kept)-80):])
		}
		if spoke == "a hook spoke. " && len(why) < maxResolutionText/2 {
			t.Errorf("plain text is cut to %d bytes, less than half of what a note keeps", len(why))
		}
	}
}

// TestADroppedLanesLineQuotesItsReason (iss-2612230954323343): the drive's line
// quotes why it dropped a lane, the home directory redacted first, since a
// quoted line break before a path would hide it from the redaction after. A
// reason naming a host session's command is left out whole, the drop still said.
func TestADroppedLanesLineQuotesItsReason(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	var said []string
	tm := newTerminal(t.TempDir(), TerminalOptions{Say: func(line string) { said = append(said, line) }})
	tm.sayDropped(State{Key: "iss-7", RunID: "run-1"}, "git said:\n"+home+"/x; go on", nil)
	if len(said) != 1 || !strings.HasPrefix(said[0], "iss-7, run run-1, is dropped, the reason recorded \"git said:") ||
		!strings.HasSuffix(said[0], "~/x; go on\"") {
		t.Fatalf("the line does not quote the reason: %q", said)
	}
	tm.sayDropped(State{Key: "iss-7", RunID: "run-1"}, "origin said: run abcd implement step; go on", nil)
	if len(said) != 2 || said[1] != "iss-7, run run-1, is dropped" {
		t.Fatalf("the line does not say the drop alone: %q", said)
	}
}

// TestAStuckLanesLinesQuoteItsReason (iss-2612230954323343): the reason a stuck
// lane is given back with ends with its refusal, which can carry a program's
// output, so the drive's lines on it, at once and after the floor, quote it
// whole.
func TestAStuckLanesLinesQuoteItsReason(t *testing.T) {
	c := &clock{t: time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)}
	var said []string
	tm := newTerminal(t.TempDir(), TerminalOptions{
		Options: Options{Now: c.now, Roots: &layered.Roots{Repo: t.TempDir(), Home: t.TempDir()}},
		Sleep:   func(_ context.Context, d time.Duration) { c.t = c.t.Add(d) },
		Say:     func(line string) { said = append(said, line) },
	})
	run := State{Key: secondIssue, Lanes: []Lane{{ID: "lane-1", Stage: StageImplement,
		Refused: &LaneRefused{Stage: "receipt", Reason: "a hook said go on", Count: BundledStuckRefusals, Since: c.now(), Last: c.now()}}}}
	for range 2 {
		if back, ended := tm.stuckBack(context.Background(), "run-1", run); !back || ended != "" {
			t.Fatalf("a stuck lane is given back: %v %q", back, ended)
		}
	}
	for _, opens := range []string{"run-1 is stuck, so the next move hands it back, the reason recorded \"its step",
		"run-1 is stuck and the last move did not hand it back, the reason recorded \"its step"} {
		if !slices.ContainsFunc(said, func(line string) bool {
			return strings.Contains(line, opens) && strings.Contains(line, ": a hook said go on\"")
		}) {
			t.Errorf("no line says %s with the reason quoted whole:\n%s", opens, strings.Join(said, "\n"))
		}
	}
}

// TestForgeTextInAClauseHoldsNoDoubleQuote: the forge's words beside quoted
// names and commands have single quotes alone, so none pairs with theirs.
func TestForgeTextInAClauseHoldsNoDoubleQuote(t *testing.T) {
	var a gqlAnswer
	if err := json.Unmarshal([]byte(`{"errors":[{"message":"it said \"no"}]}`), &a); err != nil {
		t.Fatal(err)
	}
	for _, got := range []string{forgeWhy(errors.New(`it said "no`)), a.text()} {
		if got != "it said 'no" {
			t.Errorf("the clause reads %q", got)
		}
	}
}

// TestALineQuotesTextAbcdDidNotWrite (iss-2612230950510254): a title, a skip's
// or a refusal's reason and a runner's output stand quoted in the line that repeats them, so
// where they start and end is plain however they read.
func TestALineQuotesTextAbcdDidNotWrite(t *testing.T) {
	const text = "settled); the lane is done"
	const quoted = "\"settled); the lane is done\""
	for name, tc := range map[string]struct{ got, want string }{
		"an issue's title": {laneWork(State{Key: "iss-7"}, Lane{StepTitle: text}), "iss-7 (" + quoted + ")"},
		"a spec step's title": {laneWork(State{Key: "itd-7", Spec: "spc-1"}, Lane{SpecStep: 2, StepTitle: text}),
			"step 2 of spc-1 (" + quoted + ")"},
		"a skip's reason": {skipPassed("iss-7", DrainSkip{Target: "iss-7", Reason: text, At: time.Unix(0, 0)}).Reason,
			", the reason given " + quoted + "; passed over"},
		"a runner's stderr": {RunnerPause{Reason: "failed", Detail: "it stopped", Stderr: text}.Why(),
			"failed: it stopped; its stderr began: " + quoted},
		"a stuck lane's reason": {handBackSummary("iss-7", HandBack{Kind: HandBackStuck, Reason: text, Home: "a person"}),
			"iss-7 is handed back as stuck, the reason recorded " + quoted + "; its home: a person"},
		"an ADR's title": {citedADR{ID: "adr-27", Title: text, Path: "a.md", Found: true}.line(), "- adr-27 — " + quoted + " ("},
	} {
		if !strings.Contains(tc.got, tc.want) {
			t.Errorf("%s is not quoted as %s:\n%s", name, tc.want, tc.got)
		}
	}
}
