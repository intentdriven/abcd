package cli

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// The review set a drive's question showed, carried across the drive's re-execution
// after an update (iss-2612092119094959, dcn-2612100207502352): the class map and the
// review set are taken at each run's start and stop nothing, so a run on another set
// says so, and a move onto a newer release must not take an edit made before it in as
// the set the question showed.

// carriedIn is the value args give the carried review set, "" for none, failing when
// they give it more than once.
func carriedIn(t *testing.T, args []string) string {
	t.Helper()
	got := ""
	for i, a := range args {
		v, ok := strings.CutPrefix(a, driveReviewSetFlag+"=")
		if a == driveReviewSetFlag && i+1 < len(args) {
			v, ok = args[i+1], true
		}
		if ok {
			if got != "" {
				t.Fatalf("args %q give the review set twice", args)
			}
			got = v
		}
	}
	return got
}

// TestAReexecutionCarriesTheReviewSetTheQuestionShowed: a typed drive holds the set its
// question showed; an edit of the class map stops nothing, and the move onto a newer
// release passes the set the question showed, not the edited one, in place of any the
// process was given; the start it becomes holds that set before any run reads another.
func TestAReexecutionCarriesTheReviewSetTheQuestionShowed(t *testing.T) {
	w := newUpdateWorld(t)
	w.recordTerminal(t)
	// The typed start's live proof wants the guard to refuse its probe.
	standInHarness(t, true, wallInit+wallRefused+wallResult)
	driveArgs = func() []string {
		return []string{"abcd", "drain", "--drive", "--yes", driveReviewSetFlag + "={}"}
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	showed := loop.CarriedReviewSet(w.terminal.Options)
	if showed == "" {
		t.Fatal("the drive holds no review set from its question")
	}
	w.machineConfig(t, `{"models":{"classes":{"research":"anthropic/claude-haiku-5"},"effort":{"research":"low"}},"runner":{"claude":{}}}`)
	if !w.terminal.AtBoundary(context.Background()) {
		t.Fatal("the check took time")
	}
	if len(w.reexecs) != 1 {
		t.Fatalf("re-executed %d times:\n%s%s", len(w.reexecs), out.String(), errb.String())
	}
	if got := carriedIn(t, w.reexecs[0].args); got != showed {
		t.Fatalf("the move carries %q, want the set the question showed %q", got, showed)
	}

	resumed := newUpdateWorld(t)
	resumed.useRelease(updTo)
	resumed.recordTerminal(t)
	standInHarness(t, true, wallInit+wallResult)
	resumed.liveDrain(t, 0)
	resumed.machineConfig(t, `{"models":{"classes":{"research":"anthropic/claude-haiku-5"}},"runner":{"claude":{}}}`)
	out.Reset()
	errb.Reset()
	if code := Run(resumeArgs("--max", "9", driveReviewSetFlag, showed), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if got := loop.CarriedReviewSet(resumed.terminal.Options); got != showed {
		t.Fatalf("the resumed drive holds %q, want the carried set %q", got, showed)
	}
	if text := out.String() + errb.String(); strings.Contains(text, "review set") {
		t.Fatalf("a carried set is said as missing:\n%s", text)
	}
}

// TestAResumedDriveCarriedNoReviewSetSaysSo: a release that carried no set moved the
// drive, so the runs from here are compared with the first set read after the move,
// and the drive says that once.
func TestAResumedDriveCarriedNoReviewSetSaysSo(t *testing.T) {
	w := newUpdateWorld(t)
	w.useRelease(updTo)
	w.recordTerminal(t)
	standInHarness(t, true, wallInit+wallResult)
	w.liveDrain(t, 0)
	var out, errb strings.Builder
	if code := Run(resumeArgs("--max", "9"), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	text := out.String() + errb.String()
	if got := strings.Count(text, "the review set the drive's question showed did not come across"); got != 1 {
		t.Fatalf("%d lines say no review set came across:\n%s", got, text)
	}
}

// TestACarriedReviewSetIsADrivesOwn: a start a person typed that names a review set,
// and a bare drain that does, are refused before anything starts; so is a resuming
// start whose value is not one a drive writes, naming the flag and repeating no value.
func TestACarriedReviewSetIsADrivesOwn(t *testing.T) {
	for name, args := range map[string][]string{
		"on a typed drive": {"drain", "--drive", "--yes", driveReviewSetFlag, "{}"},
		"on a bare drain":  {"drain", driveReviewSetFlag, "{}"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newUpdateWorld(t)
			w.passWalls(t)
			var out, errb strings.Builder
			code := Run(args, &out, &errb)
			if code != 2 || w.terminalCalls != 0 {
				t.Fatalf("exit %d, %d loop runs; want a refusal with nothing started:\n%s%s", code, w.terminalCalls, out.String(), errb.String())
			}
			if text := errb.String(); !strings.Contains(text, driveReviewSetFlag) || !strings.Contains(text, "a drive's own") {
				t.Fatalf("the refusal does not name the flag as a drive's own:\n%s", text)
			}
		})
	}
	for _, value := range []string{"", "{}", `{"roles":"secret-value"}`, "secret-value"} {
		t.Run("resuming "+value, func(t *testing.T) {
			w := newUpdateWorld(t)
			w.useRelease(updTo)
			w.recordTerminal(t)
			standInHarness(t, true, wallInit+wallResult)
			w.liveDrain(t, 0)
			var out, errb strings.Builder
			code := Run(resumeArgs("--max", "9", driveReviewSetFlag, value), &out, &errb)
			if code != 2 || w.terminalCalls != 0 {
				t.Fatalf("exit %d, %d loop runs; want a refusal with nothing started:\n%s%s", code, w.terminalCalls, out.String(), errb.String())
			}
			if text := errb.String(); !strings.Contains(text, driveReviewSetFlag) || strings.Contains(text, "secret-value") {
				t.Fatalf("the refusal does not name the flag, or repeats the value:\n%s", text)
			}
		})
	}
}

// TestAStepWithNoHeldSetCarriesNone: an update step that holds no review set writes no
// flag, and drops one the process was given rather than pass on a stale one.
func TestAStepWithNoHeldSetCarriesNone(t *testing.T) {
	w := newUpdateWorld(t)
	driveArgs = func() []string { return []string{"abcd", "drain", "--drive", "--yes", driveReviewSetFlag, "{}"} }
	w.step(t).atBoundary(context.Background())
	if len(w.reexecs) != 1 || slices.ContainsFunc(w.reexecs[0].args, func(a string) bool { return strings.HasPrefix(a, driveReviewSetFlag) }) {
		t.Fatalf("got %v, want one re-execution with no %s", w.reexecs, driveReviewSetFlag)
	}
}
