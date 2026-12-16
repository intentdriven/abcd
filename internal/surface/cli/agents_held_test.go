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

// defaultHeldSleep is the verb's own wait, kept before any test replaces it.
var defaultHeldSleep = heldSleep

// heldAppend adds lines to a transcript, as a sub-agent writing on does.
func heldAppend(t *testing.T, path string, lines ...string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(strings.Join(lines, "")); err != nil {
		t.Fatal(err)
	}
}

// Each refusal carries its registered code, and a --poll under the floor is
// refused as a --after under it is.
func TestAgentsHeldRefusalsCarryTheirCodes(t *testing.T) {
	now := time.Now().UTC()
	dir, _ := heldWorld(t, now)
	for _, tc := range []struct {
		args []string
		code string
	}{
		{[]string{"agents", "held"}, "agents/held-no-session"},
		{[]string{"agents", "held", "--session-dir", dir, "--after", "5m"}, "agents/held-below-floor"},
		{[]string{"agents", "held", "--session-dir", dir, "--watch", "--poll", "10s"}, "agents/held-poll-too-short"},
		{[]string{"agents", "held", "--session-dir", filepath.Join(dir, "absent")}, "agents/held-unreadable"},
	} {
		code, _, errOut := reserveRun(t, t.TempDir(), tc.args...)
		if code != 2 || !strings.Contains(errOut, tc.code) {
			t.Errorf("%v: exit %d, stderr %s; want 2 carrying %s", tc.args, code, errOut, tc.code)
		}
	}
}

// Each hold names its call's id, and --skip leaves a named call out: bare, a
// session whose only hold is skipped exits 0, and a watch re-armed with the
// call it already reported skipped waits for the next.
func TestAgentsHeldSkipLeavesANamedCallOut(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	dir, transcript := heldWorld(t, now, heldLine(t, "toolu_1", "make preflight", now.Add(-time.Hour), false))
	code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir)
	if code != 1 || !strings.Contains(out, "toolu_1") {
		t.Fatalf("exit %d; the report does not name the call's id:\n%s\n%s", code, out, errOut)
	}
	if code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--skip", "toolu_1"); code != 0 {
		t.Fatalf("--skip: exit %d, want 0\n%s\n%s", code, out, errOut)
	}
	polls := 0
	heldSleep = func(context.Context, time.Duration) error {
		polls++
		if polls == 1 {
			heldAppend(t, transcript, heldLine(t, "toolu_2", "go vet ./...", now.Add(-30*time.Minute), false))
			return nil
		}
		return errors.New("the watch did not stop on the new hold")
	}
	code, out, errOut = reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--watch", "--poll", "30s", "--skip", "toolu_1")
	if code != 1 || polls != 1 {
		t.Fatalf("exit %d after %d polls, want 1 after 1\nstdout: %s\nstderr: %s", code, polls, out, errOut)
	}
	if !strings.Contains(out, "toolu_2") || strings.Contains(out, "toolu_1") {
		t.Errorf("the watch reports the skipped call, or not the new one:\n%s", out)
	}
}

// A read that fails during a watch is refused, not waited past.
func TestAgentsHeldWatchScanErrorRefuses(t *testing.T) {
	now := time.Now().UTC()
	dir, _ := heldWorld(t, now, heldLine(t, "toolu_1", "true", now.Add(-time.Minute), false))
	heldSleep = func(context.Context, time.Duration) error { return os.RemoveAll(dir) }
	code, _, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--watch", "--poll", "30s")
	if code != 2 || !strings.Contains(errOut, "agents/held-unreadable") {
		t.Fatalf("exit %d, stderr %s; want 2 carrying agents/held-unreadable", code, errOut)
	}
}

// A cancelled wait ends at once, and a watch whose wait ends so is refused.
func TestAgentsHeldCancelledSleepStopsTheWatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() { done <- defaultHeldSleep(ctx, time.Hour) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("a cancelled wait returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a cancelled wait did not return")
	}
	now := time.Now().UTC()
	dir, _ := heldWorld(t, now, heldLine(t, "toolu_1", "true", now.Add(-time.Minute), false))
	heldSleep = func(context.Context, time.Duration) error { return context.Canceled }
	code, _, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--watch", "--poll", "30s")
	if code != 2 || !strings.Contains(errOut, "agents/held-watch-stopped") {
		t.Fatalf("exit %d, stderr %s; want 2 carrying agents/held-watch-stopped", code, errOut)
	}
}

// A timestamp whose offset the JSON encoder cannot write still yields a
// document.
func TestAgentsHeldJSONWithAnOutOfRangeOffset(t *testing.T) {
	now := time.Now().UTC()
	line := `{"type":"assistant","timestamp":"2026-12-01T00:00:00+24:00","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"true"}}]}}` + "\n"
	dir, _ := heldWorld(t, now, line)
	code, js, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--json")
	var doc struct {
		Holds []struct {
			Started string `json:"started"`
		} `json:"holds"`
	}
	if code != 1 || json.Unmarshal([]byte(js), &doc) != nil || len(doc.Holds) != 1 || doc.Holds[0].Started != "2026-11-30T00:00:00Z" {
		t.Fatalf("exit %d, want 1 and a document holding the call started 2026-11-30T00:00:00Z\nstdout: %s\nstderr: %s", code, js, errOut)
	}
}

// A year-0000 timestamp that UTC moves to year -1 still yields a document,
// its call counted as malformed.
func TestAgentsHeldJSONWithAYearZeroTimestamp(t *testing.T) {
	now := time.Now().UTC()
	line := `{"type":"assistant","timestamp":"0000-01-01T00:00:00+01:00","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"true"}}]}}` + "\n"
	dir, _ := heldWorld(t, now, line)
	code, js, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--json")
	var doc struct {
		Holds     []json.RawMessage `json:"holds"`
		Malformed int               `json:"malformed_lines"`
	}
	if code != 0 || json.Unmarshal([]byte(js), &doc) != nil || len(doc.Holds) != 0 || doc.Malformed != 1 {
		t.Fatalf("exit %d, want 0 and a document with no hold and one malformed line\nstdout: %s\nstderr: %s", code, js, errOut)
	}
}

// An id clipped and made safe for printing is skipped by the form printed.
func TestAgentsHeldSkipTakesThePrintedID(t *testing.T) {
	now := time.Now().UTC()
	raw := "toolu_\u202e" + strings.Repeat("y", 191)
	dir, _ := heldWorld(t, now, heldLine(t, raw, "true", now.Add(-time.Hour), false))
	_, js, _ := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--json")
	var doc struct {
		Holds []struct {
			ID string `json:"tool_use_id"`
		} `json:"holds"`
	}
	if json.Unmarshal([]byte(js), &doc) != nil || len(doc.Holds) != 1 {
		t.Fatalf("no hold to skip: %s", js)
	}
	if code, out, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--skip", doc.Holds[0].ID); code != 0 {
		t.Fatalf("--skip with the printed id: exit %d\n%s\n%s", code, out, errOut)
	}
}

// An id with runes the renderer redraws (a no-break space, an ideographic
// space, a private-use rune, doubled spaces) is skipped by the form the plain
// report draws.
func TestAgentsHeldSkipTakesTheIDTheReportDraws(t *testing.T) {
	now := time.Now().UTC()
	raw := "toolu_a  b c　de;$f"
	dir, _ := heldWorld(t, now, heldLine(t, raw, "true", now.Add(-time.Hour), false))
	_, out, _ := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir)
	drawn := ""
	for _, l := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(l), "id "); ok {
			drawn = rest
		}
	}
	if drawn == "" {
		t.Fatalf("no id line in the report:\n%s", out)
	}
	if code, o, e := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--skip", drawn); code != 0 {
		t.Fatalf("--skip %q, the id as drawn: exit %d\n%s\n%s", drawn, code, o, e)
	}
}

// With nothing held, the plain sub-line names the skipped calls first, in the
// right number, and fits the width uncut.
func TestAgentsHeldSubLineNamesSkippedFirstUncut(t *testing.T) {
	for _, tc := range []struct {
		stale, skipped int
		want           []string
	}{
		{3, 2, []string{"2 held calls skipped", "3 day-old transcripts"}},
		{1, 1, []string{"1 held call skipped", "1 day-old transcript"}},
		{12, 12, []string{"12 held calls skipped", "12 day-old transcripts"}},
	} {
		o := heldOutput{SessionDir: "/s", Report: heldcall.Report{Read: 1, Stale: tc.stale, HoldsSkipped: tc.skipped}}
		var b strings.Builder
		writeSummary(&b, heldSummary(o, heldcall.DefaultAfter), false)
		out := b.String()
		if strings.Contains(out, "…") {
			t.Errorf("the sub-line is cut:\n%s", out)
		}
		first := strings.Index(out, tc.want[0])
		second := strings.Index(out, tc.want[1])
		if first < 0 || second < 0 || first > second {
			t.Errorf("want %q before %q:\n%s", tc.want[0], tc.want[1], out)
		}
	}
}

// --json makes every name and id from the transcripts terminal-safe, and
// clips an oversized id.
func TestAgentsHeldJSONSanitisesNamesAndIDs(t *testing.T) {
	now := time.Now().UTC()
	longID := "toolu_" + strings.Repeat("x", 300) + "‮"
	dir, _ := heldWorld(t, now)
	sub := filepath.Join(dir, "subagents")
	if err := os.WriteFile(filepath.Join(sub, "agent-‮evil.jsonl"), []byte(heldLine(t, longID, "true", now.Add(-time.Hour), false)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(sub, "agent-a1.jsonl"), filepath.Join(sub, "link-‮\u0085.jsonl")); err != nil {
		t.Fatal(err)
	}
	code, js, errOut := reserveRun(t, t.TempDir(), "agents", "held", "--session-dir", dir, "--json")
	if code != 1 {
		t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, js, errOut)
	}
	var doc struct {
		Holds []struct {
			Agent     string `json:"agent"`
			ToolUseID string `json:"tool_use_id"`
		} `json:"holds"`
		Skipped []struct {
			File string `json:"file"`
			Why  string `json:"why"`
		} `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(js), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Holds) != 1 || len(doc.Skipped) != 1 {
		t.Fatalf("want one hold and one skipped file, got %+v", doc)
	}
	for _, s := range []string{doc.Holds[0].Agent, doc.Holds[0].ToolUseID, doc.Skipped[0].File, doc.Skipped[0].Why} {
		if strings.ContainsAny(s, "‮\u0085") {
			t.Errorf("a raw bidi or C1 rune reached --json: %q", s)
		}
	}
	if n := len(doc.Holds[0].ToolUseID); n > heldcall.IDMax {
		t.Errorf("the id is %d bytes, over %d", n, heldcall.IDMax)
	}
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
