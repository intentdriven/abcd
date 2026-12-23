package experiment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/matrix"
)

// waitUntil waits for cond for at most d and fails naming what it waited for.
func waitUntil(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("waited %s for %s, and it did not come", d, what)
}

// holdingRunner is the stand-in runner whose copies after the first passes ones
// are held where they stand until they are ended: the file it names is made
// when the first is held, and holds the held copy's process id.
func holdingRunner(t *testing.T, passes int) (held string) {
	t.Helper()
	dir := t.TempDir()
	held = filepath.Join(dir, "held")
	count := filepath.Join(dir, "count")
	if err := os.Mkdir(count, 0o700); err != nil {
		t.Fatal(err)
	}
	standInRunnerWith(t, "n=$(ls '"+count+"' | wc -l | tr -d ' ')\n: > '"+count+"'/$$\n"+
		"if [ \"$n\" -ge "+strconv.Itoa(passes)+" ]; then echo $$ > '"+held+".tmp'; mv '"+held+".tmp' '"+held+"'; exec /bin/sleep 600; fi\n")
	return held
}

// readPid reads the process id a held copy wrote.
func readPid(t *testing.T, path string) int {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	return pid
}

// stoppedRun is a run stopped in the middle of its fourth try of six, as Ctrl-C
// stops it: three finished and one cut short.
func stoppedRun(t *testing.T) (Host, matrix.RunRecord, Answers) {
	t.Helper()
	r, h := machine(t)
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","test ! -f broken.txt"]}}`)
	r.Commit("declare the check")
	held := holdingRunner(t, 3)
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 3
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	type ended struct {
		rec matrix.RunRecord
		err error
	}
	done := make(chan ended, 1)
	go func() {
		rec, _, err := p.Start(ctx, p.Plan.Digest, nil, nil)
		done <- ended{rec, err}
	}()
	waitUntil(t, 120*time.Second, "the fourth try to be held at work", func() bool { _, err := os.Stat(held); return err == nil })
	pid := readPid(t, held)
	stop()
	var out ended
	select {
	case out = <-done:
	case <-time.After(60 * time.Second):
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Fatal("the run did not end within a minute of its stop")
	}
	if out.err == nil {
		t.Fatal("the run ended whole, with its fourth try held")
	}
	waitUntil(t, 20*time.Second, "the held try's process to be gone", func() bool { return syscall.Kill(pid, 0) != nil })
	return h, out.rec, a
}

// trialsOf is the trial records of run, by key, as read from the lab.
func trialsOf(t *testing.T, h Host, run string) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	files, err := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", run, "trials", "*", "*", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		k := m["key"].(map[string]any)
		key := k["task"].(string) + "/" + k["cell"].(string) + "/" + strconv.Itoa(int(k["repeat"].(float64)))
		if out[key] != nil {
			t.Fatalf("the trial %s is on record twice", key)
		}
		out[key] = m
	}
	return out
}

// A run stopped in the middle of a try, resumed, ends with every try present
// once and the cut-short one marked as made again; what it shows first is what
// is left, and it writes nothing until it is told to go.
func TestARunStoppedInTheMiddleOfATryResumesWithEveryTryOnce(t *testing.T) {
	h, rec, a := stoppedRun(t)
	before := trialsOf(t, h, rec.RunID)
	if len(before) != 3 {
		t.Fatalf("the stopped run holds %d trials; want the 3 that finished", len(before))
	}
	standInRunner(t)
	runs, _, err := h.Unfinished(context.Background())
	if err != nil || len(runs) != 1 || runs[0].Run != rec.RunID || runs[0].Planned != 6 || runs[0].Done != 3 || runs[0].Left != 3 {
		t.Fatalf("the unfinished runs are %+v (%v); want the stopped one, 3 of 6 done", runs, err)
	}
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Run != rec.RunID || r.Tries != 6 || r.Done != 3 || r.Estimate.Tries != 3 || r.Again != 1 {
		t.Errorf("the resumption is of %s with %d tries, %d done, %d to make, %d again; want the stopped run, 6, 3, 3 and 1", r.Run, r.Tries, r.Done, r.Estimate.Tries, r.Again)
	}
	if want := 3 * a.LimitMinutes; r.Estimate.CeilingMinutes != want {
		t.Errorf("the time left is %d minutes; want the 3 tries left at %d minutes each", r.Estimate.CeilingMinutes, a.LimitMinutes)
	}
	if got := trialsOf(t, h, rec.RunID); len(got) != 3 {
		t.Fatalf("showing the plan wrote trials: %d", len(got))
	}
	if again, _ := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", rec.RunID, "copies", "*", "*", "*.again*.json")); len(again) != 0 {
		t.Fatalf("showing the plan made copies again: %v", again)
	}
	if _, _, err := r.Start(context.Background(), "", nil, nil); !errors.Is(err, matrix.ErrNotConsented) {
		t.Errorf("a start with no yes ended with %v; want a refusal for want of consent", err)
	}
	if _, _, err := r.Start(context.Background(), "not-the-digest", nil, nil); err == nil {
		t.Error("a start with another digest was not refused")
	}
	announced := 0
	got, res, err := r.Start(context.Background(), r.Plan.Digest, func(matrix.RunRecord) { announced++ }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.RunID != rec.RunID || announced != 1 {
		t.Errorf("the run is %s, announced %d times; want %s once", got.RunID, announced, rec.RunID)
	}
	after := trialsOf(t, h, rec.RunID)
	if len(after) != 6 {
		t.Fatalf("the resumed run holds %d trials; want all 6, each once", len(after))
	}
	for k, t0 := range before {
		if !slices.Equal([]any{t0["finished_at"], t0["status"]}, []any{after[k]["finished_at"], after[k]["status"]}) {
			t.Errorf("the finished try %s was written again", k)
		}
		if _, again := after[k]["made_again"]; again {
			t.Errorf("the finished try %s is marked as made again", k)
		}
	}
	var marked []string
	for k, t1 := range after {
		if n, ok := t1["made_again"]; ok {
			marked = append(marked, k)
			if n != float64(1) {
				t.Errorf("the try %s was made again %v times; want once", k, n)
			}
		}
	}
	if len(marked) != 1 || len(res.Again) != 1 || res.Again[0].String() != marked[0] {
		t.Errorf("the tries marked as made again are %v and the launch says %v; want the one cut short", marked, res.Again)
	}
	if kept := r.KeptTries(res); kept != 6 || r.Total() != 6 {
		t.Errorf("%d of %d tries are kept; want 6 of 6", kept, r.Total())
	}
	f, err := r.Findings(got, res)
	if err != nil || !f.AllRan || !f.Reviewed || f.Read != 6 {
		t.Errorf("the findings are %+v (%v); want all 6 run and read", f, err)
	}
	if runs, _, err := h.Unfinished(context.Background()); err != nil || len(runs) != 0 {
		t.Errorf("the unfinished runs after it are %+v (%v); want none", runs, err)
	}
	if _, err := h.PrepareResume(context.Background(), rec.RunID); !errors.Is(err, ErrNothingToResume) {
		t.Errorf("a resume of the finished run ended with %v; want it to say nothing is left", err)
	}
}

// A repository with no run, and one whose runs are all finished, each say so.
func TestAResumeWithNoUnfinishedRunSaysSo(t *testing.T) {
	r, h := machine(t)
	if _, err := h.PrepareResume(context.Background(), ""); !errors.Is(err, ErrNoRun) {
		t.Errorf("a resume with no run at all ended with %v; want ErrNoRun", err)
	}
	if _, err := h.PrepareResume(context.Background(), "mx-261217000000-0000"); !errors.Is(err, ErrNoRun) {
		t.Errorf("a resume of a run no lab holds ended with %v; want ErrNoRun", err)
	}
	if _, err := h.PrepareResume(context.Background(), "not a run"); !errors.Is(err, ErrNoRun) {
		t.Errorf("a resume of what is no run's id ended with %v; want ErrNoRun", err)
	}
	r.Write(".abcd/config.json", `{"experiment":{"check":["sh","-c","true"]}}`)
	r.Commit("a check")
	standInRunner(t)
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 1
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := p.Start(context.Background(), p.Plan.Digest, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []string{"", rec.RunID} {
		if _, err := h.PrepareResume(context.Background(), run); !errors.Is(err, ErrNothingToResume) || !strings.Contains(err.Error(), rec.RunID) {
			t.Errorf("a resume of a finished run named %q ended with %v; want it to say %s is finished", run, err, rec.RunID)
		}
	}
}

// Two runs unfinished, none named: both are listed by id, and naming one reads it.
func TestTwoUnfinishedRunsAreListedByID(t *testing.T) {
	h, first, _ := stoppedRun(t)
	// A second run in a lab of its own, stopped as the first was.
	held := holdingRunner(t, 1)
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 1
	time.Sleep(1100 * time.Millisecond) // run ids are to the second
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	type ended struct {
		rec matrix.RunRecord
		err error
	}
	done := make(chan ended, 1)
	go func() {
		rec, _, err := p.Start(ctx, p.Plan.Digest, nil, nil)
		done <- ended{rec, err}
	}()
	waitUntil(t, 120*time.Second, "the second run's second try to be held", func() bool { _, err := os.Stat(held); return err == nil })
	pid := readPid(t, held)
	stop()
	second := <-done
	waitUntil(t, 20*time.Second, "the held try's process to be gone", func() bool { return syscall.Kill(pid, 0) != nil })
	standInRunner(t)
	_, err = h.PrepareResume(context.Background(), "")
	var several ErrSeveralUnfinished
	if !errors.As(err, &several) || len(several.Runs) != 2 || several.Runs[0].Run != second.rec.RunID || several.Runs[1].Run != first.RunID {
		t.Fatalf("a resume naming no run ended with %v; want both runs listed, newest first", err)
	}
	for _, id := range []string{first.RunID, second.rec.RunID} {
		if r, err := h.PrepareResume(context.Background(), id); err != nil || r.Run != id {
			t.Errorf("a resume naming %s ended with %+v (%v)", id, r.Run, err)
		}
	}
}

// rewriteDeclaration rewrites the run's declaration, and the digest of it the
// run's record holds, as a person with the lab's files could; the edit keeps
// the declaration's length, which the record counts.
func rewriteDeclaration(t *testing.T, h Host, run string, edit func(string) string) {
	t.Helper()
	dir := filepath.Join(labs(t, h.Home)[0], "state", "matrix", run)
	decl, err := os.ReadFile(filepath.Join(dir, "declaration.json"))
	if err != nil {
		t.Fatal(err)
	}
	recRaw, err := os.ReadFile(filepath.Join(dir, "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	other := edit(string(decl))
	if other == string(decl) {
		t.Fatal("the declaration was not rewritten")
	}
	renamed := strings.Replace(string(recRaw), digestOf(decl), digestOf([]byte(other)), 1)
	if renamed == string(recRaw) {
		t.Fatal("the run record was not rewritten")
	}
	for name, data := range map[string]string{"declaration.json": other, "run.json": renamed} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// What was approved is what is resumed: a price, a route or a check changed in
// the run's records, and a cap changed on the machine, each refuse the resume
// and name what changed, whichever is the only thing that did.
func TestAPlanChangedSinceTheApprovalIsRefusedNamingWhatChanged(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(t *testing.T, h Host, run string)
		names  string
	}{
		"a price": {names: "the price", change: func(t *testing.T, h Host, run string) {
			rewriteDeclaration(t, h, run, func(d string) string { return strings.Replace(d, `"amount":0.05`, `"amount":0.06`, 1) })
		}},
		"a route": {names: "the route of", change: func(t *testing.T, h Host, run string) {
			rewriteDeclaration(t, h, run, func(d string) string {
				return strings.ReplaceAll(d, "openrouter/vendor/other", "openrouter/vendor/model")
			})
		}},
		"a check": {names: "declaration's check", change: func(t *testing.T, h Host, run string) {
			rewriteDeclaration(t, h, run, func(d string) string {
				return strings.Replace(d, `"test ! -f broken.txt"`, `"test ! -d broken.txt"`, 1)
			})
		}},
		"a cap": {names: "the spending cap", change: func(t *testing.T, h Host, _ string) {
			p := abcdhome.Path(h.Home, "config.json")
			raw, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(strings.Replace(string(raw), `"amount":25`, `"amount":5`, 1)), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h, rec, _ := stoppedRun(t)
			standInRunner(t)
			tc.change(t, h, rec.RunID)
			_, err := h.PrepareResume(context.Background(), "")
			if !errors.Is(err, matrix.ErrPlanChanged) || !strings.Contains(err.Error(), tc.names) {
				t.Fatalf("a resume after %s ended with %v; want it refused naming %q", name, err, tc.names)
			}
			if got := trialsOf(t, h, rec.RunID); len(got) != 3 {
				t.Errorf("a refused resume left %d trials; want the 3 it found", len(got))
			}
		})
	}
}

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// A second resume of a run, and a resume beside a launch that is at work, are
// refused as held (exit 3 at the command), the one asked for before or after the
// first is at work alike, and nothing is made by the refused one.
func TestASecondResumeBesideARunningOneIsRefusedAsHeld(t *testing.T) {
	h, rec, _ := stoppedRun(t)
	beside, err := h.PrepareResume(context.Background(), "") // asked for before the first is at work
	if err != nil {
		t.Fatal(err)
	}
	held := holdingRunner(t, 0)
	first, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan error, 1)
	go func() {
		_, _, err := first.Start(ctx, first.Plan.Digest, nil, nil)
		done <- err
	}()
	waitUntil(t, 120*time.Second, "the first resume's remade try to be held at work", func() bool { _, err := os.Stat(held); return err == nil })
	pid := readPid(t, held)
	defer func() {
		stop()
		select {
		case <-done:
		case <-time.After(60 * time.Second):
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Error("the first resume did not end within a minute of its stop")
		}
	}()
	made := len(trialsOf(t, h, rec.RunID))
	if _, err := h.PrepareResume(context.Background(), rec.RunID); !errors.Is(err, matrix.ErrLaunchHeld) {
		t.Errorf("a second resume asked for beside the first ended with %v; want the run held", err)
	}
	if _, _, err := beside.Start(context.Background(), beside.Plan.Digest, nil, nil); !errors.Is(err, matrix.ErrLaunchHeld) {
		t.Errorf("a second resume started beside the first ended with %v; want the run held", err)
	}
	if got := len(trialsOf(t, h, rec.RunID)); got != made {
		t.Errorf("a refused resume left %d trials where %d stood", got, made)
	}
}

// A copy kept because its task's review was not drawn when the run stopped is
// named as kept for that reason, and once the resume has drawn the review it is
// packed, none called faulty; and what is packed stays packed when the sweep is
// made again.
func TestACopyKeptForAnUndrawnReviewIsNotFaultyAndAPackedOneStaysPacked(t *testing.T) {
	h, rec, _ := stoppedRun(t)
	kept, err := matrix.BundleScored(context.Background(), h.RepoRoot, h.Home, rec.Lab, rec.RunID)
	if err != nil || len(kept) != 3 {
		t.Fatalf("the sweep of the stopped run gave %+v (%v); want its 3 scored copies kept", kept, err)
	}
	for _, c := range kept {
		if c.State != matrix.BundleKept || !strings.Contains(c.Reason, "review") || !strings.Contains(c.Reason, "not drawn") {
			t.Errorf("the copy %s is %s (%s); want it kept for a review not drawn", c.Key, c.State, c.Reason)
		}
	}
	standInRunner(t)
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Start(context.Background(), r.Plan.Digest, nil, nil); err != nil {
		t.Fatal(err)
	}
	faulty, err := r.Bundle(context.Background(), rec)
	if err != nil || len(faulty) != 0 {
		t.Fatalf("the sweep after the resume names %+v (%v) as kept; want every copy packed", faulty, err)
	}
	packs := func() []string {
		got, err := filepath.Glob(filepath.Join(abcdhome.Path(h.Home, "matrix"), "*", rec.RunID, "bundles", "*"))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := packs()
	if len(first) != 6 {
		t.Fatalf("the run has %d packs; want one for each of its 6 copies", len(first))
	}
	stamps := map[string]time.Time{}
	for _, p := range first {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		stamps[p] = fi.ModTime()
	}
	again, err := matrix.BundleScored(context.Background(), h.RepoRoot, h.Home, rec.Lab, rec.RunID)
	if err != nil || len(again) != 0 {
		t.Errorf("a second sweep gave %+v (%v); want nothing left to pack", again, err)
	}
	second := packs()
	if !slices.Equal(first, second) {
		t.Fatalf("a second sweep changed the packs from %v to %v", first, second)
	}
	for _, p := range second {
		if fi, err := os.Stat(p); err != nil || !fi.ModTime().Equal(stamps[p]) {
			t.Errorf("the pack %s was written again (%v)", p, err)
		}
	}
}

// stoppedInTheCheck is a run stopped while abcd runs the declared check on its
// first try's copy, as Ctrl-C does: the copy's runner finished and was paid for,
// its hand-off says launched, and it has no trial. The check is held where it
// stands while the file it names is there, and the file is removed once the run
// has ended.
func stoppedInTheCheck(t *testing.T) (Host, matrix.RunRecord) {
	t.Helper()
	h, rec, _, _ := stoppedInTheCheckHeld(t)
	return h, rec
}

// stoppedInTheCheckHeld is stoppedInTheCheck, answering also the file whose
// presence holds the declared check where it stands, removed once the run has
// ended, and the file the held check's process numbers are appended to.
func stoppedInTheCheckHeld(t *testing.T) (Host, matrix.RunRecord, string, string) {
	t.Helper()
	r, h := machine(t)
	dir := t.TempDir()
	hold, pids := filepath.Join(dir, "hold"), filepath.Join(dir, "pids")
	if err := os.WriteFile(hold, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	script := "if [ -e '" + hold + "' ] && [ -e made.txt ]; then echo $$ >> '" + pids + "'; exec /bin/sleep 600; fi; test ! -f broken.txt"
	raw, err := json.Marshal(map[string]any{"experiment": map[string]any{"check": []string{"sh", "-c", script}}})
	if err != nil {
		t.Fatal(err)
	}
	r.Write(".abcd/config.json", string(raw))
	r.Commit("declare the check")
	standInRunner(t)
	a := chosen()
	a.Work, a.Tries = a.Work[:1], 3
	p, err := Prepare(context.Background(), h, a)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	type ended struct {
		rec matrix.RunRecord
		err error
	}
	done := make(chan ended, 1)
	go func() {
		rec, _, err := p.Start(ctx, p.Plan.Digest, nil, nil)
		done <- ended{rec, err}
	}()
	waitUntil(t, 120*time.Second, "the first copy's check to be held at work", func() bool { _, err := os.Stat(pids); return err == nil })
	stop()
	var out ended
	select {
	case out = <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the run did not end within a minute of its stop")
	}
	if out.err == nil {
		t.Fatal("the run ended whole, with its first check held")
	}
	list, err := os.ReadFile(pids)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range strings.Fields(string(list)) {
		pid, err := strconv.Atoi(f)
		if err != nil {
			t.Fatal(err)
		}
		waitUntil(t, 20*time.Second, "the held check's process to be gone", func() bool { return syscall.Kill(pid, 0) != nil })
	}
	if err := os.Remove(hold); err != nil {
		t.Fatal(err)
	}
	return h, out.rec, hold, pids
}

// launchEnds is the records of run that say how each launched copy's launch
// ended, by path.
func launchEnds(t *testing.T, h Host, run string) map[string]map[string]any {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", run, "launches", "*", "*", "*.ended.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]any{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		out[f] = m
	}
	return out
}

// A copy whose runner finished and whose check did not reach an outcome is not
// one cut short: a resume never makes it again, and scores it under the run's
// lock, so it ends with its one trial, not marked as made again, and the same
// clone it had.
func TestACopyWhoseCheckDidNotEndIsScoredByTheResumeAndNeverMadeAgain(t *testing.T) {
	h, rec := stoppedInTheCheck(t)
	if got := len(trialsOf(t, h, rec.RunID)); got != 0 {
		t.Fatalf("the stopped run holds %d trials; want none, its one finished copy unscored", got)
	}
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Again != 0 || len(r.Unscored) != 1 || r.Estimate.Tries != 5 {
		t.Fatalf("the resumption makes %d tries again, holds %d unscored and has %d to make; want 0, 1 and 5", r.Again, len(r.Unscored), r.Estimate.Tries)
	}
	if _, res, err := r.Start(context.Background(), r.Plan.Digest, nil, nil); err != nil {
		t.Fatal(err)
	} else if len(res.Scored) != 1 || res.Scored[0] != r.Unscored[0] || len(res.Unscored) != 0 || len(res.Again) != 0 {
		t.Errorf("the resume scored %v, left %v unscored and made %v again; want the one copy scored and none again", res.Scored, res.Unscored, res.Again)
	}
	after := trialsOf(t, h, rec.RunID)
	if len(after) != 6 {
		t.Fatalf("the resumed run holds %d trials; want all 6, each once", len(after))
	}
	if t0 := after[r.Unscored[0].String()]; t0 == nil || t0["status"] != "passed" {
		t.Errorf("the unscored copy's trial is %v; want it scored and passed", t0)
	} else if _, again := t0["made_again"]; again {
		t.Error("the unscored copy was made again")
	}
	copies, err := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", rec.RunID, "copies", "*", "*", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range copies {
		if strings.Contains(name, ".again") {
			t.Errorf("a copy was made again: %s", name)
		}
	}
}

// Where a copy's score cannot be run unattended, the resume keeps it: its clone
// stays, the try is counted as present and unscored, and the run is not made to
// spend on it again.
func TestACopyThatCannotBeScoredUnattendedKeepsItsCloneAndIsNamed(t *testing.T) {
	h, rec := stoppedInTheCheck(t)
	var clone string
	for name, m := range launchEnds(t, h, rec.RunID) {
		if m["state"] != "launched" {
			continue
		}
		// The kept trial it would be scored from is lost.
		delete(m, "trial")
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, raw, 0o600); err != nil {
			t.Fatal(err)
		}
		clone, _ = m["clone"].(string)
	}
	if clone == "" {
		t.Fatal("no copy is launched")
	}
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Again != 0 || len(r.Unscored) != 1 {
		t.Fatalf("the resumption makes %d tries again and holds %d unscored; want 0 and 1", r.Again, len(r.Unscored))
	}
	_, res, err := r.Start(context.Background(), r.Plan.Digest, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Unscored) != 1 || res.Unscored[0] != r.Unscored[0] || len(res.Scored) != 0 || len(res.Again) != 0 {
		t.Errorf("the resume left %v unscored, scored %v and made %v again; want the one copy unscored", res.Unscored, res.Scored, res.Again)
	}
	if _, err := os.Stat(clone); err != nil {
		t.Errorf("the unscored copy's clone is not kept: %v", err)
	}
	if got := len(trialsOf(t, h, rec.RunID)); got != 5 {
		t.Errorf("the resumed run holds %d trials; want 5, the sixth present and unscored", got)
	}
	if kept := r.KeptTries(res); kept != 5 {
		t.Errorf("%d tries are kept; want the 5 with a result", kept)
	}
}

// finishedWithOneCopyUnscored is a run resumed to its end whose one launched
// copy has then lost its trial, so that copy alone is left unscored. With
// keepTrial false the kept trial its score would be read from is lost as well.
func finishedWithOneCopyUnscored(t *testing.T, keepTrial bool) (Host, matrix.RunRecord, matrix.TrialKey) {
	t.Helper()
	h, rec := stoppedInTheCheck(t)
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Start(context.Background(), r.Plan.Digest, nil, nil); err != nil {
		t.Fatal(err)
	}
	key := r.Unscored[0]
	files, err := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", rec.RunID, "trials", key.Task, key.Cell, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("the trial of %s is not on record: %v", key, err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			Key struct{ Repeat int } `json:"key"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		if m.Key.Repeat == key.Repeat {
			if err := os.Remove(f); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, ok := trialsOf(t, h, rec.RunID)[key.String()]; ok {
		t.Fatalf("the trial of %s is still on record", key)
	}
	if !keepTrial {
		for name, m := range launchEnds(t, h, rec.RunID) {
			if m["state"] != "launched" {
				continue
			}
			delete(m, "trial")
			raw, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return h, rec, key
}

// A run whose only leftover is a copy a resume can score unattended is not
// finished: the resume that scores it is not refused.
func TestARunWhoseOnlyLeftoverIsAScorableCopyIsUnfinishedAndResumes(t *testing.T) {
	h, rec, key := finishedWithOneCopyUnscored(t, true)
	open, _, err := h.Unfinished(context.Background())
	if err != nil || len(open) != 1 || open[0].Run != rec.RunID {
		t.Fatalf("the unfinished runs are %+v (%v); want the run, its one copy unscored", open, err)
	}
	r, err := h.PrepareResume(context.Background(), rec.RunID)
	if err != nil {
		t.Fatalf("the resume of a run left with one scorable copy was refused: %v", err)
	}
	if len(r.Unscored) != 1 || r.Unscored[0] != key {
		t.Fatalf("the resumption holds %v unscored; want %s", r.Unscored, key)
	}
	if _, res, err := r.Start(context.Background(), r.Plan.Digest, nil, nil); err != nil {
		t.Fatal(err)
	} else if len(res.Scored)+len(res.Unscored) != 1 || len(res.Again) != 0 {
		t.Errorf("the resume scored %v, left %v and made %v again; want the one copy dealt with and none again", res.Scored, res.Unscored, res.Again)
	}
}

// A run whose only leftover is a copy no resume can score is finished, and the
// refusal says so in the matrix's words, naming the copy and no by-hand command
// an experiment's lab refuses.
func TestARunLeftOnlyWithAnUnscorableCopyIsFinishedAndTheRefusalNamesIt(t *testing.T) {
	h, rec, key := finishedWithOneCopyUnscored(t, false)
	_, err := h.PrepareResume(context.Background(), rec.RunID)
	if !errors.Is(err, ErrNothingToResume) {
		t.Fatalf("the resume ended with %v; want nothing to resume", err)
	}
	if !strings.Contains(err.Error(), key.String()) || !strings.Contains(err.Error(), "no resume can score") {
		t.Errorf("the refusal %q does not name the unscored copy %s and say no resume can score it", err, key)
	}
	if strings.Contains(err.Error(), "lab matrix copy") {
		t.Errorf("the refusal %q names the by-hand command an experiment's lab refuses", err)
	}
}

// A resume stopped while it scores an unscored copy has written (a trial may be
// half made, a copy made again) and says so: its record is handed to the caller
// as the run that began, so the stop is reported as a stopped resume and not as
// "nothing was started".
func TestAResumeStoppedWhileItScoresHasBegun(t *testing.T) {
	h, rec, hold, pids := stoppedInTheCheckHeld(t)
	before, err := os.ReadFile(pids)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hold, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	type ended struct {
		rec matrix.RunRecord
		err error
	}
	done := make(chan ended, 1)
	begun := make(chan matrix.RunRecord, 1)
	go func() {
		got, _, err := r.Start(ctx, r.Plan.Digest, func(rec matrix.RunRecord) { begun <- rec }, nil)
		done <- ended{got, err}
	}()
	waitUntil(t, 120*time.Second, "the resume's scoring check to be held at work", func() bool {
		now, err := os.ReadFile(pids)
		return err == nil && len(now) > len(before)
	})
	stop()
	var out ended
	select {
	case out = <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the resume did not end within a minute of its stop")
	}
	list, err := os.ReadFile(pids)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range strings.Fields(string(list)) {
		if pid, err := strconv.Atoi(f); err == nil {
			waitUntil(t, 20*time.Second, "the held check's process to be gone", func() bool { return syscall.Kill(pid, 0) != nil })
		}
	}
	if err := os.Remove(hold); err != nil {
		t.Fatal(err)
	}
	if out.err == nil {
		t.Fatal("the resume ended whole, with its check held")
	}
	if out.rec.RunID != rec.RunID {
		t.Errorf("the stopped resume answered the record of run %q; want %q, as one that began", out.rec.RunID, rec.RunID)
	}
	select {
	case <-begun:
	default:
		t.Error("the resume was never recorded as begun before it stopped in its scoring")
	}
}

// spentOf is what run's spending records count against its cap: each try's last
// word, spent where it says so and held where it does not.
func spentOf(t *testing.T, h Host, run string) float64 {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", run, "spending", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	last := map[string]float64{}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var s struct {
			Held  float64  `json:"held_usd"`
			Spent *float64 `json:"spent_usd"`
		}
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		id := strings.SplitN(filepath.Base(f), ".", 2)[0]
		if s.Spent != nil {
			last[id] = *s.Spent
		} else if _, seen := last[id]; !seen {
			last[id] = s.Held
		}
	}
	sum := 0.0
	for _, v := range last {
		sum += v
	}
	return sum
}

// The plan a resume shows says what is left under the cap, counted from the
// spending records, so the person is told it before the y.
func TestTheResumePlanShowsWhatIsLeftUnderTheCap(t *testing.T) {
	h, rec, _ := stoppedRun(t)
	standInRunner(t)
	spent := spentOf(t, h, rec.RunID)
	if spent == 0 {
		t.Fatal("the stopped run's records count nothing against its cap")
	}
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if r.Cap == nil || r.CapLeft == nil || r.Cap.Amount != 25 || r.CapLeft.Amount < 25-spent-0.001 || r.CapLeft.Amount > 25-spent+0.001 {
		t.Errorf("the plan says %v of %v is left; want %.2f of 25 (%.2f counted from the records)", r.CapLeft, r.Cap, 25-spent, spent)
	}
}

// A run whose records leave the cap unable to cover one copy of any metered cell
// with work left is refused by name before the y, as certain to fail: the
// remainder is what a try cut off before it reported its cost was counted at.
func TestAResumeTheCapCannotCoverIsRefusedByNameBeforeTheYes(t *testing.T) {
	h, rec, _ := stoppedRun(t)
	standInRunner(t)
	dir := filepath.Join(labs(t, h.Home)[0], "state", "matrix", rec.RunID, "spending")
	// A try cut off before it said what it spent, counted at all that it held.
	held := `{"schema_version":1,"run":"` + rec.RunID + `","what":"copy a/b/1","cell":"vendor-model","held_usd":25}`
	if err := os.WriteFile(filepath.Join(dir, "00000000deadbeef.held.json"), []byte(held), 0o600); err != nil {
		t.Fatal(err)
	}
	made := len(trialsOf(t, h, rec.RunID))
	_, err := h.PrepareResume(context.Background(), "")
	if !errors.Is(err, matrix.ErrCapSpent) {
		t.Fatalf("a resume the cap cannot cover ended with %v; want it refused for the cap", err)
	}
	for _, want := range []string{"vendor-other", "cap", "0.00"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not say %q: %v", want, err)
		}
	}
	if got := len(trialsOf(t, h, rec.RunID)); got != made {
		t.Errorf("a refused resume left %d trials where %d stood", got, made)
	}
}

// A change made while the plan screen is open is caught at the start: the plan
// is rebuilt under the run's lock, at the moment of the yes, and held to the one
// that was shown, as a start's is.
func TestAPlanChangedWhileTheScreenWasOpenIsRefusedAtTheYes(t *testing.T) {
	h, rec, _ := stoppedRun(t)
	standInRunner(t)
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	p := abcdhome.Path(h.Home, "config.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(raw), `"amount":25`, `"amount":5`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	made := len(trialsOf(t, h, rec.RunID))
	_, _, err = r.Start(context.Background(), r.Plan.Digest, nil, nil)
	if !errors.Is(err, matrix.ErrPlanChanged) || !strings.Contains(err.Error(), "the spending cap") {
		t.Fatalf("a start after the cap changed under the open screen ended with %v; want it refused naming the cap", err)
	}
	if got := len(trialsOf(t, h, rec.RunID)); got != made {
		t.Errorf("the refused start left %d trials where %d stood", got, made)
	}
	if again, _ := filepath.Glob(filepath.Join(labs(t, h.Home)[0], "state", "matrix", rec.RunID, "copies", "*", "*", "*.again*.json")); len(again) != 0 {
		t.Errorf("the refused start made copies again: %v", again)
	}
}

// An abcd killed outright (a kill, a power cut) after the alias and the clone of
// the next copy were made, and before that copy's hand-off was written, leaves a
// clone no record holds: the next resume makes the copy again in it, and the run
// is not left unresumable.
func TestAResumeAfterAKillBeforeTheHandOffWasWrittenMakesTheCopyAgain(t *testing.T) {
	h, rec, _ := stoppedRun(t)
	standInRunner(t)
	state := filepath.Join(labs(t, h.Home)[0], "state", "matrix", rec.RunID)
	begun, err := filepath.Glob(filepath.Join(state, "launches", "*", "*", "*.launching.json"))
	if err != nil || len(begun) == 0 {
		t.Fatalf("no copy was begun (%v)", err)
	}
	// The copy that was cut short: begun, and with no trial.
	var cut, cell, task, repeat string
	for _, b := range begun {
		parts := strings.Split(filepath.ToSlash(b), "/")
		n := len(parts)
		task, cell, repeat = parts[n-3], parts[n-2], strings.TrimSuffix(parts[n-1], ".launching.json")
		if _, err := os.Stat(filepath.Join(state, "trials", task, cell, repeat+".json")); err != nil {
			cut = b
			break
		}
	}
	if cut == "" {
		t.Fatal("no copy was cut short")
	}
	raw, err := os.ReadFile(filepath.Join(state, "copies", task, cell, repeat+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var first struct{ Clone string }
	if err := json.Unmarshal(raw, &first); err != nil {
		t.Fatal(err)
	}
	alias := "copy_" + strings.Repeat("ab", 16)
	leftover := filepath.Join(filepath.Dir(first.Clone), alias)
	if err := os.MkdirAll(leftover, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leftover, "left.txt"), []byte("what a killed abcd left\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(leftover) })
	rel := filepath.Join(state, "aliases", task, cell, repeat+".again1.json")
	if err := os.MkdirAll(filepath.Dir(rel), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rel, []byte(`{"schema_version":1,"alias":"`+alias+`"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := h.PrepareResume(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.Start(context.Background(), r.Plan.Digest, nil, nil); err != nil {
		t.Fatalf("a resume after a kill before the hand-off was written ended with %v; want it to make the copy again", err)
	}
	if got := len(trialsOf(t, h, rec.RunID)); got != 6 {
		t.Errorf("the resumed run holds %d trials; want all 6", got)
	}
	if _, err := os.Stat(filepath.Join(leftover, "left.txt")); err == nil {
		t.Error("what the killed abcd left in the clone was kept, not made again")
	}
}
