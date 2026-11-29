package matrix

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// syntheticToken is a GitHub-token-shaped value built at runtime, so no
// literal reaches the tree.
func syntheticToken(seed uint64) string { return "ghp_" + testsecret.Synthetic(seed, 36) }

// handOffIn records copy key's hand-off in rec's run as state, the way the
// Launcher does, with no trial behind it.
func handOffIn(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord, key TrialKey, kind TaskKind, state HandOffState, reason string) {
	t.Helper()
	h := HandOff{SchemaVersion: HandOffSchema, Run: rec.RunID, Key: key, Kind: kind, Source: pinOf(t, rec, key.Cell).Source,
		State: state, Brief: "make the copy", Reason: reason}
	if state != HandOffRefused {
		h.Clone = "/store/" + rec.RunID + "/copy_" + strings.Repeat("a", 32)
	}
	data, err := encodeCheck(h)
	if err != nil {
		t.Fatal(err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	if err := proc.WriteState(handOffRel(rec.RunID, key), data); err != nil {
		t.Fatal(err)
	}
}

// unreturnedOf is the report's account of task's copies on cell in state.
func unreturnedOf(rep Report, task, cell string, state UnreturnedState) *UnreturnedCopies {
	for i, u := range rep.Unreturned {
		if u.Task == task && u.Cell == cell && u.State == state {
			return &rep.Unreturned[i]
		}
	}
	return nil
}

// Every copy the run handed off is accounted for: a host copy never handed
// back, a runner cell's copy waiting for its runner, a refused cell's copy and
// a pilot copy the run's start never reached are each shown, in no rate, and
// each named in the limitations.
func TestTheReportCountsEveryCopyHandedOffThatHasNoTrial(t *testing.T) {
	r, _, m, rec := reportLab(t)
	for rep := 1; rep <= 3; rep++ {
		handOffIn(t, r, m, rec, TrialKey{"feature-a", "host-big", rep}, KindCode, HandOffWaiting, "")
	}
	handOffIn(t, r, m, rec, TrialKey{"feature-a", "host-big", 4}, KindCode, HandOffWaiting, "")
	handOffIn(t, r, m, rec, TrialKey{"feature-a", "or-cheap", 6}, KindCode, HandOffAwaitingRunner, "nothing launches the runner yet")
	handOffIn(t, r, m, rec, TrialKey{"doc-page", "or-cheap", 1}, KindWriting, HandOffRefused, "the clone carries a credential")

	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("BuildReport: %v", err)
	}
	big := codeCell(t, rep, "host-big")
	if big.PassAt1.Passed != 3 || big.PassAt1.Attempts != 3 || big.NotHandedBack != 1 {
		t.Fatalf("host-big = pass@1 %d of %d, %d not handed back; want 3 of 3 with the fourth copy shown apart",
			big.PassAt1.Passed, big.PassAt1.Attempts, big.NotHandedBack)
	}
	cheap := codeCell(t, rep, "or-cheap")
	if cheap.PassAt1.Attempts != 3 || cheap.AwaitingRunner != 1 {
		t.Fatalf("or-cheap = %d attempts, %d awaiting its runner; want 3 and 1", cheap.PassAt1.Attempts, cheap.AwaitingRunner)
	}
	for _, want := range []struct {
		task, cell string
		state      UnreturnedState
		repeats    []int
	}{
		{"feature-a", "host-big", UnreturnedNotHandedBack, []int{4}},
		{"feature-a", "or-cheap", UnreturnedAwaitingRunner, []int{6}},
		{"doc-page", "or-cheap", UnreturnedRefused, []int{1}},
		{"doc-page", "or-cheap", UnreturnedNeverHandedOff, []int{2, 3}},
		{"fidelity", "host-big", UnreturnedNeverHandedOff, []int{1, 2, 3}},
	} {
		u := unreturnedOf(rep, want.task, want.cell, want.state)
		if u == nil || len(u.Repeats) != len(want.repeats) {
			t.Errorf("the report accounts %s on %s as %s: %+v; want repeats %v", want.task, want.cell, want.state, u, want.repeats)
			continue
		}
		for i := range want.repeats {
			if u.Repeats[i] != want.repeats[i] {
				t.Errorf("%s on %s %s = repeats %v; want %v", want.task, want.cell, want.state, u.Repeats, want.repeats)
			}
		}
	}
	if u := unreturnedOf(rep, "feature-a", "host-big", UnreturnedNeverHandedOff); u != nil {
		t.Errorf("host-big's returned copies are accounted as unreturned: %+v", u)
	}
	all := strings.Join(rep.Limitations, "\n")
	for _, want := range []string{
		"1 copies of feature-a on host-big (repeat 4) were handed to the host and never handed back",
		"wait for the cell's runner",
		"were refused before they started (the clone carries a credential)",
		"never handed off",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the limitations say nothing of %q:\n%s", want, all)
		}
	}
}

// A review or a judging is drawn once, so it waits while a copy of its task is
// handed to the host and not back: a copy handed back later could never join
// it. A runner cell's copy, which nothing makes yet, does not hold it.
func TestADrawWaitsForEveryCopyHandedToTheHost(t *testing.T) {
	r, home, m, rec := reportLab(t)
	handOffIn(t, r, m, rec, TrialKey{"feature-a", "host-big", 4}, KindCode, HandOffWaiting, "")
	handOffIn(t, r, m, rec, TrialKey{"doc-page", "host-big", 2}, KindWriting, HandOffWaiting, "")
	_, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a")
	if err == nil || !strings.Contains(err.Error(), "feature-a/host-big/4") || !strings.Contains(err.Error(), "not handed back") {
		t.Fatalf("ReviewRequests with a copy out = %v; want a refusal naming it", err)
	}
	_, _, err = DrawWriting(r.Root(), home, m.ID, rec.RunID, "doc-page", "good", "bad", 1)
	if err == nil || !strings.Contains(err.Error(), "doc-page/host-big/2") || !strings.Contains(err.Error(), "not handed back") {
		t.Fatalf("DrawWriting with a copy out = %v; want a refusal naming it", err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	for _, rel := range []string{reviewAskRel(rec.RunID, "feature-a", "asked.json"), judgingRel(rec.RunID, "doc-page", "packet.json")} {
		if _, err := proc.ReadState(rel); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a refused draw wrote %s: %v", rel, err)
		}
	}
}

// writeJudging screens the packet and the key before it writes them, as a
// trial is screened: a calibration example carrying a credential refuses the
// draw, and nothing is written.
func TestTheJudgingPacketPassesTheSecretScreen(t *testing.T) {
	r, _, m, rec := reportLab(t)
	in := writingInputs(2, 3, 1)
	in.Run = rec.RunID
	for i := range in.Copies {
		in.Copies[i].Key.Cell = []string{"host-big", "or-cheap"}[i/3]
	}
	in.Good = "A good page, keyed " + syntheticToken(21) + ".\n"
	p, k := draw(t, in, seedA)
	if err := writeJudging(r.Root(), m.ID, p, k); err == nil || !strings.Contains(err.Error(), "packet.json") {
		t.Fatalf("writeJudging with a credential in the packet = %v; want the screen's refusal", err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	if _, err := proc.ReadState(judgingRel(rec.RunID, "doc-page", "packet.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a refused packet was written: %v", err)
	}
}

// TestADrawReadsTheCopiesFromTheRunsRecords: review, judging and the report
// read a run's copies from its records, never by listing the run's folders,
// which a launch closes to listing while its copies run.
func TestADrawReadsTheCopiesFromTheRunsRecords(t *testing.T) {
	r, home, m, rec := reportLab(t)
	for _, dir := range []string{filepath.Join(handoffStore(home, rec.RootSHA), rec.RunID), filepath.Join(cloneStore(home, rec.RootSHA), rec.RunID)} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o300); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(dir, 0o700) })
	}
	handOffIn(t, r, m, rec, TrialKey{"feature-a", "host-big", 4}, KindCode, HandOffWaiting, "")
	handOffIn(t, r, m, rec, TrialKey{"doc-page", "host-big", 2}, KindWriting, HandOffWaiting, "")
	if _, err := ReviewRequests(r.Root(), home, m.ID, rec.RunID, "feature-a"); err == nil || !strings.Contains(err.Error(), "feature-a/host-big/4") {
		t.Fatalf("ReviewRequests with the run's folders closed = %v; want the copy out named from the records", err)
	}
	if _, _, err := DrawWriting(r.Root(), home, m.ID, rec.RunID, "doc-page", "good", "bad", 1); err == nil || !strings.Contains(err.Error(), "doc-page/host-big/2") {
		t.Fatalf("DrawWriting with the run's folders closed = %v; want the copy out named from the records", err)
	}
	if _, err := BuildReport(r.Root(), m.ID, rec.RunID); err != nil {
		t.Fatalf("BuildReport with the run's folders closed: %v", err)
	}
}

// sizingDeclaration is goodDeclaration with feature-a its one task, repeats
// as given, or-cheap's declared cost per copy, and the spending cap.
func sizingDeclaration(repeats string, capUSD int) []byte {
	d := strings.Replace(goodDeclaration,
		`{"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"},
    {"id": "doc-page", "kind": "writing", "source": ["docs/guide.md"], "criteria": "accurate against the source first"},
    {"id": "fidelity", "kind": "check", "material": ["docs/reference"]}`,
		`{"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"}`, 1)
	d = strings.Replace(d, `"settings": {"temperature": 0.6}`, `"settings": {"temperature": 0.6}, "cost_per_copy": {"amount": 2, "unit": "usd"}`, 1)
	d = strings.Replace(d, `"repeats": {"pilot": 3, "max": 20}`, `"repeats": `+repeats, 1)
	d = strings.Replace(d, `"spend_cap": {"amount": 25, "unit": "usd"}`, `"spend_cap": {"amount": `+strconv.Itoa(capUSD)+`, "unit": "usd"}`, 1)
	return []byte(d)
}

// sizingLab is a run of sizingDeclaration started by the launcher, its six
// pilot copies handed off and, with judged, host-big's three passing and
// or-cheap's three failing, each written as its trial.
func sizingLab(t *testing.T, repeats string, capUSD int, judged bool) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) { in.Declaration = sizingDeclaration(repeats, capUSD) })
	l := &Launcher{RepoRoot: r.Root(), Home: home}
	if err := l.Start(Plan{}, rec); err != nil {
		t.Fatalf("Start = %v", err)
	}
	if len(l.Handed) != 6 {
		t.Fatalf("the run handed off %d copies; want three for each builder", len(l.Handed))
	}
	if judged {
		for rep := 1; rep <= 3; rep++ {
			for cell, st := range map[string]TrialStatus{"host-big": StatusPassed, "or-cheap": StatusFailed} {
				if err := writeTrial(r.Root(), m.ID, codeTrial(t, rec, cell, rep, st)); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	return r, home, m, rec
}

// sizedCell is cell's sizing in s.
func sizedCell(t *testing.T, s TaskSizing, cell string) CellSizing {
	t.Helper()
	for _, c := range s.Cells {
		if c.Cell == cell {
			return c
		}
	}
	t.Fatalf("the sizing of %s names no cell %s: %+v", s.Task, cell, s)
	return CellSizing{}
}

// handedRepeats is each cell's repeats in hs, in the order handed off.
func handedRepeats(hs []HandOff) map[string][]int {
	out := map[string][]int{}
	for _, h := range hs {
		out[h.Key.Cell] = append(out[h.Key.Cell], h.Key.Repeat)
	}
	return out
}

// The repeats past the pilot are sized from the pilot by the power estimate
// (spec step 13): once every pilot copy of a code task holds its trial, each
// builder cell is handed off the copies its comparison needs to detect the
// declared difference, each in its own clone, a runner cell's awaiting its
// runner; the sizing is recorded once, and asked again hands off nothing more.
// Before the pilot is done nothing is sized.
func TestTheRepeatsPastThePilotAreSizedByThePowerEstimate(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, false)
	early, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(early) != 1 || early[0].State != SizingAwaitingPilot || len(early[0].Handed) != 0 {
		t.Fatalf("SizeRepeats before the pilot is done = %+v, %v; want feature-a awaiting its pilot, nothing handed off", early, err)
	}
	for rep := 1; rep <= 3; rep++ {
		for cell, st := range map[string]TrialStatus{"host-big": StatusPassed, "or-cheap": StatusFailed} {
			if err := writeTrial(r.Root(), m.ID, codeTrial(t, rec, cell, rep, st)); err != nil {
				t.Fatal(err)
			}
		}
	}
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingSized {
		t.Fatalf("SizeRepeats once the pilot is done = %+v, %v; want feature-a sized", got, err)
	}
	s := got[0]
	want := repeatsNeeded(0.7, 0.5)
	for _, cell := range []string{"host-big", "or-cheap"} {
		c := sizedCell(t, s, cell)
		if c.Needed != want || c.Repeats != want || c.HeldBy != "" || c.Counted != 3 {
			t.Errorf("cell %s is sized %+v; want %d repeats, the power estimate's, held by nothing", cell, c, want)
		}
	}
	reps := handedRepeats(s.Handed)
	if len(s.Handed) != 2*(want-3) || len(reps["host-big"]) != want-3 || reps["host-big"][0] != 4 || reps["or-cheap"][want-4] != want {
		t.Fatalf("handed off %v; want repeats 4 to %d of each builder", reps, want)
	}
	store := cloneStore(home, rec.RootSHA)
	for _, h := range s.Handed {
		wantState := HandOffWaiting
		if h.Key.Cell == "or-cheap" {
			wantState = HandOffAwaitingRunner
		}
		if h.State != wantState || filepath.Dir(h.Clone) != filepath.Join(store, rec.RunID) {
			t.Errorf("copy %s is handed off %s at %s; want %s in its own clone in the clone store", h.Key, h.State, h.Clone, wantState)
		}
		if _, err := os.Stat(filepath.Join(h.Clone, "README.md")); err != nil {
			t.Errorf("copy %s has no clone of the frozen commit: %v", h.Key, err)
		}
		if back := handOffNow(t, r, m, rec, h.Key); back.State != wantState {
			t.Errorf("copy %s's hand-off reads %s; want %s", h.Key, back.State, wantState)
		}
	}
	if _, err := os.Stat(filepath.Join(runDir(home, m, rec.RunID), "sizing", "feature-a.json")); err != nil {
		t.Fatalf("the sizing is not recorded: %v", err)
	}
	again, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(again) != 1 || again[0].State != SizingSized || len(again[0].Handed) != 0 ||
		sizedCell(t, again[0], "host-big").Repeats != want {
		t.Fatalf("SizeRepeats asked again = %+v, %v; want the sizing as recorded and nothing more handed off", again, err)
	}
}

// The sized repeats are capped by repeats.max, which the person consented to,
// and by the spending cap's remainder: a metered cell is handed off only the
// copies the remainder covers at its declared cost per copy, after what the
// pilot spent, and each cell held short of its estimate says what held it.
func TestTheSizedRepeatsAreCappedByRepeatsMaxAndTheSpendingCap(t *testing.T) {
	t.Run("repeats.max", func(t *testing.T) {
		r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 5, "min_difference": 0.7}`, 25, true)
		got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
		if err != nil || len(got) != 1 || got[0].State != SizingSized {
			t.Fatalf("SizeRepeats = %+v, %v", got, err)
		}
		for _, cell := range []string{"host-big", "or-cheap"} {
			if c := sizedCell(t, got[0], cell); c.Repeats != 5 || c.HeldBy != HeldByMax || c.Needed != repeatsNeeded(0.7, 0.5) {
				t.Errorf("cell %s is sized %+v; want 5 repeats, held by repeats.max", cell, c)
			}
		}
		if reps := handedRepeats(got[0].Handed); len(reps["host-big"]) != 2 || len(reps["or-cheap"]) != 2 {
			t.Fatalf("handed off %v; want repeats 4 and 5 of each builder", reps)
		}
	})
	t.Run("spend cap", func(t *testing.T) {
		// A cap of 10, 1.50 spent by the pilot: 8.50 left covers four of
		// or-cheap's copies at 2 each, and the host cell spends nothing
		// metered.
		r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 10, true)
		got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
		if err != nil || len(got) != 1 || got[0].State != SizingSized {
			t.Fatalf("SizeRepeats = %+v, %v", got, err)
		}
		want := repeatsNeeded(0.7, 0.5)
		if c := sizedCell(t, got[0], "host-big"); c.Repeats != want || c.HeldBy != "" {
			t.Errorf("host-big is sized %+v; want %d repeats, held by nothing", c, want)
		}
		if c := sizedCell(t, got[0], "or-cheap"); c.Repeats != 7 || c.HeldBy != HeldBySpendCap {
			t.Errorf("or-cheap is sized %+v; want 7 repeats, held by the spending cap's remainder", c)
		}
		if reps := handedRepeats(got[0].Handed); len(reps["or-cheap"]) != 4 || len(reps["host-big"]) != want-3 {
			t.Fatalf("handed off %v; want four of or-cheap's and %d of host-big's", reps, want-3)
		}
	})
}

// A run that declares no smallest difference, or whose code task's review was
// drawn from its pilot already, is not sized: nothing is handed off past the
// pilot, and the sizing says why.
func TestARunIsNotSizedWithoutADifferenceOrOnceItsReviewIsDrawn(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20}`, 25, true)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingNotSized || len(got[0].Handed) != 0 || !strings.Contains(got[0].Note, "min_difference") {
		t.Fatalf("SizeRepeats with no difference declared = %+v, %v; want it not sized, naming repeats.min_difference", got, err)
	}

	r2, home2, m2, rec2 := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	proc, err := lab.OpenProcedure(r2.Root(), m2.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = proc.WriteState(reviewAskRel(rec2.RunID, "feature-a", "asked.json"), []byte("{}\n"))
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	got, err = SizeRepeats(r2.Root(), home2, m2.ID, rec2.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingNotSized || len(got[0].Handed) != 0 || !strings.Contains(got[0].Note, "review") {
		t.Fatalf("SizeRepeats once the review is drawn = %+v, %v; want it not sized, naming the review", got, err)
	}
	if _, err := os.Stat(filepath.Join(runDir(home2, m2, rec2.RunID), "sizing", "feature-a.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a run not sized recorded a sizing: %v", err)
	}
}

// A sizing that finds the run's sizing lock held by another sizing, or by a
// review's draw, is no failure of the hand-back that asked for it. It hands
// off nothing, says the sizing is held, and names the launch that sizes the
// run again, since a review's draw sizes nothing.
func TestASizingWhoseLockIsHeldLeavesItToTheHolder(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	defer func(w time.Duration) { sizingLockWait = w }(sizingLockWait)
	sizingLockWait = 10 * time.Millisecond
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	var got []TaskSizing
	err = proc.WithStateLock(sizingLock(rec.RunID), 0, func() error {
		var serr error
		got, serr = SizeRepeats(r.Root(), home, m.ID, rec.RunID)
		return serr
	})
	if err != nil || len(got) != 1 || got[0].State != SizingHeld || len(got[0].Handed) != 0 ||
		!strings.Contains(got[0].Note, "abcd lab matrix launch") || strings.Contains(got[0].Note, "sizes what this one would") {
		t.Fatalf("SizeRepeats while the lock is held = %+v, %v; want feature-a's sizing held, nothing handed off, naming the launch that sizes it again", got, err)
	}
	if _, err := os.Stat(filepath.Join(runDir(home, m, rec.RunID), "sizing", "feature-a.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a held sizing recorded one: %v", err)
	}
}

// twoTaskLab is sizingLab with two code tasks, feature-b declared before
// feature-a, their twelve pilot copies handed off; every pilot trial is
// written but those skip names.
func twoTaskLab(t *testing.T, capUSD int, skip ...TrialKey) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	decl := strings.Replace(string(sizingDeclaration(`{"pilot": 3, "max": 20, "min_difference": 0.7}`, capUSD)),
		`{"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"}`,
		`{"id": "feature-b", "kind": "code", "intent": "itd-2610161733316518"}, {"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"}`, 1)
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) { in.Declaration = []byte(decl) })
	l := &Launcher{RepoRoot: r.Root(), Home: home}
	if err := l.Start(Plan{}, rec); err != nil {
		t.Fatalf("Start = %v", err)
	}
	if len(l.Handed) != 12 {
		t.Fatalf("the run handed off %d copies; want three for each builder of each task", len(l.Handed))
	}
	for _, task := range []string{"feature-a", "feature-b"} {
		for rep := 1; rep <= 3; rep++ {
			for cell, st := range map[string]TrialStatus{"host-big": StatusPassed, "or-cheap": StatusFailed} {
				key := TrialKey{Task: task, Cell: cell, Repeat: rep}
				if !slices.Contains(skip, key) {
					writeTaskTrial(t, r, m, rec, key, st)
				}
			}
		}
	}
	return r, home, m, rec
}

// writeTaskTrial writes copy key's code trial with status st.
func writeTaskTrial(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord, key TrialKey, st TrialStatus) {
	t.Helper()
	tr := codeTrial(t, rec, key.Cell, key.Repeat, st)
	tr.Key = key
	if err := writeTrial(r.Root(), m.ID, tr); err != nil {
		t.Fatal(err)
	}
}

// sizingOf is task's sizing in got.
func sizingOf(t *testing.T, got []TaskSizing, task string) TaskSizing {
	t.Helper()
	for _, s := range got {
		if s.Task == task {
			return s
		}
	}
	t.Fatalf("no sizing of %s in %+v", task, got)
	return TaskSizing{}
}

// A sizing cut short while one of its copies' clones is being made, so the
// copy's alias is recorded and its clone left behind with no hand-off, is
// resumed when the run is sized again: the leftover clone, which no copy was
// ever handed, is deleted and made afresh, and the copy is handed off.
func TestASizingCutShortMidCloneResumesPastItsLeftoverClone(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingSized {
		t.Fatalf("SizeRepeats = %+v, %v", got, err)
	}
	key := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 4}
	clone := handOffNow(t, r, m, rec, key).Clone
	if err := os.Remove(filepath.Join(runDir(home, m, rec.RunID), "copies", "feature-a", "host-big", "4.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clone, "half-made"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	again, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(again) != 1 || len(again[0].Handed) != 1 || again[0].Handed[0].Key != key {
		t.Fatalf("SizeRepeats past a leftover clone = %+v, %v; want copy %s handed off", again, err, key)
	}
	if h := handOffNow(t, r, m, rec, key); h.Clone != clone || h.State != HandOffWaiting {
		t.Fatalf("copy %s is handed off %+v; want it waiting in its clone at %s", key, h, clone)
	}
	if _, err := os.Stat(filepath.Join(clone, "half-made")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the clone kept the cut attempt's leftovers: %v", err)
	}
	if _, err := os.Stat(filepath.Join(clone, "README.md")); err != nil {
		t.Fatalf("the clone was not made again: %v", err)
	}
}

// A sizing recorded and cut short before it handed off its metered copies is
// resumed before any fresh task is sized, so the spending cap's remainder it
// holds is not handed out again to a task declared before it.
func TestAResumedSizingIsHeldAgainstTheRemainderBeforeAFreshOne(t *testing.T) {
	last := TrialKey{Task: "feature-b", Cell: "host-big", Repeat: 3}
	// A cap of 12, 3 spent by both pilots' six metered copies: 9 left covers
	// four of feature-a's or-cheap copies at 2 each, and 1 is left.
	r, home, m, rec := twoTaskLab(t, 12, last)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || sizingOf(t, got, "feature-b").State != SizingAwaitingPilot {
		t.Fatalf("SizeRepeats = %+v, %v; want feature-b awaiting its pilot", got, err)
	}
	a := sizingOf(t, got, "feature-a")
	if c := sizedCell(t, a, "or-cheap"); a.State != SizingSized || c.Repeats != 7 || c.HeldBy != HeldBySpendCap {
		t.Fatalf("feature-a is sized %+v; want or-cheap at 7, held by the spending cap's remainder", a)
	}
	// Cut short: feature-a's metered copies were never handed off.
	for _, h := range a.Handed {
		if h.Key.Cell != "or-cheap" {
			continue
		}
		if err := os.Remove(filepath.Join(runDir(home, m, rec.RunID), "copies", "feature-a", "or-cheap", strconv.Itoa(h.Key.Repeat)+".json")); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(h.Clone); err != nil {
			t.Fatal(err)
		}
	}
	writeTaskTrial(t, r, m, rec, last, StatusPassed)
	got, err = SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("SizeRepeats once feature-b's pilot is done = %+v, %v", got, err)
	}
	if reps := handedRepeats(sizingOf(t, got, "feature-a").Handed); len(reps["or-cheap"]) != 4 {
		t.Fatalf("feature-a's resumed sizing handed off %v; want its four or-cheap copies", reps)
	}
	b := sizingOf(t, got, "feature-b")
	if c := sizedCell(t, b, "or-cheap"); b.State != SizingSized || c.Repeats != 3 || c.HeldBy != HeldBySpendCap {
		t.Fatalf("feature-b is sized %+v; want or-cheap held at its pilot by the remainder feature-a holds", b)
	}
	if reps := handedRepeats(b.Handed); len(reps["or-cheap"]) != 0 {
		t.Fatalf("feature-b handed off %v; want no or-cheap copy", reps)
	}
}

// A sizing re-reads the run's trials before it lets go of the run's sizing
// lock, and sizes again a pilot that ended while it held it: that pilot's
// last hand-back waited on the lock and may have given up, and nothing else
// would size it.
func TestTheSizingHolderSizesAPilotThatEndsWhileItHoldsTheLock(t *testing.T) {
	last := TrialKey{Task: "feature-b", Cell: "host-big", Repeat: 3}
	r, home, m, rec := twoTaskLab(t, 25, last)
	defer func(f func()) { afterSizingPass = f }(afterSizingPass)
	passes := 0
	afterSizingPass = func() {
		if passes++; passes == 1 {
			writeTaskTrial(t, r, m, rec, last, StatusPassed)
		}
	}
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil {
		t.Fatalf("SizeRepeats = %+v, %v", got, err)
	}
	for _, task := range []string{"feature-a", "feature-b"} {
		if s := sizingOf(t, got, task); s.State != SizingSized || len(s.Handed) == 0 {
			t.Errorf("%s is %+v; want it sized and its copies handed off", task, s)
		}
	}
}

// cutSizingShort takes back the hand-offs of the copies s handed off, as a
// sizing cut short before it handed them off leaves them; with clones, their
// clones are deleted too.
func cutSizingShort(t *testing.T, home string, m lab.Minted, rec RunRecord, s TaskSizing, clones bool) {
	t.Helper()
	for _, h := range s.Handed {
		if err := os.Remove(filepath.Join(runDir(home, m, rec.RunID), "copies", h.Key.Task, h.Key.Cell, strconv.Itoa(h.Key.Repeat)+".json")); err != nil {
			t.Fatal(err)
		}
		if clones {
			if err := os.RemoveAll(h.Clone); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// A sizing recorded and cut short is not resumed once its task's review is
// drawn: a review is drawn once, from every copy there is, so a copy handed
// off past it would be built and scored and never reviewed. The record is
// kept, and the sizing says why nothing more is handed off.
func TestAResumedSizingHandsOffNothingOnceTheReviewIsDrawn(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingSized || len(got[0].Handed) == 0 {
		t.Fatalf("SizeRepeats = %+v, %v", got, err)
	}
	cutSizingShort(t, home, m, rec, got[0], true)
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = proc.WriteState(reviewAskRel(rec.RunID, "feature-a", "asked.json"), []byte("{}\n"))
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	again, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(again) != 1 || again[0].State != SizingNotSized || len(again[0].Handed) != 0 || !strings.Contains(again[0].Note, "review") {
		t.Fatalf("SizeRepeats once the review is drawn = %+v, %v; want nothing more handed off, naming the review", again, err)
	}
	if _, err := os.Stat(filepath.Join(runDir(home, m, rec.RunID), "copies", "feature-a", "host-big", "4.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a copy past the drawn review was handed off: %v", err)
	}
	if _, err := os.Stat(filepath.Join(runDir(home, m, rec.RunID), "sizing", "feature-a.json")); err != nil {
		t.Fatalf("the sizing's record is not kept: %v", err)
	}
}

// A sizing that resumes past a leftover at a copy's alias deletes a link
// there as the link it is, never what it points at, and makes the copy's
// clone afresh.
func TestALinkAtACopysAliasIsDeletedAsALink(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingSized {
		t.Fatalf("SizeRepeats = %+v, %v", got, err)
	}
	key := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 4}
	clone := handOffNow(t, r, m, rec, key).Clone
	cutSizingShort(t, home, m, rec, TaskSizing{Handed: []HandOff{{Key: key, Clone: clone}}}, true)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "keep"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, clone); err != nil {
		t.Fatal(err)
	}
	again, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(again) != 1 || len(again[0].Handed) != 1 || again[0].Handed[0].Key != key {
		t.Fatalf("SizeRepeats past a link at the alias = %+v, %v; want copy %s handed off", again, err, key)
	}
	if _, err := os.Stat(filepath.Join(outside, "keep")); err != nil {
		t.Fatalf("what the link pointed at was deleted: %v", err)
	}
	if fi, err := os.Lstat(clone); err != nil || !fi.IsDir() {
		t.Fatalf("the copy's clone is not a real directory: %v %v", fi, err)
	}
}

// A sizing deletes a leftover clone only through a run folder in the clone
// store that is a real directory: where the folder is a link, the leftover
// it leads to is kept and the sizing says so.
func TestALeftoverIsKeptWhenItsRunFolderIsALink(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingSized {
		t.Fatalf("SizeRepeats = %+v, %v", got, err)
	}
	key := TrialKey{Task: "feature-a", Cell: "host-big", Repeat: 4}
	clone := handOffNow(t, r, m, rec, key).Clone
	cutSizingShort(t, home, m, rec, TaskSizing{Handed: []HandOff{{Key: key, Clone: clone}}}, false)
	folder := filepath.Dir(clone)
	moved := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Rename(folder, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, folder); err != nil {
		t.Fatal(err)
	}
	if _, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID); err == nil {
		t.Fatalf("SizeRepeats deleted a leftover through a linked run folder")
	}
	if _, err := os.Stat(filepath.Join(moved, filepath.Base(clone), "README.md")); err != nil {
		t.Fatalf("the leftover behind the link was deleted: %v", err)
	}
}

// A sizing that handed off every copy it names stays sized once its task's
// review is drawn: the review was drawn from all of them.
func TestASizingHandedOffWholeStaysSizedOnceTheReviewIsDrawn(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(got) != 1 || got[0].State != SizingSized || len(got[0].Handed) == 0 {
		t.Fatalf("SizeRepeats = %+v, %v", got, err)
	}
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = proc.WriteState(reviewAskRel(rec.RunID, "feature-a", "asked.json"), []byte("{}\n"))
	proc.Close()
	if err != nil {
		t.Fatal(err)
	}
	again, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err != nil || len(again) != 1 || again[0].State != SizingSized || len(again[0].Handed) != 0 || strings.Contains(again[0].Note, "review") {
		t.Fatalf("SizeRepeats once the review of a whole sizing is drawn = %+v, %v; want it sized as recorded, nothing more handed off", again, err)
	}
}

// A run whose record is keyed on another repository's root commit than its
// lab's is not sized: its clones would be made and deleted in another
// repository's clone store.
func TestARunKeyedOnAnotherRootCommitIsNotSized(t *testing.T) {
	r, home, m, rec := sizingLab(t, `{"pilot": 3, "max": 20, "min_difference": 0.7}`, 25, true)
	path := filepath.Join(runDir(home, m, rec.RunID), "run.json")
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	named := `"root_sha": "` + rec.RootSHA + `"`
	if strings.Count(string(raw), named) != 1 {
		t.Fatalf("the run's record does not name its root commit once: %s", raw)
	}
	other := strings.Replace(string(raw), named, `"root_sha": "`+strings.Repeat("9", len(rec.RootSHA))+`"`, 1)
	if other == string(raw) {
		t.Fatalf("the run's record names no root_sha to replace: %s", raw)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(other), fi.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
	got, err := SizeRepeats(r.Root(), home, m.ID, rec.RunID)
	if err == nil || !strings.Contains(err.Error(), "root commit") {
		t.Fatalf("SizeRepeats of a run keyed on another root commit = %+v, %v; want it refused", got, err)
	}
	if _, err := os.Stat(filepath.Join(runDir(home, m, rec.RunID), "sizing", "feature-a.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a run keyed on another root commit was sized: %v", err)
	}
}
