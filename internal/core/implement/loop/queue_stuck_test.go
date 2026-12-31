package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The watch over a merge-queue entry read as UNMERGEABLE
// (iss-2612250957397912). It acts only on an entry queued by the loop's account
// at the pushed head. A first sighting marks the lane; if the entry is still
// UNMERGEABLE once 30 minutes of grace have passed, it is dequeued and queued
// anew; once 3 tries are counted at a head the step refuses for a person.

var stuckSeen = time.Date(2026, 10, 15, 8, 0, 0, 0, time.UTC)

const pastGrace = 31 * time.Minute

// queueEntry makes the forge answer that pull request #7 at head is in the
// merge queue, its entry id in state, queued by enqueuer. The loop's own
// account is author-a.
func (f *landFixture) queueEntry(t *testing.T, head, id, state, enqueuer string) {
	t.Helper()
	f.writeGH(t, "queue.json", map[string]any{"data": map[string]any{"viewer": map[string]any{"login": "author-a"},
		"repository": map[string]any{"pullRequest": map[string]any{"id": "PR_kwDOstub7", "state": "OPEN", "headRefOid": head, "isInMergeQueue": true,
			"mergeQueueEntry":  map[string]any{"id": id, "state": state, "position": 2, "enqueuer": map[string]any{"login": enqueuer}},
			"autoMergeRequest": nil, "mergeStateStatus": "CLEAN", "timelineItems": map[string]any{"nodes": []any{}}}}}})
}

// stuckMark is the mark the state file keeps on the run's lane's landing, nil
// for none.
func (f *landFixture) stuckMark(t *testing.T) map[string]any {
	t.Helper()
	var st struct {
		Lanes []struct {
			Landing struct {
				QueueStuck map[string]any `json:"queue_stuck"`
			} `json:"landing"`
		} `json:"lanes"`
	}
	if err := json.Unmarshal(stateBytes(t, f.repo.Root(), f.runID), &st); err != nil {
		t.Fatal(err)
	}
	return st.Lanes[0].Landing.QueueStuck
}

// stuckFixture is an armed lane whose entry, queued by the loop's account,
// the forge reports UNMERGEABLE.
func stuckFixture(t *testing.T) (*landFixture, Lane) {
	t.Helper()
	f := newLandFixture(t, queueRuleset("MERGE"))
	l := f.landedToArmedOnce(t)
	f.queueEntry(t, l.Landing.Pushed, "MQE_1", "UNMERGEABLE", "author-a")
	return f, l
}

// noted steps the run at at, a step that records a line and stays at land, and
// is that line.
func (f *landFixture) noted(t *testing.T, at time.Time) string {
	t.Helper()
	res, err := f.stepAt(at)
	if err != nil {
		t.Fatalf("the step at %s records its line, not refused: %v", at.Format("15:04"), err)
	}
	if res.Stage != StageLand {
		t.Fatalf("the lane stays at land: %+v", res)
	}
	return f.lastNote(t)
}

// refusedAt steps the run at at, a step that is refused.
func (f *landFixture) refusedAt(t *testing.T, at time.Time) *Refusal {
	t.Helper()
	_, err := f.stepAt(at)
	return mustRefusal(t, err)
}

func dequeues(log string) int { return strings.Count(log, "dequeuePullRequest") }

func TestAnUnmergeableEntryPastTheGraceIsTakenOutAndQueuedAgain(t *testing.T) {
	f, l := stuckFixture(t)
	pushed := l.Landing.Pushed

	note := f.noted(t, stuckSeen)
	if !strings.Contains(note, "is UNMERGEABLE") || !strings.Contains(note, "after 08:30 UTC") {
		t.Fatalf("the first sight says what is done and when: %q", note)
	}
	if m := f.stuckMark(t); m["since"] != "2026-10-15T08:00:00Z" || m["head"] != pushed {
		t.Fatalf("the lane keeps when the entry was first seen stuck, at which head: %v", m)
	}
	r := f.refusedAt(t, stuckSeen.Add(10*time.Minute))
	if !r.Contention || !strings.Contains(r.Reason, "after 08:30 UTC") || dequeues(f.ghLog(t)) != 0 {
		t.Fatalf("inside the grace it is waited on: %+v", r)
	}

	before := f.ghLog(t)
	note = f.noted(t, stuckSeen.Add(pastGrace))
	log := strings.TrimPrefix(f.ghLog(t), before)
	off, on := strings.Index(log, "dequeuePullRequest"), strings.Index(log, "enqueuePullRequest")
	if off < 0 || on < off || !strings.Contains(log, "h="+pushed) {
		t.Fatalf("past the grace it is taken out, then queued again pinned to %s:\n%s", pushed, log)
	}
	if strings.Contains(log, "pr merge") {
		t.Fatalf("an entry with no auto-merge on it is neither disarmed nor armed:\n%s", log)
	}
	if !strings.Contains(note, "queued it again") || !strings.Contains(note, "1 of 3") {
		t.Fatalf("the record says what was done: %q", note)
	}
	if m := f.stuckMark(t); m["since"] != nil || m["tries"] != float64(1) {
		t.Fatalf("the try is counted and the mark cleared: %v", m)
	}
}

// Once the tries at a head are spent, the lane goes to a person with the act to
// take, and pushing a new head resets the count.
func TestAStuckEntryIsRequeuedThreeTimesAtOneHeadThenRefused(t *testing.T) {
	f, l := stuckFixture(t)
	at := stuckSeen
	for range 3 {
		f.noted(t, at)
		at = at.Add(pastGrace)
		f.noted(t, at)
		at = at.Add(time.Minute)
	}
	if note := f.noted(t, at); !strings.Contains(note, "stops for a person") {
		t.Fatalf("at the bound the first sight says the loop stops for a person: %q", note)
	}
	for range 2 {
		at = at.Add(pastGrace)
		r := f.refusedAt(t, at)
		// It is still in the queue, so it is not reported as out of it.
		if r.Contention || r.outOfQueue || !strings.Contains(r.Reason, "still UNMERGEABLE") || !strings.Contains(r.Reason, "3 tries") ||
			!strings.Contains(r.Remedy, "take it out of the merge queue") {
			t.Fatalf("past the bound it is refused for a person, saying what to do: %+v", r)
		}
	}
	if n := dequeues(f.ghLog(t)); n != 3 {
		t.Fatalf("it is taken out 3 times at one head, not %d", n)
	}

	next := movedOnOrigin(t, f, l)
	f.setLanding(t, func(ld *Landing) { ld.Pushed = next })
	f.queueEntry(t, next, "MQE_9", "UNMERGEABLE", "author-a")
	f.noted(t, at)
	before := f.ghLog(t)
	note := f.noted(t, at.Add(pastGrace))
	if !strings.Contains(f.ghLog(t)[len(before):], "h="+next) || !strings.Contains(note, "1 of 3") {
		t.Fatalf("a new head starts the count again: %q", note)
	}
}

func TestTheStuckMarkGoesWhenTheEntryChanges(t *testing.T) {
	f, l := stuckFixture(t)
	f.noted(t, stuckSeen)
	f.queueEntry(t, l.Landing.Pushed, "MQE_1", "AWAITING_CHECKS", "author-a")
	if note := f.noted(t, stuckSeen.Add(5*time.Minute)); !strings.Contains(note, "no longer UNMERGEABLE") {
		t.Fatalf("a changed state clears the mark: %q", note)
	}
	if m := f.stuckMark(t); m["since"] != nil {
		t.Fatalf("the mark is cleared: %v", m)
	}
	f.queueEntry(t, l.Landing.Pushed, "MQE_1", "UNMERGEABLE", "author-a")
	f.noted(t, stuckSeen.Add(40*time.Minute))

	// Another entry, seen by no step in between, has a grace of its own.
	f.queueEntry(t, l.Landing.Pushed, "MQE_2", "UNMERGEABLE", "author-a")
	note := f.noted(t, stuckSeen.Add(40*time.Minute+pastGrace))
	if !strings.Contains(note, "is UNMERGEABLE") || dequeues(f.ghLog(t)) != 0 {
		t.Fatalf("a new entry is first seen, not taken out: %q\n%s", note, f.ghLog(t))
	}
}

func TestAStuckEntryIsLeftAsItIs(t *testing.T) {
	t.Run("another account queued it", func(t *testing.T) {
		f, l := stuckFixture(t)
		f.queueEntry(t, l.Landing.Pushed, "MQE_1", "UNMERGEABLE", "someone-else")
		for _, at := range []time.Time{stuckSeen, stuckSeen.Add(2 * time.Hour)} {
			r := f.refusedAt(t, at)
			if !r.Contention || !strings.Contains(r.Reason, "in main's merge queue (unmergeable, position 2)") {
				t.Fatalf("it is waited on: %+v", r)
			}
		}
		if m := f.stuckMark(t); m != nil || dequeues(f.ghLog(t)) != 0 {
			t.Fatalf("nothing is marked or taken out: %v\n%s", m, f.ghLog(t))
		}
	})
	t.Run("a release holds every merge", func(t *testing.T) {
		f, _ := stuckFixture(t)
		now := time.Now().UTC().Truncate(time.Second)
		f.noted(t, now.Add(-pastGrace))
		reserveRelease(t, otherCopy(t, f.bare, quinnEmail), "rel-v0.16.0", now.Add(-time.Minute))
		r := f.refusedAt(t, now)
		if !r.Contention || !r.releaseHeld || dequeues(f.ghLog(t)) != 0 {
			t.Fatalf("under a release's hold the lane waits and takes nothing out: %+v", r)
		}
	})
	t.Run("the merge gate refuses the head", func(t *testing.T) {
		f, _ := stuckFixture(t)
		f.noted(t, stuckSeen)
		if err := os.Remove(filepath.Join(f.gh, "approved")); err != nil {
			t.Fatal(err)
		}
		r := f.refusedAt(t, stuckSeen.Add(pastGrace))
		if !r.Contention || !strings.Contains(r.Reason, "would not arm") || dequeues(f.ghLog(t)) != 0 {
			t.Fatalf("a head the gate would not arm is not queued again: %+v", r)
		}
	})
}

// A forge that refuses a half of the act: the entry it would not give up is
// counted and tried again a grace later, and a pull request it would not queue
// again is armed, or refused for a person where the arming is refused too.
func TestAStuckEntryTheForgeRefusesToRequeue(t *testing.T) {
	refusing := func(t *testing.T, names ...string) (*landFixture, string, string) {
		t.Helper()
		f, l := stuckFixture(t)
		f.noted(t, stuckSeen)
		for _, name := range names {
			if err := os.WriteFile(filepath.Join(f.gh, name), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return f, l.Landing.Pushed, f.ghLog(t)
	}
	t.Run("the dequeue", func(t *testing.T) {
		f, _, before := refusing(t, "refuse-dequeue")
		note := f.noted(t, stuckSeen.Add(pastGrace))
		if !strings.Contains(note, "refused to take it out") || strings.Contains(f.ghLog(t)[len(before):], "enqueuePullRequest") {
			t.Fatalf("a refused dequeue queues nothing: %q", note)
		}
		// The same line stands for an answer that never arrived whole.
		if !strings.Contains(note, "or its answer was lost") || !strings.Contains(note, "gh pr merge 7 --auto --merge --match-head-commit=") {
			t.Fatalf("the dequeue might have happened, so the line has to give the way to check and to arm: %q", note)
		}
		if m := f.stuckMark(t); m["tries"] != float64(1) || m["since"] != "2026-10-15T08:31:00Z" {
			t.Fatalf("it is counted, and waits a grace before the next: %v", m)
		}
	})
	t.Run("the enqueue", func(t *testing.T) {
		f, pushed, before := refusing(t, "refuse-enqueue")
		note := f.noted(t, stuckSeen.Add(pastGrace))
		log := f.ghLog(t)[len(before):]
		if !strings.Contains(log, "pr merge 7 --auto --merge --match-head-commit="+pushed) || !strings.Contains(note, "armed") {
			t.Fatalf("a refused enqueue leaves the pull request armed, not disarmed outside the queue: %q\n%s", note, log)
		}
	})
	t.Run("the enqueue and the arming", func(t *testing.T) {
		f, pushed, _ := refusing(t, "refuse-enqueue", "refuse-rearm")
		r := f.refusedAt(t, stuckSeen.Add(pastGrace))
		// The forge answered both, so it is certainly out and unarmed.
		if r.Contention || !r.outOfQueue || r.sayWaiting || !strings.Contains(r.Reason, "is now OUT OF THE QUEUE and not armed") ||
			!strings.Contains(r.Remedy, "gh pr merge 7 --auto --merge --match-head-commit="+pushed) {
			t.Fatalf("it is refused, naming the arming: %+v", r)
		}
	})
}

// wrapGH puts a forge client before the stub that runs script first, $d being
// the stub's own directory.
func (f *landFixture) wrapGH(t *testing.T, script string) {
	t.Helper()
	stub := filepath.Join(f.gh, "gh")
	if err := os.Rename(stub, filepath.Join(f.gh, "gh.stub")); err != nil {
		t.Fatal(err)
	}
	wrap := "#!/bin/sh\n" + `d="$(cd "$(dirname "$0")" && pwd)"` + "\n" + script + "\n" + `exec "$d/gh.stub" "$@"` + "\n"
	if err := os.WriteFile(stub, []byte(wrap), 0o755); err != nil {
		t.Fatal(err)
	}
}

// loses makes every forge call whose arguments match the shell pattern fail
// as a lost network does.
func (f *landFixture) loses(t *testing.T, pattern string) {
	t.Helper()
	f.wrapGH(t, `case "$*" in `+pattern+`) printf '%s\n' "$*" >> "$d/gh.log"; echo "dial tcp 140.82.112.6:443: connect: network is unreachable" >&2; exit 1 ;; esac`)
}

// thenQueue makes the forge answer the next read of the queue as it does now,
// and every read after it as after sets it.
func (f *landFixture) thenQueue(t *testing.T, after func()) {
	t.Helper()
	path := filepath.Join(f.gh, "queue.json")
	now, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	after()
	then, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f.ghFile(t, "then.json", string(then))
	f.ghFile(t, "queue.json", string(now))
	f.wrapGH(t, `case "$*" in *QUEUE_EVENT*) if [ -f "$d/then.json" ]; then "$d/gh.stub" "$@"; s=$?; mv "$d/then.json" "$d/queue.json"; exit $s; fi ;; esac`)
}

// After the fence and the merge gate have passed, the queue gets a second read.
// Unless it still shows the very entry that was judged stuck, the step leaves the
// queue alone and counts no try.
func TestAStuckEntryIsReadAgainBeforeItIsTakenOut(t *testing.T) {
	for name, after := range map[string]func(t *testing.T, f *landFixture, pushed string){
		"recovered": func(t *testing.T, f *landFixture, pushed string) {
			f.queueEntry(t, pushed, "MQE_1", "AWAITING_CHECKS", "author-a")
		},
		"replaced": func(t *testing.T, f *landFixture, pushed string) {
			f.queueEntry(t, pushed, "MQE_2", "UNMERGEABLE", "author-a")
		},
		"queued by another": func(t *testing.T, f *landFixture, pushed string) {
			f.queueEntry(t, pushed, "MQE_1", "UNMERGEABLE", "someone-else")
		},
		"at another head": func(t *testing.T, f *landFixture, _ string) {
			f.queueEntry(t, strings.Repeat("cd", 20), "MQE_1", "UNMERGEABLE", "author-a")
		},
		"gone": func(t *testing.T, f *landFixture, pushed string) {
			f.queueAnswer(t, stubQueue{head: pushed, status: "BLOCKED"})
		},
		"unreadable": func(t *testing.T, f *landFixture, _ string) {
			f.ghFile(t, "queue.json", `{"errors":[{"message":"the forge is busy"}]}`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, l := stuckFixture(t)
			f.noted(t, stuckSeen)
			f.thenQueue(t, func() { after(t, f, l.Landing.Pushed) })
			r := f.refusedAt(t, stuckSeen.Add(pastGrace))
			if n := dequeues(f.ghLog(t)); n != 0 {
				t.Fatalf("an entry %s between the two reads is taken out %d time(s)", name, n)
			}
			ending := "that entry changed while the loop asked"
			if name == "unreadable" {
				ending = "its place could not be read again (the forge answered with errors: the forge is busy)"
			}
			// The place read first may no longer hold, so the sentence is checked
			// whole: what was found then, and what stopped the requeue since.
			want := "; the step's first read found its entry in main's merge queue, and " + ending +
				", so nothing is taken out and no try is counted"
			if !r.Contention || !strings.Contains(r.Reason, want) {
				t.Fatalf("it is the ordinary wait, saying %q: %+v", want, r)
			}
			if strings.Contains(r.Reason, "it is in main's merge queue") {
				t.Fatalf("it says where the entry was, not where it is: %q", r.Reason)
			}
			if m := f.stuckMark(t); m["tries"] != nil {
				t.Fatalf("no try is counted: %v", m)
			}
		})
	}
}

// A network lost at any of the requeue's calls leaves it unknown whether the
// forge took that call, so none says as certain where the pull request is, and
// none is reported as out of the queue.
func TestAStuckEntrysRequeueThatLosesTheNetwork(t *testing.T) {
	for name, c := range map[string]struct{ lost, refused, reason string }{
		"at the dequeue": {lost: "*dequeuePullRequest*", reason: "might now be OUT OF THE QUEUE"},
		"at the queuing": {lost: "*enqueuePullRequest*", reason: "might now be unarmed or OUT OF THE QUEUE"},
		"at the arming":  {lost: `"pr merge "*"--auto "*`, refused: "refuse-enqueue", reason: "might now be unarmed or OUT OF THE QUEUE"},
	} {
		t.Run(name, func(t *testing.T) {
			f, l := stuckFixture(t)
			f.noted(t, stuckSeen)
			if c.refused != "" {
				f.ghFile(t, c.refused, "")
			}
			f.loses(t, c.lost)
			r := f.refusedAt(t, stuckSeen.Add(pastGrace))
			if !strings.Contains(r.Reason, c.reason) || !strings.Contains(r.Reason, "lost the network") || r.outOfQueue || !r.sayWaiting {
				t.Fatalf("it says where the pull request may be (%q), and reads as waiting: out %v, say %v, %+v", c.reason, r.outOfQueue, r.sayWaiting, r)
			}
			arm := "`gh pr merge 7 --auto --merge --match-head-commit=" + l.Landing.Pushed + "`"
			if !strings.Contains(r.Remedy, arm) || strings.Contains(r.Remedy, "the lane retries") {
				t.Fatalf("the remedy says how to arm it, and promises no retry: %q", r.Remedy)
			}
			if !strings.Contains(r.Remedy, "on its page") {
				t.Fatalf("the remedy says how to see where it is: %q", r.Remedy)
			}
		})
	}
}

// On a drain, a stuck entry refused at the bound is parked as a lane awaiting
// its merge: it stays renewed and carries the refusal's words as its note. Because
// the entry remains queued, no drive event marks the landing dropped.
func TestAStuckEntryRefusedAtTheBoundStaysAWaitingLaneOnADrain(t *testing.T) {
	base := time.Now().UTC().Truncate(time.Second)
	f, pushed := parkedRearmDrive(t, base.Add(-time.Hour))
	f.queueEntry(t, pushed, "MQE_1", "UNMERGEABLE", "author-a")
	since := base.Add(-pastGrace)
	f.setLanding(t, func(ld *Landing) {
		ld.QueueStuck = &QueueStuck{Head: pushed, Entry: "MQE_1", Since: &since, Tries: maxRequeues}
	})
	var events []DriveEvent
	tm := newTerminal(f.repo.Root(), TerminalOptions{Stages: DefaultStages(), Event: func(e DriveEvent) { events = append(events, e) }})

	res := f.drainAt(t, base)
	p := parkedOf(t, res, f.runID)
	if p.State != ParkedWaiting || !p.held() {
		t.Fatalf("the lane is parked waiting and renewed, not dropped: %+v", p)
	}
	for _, want := range []string{"still UNMERGEABLE", "take it out of the merge queue"} {
		if !strings.Contains(p.Note, want) || !strings.Contains(res.Next, want) {
			t.Fatalf("the parked lane and the move's next say %q: %q\n%s", want, p.Note, res.Next)
		}
	}
	tm.sayMove(res)
	tm.sayMove(res)
	var said []DriveEvent
	for _, e := range events {
		if e.Kind == EventNote && strings.Contains(e.Sentence, "UNMERGEABLE") {
			said = append(said, e)
		}
	}
	if len(said) != 1 || said[0].Landing != "" || said[0].Cause != "" || !strings.Contains(said[0].Sentence, "take it out of the merge queue") {
		t.Fatalf("the drive says the refusal's words once, moving the landing nowhere: %+v", said)
	}
	if n := dequeues(f.ghLog(t)); n != 0 {
		t.Fatalf("nothing more is taken out: %d", n)
	}
}

// The mark is state version 36's: a version-35 file reads with nothing marked,
// and one carrying a mark is refused naming it.
func TestAStuckMarkIsTheVersionAfter35(t *testing.T) {
	f, l := stuckFixture(t)
	root, id := f.repo.Root(), f.runID
	at35 := func(mark map[string]any) {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(stateBytes(t, root, id), &m); err != nil {
			t.Fatal(err)
		}
		m["schema_version"] = 35
		if mark != nil {
			m["lanes"].([]any)[0].(map[string]any)["landing"].(map[string]any)["queue_stuck"] = mark
		}
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(runStatePath(root, id), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	at35(nil)
	st, err := ReadState(root, id)
	if err != nil {
		t.Fatalf("a version-35 file reads: %v", err)
	}
	if st.SchemaVersion != SchemaVersion || f.stuckMark(t) != nil {
		t.Fatalf("it reads as the current version with nothing marked: %d %v", st.SchemaVersion, f.stuckMark(t))
	}
	at35(map[string]any{"head": l.Landing.Pushed, "tries": 1})
	_, err = ReadState(root, id)
	if r, ok := AsRefusal(err); !ok || !strings.Contains(r.Reason, "`queue_stuck`") || !strings.Contains(r.Reason, "which version 35 never wrote") {
		t.Fatalf("the read refuses naming queue_stuck: %v", err)
	}
}
