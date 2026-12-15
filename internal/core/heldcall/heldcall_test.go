package heldcall

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// now is the injected clock every scan in this file reads against.
var now = time.Date(2026, 12, 1, 14, 0, 0, 0, time.UTC)

// call is one Bash tool_use line of an assistant turn, started at.
func call(id, command string, at time.Time, background bool) string {
	input := map[string]any{"command": command, "description": "a step"}
	if background {
		input["run_in_background"] = true
	}
	line, _ := json.Marshal(map[string]any{
		"type": "assistant", "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"role": "assistant", "content": []any{
			map[string]any{"type": "tool_use", "id": id, "name": "Bash", "input": input},
		}},
	})
	return string(line)
}

// result is the tool_result line that answers the call id.
func result(id string, at time.Time) string {
	line, _ := json.Marshal(map[string]any{
		"type": "user", "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "tool_result", "tool_use_id": id, "content": "ok"},
		}},
	})
	return string(line)
}

// session makes a session directory whose subagents/ holds one transcript per
// name, each the lines given, and returns the session directory.
func session(t *testing.T, files map[string][]string) string {
	t.Helper()
	dir := t.TempDir()
	sub := filepath.Join(dir, SubagentsDir)
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, lines := range files {
		p := filepath.Join(sub, name)
		if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now.Add(-time.Minute), now.Add(-time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func scan(t *testing.T, dir string) Report {
	t.Helper()
	r, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter})
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	return r
}

// A foreground shell call with no result for longer than the threshold is
// reported, naming the agent, its start, its age and its command.
func TestHeldCallOlderThanTheThresholdIsReported(t *testing.T) {
	started := now.Add(-3*time.Hour - 29*time.Minute)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {call("toolu_1", "rm -rf build", started, false)}})
	r := scan(t, dir)
	if len(r.Holds) != 1 {
		t.Fatalf("want one hold, got %+v", r.Holds)
	}
	h := r.Holds[0]
	if h.Agent != "agent-a1.jsonl" || h.ToolUseID != "toolu_1" || h.Command != "rm -rf build" || !h.Started.Equal(started) {
		t.Errorf("the hold names the wrong call: %+v", h)
	}
	if h.Age != 3*time.Hour+29*time.Minute || h.AgeSeconds != int64(h.Age/time.Second) {
		t.Errorf("age %v (%d s), want 3h29m", h.Age, h.AgeSeconds)
	}
	if r.Read != 1 {
		t.Errorf("files read %d, want 1", r.Read)
	}
}

// A call answered by its result is not held, and a copy of the call written
// after its result does not bring it back.
func TestHeldCallWithAResultIsNotReported(t *testing.T) {
	at := now.Add(-time.Hour)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		call("toolu_1", "go test ./...", at, false),
		result("toolu_1", at.Add(time.Minute)),
		call("toolu_1", "go test ./...", at, false),
	}})
	if r := scan(t, dir); len(r.Holds) != 0 {
		t.Fatalf("an answered call was reported: %+v", r.Holds)
	}
}

// A call run in the background has no result until it ends, whenever that is,
// so it is never held.
func TestHeldCallInTheBackgroundIsNotReported(t *testing.T) {
	dir := session(t, map[string][]string{"agent-a1.jsonl": {call("toolu_1", "make preflight", now.Add(-time.Hour), true)}})
	if r := scan(t, dir); len(r.Holds) != 0 {
		t.Fatalf("a background call was reported: %+v", r.Holds)
	}
}

// A call younger than the threshold may still be running, so it is not held.
func TestHeldCallYoungerThanTheThresholdIsNotReported(t *testing.T) {
	dir := session(t, map[string][]string{"agent-a1.jsonl": {call("toolu_1", "go vet ./...", now.Add(-DefaultAfter+time.Second), false)}})
	if r := scan(t, dir); len(r.Holds) != 0 {
		t.Fatalf("a call inside the threshold was reported: %+v", r.Holds)
	}
}

// A line that does not decode is passed over and counted, and the lines
// around it are still read.
func TestHeldMalformedLineIsSkipped(t *testing.T) {
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		`{"type":"assistant","message":{"content":[{"type":"tool_use"`,
		call("toolu_2", "sleep 1", now.Add(-time.Hour), false),
	}})
	r := scan(t, dir)
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_2" {
		t.Fatalf("the line after a malformed one was not read: %+v", r.Holds)
	}
	if r.MalformedLines != 1 {
		t.Errorf("malformed lines %d, want 1", r.MalformedLines)
	}
}

// A transcript not written to in the last day is skipped unread and counted.
func TestHeldStaleFileIsSkipped(t *testing.T) {
	dir := session(t, map[string][]string{"agent-old.jsonl": {call("toolu_1", "true", now.Add(-48*time.Hour), false)}})
	p := filepath.Join(dir, SubagentsDir, "agent-old.jsonl")
	old := now.Add(-FreshWithin - time.Minute)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	r := scan(t, dir)
	if len(r.Holds) != 0 || r.Stale != 1 || r.Read != 0 {
		t.Fatalf("a stale file was read: holds %+v, stale %d, read %d", r.Holds, r.Stale, r.Read)
	}
}

// A transcript over the byte cap is read from its last MaxBytes only, where a
// hold is, and the report names it as capped.
func TestHeldByteCapIsHonoured(t *testing.T) {
	filler := result("toolu_none", now.Add(-2*time.Hour))
	lines := []string{call("toolu_early", "echo early", now.Add(-2*time.Hour), false)}
	for range 50 {
		lines = append(lines, filler)
	}
	lines = append(lines, call("toolu_late", "echo late", now.Add(-time.Hour), false))
	dir := session(t, map[string][]string{"agent-big.jsonl": lines})
	limit := int64(len(filler)+1)*10 + int64(len(lines[len(lines)-1])+1)
	r, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter, MaxBytes: limit})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Capped) != 1 || r.Capped[0] != "agent-big.jsonl" {
		t.Errorf("capped %v, want the big file named", r.Capped)
	}
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_late" {
		t.Fatalf("want the hold in the tail alone, got %+v", r.Holds)
	}
}

// A transcript that is a link to a file outside the directory is never
// followed: it is named as skipped and its content is not read.
func TestHeldSymlinkOutsideIsNotFollowed(t *testing.T) {
	dir := session(t, map[string][]string{})
	outside := filepath.Join(t.TempDir(), "elsewhere.jsonl")
	if err := os.WriteFile(outside, []byte(call("toolu_x", "cat secrets", now.Add(-time.Hour), false)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, SubagentsDir, "agent-link.jsonl")); err != nil {
		t.Fatal(err)
	}
	r := scan(t, dir)
	if len(r.Holds) != 0 || r.Read != 0 {
		t.Fatalf("a link was followed: holds %+v, read %d", r.Holds, r.Read)
	}
	if len(r.Skipped) != 1 || r.Skipped[0].File != "agent-link.jsonl" {
		t.Errorf("the link is not named as skipped: %+v", r.Skipped)
	}
}

// A subagents directory that is itself a link is refused, never followed.
func TestHeldSymlinkedSubagentsDirectoryIsRefused(t *testing.T) {
	dir := t.TempDir()
	target := session(t, map[string][]string{"agent-a1.jsonl": {call("toolu_1", "true", now.Add(-time.Hour), false)}})
	if err := os.Symlink(filepath.Join(target, SubagentsDir), filepath.Join(dir, SubagentsDir)); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter}); err == nil {
		t.Fatal("a linked subagents directory was read")
	}
}

// A session with no subagents directory yet holds nothing, and says so.
func TestHeldNoSubagentsDirectoryIsNoHold(t *testing.T) {
	r := scan(t, t.TempDir())
	if !r.NoSubagents || len(r.Holds) != 0 {
		t.Fatalf("want no subagents and no hold, got %+v", r)
	}
}

// A threshold at or below the host's own limit for a foreground call is
// refused: a call still running could be reported.
func TestHeldThresholdBelowTheFloorIsRefused(t *testing.T) {
	for _, d := range []time.Duration{0, time.Minute, HostForegroundLimit, Floor - time.Second} {
		if err := CheckAfter(d); !errors.Is(err, ErrBelowFloor) {
			t.Errorf("CheckAfter(%v) = %v, want ErrBelowFloor", d, err)
		}
		if _, err := Scan(Options{SessionDir: t.TempDir(), Now: now, After: d}); !errors.Is(err, ErrBelowFloor) {
			t.Errorf("Scan with After %v = %v, want ErrBelowFloor", d, err)
		}
	}
	if err := CheckAfter(Floor); err != nil {
		t.Errorf("CheckAfter(Floor) = %v", err)
	}
	if Floor <= HostForegroundLimit {
		t.Errorf("the floor %v does not sit above the host's limit %v", Floor, HostForegroundLimit)
	}
}

// A long command is clipped to CommandMax bytes of valid text, and says so.
func TestHeldLongCommandIsClipped(t *testing.T) {
	long := strings.Repeat("é", CommandMax)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {call("toolu_1", long, now.Add(-time.Hour), false)}})
	r := scan(t, dir)
	if len(r.Holds) != 1 {
		t.Fatalf("holds %+v", r.Holds)
	}
	h := r.Holds[0]
	if !h.CommandClipped || len(h.Command) > CommandMax || !strings.HasPrefix(long, h.Command) {
		t.Errorf("the command was not clipped to %d bytes of valid text: %d bytes, clipped %v", CommandMax, len(h.Command), h.CommandClipped)
	}
}

// A session directory that does not exist is an error, never an empty report.
func TestHeldMissingSessionDirectoryIsAnError(t *testing.T) {
	if _, err := Scan(Options{SessionDir: filepath.Join(t.TempDir(), "absent"), Now: now, After: DefaultAfter}); err == nil {
		t.Fatal("a missing session directory read as no hold")
	}
}
