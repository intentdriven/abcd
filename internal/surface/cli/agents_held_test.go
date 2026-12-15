package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/heldcall"
)

// heldLine is one transcript line: a Bash call, or with result set the result
// that answers it.
func heldLine(t *testing.T, id, command string, at time.Time, result bool) string {
	t.Helper()
	item := map[string]any{"type": "tool_use", "id": id, "name": "Bash", "input": map[string]any{"command": command}}
	kind := "assistant"
	if result {
		item, kind = map[string]any{"type": "tool_result", "tool_use_id": id, "content": "ok"}, "user"
	}
	line, err := json.Marshal(map[string]any{"type": kind, "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"role": kind, "content": []any{item}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

// heldWorld is a session directory whose one sub-agent transcript holds lines,
// a clock fixed at now and a sleep that fails the test if it is ever reached;
// it returns the session directory and the transcript's path.
func heldWorld(t *testing.T, now time.Time, lines ...string) (string, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	sub := filepath.Join(dir, heldcall.SubagentsDir)
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(sub, "agent-a1.jsonl")
	if err := os.WriteFile(p, []byte(strings.Join(lines, "")), 0o600); err != nil {
		t.Fatal(err)
	}
	clock, sleep := heldClock, heldSleep
	t.Cleanup(func() { heldClock, heldSleep = clock, sleep })
	heldClock = func() time.Time { return now }
	heldSleep = func(context.Context, time.Duration) error {
		t.Fatal("the verb waited, and only --watch waits")
		return nil
	}
	return dir, p
}

// Bare, with no session directory named, the verb refuses rather than guess
// whose transcripts to read.
func TestAgentsHeldBareRefuses(t *testing.T) {
	now := time.Now().UTC()
	heldWorld(t, now)
	code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held")
	if code != 2 {
		t.Fatalf("exit %d, want 2\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	if !strings.Contains(errOut, "--session-dir") {
		t.Errorf("the refusal does not name --session-dir: %s", errOut)
	}
}

// Named a session directory, the verb reports a held call, its agent, age and
// command, made terminal-safe, and exits 1; --json carries the same.
func TestAgentsHeldReportsAHold(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir, _ := heldWorld(t, now, heldLine(t, "toolu_1", "rm -rf build\x1b[2J", now.Add(-3*time.Hour-29*time.Minute), false))
	code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	for _, want := range []string{"abcd agents held", "agent-a1.jsonl", "3h29m", "rm -rf build?[2J"} {
		if !strings.Contains(out, want) {
			t.Errorf("the report does not say %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b") {
		t.Errorf("the report carries a raw escape:\n%q", out)
	}
	code, js, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--json")
	if code != 1 {
		t.Fatalf("--json: exit %d, stderr %s", code, errOut)
	}
	var doc struct {
		AfterSeconds int64 `json:"after_seconds"`
		Holds        []struct {
			Agent      string `json:"agent"`
			Command    string `json:"command"`
			AgeSeconds int64  `json:"age_seconds"`
		} `json:"holds"`
	}
	if err := json.Unmarshal([]byte(js), &doc); err != nil {
		t.Fatalf("--json does not parse: %v\n%s", err, js)
	}
	if len(doc.Holds) != 1 || doc.Holds[0].Agent != "agent-a1.jsonl" || doc.Holds[0].AgeSeconds != 3*3600+29*60 ||
		doc.Holds[0].Command != "rm -rf build?[2J" || doc.AfterSeconds != 12*60 {
		t.Errorf("--json says %+v", doc)
	}
}

// A session with nothing held exits 0 and says so.
func TestAgentsHeldNothingHeldExitsZero(t *testing.T) {
	now := time.Now().UTC()
	at := now.Add(-time.Hour)
	dir, _ := heldWorld(t, now, heldLine(t, "toolu_1", "go test", at, false), heldLine(t, "toolu_1", "", at.Add(time.Minute), true))
	code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir)
	if code != 0 {
		t.Fatalf("exit %d, want 0\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	if !strings.Contains(out, "No call held") {
		t.Errorf("the report does not say nothing is held:\n%s", out)
	}
}

// A threshold at or under the host's own limit is refused with the reason.
func TestAgentsHeldAfterBelowTheFloorRefuses(t *testing.T) {
	now := time.Now().UTC()
	dir, _ := heldWorld(t, now)
	for _, after := range []string{"5m", "10m", "0s"} {
		code, _, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--after", after)
		if code != 2 || !strings.Contains(errOut, "10m") {
			t.Errorf("--after %s: exit %d, stderr %s; want 2 naming the host's 10m limit", after, code, errOut)
		}
	}
}

// --watch polls until a hold it has not reported appears, then reports it and
// exits 1; the poll and the clock are the test's, so nothing sleeps.
func TestAgentsHeldWatchExitsOnTheFirstNewHold(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir, _ := heldWorld(t, now, heldLine(t, "toolu_1", "go vet ./...", now.Add(-time.Minute), false))
	polls := 0
	var waited []time.Duration
	heldSleep = func(_ context.Context, d time.Duration) error {
		polls++
		waited = append(waited, d)
		switch polls {
		case 1:
			// Time passes and the call stays unanswered: it is held now.
			heldClock = func() time.Time { return now.Add(20 * time.Minute) }
		case 5:
			return errors.New("the watch did not stop on the hold")
		}
		return nil
	}
	code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--watch", "--poll", "30s")
	if code != 1 {
		t.Fatalf("exit %d, want 1 after %d polls\nstdout: %s\nstderr: %s", code, polls, out, errOut)
	}
	if polls != 1 || waited[0] != 30*time.Second {
		t.Errorf("polled %d times (%v), want once for 30s", polls, waited)
	}
	if !strings.Contains(out, "go vet ./...") || !strings.Contains(out, "21m") {
		t.Errorf("the watch does not report the hold:\n%s", out)
	}
}
