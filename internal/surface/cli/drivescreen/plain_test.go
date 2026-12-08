package drivescreen

import (
	"flag"
	"os"
	"strings"
	"testing"
	"time"
)

// update rewrites the golden files under testdata from what the code draws.
// A rewritten golden is read line by line before it is committed.
var update = flag.Bool("update", false, "rewrite the golden files under testdata")

// Plain lines (spc-2611251805244246 step 5; criteria 4a, 5e and 6): where no
// region is redrawn the drive writes one line per event, quiet ones included,
// each its UTC time, the whole id and a short form composed from the event's
// fields; an outcome as its two lines with the ASCII mark and its word; and a
// state line at each change of the state's word, its on part or its act.

// replayPlain is the fixture as plain lines in f.
func replayPlain(t testing.TB, f Frame) string {
	t.Helper()
	p := Plain{Frame: f, Model: &Model{}}
	var out []string
	for _, s := range loadDriveFixture(t) {
		switch {
		case s.Event != nil:
			out = append(out, p.Apply(*s.Event)...)
		case s.State != nil:
			out = append(out, p.Set(*s.State)...)
		}
	}
	return strings.Join(out, "\n") + "\n"
}

func TestPlainLinesOfTheFixtureEqualTheGolden(t *testing.T) {
	got := replayPlain(t, Frame{UTF8: true})
	const golden = "testdata/plain.txt"
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to write it)", err)
	}
	if got != string(want) {
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := 0; i < max(len(gl), len(wl)); i++ {
			g, w := "", ""
			if i < len(gl) {
				g = gl[i]
			}
			if i < len(wl) {
				w = wl[i]
			}
			if g != w {
				t.Fatalf("plain line %d is\n%q\nwant\n%q", i+1, g, w)
			}
		}
	}
}

// The plain lines are the same whatever the window, the look, the colour rung
// or the locale: a pipe, the plain look at a terminal and every other frame
// give the golden byte for byte, since the fixture's foreign text is ASCII but
// for the runes every frame masks.
func TestPlainLinesAreTheSameInEveryFrame(t *testing.T) {
	want := replayPlain(t, Frame{UTF8: true})
	for _, f := range []Frame{
		{},
		{Cols: 80, UTF8: true, Look: LookPlain},
		{Cols: 50, Look: LookPlain},
		{Cols: 120, UTF8: true, Look: LookHighContrast},
		{Cols: 80, UTF8: true, AmbiguousWide: true},
	} {
		if got := replayPlain(t, f); got != want {
			t.Errorf("%+v gives other plain lines", f)
		}
	}
}

func TestPlainLinesHoldNoControlByteAndEveryIDWhole(t *testing.T) {
	got := replayPlain(t, Frame{UTF8: true})
	for i, b := range []byte(got) {
		if b < 0x20 && b != '\n' || b == 0x7f {
			t.Fatalf("byte %d of the plain lines is %#x", i, b)
		}
	}
	for _, host := range []string{"abcd implement receipt", "abcd implement step"} {
		if strings.Contains(got, host) {
			t.Errorf("a plain line names %q, a host session's command", host)
		}
	}
	for _, id := range []string{fxA, fxB, fxC, fxD, fxE, fxF, fxG, fxH, fxI, fxJ, "run-2611280824406613"} {
		if !strings.Contains(got, " "+id+" ") && !strings.Contains(got, " "+id+":") {
			t.Errorf("no plain line carries %s whole", id)
		}
	}
	states := 0
	for _, l := range strings.Split(got, "\n") {
		if strings.Contains(l, "Z state: ") {
			states++
		}
	}
	if states != 15 {
		t.Errorf("%d state lines, want one per change (15)", states)
	}
}

// A short form is composed from the event's fields and never takes its
// Detail, which may be a host session's words, nor its Sentence, but for a
// note, which is its sentence.
func TestPlainEventTakesNoDetailAndNoSentenceButANotes(t *testing.T) {
	f := Frame{UTF8: true}
	at := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	for _, k := range plainKinds {
		e := Event{At: at, Kind: k, Issue: "iss-1", Run: "run-1", Lane: "lane-1", Stage: "implement", Round: 2,
			Cause: "a cause", Ask: "an ask", Command: "abcd iss-1", Activity: "ran a command", PR: 9,
			Detail: "run abcd implement receipt run-1", Host: true, Sentence: "SENTENCE"}
		got := f.PlainEvent(e)
		if strings.Contains(got, "receipt") {
			t.Errorf("%s: %q carries the detail", k, got)
		}
		if strings.Contains(got, "SENTENCE") != (k == KindNote) {
			t.Errorf("%s: %q", k, got)
		}
		if !strings.HasPrefix(got, "2026-11-28T09:00:00Z iss-1 ") {
			t.Errorf("%s: %q does not start with the UTC time and the whole id", k, got)
		}
	}
}

// plainKinds are the kinds the loop hands over.
var plainKinds = []Kind{KindJudged, KindOpened, KindTook, KindStageStarted, KindStageDone, KindRoundFailed,
	KindRoundNotRun, KindActivity, KindStillRunning, KindWait, KindResumed, KindLanded, KindMerged,
	KindHandedBack, KindHeldBack, KindPassedOver, KindSetAside, KindStopping, KindNote}

func TestPlainShortFormsOfEachKind(t *testing.T) {
	f := Frame{}
	at := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	until := at.Add(10 * time.Minute)
	for _, c := range []struct {
		e    Event
		want string
	}{
		{Event{Kind: KindJudged, Eligible: 4}, "judged: 4 eligible"},
		{Event{Kind: KindOpened, Lane: "lane-2", Run: "run-9"}, "run-9 lane-2 opened, run-9"},
		{Event{Kind: KindTook, Issue: "iss-1", Lane: "lane-2", Run: "run-9", Over: true, Title: "t"}, "iss-1 lane-2 taken over, run-9: t"},
		{Event{Kind: KindTook, Issue: "iss-1", Lane: "lane-2", Run: "run-9"}, "iss-1 lane-2 taken up, run-9"},
		{Event{Kind: KindStageStarted, Issue: "iss-1", Stage: "worktree"}, "iss-1 worktree started"},
		{Event{Kind: KindStageDone, Issue: "iss-1", Stage: "brief", Round: 1}, "iss-1 brief round 1 done"},
		{Event{Kind: KindRoundFailed, Issue: "iss-1", Stage: "validate", Round: 3}, "iss-1 validate round 3 failed"},
		{Event{Kind: KindActivity, Issue: "iss-1", Activity: "searched"}, "iss-1 activity: searched"},
		{Event{Kind: KindWait, Cause: "the pace window"}, "paused: the pace window"},
		{Event{Kind: KindWait, Issue: "iss-1", Stage: "land", Until: until, Cause: "c"}, "iss-1 land paused: c; resumes about 2026-11-28T09:10:00Z"},
		{Event{Kind: KindResumed}, "resumed"},
		{Event{Kind: KindMerged, Issue: "iss-1", PR: 3}, "iss-1 merged: pull request #3"},
		{Event{Kind: KindPassedOver, Issue: "iss-1", Cause: "another holds it"}, "iss-1 passed over: another holds it"},
		{Event{Kind: KindHeldBack, Issue: "iss-1"}, "iss-1 held back"},
		{Event{Kind: "a-new-kind", Cause: "c"}, "a-new-kind: c"},
	} {
		c.e.At = at
		if got := f.PlainEvent(c.e); got != "2026-11-28T09:00:00Z "+c.want {
			t.Errorf("%s: %q, want %q", c.e.Kind, got, c.want)
		}
	}
}

func TestPlainMasksEveryFieldItWrites(t *testing.T) {
	f := Frame{UTF8: true}
	at := time.Unix(0, 0)
	for _, h := range hostileTitles {
		for _, k := range plainKinds {
			e := Event{At: at, Kind: k, Issue: h, Run: h, Lane: h, Stage: h, Round: 1, Title: h, Cause: h,
				Ask: h, Activity: h, Sentence: h, Until: at, Wait: time.Minute, PR: 1, Eligible: 1}
			if r, ok := controlFree(f.PlainEvent(e)); !ok {
				t.Errorf("%s with %q: the line holds %U", k, h, r)
			}
		}
		r := &Run{Issue: h, Title: h, Ask: h, Cause: h, Outcome: OutcomeHandedBack}
		for _, o := range []Outcome{OutcomeHandedBack, OutcomeSetAside, OutcomePassedOver, OutcomeLanded} {
			r.Outcome = o
			for _, l := range f.PlainOutcome(r) {
				if c, ok := controlFree(l); !ok {
					t.Errorf("%v outcome with %q holds %U", o, h, c)
				}
			}
		}
		s := State{Word: h, On: h, Do: h}
		if c, ok := controlFree(f.PlainState(s)); !ok {
			t.Errorf("state with %q holds %U", h, c)
		}
	}
}

// An outcome's second line starts beneath the title's first letter, and an
// issue with no title is named by its whole id.
func TestPlainOutcomeLinesStartBeneathTheTitle(t *testing.T) {
	f := Frame{UTF8: true}
	r := &Run{Issue: "iss-7", Outcome: OutcomeSetAside, Cause: "why"}
	got := f.PlainOutcome(r)
	if len(got) != 2 || got[0] != ".. waiting iss-7" || got[1] != "           set aside: why" {
		t.Errorf("%q", got)
	}
	r = &Run{Issue: "iss-7", Title: "T", Outcome: OutcomePassedOver, Cause: "held"}
	if got := f.PlainOutcome(r); got[0] != "- not started T" || got[1] != "              passed over: held" {
		t.Errorf("%q", got)
	}
}
