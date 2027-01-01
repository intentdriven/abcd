//go:build unix

package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// reported runs recorded through a spend tap in pieces of size bytes, as a
// harness's output arrives.
func reported(recorded string, size int, read func([]byte, bool) (SpendReport, bool)) []SpendReport {
	var got []SpendReport
	tap := newSpendTap(&SpendMeter{Report: func(r SpendReport) { got = append(got, r) }}, read)
	for piece := range slices.Chunk([]byte(recorded), size) {
		_, _ = tap.Write(piece)
	}
	tap.Close()
	_, _ = tap.Write([]byte(recorded))
	return got
}

func recording(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestEachHarnessesCostIsReadAsItReportsIt: opencode's as each step of its
// recorded run ends, claude's once from its recorded run's result, whatever
// pieces the output arrives in; a step that cannot be read says so, work at a
// cost of zero is told from none, and a failed session's zero says nothing.
func TestEachHarnessesCostIsReadAsItReportsIt(t *testing.T) {
	open := recording(t, "opencode-run-1.18.31.jsonl")
	step := func(part string) string { return `{"type":"step_finish","sessionID":"s","part":{` + part + `}}` + "\n" }
	result := func(rest string) string { return `{"type":"result","subtype":"success",` + rest + "}\n" }
	const unread, unpriced = "unread", "unpriced"
	for _, tc := range []struct {
		name, out string
		read      func([]byte, bool) (SpendReport, bool)
		want      []any
	}{
		{"opencode's recorded run", open, openCodeSpend, []any{0.0012, 0.0008}},
		{"opencode's recorded run, its first step cut short", strings.Replace(open, `"cost":0.0012`, `"cost":`, 1), openCodeSpend, []any{unread, 0.0008}},
		{"opencode's recorded run, its first step naming no cost", strings.Replace(open, `"cost":0.0012,`, ``, 1), openCodeSpend, []any{unread, 0.0008}},
		{"a step's cost below zero", step(`"cost":-1`), openCodeSpend, []any{unread}},
		{"a step too long to read", `{"type":"step_finish","x":"` + strings.Repeat("a", spendMaxLine) + `","part":{"cost":1}}` + "\n", openCodeSpend, []any{unread}},
		{"a tool's output too long to read", `{"type":"tool_use","x":"` + strings.Repeat("a", spendMaxLine) + `"}` + "\n", openCodeSpend, nil},
		{"a line that is no event", "not an event\n", openCodeSpend, nil},
		{"a step with tokens at a cost of zero", step(`"cost":0,"tokens":{"input":10,"output":0}`), openCodeSpend, []any{unpriced}},
		{"a step at a cost of zero that names no tokens", step(`"cost":0`), openCodeSpend, []any{unpriced}},
		{"a step with no tokens at a cost of zero", step(`"cost":0,"tokens":{"input":0,"output":0}`), openCodeSpend, []any{0.0}},
		{"a last line with no end", strings.TrimRight(step(`"cost":2,"tokens":{"input":1}`), "\n"), openCodeSpend, []any{2.0}},
		{"claude's recorded run", recording(t, "claude-stream-2.1.302.jsonl"), claudeSpend, []any{0.0038804800000000004}},
		{"claude's result naming no cost", result(`"is_error":false`), claudeSpend, nil},
		{"claude's result at a cost of zero", result(`"total_cost_usd":0,"usage":{"input_tokens":5}`), claudeSpend, []any{unpriced}},
		{"claude's session crashed", result(`"is_error":true,"total_cost_usd":0`), claudeSpend, nil},
		{"claude's session failed having spent", result(`"is_error":true,"total_cost_usd":1.5`), claudeSpend, []any{1.5}},
	} {
		size := 7
		if len(tc.out) > 1<<20 {
			size = 1 << 16
		}
		var got []any
		for _, r := range reported(tc.out, size, tc.read) {
			switch {
			case r.Unread:
				got = append(got, unread)
			case r.Unpriced:
				got = append(got, unpriced)
			default:
				got = append(got, r.Cost)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: reported %v, want %v", tc.name, got, tc.want)
		}
	}
}

// harnessAt puts a fake program named harness on PATH and returns a request for
// it. The program answers what opencode is asked of its permission rules before
// a run, so script is the run alone.
func harnessAt(t *testing.T, harness, script string) Request {
	t.Helper()
	f := newFake(t, "ok")
	if err := os.WriteFile(filepath.Join(f.bin, harness), []byte("#!/bin/sh\n"+
		`if [ "$1" = debug ]; then echo '{"permission":[{"permission":"*","pattern":"*","action":"allow"}]}'; exit 0; fi`+"\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", f.bin+":/usr/bin:/bin")
	return f.request("ruthless-reviewer")
}

// TestClaudeIsHandedItsSpendingLimit: the limit reaches claude as its own flag,
// and only where a launch names one; a run that stopped at it is no failure of
// its model's, and reports what it spent.
func TestClaudeIsHandedItsSpendingLimit(t *testing.T) {
	logs := t.TempDir()
	req := harnessAt(t, "claude", `for a in "$@"; do echo "$a"; done > '`+logs+`/args'
echo '{"type":"system","subtype":"init","session_id":"s","model":"claude-opus-5-5"}'
echo '{"type":"result","subtype":"error_max_budget_usd","is_error":true,"session_id":"s","total_cost_usd":4.6,"usage":{"input_tokens":5,"output_tokens":9}}'
exit 1
`)
	limited := func() bool {
		raw, err := os.ReadFile(filepath.Join(logs, "args"))
		if err != nil {
			t.Fatal(err)
		}
		return slices.Contains(strings.Split(string(raw), "\n"), "--max-budget-usd=4.5")
	}
	if _, _, err := unfencedClaude("").Run(context.Background(), req); err == nil || errors.Is(err, ErrSpendCap) {
		t.Errorf("a run handed no limit = %v", err)
	}
	if limited() {
		t.Error("a launch that names no limit hands claude one")
	}
	began, spent := false, 0.0
	req.Spend = &SpendMeter{Budget: 4.5, Started: func() { began = true }, Report: func(r SpendReport) { spent = r.Cost }}
	_, _, err := unfencedClaude("").Run(context.Background(), req)
	var fl *Failure
	if !errors.As(err, &fl) || !errors.Is(err, ErrSpendCap) || fl.NotRun() != NotRunCap || !fl.Began() {
		t.Fatalf("a run that stopped at its limit = %v; want it ended by the cap and not its model's failure", err)
	}
	// A limit of the launch's own, less than what was left of the run's cap, is
	// one the model was tried against and did not finish within.
	req.Spend.Own, req.Spend.BudgetIs = true, "its own limit, five times its declared price"
	_, _, err = unfencedClaude("").Run(context.Background(), req)
	var own *Failure
	if !errors.As(err, &own) || errors.Is(err, ErrSpendCap) || own.NotRun() != "" || !strings.Contains(own.Detail, "its own limit") {
		t.Errorf("a run that stopped at its own limit = %v; want the model's failure, saying whose limit", err)
	}
	if !limited() || !began || spent != 4.6 {
		t.Errorf("handed its limit %v, started %v, and %v reported; want 4.6", limited(), began, spent)
	}
}

// TestALaunchEndedOverItsSpendingSaysSo: a launch whose context is cancelled
// over what it spends is ended in its middle and says why, and no other stop
// reads as one.
func TestALaunchEndedOverItsSpendingSaysSo(t *testing.T) {
	for _, over := range []bool{true, false} {
		ctx, end := context.WithCancelCause(context.Background())
		stop := time.AfterFunc(300*time.Millisecond, func() {
			if over {
				end(&SpendStop{Why: "the cap was reached"})
				return
			}
			end(nil)
		})
		l := defaultLauncher()
		_, err := l.run(ctx, OpenCode, "/bin/sh", []string{"-c", "exec sleep 60"}, nil, t.TempDir(), time.Minute)
		stop.Stop()
		end(nil)
		var fl *Failure
		if !errors.As(err, &fl) || !errors.Is(err, ErrKilled) {
			t.Fatalf("a launch stopped = %v; want it killed", err)
		}
		if errors.Is(err, ErrSpendCap) != over || strings.Contains(fl.Detail, "the cap was reached") != over || (fl.NotRun() == NotRunCap) != over {
			t.Errorf("stopped over its spending %v, it reads %v (%q)", over, err, fl.NotRun())
		}
	}
}

// TestALaunchWhoseSpendingHasEndedIsNotStarted: a launch asked for after its
// run's cap was reached starts no harness, and says the cap is why.
func TestALaunchWhoseSpendingHasEndedIsNotStarted(t *testing.T) {
	ctx, end := context.WithCancelCause(context.Background())
	end(&SpendStop{Why: "the cap was reached"})
	dir := t.TempDir()
	_, err := defaultLauncher().run(ctx, OpenCode, "/bin/sh", []string{"-c", "echo > started; exec sleep 60"}, nil, dir, time.Minute)
	var fl *Failure
	if !errors.As(err, &fl) || !errors.Is(err, ErrNotStarted) || fl.NotRun() != NotRunCap || fl.Began() || !strings.Contains(fl.Detail, "the cap was reached") {
		t.Errorf("a launch after the cap = %v; want it not started, over the cap", err)
	}
	time.Sleep(200 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
		t.Error("its harness was started")
	}
}

// TestALaunchEndedOverItsSpendingHadBegunOnlyWhereItsModelWasAtWork: a launch
// ended over the cap reads as begun where its harness showed the model at work,
// a step not yet finished included, and not where it had only started itself,
// since what is said of its model is what was seen.
func TestALaunchEndedOverItsSpendingHadBegunOnlyWhereItsModelWasAtWork(t *testing.T) {
	const start = `{"type":"system","subtype":"init","session_id":"s","model":"claude-opus-5-5"}`
	for _, tc := range []struct {
		name, harness, said string
		began               bool
	}{
		{"opencode that said nothing yet", OpenCode, "", false},
		{"opencode in its first step", OpenCode, `{"type":"step_start","sessionID":"ses_1","part":{"type":"step-start"}}`, true},
		{"opencode after a step it reported no tokens of", OpenCode, `{"type":"step_finish","sessionID":"ses_1","part":{"type":"step-finish"}}`, true},
		{"claude that only started", Claude, start, false},
		{"claude thinking", Claude, start + "\n" + `{"type":"system","subtype":"thinking_tokens","session_id":"s"}`, true},
		{"claude that said something", Claude, start + "\n" + `{"type":"assistant","session_id":"s","message":{"content":[{"type":"text","text":"I will"}]}}`, true},
		{"claude waiting on a rate limit once it had worked", Claude, start + "\n" + `{"type":"assistant","session_id":"s","message":{"content":[],"usage":{"input_tokens":5,"output_tokens":9}}}` +
			"\n" + `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","rateLimitType":"five_hour"}}`, true},
		{"claude whose login was refused", Claude, start + "\n" + `{"type":"assistant","session_id":"s","error":"authentication_failed","message":{"content":[]}}`, false},
		{"claude refused by its service", Claude, start + "\n" + `{"type":"assistant","session_id":"s","error":"server_error","message":{"content":[]}}`, false},
	} {
		dir := t.TempDir()
		req := harnessAt(t, tc.harness, "cat <<'EOF'\n"+tc.said+"\nEOF\n: > '"+dir+"/said'\nexec sleep 60\n")
		ctx, end := context.WithCancelCause(context.Background())
		go func() {
			for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if _, err := os.Stat(filepath.Join(dir, "said")); err == nil {
					break
				}
			}
			end(&SpendStop{Why: "the cap was reached"})
		}()
		req.Spend = &SpendMeter{Report: func(SpendReport) {}}
		var r Runner = newOpenCode("")
		if tc.harness == Claude {
			r = unfencedClaude("")
		}
		_, _, err := r.Run(ctx, req)
		end(nil)
		var fl *Failure
		if !errors.As(err, &fl) || fl.NotRun() != NotRunCap {
			t.Errorf("%s = %v; want it ended over the cap", tc.name, err)
			continue
		}
		if fl.Began() != tc.began {
			t.Errorf("%s reads as begun %v, want %v", tc.name, fl.Began(), tc.began)
		}
	}
}

// TestARunnerSaysHowItReportsItsCost: both runners abcd ships can be held to a
// spending cap, and one it does not know cannot.
func TestARunnerSaysHowItReportsItsCost(t *testing.T) {
	for name, want := range map[string]CostReport{OpenCode: CostByStep, Claude: CostAtEnd, Host: "", "another": ""} {
		if got := CostReportOf(name); got != want {
			t.Errorf("%s reports its cost %q, want %q", name, got, want)
		}
	}
}
