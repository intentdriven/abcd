package loop

// preflightfix_lane_test.go is iss-2701020156377814's standstill: two lanes side
// by side, the later one first at its landing.

import (
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// laterLaneAtItsLanding walks a two-lane run until lane-2's records commit is
// made and not pushed, with lane-1's implementer still out.
func laterLaneAtItsLanding(t *testing.T) *parFixture {
	t.Helper()
	f := newParFixture(t, "1. One\n2. Two\n   - needs: none\n", Options{SubAgents: strp("3")})
	f.bothImplementersOut(t)
	f.implement(t, "lane-2", "two.txt")
	f.roundPassed(t, "lane-2")
	for range 10 {
		if l := f.lane(t, "lane-2"); l.Stage == StageLand && l.Landing != nil && l.Landing.RecordsDone {
			return f
		}
		f.step(t)
	}
	t.Fatalf("lane-2's landing never made its records commit: %+v", f.lane(t, "lane-2"))
	return nil
}

// TestAPreflightFailureIsNotedOnlyAtAnUnpushedLandingHead: a lane named for the
// note that is not at such a head is refused by name, naming the lane that is,
// and no lane of the name is refused too. Named, that lane takes the note.
func TestAPreflightFailureIsNotedOnlyAtAnUnpushedLandingHead(t *testing.T) {
	f := laterLaneAtItsLanding(t)
	log := []byte("--- FAIL: TestX\n")
	before := f.state(t)
	// kept lists the preflight outputs the run keeps, which a note writes.
	kept := func() (files []string) {
		t.Helper()
		err := filepath.WalkDir(filepath.Join(f.repo.Root(), ".abcd", ".work.local", "run"), func(path string, d fs.DirEntry, err error) error {
			if err == nil && d.Name() == PreflightLogFileName {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return files
	}

	for lane, want := range map[string][]string{
		"lane-1": {"lane-1 is at implement", "lane-2"},
		"lane-9": {`the run has no lane "lane-9"`},
	} {
		_, err := NotePreflightFailed(f.repo.Root(), f.runID, lane, log, f.opts())
		var r *Refusal
		if !errors.As(err, &r) {
			t.Fatalf("%s: %v", lane, err)
		}
		for _, w := range want {
			if !strings.Contains(r.Reason+"; "+r.Remedy, w) {
				t.Errorf("%s is refused without saying %q: %v", lane, w, err)
			}
		}
		if after := f.state(t); !reflect.DeepEqual(after, before) {
			t.Fatalf("a note refused for %s changed the run: %+v", lane, after.Lanes)
		}
		if files := kept(); len(files) != 0 {
			t.Fatalf("a note refused for %s kept the output: %v", lane, files)
		}
	}
	if rel, err := NotePreflightFailed(f.repo.Root(), f.runID, "lane-2", log, f.opts()); err != nil || !strings.Contains(rel, "/lane-2/") {
		t.Fatalf("lane-2 named: %q, %v", rel, err)
	}
}

// TestAPreflightFailureOfALaterLaneIsNotedAndBothLanesLand: lane-2 reaches its
// landing first and its preflight fails there. The failure is noted on lane-2,
// its fix round opens and lands it, and lane-1, whose landing waits for
// lane-2's, then lands too.
func TestAPreflightFailureOfALaterLaneIsNotedAndBothLanesLand(t *testing.T) {
	f := laterLaneAtItsLanding(t)
	head := f.lane(t, "lane-2").HeadSHA

	rel, err := NotePreflightFailed(f.repo.Root(), f.runID, "", []byte("--- FAIL: TestX\n"), f.opts())
	if err != nil {
		t.Fatalf("the later lane's failed preflight is noted: %v", err)
	}
	if !strings.Contains(rel, "/lane-2/") {
		t.Fatalf("it is noted on the lane whose landing it is: %s", rel)
	}
	f.stepUntil(t, "lane-2's fix implementer is out", func(st State) bool { return len(st.Lanes[1].Awaits) == 1 })
	if l := f.lane(t, "lane-2"); l.pendingSync() == nil || l.pendingSync().PreflightLog != rel || l.pendingSync().Merged != head {
		t.Fatalf("a fix round opens on lane-2 over its landing head: %+v", l)
	}
	f.implement(t, "lane-2", "fix.txt")
	f.stepUntil(t, "lane-2's fix round is judged", func(st State) bool { return len(st.Lanes[1].Awaits) > 0 })
	f.roundPassed(t, "lane-2")
	f.landed(t, "lane-2")

	f.implement(t, "lane-1", "one.txt")
	f.roundPassed(t, "lane-1")
	// lane-2's merge owes lane-1 a sync, judged by a round of its own.
	f.stepUntil(t, "lane-1 has its records commit", func(st State) bool {
		l := st.Lanes[0]
		if l.Stage == StageValidate && len(l.Awaits) > 0 {
			f.passAll(t, "lane-1")
			return false
		}
		return l.Stage == StageLand && l.Landing != nil && l.Landing.RecordsDone
	})
	f.landed(t, "lane-1")
}
