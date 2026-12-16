package matrix

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// The lanes a launch makes its copies in (spc-2612160118357936 step 2): one for
// every local model together and one for each remote route, each making its
// copies one after another, and the limit an experiment chose for each copy.

// laneLab is a lab whose run declares two local builders, one on OpenRouter
// and one on another remote provider, a task's copies of each waiting for
// their runner, with as many copies at once as concurrency.
func laneLab(t *testing.T, concurrency, repeats int, edits ...func(string) string) (*gittest.Repo, string, lab.Minted, RunRecord) {
	t.Helper()
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		decl := strings.Replace(`{
  "schema_version": 1,
  "name": "lanes",
  "tasks": [{"id": "feature-a", "kind": "code", "intent": "itd-2610161733316518"}],
  "builders": [
    {"id": "local-a", "route": "builder=runner:opencode@local/qwen"},
    {"id": "local-b", "route": "builder=runner:opencode@local/devstral"},
    {"id": "or-cheap", "route": "builder=runner:opencode@openrouter/vendor/model"},
    {"id": "or-dear", "route": "builder=runner:opencode@openrouter/vendor/other"},
    {"id": "direct", "route": "builder=runner:opencode@elsewhere/model"}
  ],
  "repeats": {"pilot": 3, "max": 20},
  "spend_cap": {"amount": 25, "unit": "usd"},
  "load_cap": 1,
  "concurrency": N
}`, "N", strconv.Itoa(concurrency), 1)
		for _, edit := range edits {
			decl = edit(decl)
		}
		in.Declaration = []byte(decl)
		local := func(cell, model string) CellPin {
			return CellPin{Cell: cell, Role: RoleBuilder, Source: SourceLocal, Runner: "opencode", Model: model, HarnessVersion: "1.2.3",
				LocalPin: &LocalPin{Runtime: "llama.cpp", RuntimeVersion: "b6000", WeightsSHA256: hex64("7"), Quantisation: "Q4_K_M"}}
		}
		router := func(cell, model string) CellPin {
			return CellPin{Cell: cell, Role: RoleBuilder, Source: SourceOpenRouter, Runner: "opencode", Model: model, HarnessVersion: "1.2.3",
				ProviderPin: &ProviderPin{Order: []string{"provider-a"}}}
		}
		in.Cells = []CellPin{local("local-a", "local/qwen"), local("local-b", "local/devstral"),
			router("or-cheap", "openrouter/vendor/model"), router("or-dear", "openrouter/vendor/other"),
			{Cell: "direct", Role: RoleBuilder, Source: SourceProvider, Runner: "opencode", Model: "elsewhere/model", HarnessVersion: "1.2.3"}}
	})
	for _, pin := range rec.Cells {
		for rep := 1; rep <= repeats; rep++ {
			awaitRunner(t, r, home, m, rec, TrialKey{Task: "feature-a", Cell: pin.Cell, Repeat: rep}, KindCode)
		}
	}
	return r, home, m, rec
}

// made is a cell whose runner makes its copy at once.
func made() *fakeCell {
	return &fakeCell{answer: madeReceipt, transcript: func(req runner.Request) string { return "read " + req.Brief + "\n" }}
}

// laneWatch counts the copies in flight in each lane and over the remote lanes
// together, as their runner would be at work.
type laneWatch struct {
	mu                    sync.Mutex
	now, peak             map[string]int
	remoteNow, remotePeak int
}

// cells is a launcher's configure: each copy is in flight for hold, then
// answers.
func (w *laneWatch) cells(hold time.Duration) func(CellPin) (cellDispatch, error) {
	w.now, w.peak = map[string]int{}, map[string]int{}
	return func(pin CellPin) (cellDispatch, error) {
		lane := strings.SplitN(pin.Model, "/", 2)[0]
		return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
			w.mu.Lock()
			w.now[lane]++
			w.peak[lane] = max(w.peak[lane], w.now[lane])
			if lane != "local" {
				w.remoteNow++
				w.remotePeak = max(w.remotePeak, w.remoteNow)
			}
			w.mu.Unlock()
			time.Sleep(hold)
			w.mu.Lock()
			w.now[lane]--
			if lane != "local" {
				w.remoteNow--
			}
			w.mu.Unlock()
			return made().dispatch(ctx, req, check)
		}, nil
	}
}

// TestNoTwoLocalCopiesRunAtOnceAtAnyConcurrency: however many copies the run
// lets run at once, the copies of its local models run one at a time, those of
// one model and those of two, and so do the copies of one remote route; the
// run's concurrency bounds the remote routes together.
func TestNoTwoLocalCopiesRunAtOnceAtAnyConcurrency(t *testing.T) {
	for _, concurrency := range []int{1, 2, 8} {
		r, home, m, rec := laneLab(t, concurrency, 2)
		w := &laneWatch{}
		l := testLauncher(r, home, m, nil)
		l.configure = w.cells(60 * time.Millisecond)
		res, err := l.launch(context.Background(), rec.RunID, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Copies) != 10 {
			t.Fatalf("concurrency %d: every copy is launched: %+v", concurrency, res.Copies)
		}
		for _, c := range res.Copies {
			if c.State != HandOffLaunched {
				t.Errorf("concurrency %d: copy %s was left %s: %s", concurrency, c.Key, c.State, c.Reason)
			}
		}
		for _, lane := range []string{"local", "openrouter", "elsewhere"} {
			if w.peak[lane] != 1 {
				t.Errorf("concurrency %d: %d copies of the lane %s ran at once", concurrency, w.peak[lane], lane)
			}
		}
		if w.remotePeak > concurrency {
			t.Errorf("%d remote copies ran at once; the run declares %d", w.remotePeak, concurrency)
		}
	}
}

// TestARemoteCopyStartsWhileALocalOneRuns: a local copy at work holds no remote
// one back, at a concurrency of one too, and two remote routes run beside each
// other where the run's concurrency lets them: each waits inside its runner
// for the others to be in theirs.
func TestARemoteCopyStartsWhileALocalOneRuns(t *testing.T) {
	for concurrency, meet := range map[int]int{1: 2, 2: 3} {
		r, home, m, rec := laneLab(t, concurrency, 1)
		var mu sync.Mutex
		in := map[string]bool{}
		met := make(chan struct{})
		l := testLauncher(r, home, m, nil)
		l.configure = func(pin CellPin) (cellDispatch, error) {
			lane := strings.SplitN(pin.Model, "/", 2)[0]
			return func(ctx context.Context, req runner.Request, check *copyCheck) (runner.Outcome, error) {
				mu.Lock()
				first := !in[lane]
				in[lane] = true
				if first && len(in) == meet {
					close(met)
				}
				waits := first && len(in) <= meet
				mu.Unlock()
				if waits {
					select {
					case <-met:
					case <-time.After(20 * time.Second):
						t.Errorf("concurrency %d: a copy of %s ran with no copy of %d lanes beside it", concurrency, pin.Cell, meet)
					}
				}
				return made().dispatch(ctx, req, check)
			}, nil
		}
		if _, err := l.launch(context.Background(), rec.RunID, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
}

// TestACopyPastItsLimitIsStoppedAndTheNextStarts: the limit an experiment chose
// ends the copy that reached it and no other. The copy is recorded as tried and
// not passed, its process is gone, and the next copy of its lane is made.
func TestACopyPastItsLimitIsStoppedAndTheNextStarts(t *testing.T) {
	// Priced, so what the stopped copy spent is known and holds back none.
	r, home, m, rec, _ := checkLab(t, func(in *runInputs) {
		in.Declaration = []byte(strings.Replace(string(in.Declaration), `"settings": {"temperature": 0.6}`,
			`"settings": {"temperature": 0.6}, "cost_per_copy": {"amount": 1, "unit": "usd"}`, 1))
	})
	slow, next := TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 1}, TrialKey{Task: "feature-a", Cell: "or-cheap", Repeat: 2}
	awaitRunner(t, r, home, m, rec, slow, KindCode)
	awaitRunner(t, r, home, m, rec, next, KindCode)
	logs := t.TempDir()
	ran := filepath.Join(logs, "first")
	quick := strings.TrimPrefix(fakeOpenCode(logs, string(madeReceipt), openCodeStream(t), 0), "#!/bin/sh\n")
	const unstopped = 300 * time.Second
	d := launchCell(t, home, fmt.Sprintf("#!/bin/sh\nif [ ! -e '%[1]s' ]; then echo $$ > '%[1]s'; exec /bin/sleep %[2]d; fi\n", ran, int(unstopped.Seconds()))+quick)
	l := testLauncher(r, home, m, d)
	l.limit = 3 * time.Second
	began := time.Now()
	res, err := l.launch(context.Background(), rec.RunID, nil, nil)
	if err != nil {
		t.Fatalf("a copy past its limit is the copy's, never the run's error: %v", err)
	}
	if err := testtiming.CutShort.Check(fmt.Sprintf("the launch, with a limit of %s a copy,", l.limit), time.Since(began), unstopped); err != nil {
		t.Error(err)
	}
	tr, ok := trialOf(t, r, m, rec, slow)
	if !ok || tr.Status != StatusFailed || !strings.Contains(tr.Reason, "within the time allowed") {
		t.Fatalf("the copy past its limit was tried and did not pass: %+v", tr)
	}
	if alive(readPid(t, ran)) {
		t.Error("the copy past its limit is still at work")
	}
	if len(res.Copies) != 2 || handOffNow(t, r, m, rec, next).State != HandOffLaunched || handOffNow(t, r, m, rec, next).Trial == nil {
		t.Fatalf("the next copy is made: %+v", res.Copies)
	}
}

// TestTheLimitIsTheExperimentsAndARunByHandKeepsItsRunners: each copy of an
// experiment's run carries the limit the person chose, and a copy of a run the
// lab's own verbs launch carries none, so its runner's own limit holds.
func TestTheLimitIsTheExperimentsAndARunByHandKeepsItsRunners(t *testing.T) {
	for block, want := range map[string]time.Duration{
		``: 0,
		`, "experiment": {"limit_minutes": 90, "metrics": []}`: 90 * time.Minute,
	} {
		r, home, m, rec := laneLab(t, 2, 1, func(d string) string {
			return strings.Replace(d, `"concurrency": 2`, `"concurrency": 2`+block, 1)
		})
		f := made()
		if _, err := testLauncher(r, home, m, f.dispatch).launch(context.Background(), rec.RunID, nil, nil); err != nil {
			t.Fatal(err)
		}
		if len(f.reqs) != 5 {
			t.Fatalf("%d copies were dispatched, want 5", len(f.reqs))
		}
		for _, req := range f.reqs {
			if req.Timeout != want {
				t.Errorf("with the block %q a copy may run for %s, want %s", block, req.Timeout, want)
			}
		}
	}
}
