package heldcall

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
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
	// The cap lands seven bytes into a filler line, so the read starts mid-line
	// and that partial line must be passed over, not counted as malformed.
	limit := int64(len(filler)+1)*10 + int64(len(lines[len(lines)-1])+1) + int64(len(filler)+1) - 7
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
	if r.MalformedLines != 0 {
		t.Errorf("the line the cap cut was read as malformed (%d); it is passed over", r.MalformedLines)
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

// A long command is clipped to CommandMax bytes of valid text, and says so;
// the cut lands inside a two-byte rune, so the clip steps back to its start.
func TestHeldLongCommandIsClipped(t *testing.T) {
	long := "a" + strings.Repeat("é", CommandMax)
	if utf8.RuneStart(long[CommandMax]) {
		t.Fatal("the fixture's cut does not land inside a rune")
	}
	dir := session(t, map[string][]string{"agent-a1.jsonl": {call("toolu_1", long, now.Add(-time.Hour), false)}})
	r := scan(t, dir)
	if len(r.Holds) != 1 {
		t.Fatalf("holds %+v", r.Holds)
	}
	h := r.Holds[0]
	if !h.CommandClipped || len(h.Command) != CommandMax-1 || !utf8.ValidString(h.Command) || !strings.HasPrefix(long, h.Command) {
		t.Errorf("the command was not clipped back to %d bytes of valid text: %d bytes, valid %v, clipped %v",
			CommandMax-1, len(h.Command), utf8.ValidString(h.Command), h.CommandClipped)
	}
}

// turn is one assistant line making several tool calls at once.
func turn(at time.Time, items ...map[string]any) string {
	content := make([]any, len(items))
	for i, it := range items {
		content[i] = it
	}
	line, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"role": "assistant", "content": content}})
	return string(line)
}

func use(id, tool string, input map[string]any) map[string]any {
	return map[string]any{"type": "tool_use", "id": id, "name": tool, "input": input}
}

// A call queued behind a sibling in the same turn only begins when the sibling
// ends, so its age runs from the sibling's result, not from the turn.
func TestHeldQueuedCallStartsWhenItsSiblingEnds(t *testing.T) {
	t0 := now.Add(-20 * time.Minute)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		turn(t0, use("toolu_1", "Bash", map[string]any{"command": "go test ./..."}), use("toolu_2", "Bash", map[string]any{"command": "go vet ./..."})),
		result("toolu_1", t0.Add(7*time.Minute)),
	}})
	r, err := Scan(Options{SessionDir: dir, Now: t0.Add(12 * time.Minute), After: DefaultAfter})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Holds) != 0 {
		t.Fatalf("at minute 12 a call that began at minute 7 was reported: %+v", r.Holds)
	}
	r, err = Scan(Options{SessionDir: dir, Now: t0.Add(20 * time.Minute), After: DefaultAfter})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_2" || !r.Holds[0].Started.Equal(t0.Add(7*time.Minute)) || r.Holds[0].Age != 13*time.Minute {
		t.Fatalf("at minute 20 want toolu_2 held 13m from minute 7, got %+v", r.Holds)
	}
}

// A file tool waiting on a permission question holds as a shell call does and
// is reported with its tool and file; the agent tool and a server's tools can
// run long, so they are never held.
func TestHeldFileToolsAreTrackedAndLongRunnersAreNot(t *testing.T) {
	at := now.Add(-time.Hour)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		turn(at, use("toolu_e", "Edit", map[string]any{"file_path": "/w/a.go"})),
		turn(at.Add(time.Second), use("toolu_w", "Write", map[string]any{"file_path": "/w/b.go"})),
		turn(at.Add(2*time.Second), use("toolu_n", "NotebookEdit", map[string]any{"notebook_path": "/w/c.ipynb"})),
		turn(at.Add(3*time.Second), use("toolu_a", "Agent", map[string]any{"prompt": "x"})),
		turn(at.Add(4*time.Second), use("toolu_t", "Task", map[string]any{"prompt": "x"})),
		turn(at.Add(5*time.Second), use("toolu_m", "mcp__server__tool", map[string]any{})),
	}})
	r := scan(t, dir)
	got := map[string]string{}
	for _, h := range r.Holds {
		got[h.ToolUseID] = h.Tool + " " + h.Command
	}
	want := map[string]string{"toolu_e": "Edit /w/a.go", "toolu_w": "Write /w/b.go", "toolu_n": "NotebookEdit /w/c.ipynb"}
	if len(got) != len(want) {
		t.Fatalf("held %v, want %v", got, want)
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s: got %q, want %q", id, got[id], w)
		}
	}
}

// A call the host copies into a later line before its result is one call,
// not two.
func TestHeldCallCopiedBeforeItsResultIsOneHold(t *testing.T) {
	at := now.Add(-time.Hour)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		call("toolu_1", "make build", at, false),
		call("toolu_1", "make build", at.Add(time.Minute), false),
	}})
	r := scan(t, dir)
	if len(r.Holds) != 1 || !r.Holds[0].Started.Equal(at) {
		t.Fatalf("want one hold from the first line, got %+v", r.Holds)
	}
}

// A timestamp with a zone offset is read as the instant it names, and held in
// UTC; an offset the JSON encoder cannot write is held in UTC too.
func TestHeldTimestampWithAZoneOffset(t *testing.T) {
	for _, stamp := range []string{"2026-12-01T12:00:00+01:00", "2026-12-01T00:00:00+24:00"} {
		line := `{"type":"assistant","timestamp":"` + stamp + `","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"true"}}]}}`
		dir := session(t, map[string][]string{"agent-a1.jsonl": {line}})
		r := scan(t, dir)
		if len(r.Holds) != 1 {
			t.Fatalf("%s: holds %+v", stamp, r.Holds)
		}
		want, _ := time.Parse(time.RFC3339, stamp)
		h := r.Holds[0]
		if !h.Started.Equal(want) || h.Started.Location() != time.UTC {
			t.Errorf("%s: started %v, want %v in UTC", stamp, h.Started, want.UTC())
		}
		if _, err := json.Marshal(r); err != nil {
			t.Errorf("%s: the report does not encode: %v", stamp, err)
		}
	}
}

// A held agent writes nothing, so its transcript goes a day untouched: its
// tail is still read, and a call left unanswered there is reported. A stale
// transcript whose calls are all answered holds nothing.
func TestHeldStaleFileTailIsStillRead(t *testing.T) {
	started := now.Add(-30 * time.Hour)
	dir := session(t, map[string][]string{
		"agent-held.jsonl": {call("toolu_h", "rm -rf build", started, false)},
		"agent-done.jsonl": {call("toolu_d", "true", started, false), result("toolu_d", started.Add(time.Second))},
	})
	old := now.Add(-FreshWithin - time.Hour)
	for _, name := range []string{"agent-held.jsonl", "agent-done.jsonl"} {
		if err := os.Chtimes(filepath.Join(dir, SubagentsDir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	r := scan(t, dir)
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_h" {
		t.Fatalf("want the stale file's unanswered call held, got %+v", r.Holds)
	}
	if r.Stale != 2 {
		t.Errorf("stale %d, want both files read from their tail", r.Stale)
	}
}

// A stale transcript is read from its last StaleTailBytes, widened back until
// the read holds its last call, and never past MaxBytes.
func TestHeldStaleFileReadWidensToItsLastCallWithinTheCap(t *testing.T) {
	filler := result("toolu_none", now.Add(-40*time.Hour))
	lines := []string{call("toolu_early", "echo early", now.Add(-40*time.Hour), false)}
	for len(strings.Join(lines, "\n")) < 3*StaleTailBytes {
		lines = append(lines, filler)
	}
	dir := session(t, map[string][]string{"agent-old.jsonl": lines})
	old := now.Add(-FreshWithin - time.Hour)
	if err := os.Chtimes(filepath.Join(dir, SubagentsDir, "agent-old.jsonl"), old, old); err != nil {
		t.Fatal(err)
	}
	if r := scan(t, dir); len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_early" {
		t.Fatalf("the read did not widen back to the last call: %+v", r.Holds)
	}
	r, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter, MaxBytes: 2 * StaleTailBytes})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Holds) != 0 {
		t.Fatalf("the widened read passed MaxBytes: %+v", r.Holds)
	}
}

// staleSession is session with every transcript's mtime a day and an hour
// old.
func staleSession(t *testing.T, files map[string][]string) string {
	t.Helper()
	dir := session(t, files)
	old := now.Add(-FreshWithin - time.Hour)
	for name := range files {
		if err := os.Chtimes(filepath.Join(dir, SubagentsDir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A held Write carries its whole content on its line, so a day-old
// transcript's tail can land inside it: the read widens back to the line's
// start rather than drop it.
func TestHeldStaleWriteLongerThanTheTailIsReported(t *testing.T) {
	at := now.Add(-25 * time.Hour)
	dir := staleSession(t, map[string][]string{"agent-w.jsonl": {
		turn(at, use("toolu_w", "Write", map[string]any{"file_path": "/w/big.txt", "content": strings.Repeat("x", 70<<10)})),
	}})
	if r := scan(t, dir); len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_w" {
		t.Fatalf("a held Write longer than the tail was missed: %+v", r.Holds)
	}
}

// A held shell call followed by a long queued Write of the same turn, both a
// day old: the read widens past the Write, and the shell call is held.
func TestHeldStaleCallBehindALongQueuedWriteIsReported(t *testing.T) {
	at := now.Add(-25 * time.Hour)
	dir := staleSession(t, map[string][]string{"agent-q.jsonl": {
		turnID("msg_1", at, use("toolu_b", "Bash", map[string]any{"command": "make preflight"})),
		turnID("msg_1", at, use("toolu_w", "Write", map[string]any{"file_path": "/w/big.txt", "content": strings.Repeat("x", 80<<10)})),
	}})
	r := scan(t, dir)
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_b" {
		t.Fatalf("want the shell call held and the Write queued behind it, got %+v", r.Holds)
	}
}

// A read whose cut lands exactly on a line's start keeps that line.
func TestHeldCutOnALineStartKeepsTheLine(t *testing.T) {
	first := call("toolu_a", "true", now.Add(-time.Hour), false)
	last := call("toolu_z", "echo last", now.Add(-time.Hour), false)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {first, last}})
	r, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter, MaxBytes: int64(len(last) + 1)})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_z" {
		t.Fatalf("the line the cut began on was dropped: %+v", r.Holds)
	}
}

// turnID is turn with the host's message id, which every line of one turn
// carries.
func turnID(id string, at time.Time, items ...map[string]any) string {
	content := make([]any, len(items))
	for i, it := range items {
		content[i] = it
	}
	line, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"id": id, "role": "assistant", "content": content}})
	return string(line)
}

// A tracked call queued behind an untracked one of the same turn that has
// not answered has not begun, so it is not held.
func TestHeldCallBehindAnOpenUntrackedSiblingIsNotHeld(t *testing.T) {
	t0 := now.Add(-15 * time.Minute)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		turn(t0, use("toolu_m", "mcp__x__y", map[string]any{}), use("toolu_b", "Bash", map[string]any{"command": "go test ./..."})),
	}})
	if r := scan(t, dir); len(r.Holds) != 0 {
		t.Fatalf("a call queued behind an open server call was held: %+v", r.Holds)
	}
}

// A timestamp whose instant falls outside years 0 to 9999 in UTC cannot be
// written as JSON: its call is dropped and counted as malformed.
func TestHeldTimestampOutsideTheEncodableYearsIsMalformed(t *testing.T) {
	line := `{"type":"assistant","timestamp":"0000-01-01T00:00:00+01:00","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Bash","input":{"command":"true"}}]}}`
	dir := session(t, map[string][]string{"agent-a1.jsonl": {line}})
	r := scan(t, dir)
	if len(r.Holds) != 0 || r.MalformedLines != 1 {
		t.Fatalf("holds %+v, malformed %d; want none and 1", r.Holds, r.MalformedLines)
	}
	if _, err := json.Marshal(r); err != nil {
		t.Fatalf("the report does not encode: %v", err)
	}
}

// A hold carries the id in the form it is printed, clipped and made
// terminal-safe, and that form skips it.
func TestHeldSkipMatchesThePrintedID(t *testing.T) {
	raw := "toolu_‮" + strings.Repeat("y", 191)
	dir := session(t, map[string][]string{"agent-a1.jsonl": {call(raw, "true", now.Add(-time.Hour), false)}})
	r := scan(t, dir)
	if len(r.Holds) != 1 {
		t.Fatalf("holds %+v", r.Holds)
	}
	printed := r.Holds[0].ToolUseID
	if printed != printedID(raw) || len(printed) > IDMax || strings.Contains(printed, "‮") {
		t.Fatalf("the hold's id %q is not the printed form", printed)
	}
	r, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter, Skip: []string{printed}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Holds) != 0 || r.HoldsSkipped != 1 {
		t.Fatalf("the printed id did not skip the call: %+v, skipped %d", r.Holds, r.HoldsSkipped)
	}
}

// Holds past MaxHolds are counted, not listed; skipped calls are left out.
func TestHeldReportIsBoundedAndSkipsNamedCalls(t *testing.T) {
	var lines []string
	for i := range MaxHolds + 3 {
		lines = append(lines, call(fmt.Sprintf("toolu_%03d", i), "true", now.Add(-time.Hour+time.Duration(i)*time.Second), false))
	}
	dir := session(t, map[string][]string{"agent-a1.jsonl": lines})
	r, err := Scan(Options{SessionDir: dir, Now: now, After: DefaultAfter, Skip: []string{"toolu_000"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Holds) != MaxHolds || r.HoldsOmitted != 2 || r.HoldsSkipped != 1 {
		t.Fatalf("listed %d, omitted %d, skipped %d; want %d, 2, 1", len(r.Holds), r.HoldsOmitted, r.HoldsSkipped, MaxHolds)
	}
	if r.Holds[0].ToolUseID != "toolu_001" {
		t.Errorf("the skipped call is listed: first is %s", r.Holds[0].ToolUseID)
	}
}

// A session directory that does not exist is an error, never an empty report.
func TestHeldMissingSessionDirectoryIsAnError(t *testing.T) {
	if _, err := Scan(Options{SessionDir: filepath.Join(t.TempDir(), "absent"), Now: now, After: DefaultAfter}); err == nil {
		t.Fatal("a missing session directory read as no hold")
	}
}

// A day-old turn of a held shell call, a long queued Write and a last call
// after it: the read widens back to the turn's start, wherever the tail cuts,
// and names the shell call, never a call queued behind it.
func TestHeldStaleReadWidensToTheStartOfTheHeldTurn(t *testing.T) {
	at := now.Add(-25 * time.Hour)
	big := strings.Repeat("x", 80<<10)
	for name, last := range map[string]map[string]any{
		"a server call":           use("toolu_last", "mcp__x__y", map[string]any{}),
		"a background shell call": use("toolu_last", "Bash", map[string]any{"command": "sleep 600", "run_in_background": true}),
		"a tracked call":          use("toolu_last", "Bash", map[string]any{"command": "echo queued"}),
	} {
		t.Run(name, func(t *testing.T) {
			dir := staleSession(t, map[string][]string{"agent-q.jsonl": {
				turnID("msg_1", at, use("toolu_b", "Bash", map[string]any{"command": "make preflight"})),
				turnID("msg_1", at, use("toolu_w", "Write", map[string]any{"file_path": "/w/big.txt", "content": big})),
				turnID("msg_1", at, last),
			}})
			r := scan(t, dir)
			if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_b" {
				t.Fatalf("want the held shell call named alone, got %+v", r.Holds)
			}
		})
	}
}

// A call whose turn provably starts inside the tail, after a result line,
// stops the widening: a line further back than the tail is never read (were
// it, it would count as malformed).
func TestHeldStaleReadStopsWhenTheTurnStartIsProven(t *testing.T) {
	at := now.Add(-25 * time.Hour)
	far := `{"type":"assistant","tool_use":"` + strings.Repeat("y", 100<<10)
	dir := staleSession(t, map[string][]string{"agent-p.jsonl": append([]string{
		far,
		turnID("msg_l", at, use("toolu_l", "Bash", map[string]any{"command": "true"})),
		result("toolu_l", at),
	}, heldTurnM(at)...)})
	r := scan(t, dir)
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_a" {
		t.Fatalf("want the held shell call named alone, got %+v", r.Holds)
	}
	if r.MalformedLines != 0 {
		t.Fatalf("the read widened past turn L, a proven turn start: %d malformed", r.MalformedLines)
	}
}

// heldTurnM is one turn as the host writes it: an untracked Read, a held
// shell call, an 80 KiB queued Write, the Read's result written while the
// turn's later calls still are, then a server call.
func heldTurnM(at time.Time) []string {
	return []string{
		turnID("msg_m", at, use("toolu_x", "Read", map[string]any{"file_path": "/w/a.go"})),
		turnID("msg_m", at, use("toolu_a", "Bash", map[string]any{"command": "make preflight"})),
		turnID("msg_m", at, use("toolu_bw", "Write", map[string]any{"file_path": "/w/big.txt", "content": strings.Repeat("x", 80<<10)})),
		result("toolu_x", at),
		turnID("msg_m", at, use("toolu_c", "mcp__x__y", map[string]any{})),
	}
}

// textLine is an assistant line of turn id carrying only text, as long as
// size: the host writes one for a turn's reasoning between its calls.
func textLine(id string, at time.Time, size int) string {
	line, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"id": id, "role": "assistant", "content": []any{map[string]any{"type": "text", "text": strings.Repeat("t", size)}}}})
	return string(line)
}

// blobLine is the host's copy of a turn's calls and results, written as the
// next request goes out; it is never a call of its own.
func blobLine(at time.Time, items ...map[string]any) string {
	content := make([]any, len(items))
	for i, it := range items {
		content[i] = it
	}
	line, _ := json.Marshal(map[string]any{"type": "api-request-blob", "timestamp": at.Format(time.RFC3339Nano),
		"message": map[string]any{"role": "user", "content": content}})
	return string(line)
}

// The host runs a turn's read-only shell calls side by side, so a later
// sibling can be answered while an earlier call is held. A day-old read whose
// tail holds only that answered sibling has not reached the held call, and a
// copy of the turn's calls after it is no later turn: it widens and names the
// held call.
func TestHeldStaleReadOfOneAnsweredTurnWidens(t *testing.T) {
	at := now.Add(-25 * time.Hour)
	a := use("toolu_a", "Bash", map[string]any{"command": "make preflight"})
	b := use("toolu_b2", "Bash", map[string]any{"command": "git status"})
	for name, tail := range map[string][]string{
		"no copy":         nil,
		"a copy after it": {blobLine(at, a, b)},
	} {
		t.Run(name, func(t *testing.T) {
			lines := append([]string{
				turnID("msg_m", at, a),
				textLine("msg_m", at, 80<<10),
				turnID("msg_m", at, b),
				result("toolu_b2", at),
			}, tail...)
			r := scan(t, staleSession(t, map[string][]string{"agent-p.jsonl": lines}))
			if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_a" {
				t.Fatalf("want the held shell call named, got %+v", r.Holds)
			}
		})
	}
}

// A day-old read holding two whole answered turns settles: the earlier turn
// ended before the later began, so nothing held lies before it, and a line
// further back is never read (were it, it would count as malformed).
func TestHeldStaleReadOfTwoAnsweredTurnsSettles(t *testing.T) {
	at := now.Add(-25 * time.Hour)
	far := `{"type":"assistant","tool_use":"` + strings.Repeat("y", 100<<10)
	dir := staleSession(t, map[string][]string{"agent-p.jsonl": {
		far,
		turnID("msg_l", at, use("toolu_l", "Bash", map[string]any{"command": "true"})),
		result("toolu_l", at),
		turnID("msg_m", at, use("toolu_m", "Bash", map[string]any{"command": "true"})),
		result("toolu_m", at),
	}})
	r := scan(t, dir)
	if len(r.Holds) != 0 || r.MalformedLines != 0 {
		t.Fatalf("holds %+v, malformed %d; want none and none", r.Holds, r.MalformedLines)
	}
}

// A copy of a turn's calls is never read as a call, even with no result.
func TestHeldCopyOfACallIsNeverACall(t *testing.T) {
	dir := session(t, map[string][]string{"agent-a1.jsonl": {
		blobLine(now.Add(-time.Hour), use("toolu_copy", "Bash", map[string]any{"command": "make preflight"})),
	}})
	if r := scan(t, dir); len(r.Holds) != 0 {
		t.Fatalf("a copied call was held: %+v", r.Holds)
	}
}

// A sibling's result is written between a turn's own calls, so a result line
// in the read does not prove the turn began inside it: a day-old read whose
// tail starts inside the turn's long Write widens past that result and names
// the held shell call.
func TestHeldStaleReadIsNotSettledByAResultInsideTheTurn(t *testing.T) {
	dir := staleSession(t, map[string][]string{"agent-m.jsonl": heldTurnM(now.Add(-25 * time.Hour))})
	r := scan(t, dir)
	if len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_a" {
		t.Fatalf("want the held shell call named alone, got %+v", r.Holds)
	}
}

// The host writes each call of one turn on its own line under the turn's
// message id: a shell call behind an open server call of the same message
// has not begun, and one under another message id has.
func TestHeldTurnsAreGroupedByMessageID(t *testing.T) {
	t0 := now.Add(-15 * time.Minute)
	bash := use("toolu_b", "Bash", map[string]any{"command": "go test ./..."})
	mcp := use("toolu_m", "mcp__x__y", map[string]any{})
	same := session(t, map[string][]string{"agent-a1.jsonl": {turnID("msg_1", t0, mcp), turnID("msg_1", t0, bash)}})
	if r := scan(t, same); len(r.Holds) != 0 {
		t.Fatalf("a call behind an open sibling on its own line was held: %+v", r.Holds)
	}
	apart := session(t, map[string][]string{"agent-a1.jsonl": {turnID("msg_1", t0, mcp), turnID("msg_2", t0, bash)}})
	if r := scan(t, apart); len(r.Holds) != 1 || r.Holds[0].ToolUseID != "toolu_b" {
		t.Fatalf("a call of another message was taken as queued: %+v", r.Holds)
	}
}

// holdsCall finds the call key when a read's chunk boundary splits it.
func TestHeldCallKeySplitAcrossTwoChunksIsFound(t *testing.T) {
	key := string(toolKeys[0])
	for _, split := range []int{1, len(key) / 2, len(key) - 1} {
		body := strings.Repeat("x", (64<<10)-split) + key + strings.Repeat("z", 100)
		path := filepath.Join(t.TempDir(), "t.jsonl")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		has, err := holdsCall(f, 0, int64(len(body)))
		f.Close()
		if err != nil || !has {
			t.Fatalf("split %d: the key across a chunk boundary was missed (err %v)", split, err)
		}
	}
}

// The reading is linear in the calls it holds open: many open one-call
// turns, and results for other calls between them, cost a bounded number of
// comparisons of a call against a result or another call, counted where a
// quadratic reading would spend them.
func TestHeldReadingIsLinearInOpenCalls(t *testing.T) {
	const n = 3000
	var b strings.Builder
	for i := range n {
		b.WriteString(turnID(fmt.Sprintf("msg_%d", i), now.Add(-time.Hour), use(fmt.Sprintf("toolu_%d", i), "Bash", map[string]any{"command": "true"})))
		b.WriteByte('\n')
		b.WriteString(result(fmt.Sprintf("toolu_other_%d", i), now.Add(-time.Hour)))
		b.WriteByte('\n')
	}
	comparisons := 0
	compareHook = func() { comparisons++ }
	t.Cleanup(func() { compareHook = nil })
	res, err := pending(strings.NewReader(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.calls) != n {
		t.Fatalf("calls %d, want %d", len(res.calls), n)
	}
	if comparisons > 4*n {
		t.Fatalf("%d comparisons for %d open calls and %d results, over %d", comparisons, n, n, 4*n)
	}
}
