package matrix

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// An experiment's launch asks its own reviews (spc-2612160118357936 step 14).

const (
	localBuilderCells   = `{"id": "local-a", "route": "builder=runner:opencode@local/qwen"}, {"id": "local-b", "route": "builder=runner:opencode@local/devstral"}`
	meteredBuilderCell  = `{"id": "or-cheap", "route": "builder=runner:opencode@openrouter/vendor/model", "cost_per_copy": {"amount": 1, "unit": "usd"}}`
	meteredReviewerCell = `"reviewers": [{"id": "reads", "route": "reviewer=runner:claude@paid/judge", "cost_per_copy": {"amount": 0.02, "unit": "usd"}}],`
)

// reviewLab is an experiment's run of two code tasks scored by the declared
// check, each builder's repeats copies of both waiting for their runner.
func reviewLab(t *testing.T, builders, reviewers, spendCap string, repeats int) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("no /bin/sh")
	}
	decl := `{
  "schema_version": 1,
  "name": "reviews",
  "tasks": [{"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"}, {"id": "feature-b", "kind": "code", "intent": "itd-2612141509467149"}],
  "builders": [` + builders + `],
  ` + reviewers + `
  "repeats": {"pilot": ` + strconv.Itoa(repeats) + `, "max": ` + strconv.Itoa(repeats) + `, "quick_look": true},
  "spend_cap": {"amount": ` + spendCap + `, "unit": "usd"},
  "load_cap": 1,
  "concurrency": 2,
  "experiment": {"limit_minutes": 60, "metrics": [], "check": ["/bin/sh", "scripts/check.sh"]}
}`
	local := func(cell, model string) CellPin {
		return CellPin{Cell: cell, Role: RoleBuilder, Source: SourceLocal, Runner: "opencode", Model: model, HarnessVersion: "1.2.3",
			LocalPin: &LocalPin{Runtime: "llama.cpp", RuntimeVersion: "b6000", WeightsSHA256: hex64("7"), Quantisation: "Q4_K_M"}}
	}
	r, home, m, rec, _ := checkLabWith(t, checkedFiles("/bin/sh", "scripts/check.sh"), func(in *runInputs) {
		in.Declaration = []byte(decl)
		in.Cells = nil
		for _, pin := range []CellPin{local("local-a", "local/qwen"), local("local-b", "local/devstral"),
			{Cell: "or-cheap", Role: RoleBuilder, Source: SourceOpenRouter, Runner: "opencode", Model: "openrouter/vendor/model", HarnessVersion: "1.2.3",
				ProviderPin: &ProviderPin{Order: []string{"provider-a"}}},
			{Cell: "reads", Role: RoleReviewer, Source: SourceProvider, Runner: "claude", Model: "paid/judge", HarnessVersion: "1.2.3"}} {
			if strings.Contains(decl, `"id": "`+pin.Cell+`"`) {
				in.Cells = append(in.Cells, pin)
			}
		}
	})
	for _, pin := range rec.Cells {
		for rep := 1; pin.Role == RoleBuilder && rep <= repeats; rep++ {
			for _, task := range []string{"feature-a", "feature-b"} {
				awaitRunner(t, r, home, m, rec, TrialKey{Task: task, Cell: pin.Cell, Repeat: rep}, KindCode)
			}
		}
	}
	return r, home, m, rec
}

// copyAt is the copy whose clone is at dir.
func copyAt(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord) func(dir string) TrialKey {
	t.Helper()
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	handed, err := readHandOffs(proc, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	at := map[string]TrialKey{}
	for _, h := range handed {
		at[h.Clone] = h.Key
	}
	return func(dir string) TrialKey {
		k, ok := at[dir]
		if !ok {
			t.Errorf("a copy is made in %s, which is no clone of the run", dir)
		}
		return k
	}
}

// building is a launcher's configure: edit changes each copy's clone before its
// builder says it made it, and the reviewer answers from judge.
func building(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord, judge cellDispatch, edit func(ctx context.Context, key TrialKey, clone string)) func(CellPin) (cellDispatch, error) {
	keyOf := copyAt(t, r, m, rec)
	return func(pin CellPin) (cellDispatch, error) {
		if pin.Role == RoleReviewer {
			return judge, nil
		}
		return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			edit(ctx, keyOf(req.Dir), req.Dir)
			return made().dispatch(ctx, req, check)
		}, nil
	}
}

// askedOf is task's review as it was drawn.
func askedOf(t *testing.T, r *gittest.Repo, m lab.Minted, rec RunRecord, task string) reviewAsked {
	t.Helper()
	proc, err := lab.OpenProcedure(r.Root(), m.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Close()
	a, drawn, err := readAsked(proc, rec.RunID, task)
	if err != nil || !drawn {
		t.Fatalf("the review of %s is not drawn: %v", task, err)
	}
	return a
}

func write(t *testing.T, dir, name, text string) {
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
		t.Error(err)
	}
}

// TestAnExperimentAsksItsReviewsItself: one launch ends with every copy of
// every task read once, and nothing a reviewer was handed names the builder,
// though each builder wrote where it ran into its change. A second launch asks
// nothing again.
func TestAnExperimentAsksItsReviewsItself(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 2)
	c := &reviewerCell{}
	l := testLauncher(r, home, m, nil)
	var mu sync.Mutex
	var clones []string
	l.configure = building(t, r, m, rec, c.dispatch, func(_ context.Context, key TrialKey, clone string) {
		write(t, clone, "made.md", "made in "+clone+"\n")
		mu.Lock()
		defer mu.Unlock()
		clones = append(clones, clone)
	})
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Copies) != 8 || len(res.Judges) != 8 || len(res.Undrawn) != 0 {
		t.Fatalf("the launch made %d copies and asked %+v (undrawn %+v); want eight of each", len(res.Copies), res.Judges, res.Undrawn)
	}
	for _, j := range res.Judges {
		if j.State != JudgeAnswered {
			t.Errorf("the reading %+v; want it answered", j)
		}
	}
	for _, task := range []string{"feature-a", "feature-b"} {
		a := askedOf(t, r, m, rec, task)
		if len(a.Copies) != 4 || len(a.Apart) != 0 {
			t.Errorf("the review of %s asks about %+v, apart %+v; want its four copies", task, a.Copies, a.Apart)
		}
		for _, req := range a.Requests {
			for _, name := range append([]string{"local-a", "local-b", "qwen", "devstral", "opencode", rec.RunID}, clones...) {
				if strings.Contains(req, name) {
					t.Errorf("a request names %s:\n%s", name, req)
				}
			}
			if !strings.Contains(req, redactedMark) {
				t.Errorf("a request does not show the line that named its clone:\n%s", req)
			}
		}
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	for _, cr := range rep.Code {
		if len(cr.Reviewers) != 1 || cr.Reviewers[0].Unanswered != 0 {
			t.Errorf("the report of %s holds the reviewers %+v; want reads, with nothing unanswered", cr.Task, cr.Reviewers)
		}
	}
	again, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil || len(again.Judges) != 0 || len(c.reqs) != 8 {
		t.Errorf("a second launch asked %+v (%v); want nothing", again.Judges, err)
	}
}

// TestATasksReviewIsAskedWhileAnothersTryRuns: a task's review does not wait
// for the other task's tries.
func TestATasksReviewIsAskedWhileAnothersTryRuns(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	c := &reviewerCell{}
	read := make(chan struct{}, 4)
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
		out, err := c.dispatch(ctx, req, check)
		read <- struct{}{}
		return out, err
	}, func(_ context.Context, key TrialKey, clone string) {
		write(t, clone, "made.md", "made\n")
		if key != (TrialKey{Task: "feature-b", Cell: "local-b", Repeat: 1}) {
			return
		}
		select {
		case <-read:
		case <-time.After(20 * time.Second):
			t.Error("no copy of feature-a is read while the last try of feature-b runs")
		}
	})
	if res, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil || len(res.Judges) != 4 {
		t.Fatalf("the launch asked %+v, %v; want four readings", res.Judges, err)
	}
}

// TestNoReadingStartsBeforeTheLastMeteredTryIsIn: a reading holds what is left
// of the cap, so none starts while a metered try is still to be made, though
// another task's are all in.
func TestNoReadingStartsBeforeTheLastMeteredTryIsIn(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells+", "+meteredBuilderCell, meteredReviewerCell, "25", 1)
	c := &reviewerCell{}
	var mu sync.Mutex
	ended := map[string]int{}
	metered := false
	early := make(chan struct{}, 1)
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
		mu.Lock()
		if !metered {
			t.Error("a copy is read while a metered try is still to be made")
			select {
			case early <- struct{}{}:
			default:
			}
		}
		mu.Unlock()
		return c.dispatch(ctx, req, check)
	}, func(_ context.Context, key TrialKey, clone string) {
		write(t, clone, "made.md", "made\n")
		last := key == (TrialKey{Task: "feature-b", Cell: "or-cheap", Repeat: 1})
		for deadline := time.Now().Add(20 * time.Second); last && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			mu.Lock()
			n := ended["feature-a"]
			mu.Unlock()
			if n == 3 {
				// Every try of feature-a is made: once scored, its review would
				// be drawn and asked.
				select {
				case <-early:
				case <-time.After(4 * time.Second):
				}
				break
			}
		}
		mu.Lock()
		defer mu.Unlock()
		ended[key.Task]++
		metered = metered || last
	})
	if res, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil || len(res.Judges) != 6 || res.CapReached {
		t.Fatalf("the launch asked %+v, %v; want six readings inside the cap", res.Judges, err)
	}
}

// TestAReviewerThatFailsOnOneCopyReadsTheRest: the copy it failed on is named
// with why, in the report and beside the builder's figures, and so is one no
// request can be made for.
func TestAReviewerThatFailsOnOneCopyReadsTheRest(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	failing := TrialKey{Task: "feature-a", Cell: "local-a", Repeat: 1}
	secret := TrialKey{Task: "feature-b", Cell: "local-b", Repeat: 1}
	c := &reviewerCell{}
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
		if brief, err := os.ReadFile(req.Brief); err == nil && strings.Contains(string(brief), "the awkward one") {
			c.bad = briefLabel.FindString(string(brief))
		}
		out, err := c.dispatch(ctx, req, check)
		if out.Failure != nil {
			// What it cost is read from its harness, whatever it answered.
			out.Failure.Used = &runner.Spend{Cost: &oracle.Cost{Amount: 0.02, Unit: oracle.CostUSD}}
		}
		return out, err
	}, func(_ context.Context, key TrialKey, clone string) {
		text := "made\n"
		switch key {
		case failing:
			text = "the awkward one\n"
		case secret:
			text = "token = " + syntheticToken(7) + "\n"
		}
		write(t, clone, "made.md", text)
	})
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	states := map[JudgeState]int{}
	for _, j := range res.Judges {
		states[j.State]++
	}
	if states[JudgeAnswered] != 2 || states[JudgeFailed] != 1 || len(res.Judges) != 3 || len(res.Undrawn) != 0 {
		t.Fatalf("the readings are %+v, undrawn %+v; want two answered and one failed", res.Judges, res.Undrawn)
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	said := strings.Join(rep.Limitations, "\n")
	for _, want := range []string{"the reviewer reads gave no verdict on the copy of feature-a on local-a (repeat 1)",
		"no reviewer was asked about the copy of feature-b on local-b (repeat 1)"} {
		if !strings.Contains(said, want) {
			t.Errorf("the report does not say %q:\n%s", want, said)
		}
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, res)
	if err != nil {
		t.Fatal(err)
	}
	if f.Read != 2 || len(f.Builders) != 2 {
		t.Fatalf("the findings = %+v; want two tries read", f)
	}
	for i, want := range []TrialKey{failing, secret} {
		b := f.Builders[i]
		if b.Read != 1 || b.NoDefect != 0 || len(b.Unread) != 1 || b.Unread[0].Key != want || b.Unread[0].Reason == "" {
			t.Errorf("%s's findings = %+v; want %s unread, with why", b.Cell, b, want)
		}
	}
}

// TestARunWithNothingToReviewEndsAndSaysSo: every builder changed nothing, so
// the launch ends without its reviewer, each try named with why.
func TestARunWithNothingToReviewEndsAndSaysSo(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	c := &reviewerCell{}
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, c.dispatch, func(context.Context, TrialKey, string) {})
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil || len(res.Judges) != 0 || len(c.reqs) != 0 || len(res.Undrawn) != 0 {
		t.Fatalf("the launch = %+v, %v; want it ended with nothing asked", res, err)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, res)
	if err != nil {
		t.Fatal(err)
	}
	if !f.Reviewed || f.Read != 0 {
		t.Errorf("the findings say reviewed %v, read %d; want a reviewer that read nothing", f.Reviewed, f.Read)
	}
	for _, b := range f.Builders {
		if b.Tried != 2 || len(b.NothingToRead) != 2 || b.NothingToRead[0].Reason == "" || len(b.Unread) != 0 {
			t.Errorf("%s's findings = %+v; want two tries with nothing to read, saying why", b.Cell, b)
		}
	}
}

// TestARunWithNoReviewerEndsWithNoReviewAsked: and its report says nobody read
// the copies.
func TestARunWithNoReviewerEndsWithNoReviewAsked(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, "", "25", 1)
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, nil, func(_ context.Context, _ TrialKey, clone string) { write(t, clone, "made.md", "made\n") })
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil || len(res.Judges) != 0 || len(res.Undrawn) != 0 {
		t.Fatalf("the launch = %+v, %v; want it ended with no review", res, err)
	}
	rep, err := BuildReport(r.Root(), m.ID, rec.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if said := strings.Join(rep.Limitations, "\n"); strings.Count(said, "the run has no reviewer, so nobody read the copies") != 2 {
		t.Errorf("the report does not say each task went unread:\n%s", said)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, res)
	if err != nil || f.Reviewed || f.Read != 0 || len(f.Builders[0].Unread)+len(f.Builders[0].NothingToRead) != 0 {
		t.Errorf("the findings = %+v, %v; want a run with no reviewer and no try called unread", f, err)
	}
}

// TestReadingsAreHeldToTheCap: a reading the cap's remainder does not cover is
// not asked, the launch says the cap was reached, and the copy is named.
func TestReadingsAreHeldToTheCap(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "0.03", 1)
	c := &reviewerCell{}
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, c.dispatch, func(_ context.Context, _ TrialKey, clone string) { write(t, clone, "made.md", "made\n") })
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	held := 0
	for _, j := range res.Judges {
		if j.State == JudgeHeld {
			held++
		}
	}
	if len(c.reqs) != 1 || held != 3 || len(res.Judges) != 4 || !res.CapReached {
		t.Fatalf("%d readings asked, of %+v, cap reached %v; want one asked, three held, each named once", len(c.reqs), res.Judges, res.CapReached)
	}
	f, err := ReadFindings(r.Root(), m.ID, rec.RunID, res)
	if err != nil || !f.CapReached || f.Read != 1 {
		t.Fatalf("the findings = %+v, %v; want the cap reached and one try read", f, err)
	}
	unread := append(f.Builders[0].Unread, f.Builders[1].Unread...)
	if len(unread) != 3 || !strings.Contains(unread[0].Reason, "cap") {
		t.Errorf("the unread tries = %+v; want three, held by the cap", unread)
	}
}

// TestAnInterruptDuringAReviewLeavesNothingRunning: the reviewer's harness and
// its child are gone once the launch has returned.
func TestAnInterruptDuringAReviewLeavesNothingRunning(t *testing.T) {
	r, home, m, rec := reviewLab(t, localBuilderCells, meteredReviewerCell, "25", 1)
	dir := t.TempDir()
	judge := claudeCell(t, home, atWork(dir))
	l := testLauncher(r, home, m, nil)
	l.configure = building(t, r, m, rec, judge, func(_ context.Context, _ TrialKey, clone string) { write(t, clone, "made.md", "made\n") })
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		for deadline := time.Now().Add(60 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if raw, err := os.ReadFile(filepath.Join(dir, "harness")); err == nil && strings.HasSuffix(string(raw), "\n") {
				break
			}
		}
		stop()
	}()
	if _, err := l.launch(ctx, rec.RunID, nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("an interrupted launch = %v; want the interrupt", err)
	}
	for _, who := range []string{"harness", "child"} {
		pid := readPid(t, filepath.Join(dir, who))
		for deadline := time.Now().Add(10 * time.Second); alive(pid) && time.Now().Before(deadline); {
			time.Sleep(20 * time.Millisecond)
		}
		if alive(pid) {
			t.Errorf("the reviewer's %s (pid %d) outlived the interrupt", who, pid)
		}
	}
}
