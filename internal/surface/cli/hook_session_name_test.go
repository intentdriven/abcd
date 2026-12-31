package cli

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/intentdriven/abcd/internal/core/copies"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/sessionname"
)

// nameFixture is one machine for the naming hooks: a hermetic HOME holding
// one waiting inbox report (so session start has a stdout line of its own to
// carry), a working directory with no persona list, and a process table in
// which every hook runs under a shell whose parent is the host.
type nameFixture struct {
	home, cwd string
	procs     []machineload.Proc
	tableErr  error
	made      time.Time
}

func newNameFixture(t *testing.T) *nameFixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	// A project folder the run inherits would name the title's repository.
	t.Setenv("CLAUDE_PROJECT_DIR", "")
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	noAmbientPluginRoot(t)
	inbox := abcdhome.Path(home, "inbox")
	if err := os.MkdirAll(filepath.Join(inbox, "promoted"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inbox, "1234567890123456-"+strings.Repeat("a", 40)+".md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &nameFixture{home: home, cwd: t.TempDir(), made: time.Now()}
	// The title's version suffix is its own test's: here the bare name.
	prevSuffix := sessionTitleSuffix
	sessionTitleSuffix = func(context.Context, string) string { return "" }
	t.Cleanup(func() { sessionTitleSuffix = prevSuffix })
	prev := sessionNameMachine
	sessionNameMachine = func() (sessionname.Machine, bool) { return f.machine(), true }
	t.Cleanup(func() { sessionNameMachine = prev })
	return f
}

// hookShell is the pid of the shell every fixture hook runs under, whose
// parent is the session's host.
const hookShell = 4242

// launch makes host the process the next hook runs under.
func (f *nameFixture) launch(host int) {
	f.procs = append(f.procs[:0:0],
		machineload.Proc{PID: host, PPID: 1, Name: "claude", Age: time.Hour},
		machineload.Proc{PID: hookShell, PPID: host, Name: "sh", Age: time.Second})
}

func (f *nameFixture) machine() sessionname.Machine {
	return sessionname.Machine{
		Home: f.home,
		From: hookShell,
		ReadTable: func() (sessionname.Table, error) {
			if f.tableErr != nil {
				return sessionname.Table{}, f.tableErr
			}
			// A process grows older as the clock moves, or a slow machine
			// reads a live host's start time as a different process's.
			procs := slices.Clone(f.procs)
			for i := range procs {
				procs[i].Age += time.Since(f.made)
			}
			return sessionname.Table{Procs: procs, ReadAt: time.Now()}, nil
		},
		LockTimeout: 2 * time.Second,
	}
}

// startJSON is a SessionStart payload; extra fields are merged in.
func startJSON(t *testing.T, sid, cwd string, extra map[string]string) string {
	t.Helper()
	m := map[string]string{"session_id": sid, "cwd": cwd, "hook_event_name": "SessionStart"}
	for k, v := range extra {
		m[k] = v
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// promptJSON is a UserPromptSubmit payload carrying the session's title.
func promptJSON(t *testing.T, sid, cwd, prompt, title string) string {
	t.Helper()
	b, err := json.Marshal(map[string]string{
		"session_id": sid, "cwd": cwd, "prompt": prompt,
		"hook_event_name": "UserPromptSubmit", "session_title": title,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// titled is the hook output that sets a title.
type titled struct {
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
		SessionTitle      string `json:"sessionTitle"`
	} `json:"hookSpecificOutput"`
}

// decodeTitled reads stdout as exactly one JSON object of the titled shape.
func decodeTitled(t *testing.T, stdout string) titled {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stdout))
	dec.DisallowUnknownFields()
	var out titled
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("stdout is not one hook-output object: %v\n%s", err, stdout)
	}
	if dec.More() {
		t.Fatalf("stdout carries more than one JSON value:\n%s", stdout)
	}
	return out
}

// renamedPrompt is the prompt hook's output on the prompt that gives a session
// a new name: the title, and the notice in the person's line and the context.
type renamedPrompt struct {
	SystemMessage      string `json:"systemMessage"`
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
		SessionTitle      string `json:"sessionTitle"`
	} `json:"hookSpecificOutput"`
}

// decodeRenamed reads stdout as exactly one object of the renamed shape and
// fails unless it sets title with a notice, in both places, that says so.
func decodeRenamed(t *testing.T, stdout, title, replaced string) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stdout))
	dec.DisallowUnknownFields()
	var out renamedPrompt
	if err := dec.Decode(&out); err != nil || dec.More() {
		t.Fatalf("stdout is not one hook-output object (%v):\n%s", err, stdout)
	}
	if out.HookSpecificOutput.SessionTitle != title {
		t.Fatalf("the prompt set the title %q, want %q", out.HookSpecificOutput.SessionTitle, title)
	}
	for where, text := range map[string]string{"person's line": out.SystemMessage, "context": out.HookSpecificOutput.AdditionalContext} {
		if strings.Count(text, "abcd session name:") != 1 || !strings.Contains(text, "holds the name "+replaced) || !strings.Contains(text, "now "+title) {
			t.Fatalf("the %s does not carry the one notice that the session is now %s in place of %s: %q", where, title, replaced, text)
		}
	}
}

// unnamedStart is what session start prints when naming does not run at all:
// the bytes every unnamed outcome must reproduce.
func unnamedStart(t *testing.T, payload string) string {
	t.Helper()
	prev := sessionNameMachine
	sessionNameMachine = func() (sessionname.Machine, bool) { return sessionname.Machine{}, false }
	defer func() { sessionNameMachine = prev }()
	out, _, code := runSessionStart(payload, "hook", "session-start")
	if code != 0 {
		t.Fatalf("unnamed session start exited %d", code)
	}
	return out
}

// TestSessionStartReservesWithoutATitle is decision 9 at the hook: a new
// session's start hook reserves Alice in the register and prints exactly what
// it prints without naming, with no title object; the name is set at the
// first prompt.
func TestSessionStartReservesWithoutATitle(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	payload := startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"})
	want := unnamedStart(t, payload)
	if !strings.Contains(want, "wait in the inbox") {
		t.Fatalf("the fixture's plain session start has no stdout line to compare: %q", want)
	}
	stdout, stderr, code := runSessionStart(payload, "hook", "session-start")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if stdout != want {
		t.Fatalf("stdout = %q, want the unnamed %q", stdout, want)
	}
	reg, err := os.ReadFile(abcdhome.Path(f.home, "sessions", "names.json"))
	if err != nil || !strings.Contains(string(reg), `"name": "Alice"`) {
		t.Fatalf("the register does not reserve Alice (%v):\n%s", err, reg)
	}
}

// TestFirstPromptsFollowStartOrder is C1, C2 and C3 through the hooks: two
// sessions start, the second prompts first, and each is titled with the name
// its start reserved, at its first prompt only.
func TestFirstPromptsFollowStartOrder(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	f.launch(2000)
	f.procs = append(f.procs, machineload.Proc{PID: 1000, PPID: 1, Name: "claude", Age: time.Hour})
	runSessionStart(startJSON(t, "s2", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	for _, c := range []struct{ sid, title, want string }{
		{"s2", "", "Bob"},
		{"s1", "", "Alice"},
		{"s1", "Alice", ""},
		{"s2", "Bob", ""},
	} {
		stdout, _ := runHook(t, promptJSON(t, c.sid, f.cwd, "paint a landscape", c.title), "hook", "prompt-router")
		got := ""
		if strings.HasPrefix(stdout, "{") {
			got = decodeTitled(t, stdout).HookSpecificOutput.SessionTitle
		}
		if got != c.want {
			t.Fatalf("%s prompting with title %q was titled %q, want %q (stdout %q)", c.sid, c.title, got, c.want, stdout)
		}
	}
}

// TestSessionStartUnnamedIsByteIdentical is C1, C4, C5, C11 and C12 at the
// hook: session start never sets a title, so stdout is byte for byte what it
// is without naming, whether a name was reserved or not; a failure adds one
// stderr line, and the exit stays 0.
func TestSessionStartUnnamedIsByteIdentical(t *testing.T) {
	for name, c := range map[string]struct {
		extra    map[string]string
		tableErr error
		noted    bool
	}{
		"a new session":       {extra: map[string]string{"source": "startup"}},
		"a person's own name": {extra: map[string]string{"source": "startup", "session_title": "Zed"}},
		"a sub-agent":         {extra: map[string]string{"source": "startup", "agent_id": "ag-1"}},
		"compaction":          {extra: map[string]string{"source": "compact", "session_title": "Alice"}},
		"a resume":            {extra: map[string]string{"source": "resume", "session_title": "Bob"}},
		"no source":           {extra: map[string]string{}},
		"process table fails": {extra: map[string]string{"source": "startup"}, tableErr: errors.New("ps failed"), noted: true},
		"unsupported":         {extra: map[string]string{"source": "startup"}, tableErr: machineload.ErrUnsupported, noted: true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newNameFixture(t)
			f.launch(1000)
			f.tableErr = c.tableErr
			payload := startJSON(t, "s1", f.cwd, c.extra)
			want := unnamedStart(t, payload)
			stdout, stderr, code := runSessionStart(payload, "hook", "session-start")
			if code != 0 {
				t.Fatalf("exit %d", code)
			}
			if stdout != want {
				t.Fatalf("stdout = %q, want the unnamed %q", stdout, want)
			}
			if n := strings.Count(stderr, "abcd session name:"); (n == 1) != c.noted || n > 1 {
				t.Fatalf("stderr carries %d naming notes, want noted=%v:\n%s", n, c.noted, stderr)
			}
		})
	}
}

// TestPromptRouterSetsTheTitleOnce is C1 and C3: the first prompt of a
// session whose start reserved a name, and which has no title yet, sets it,
// carrying the router's text as additional context; later prompts print
// exactly what they print today.
func TestPromptRouterSetsTheTitleOnce(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")

	// The reference: the same first prompt, from a session abcd reserved
	// nothing for.
	want, _ := runHook(t, promptJSON(t, "other", f.cwd, "commit this change", ""), "hook", "prompt-router")
	if want == "" {
		t.Fatal("the reference prompt injected nothing, so the carried text proves nothing")
	}

	stdout, _ := runHook(t, promptJSON(t, "s1", f.cwd, "commit this change", ""), "hook", "prompt-router")
	got := decodeTitled(t, stdout)
	if got.HookSpecificOutput.HookEventName != "UserPromptSubmit" || got.HookSpecificOutput.SessionTitle != "Alice" {
		t.Fatalf("first prompt output = %+v, want UserPromptSubmit titled Alice", got)
	}
	if got.HookSpecificOutput.AdditionalContext != want {
		t.Fatalf("additionalContext = %q, want the plain text %q", got.HookSpecificOutput.AdditionalContext, want)
	}

	second, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Alice"), "hook", "prompt-router")
	if strings.Contains(second, "sessionTitle") {
		t.Fatalf("the second prompt set the title again: %q", second)
	}
}

// TestPromptRouterSetsTheTitleWhenTheRulesFailToLoad: a rules.json that will
// not load injects nothing, but the title owed on this prompt is still set,
// with empty additional context, and the --json envelope names it beside the
// error.
func TestPromptRouterSetsTheTitleWhenTheRulesFailToLoad(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		f := newNameFixture(t)
		if err := os.MkdirAll(filepath.Join(f.cwd, ".abcd"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(f.cwd, ".abcd", "rules.json"), []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		f.launch(1000)
		runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
		args := []string{"hook", "prompt-router"}
		if asJSON {
			args = append(args, "--json")
		}
		stdout, stderr := runHook(t, promptJSON(t, "s1", f.cwd, "commit this change", ""), args...)
		if !strings.Contains(stderr, "injecting nothing") {
			t.Fatalf("the rules did not fail to load:\n%s", stderr)
		}
		if !asJSON {
			got := decodeTitled(t, stdout)
			if got.HookSpecificOutput.SessionTitle != "Alice" || got.HookSpecificOutput.AdditionalContext != "" {
				t.Fatalf("hook output = %+v, want Alice with empty context", got)
			}
			continue
		}
		var env struct {
			Error        string `json:"error"`
			SessionTitle string `json:"session_title"`
		}
		if err := json.Unmarshal([]byte(stdout), &env); err != nil || env.Error == "" || env.SessionTitle != "Alice" {
			t.Fatalf("envelope %q (%v), want an error and session_title Alice", stdout, err)
		}
	}
}

// TestPromptRouterReplacesAResumedNameARunningSessionHolds is C5's exception
// (decision 10) through the hooks: Alice ended, naming restarted and a new
// session took Alice; the first Alice resumed is given Bob, set at its first
// prompt in place of the title it carries.
func TestPromptRouterReplacesAResumedNameARunningSessionHolds(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	f.launch(2000) // the first host has ended
	runSessionStart(startJSON(t, "s2", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	f.launch(3000)
	f.procs = append(f.procs, machineload.Proc{PID: 2000, PPID: 1, Name: "claude", Age: time.Hour})
	stdout, _, _ := runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "resume", "session_title": "Alice"}), "hook", "session-start")
	if strings.HasPrefix(stdout, "{") {
		t.Fatalf("resume set a title at start: %q", stdout)
	}
	out, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Alice"), "hook", "prompt-router")
	decodeRenamed(t, out, "Bob", "Alice")
	out, _ = runHook(t, promptJSON(t, "s2", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	if got := decodeTitled(t, out).HookSpecificOutput.SessionTitle; got != "Alice" {
		t.Fatalf("the new session was titled %q, want Alice", got)
	}
}

// TestPromptRouterRenamesAForkOfARunningSession is the live sequence of
// 2026-10-16 through the hooks: Alice runs, and a fork of it starts as a new
// session id carrying Alice's title, with source fork (seen live). The fork's
// first prompt sets Bob in place of the inherited title, and Alice keeps
// Alice.
func TestPromptRouterRenamesAForkOfARunningSession(t *testing.T) {
	for _, source := range []string{"fork"} {
		t.Run(source, func(t *testing.T) {
			f := newNameFixture(t)
			f.launch(1000)
			runSessionStart(startJSON(t, "p", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
			runHook(t, promptJSON(t, "p", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
			f.launch(2000)
			f.procs = append(f.procs, machineload.Proc{PID: 1000, PPID: 1, Name: "claude", Age: time.Hour})
			stdout, _, _ := runSessionStart(startJSON(t, "f", f.cwd, map[string]string{"source": source, "session_title": "Alice"}), "hook", "session-start")
			if strings.HasPrefix(stdout, "{") {
				t.Fatalf("the fork set a title at start: %q", stdout)
			}
			out, _ := runHook(t, promptJSON(t, "f", f.cwd, "paint a landscape", "Alice"), "hook", "prompt-router")
			if !strings.HasPrefix(out, "{") {
				t.Fatalf("the fork's first prompt set no title: %q", out)
			}
			decodeRenamed(t, out, "Bob", "Alice")
			if out, _ := runHook(t, promptJSON(t, "p", f.cwd, "paint a landscape", "Alice"), "hook", "prompt-router"); strings.HasPrefix(out, "{") {
				t.Fatalf("the parent was retitled: %q", out)
			}
		})
	}
}

// TestPromptRouterLeavesARenamedSessionAlone is C4 at the prompt: a session the
// person renamed before its first prompt is owed nothing, and its output is
// the plain text.
func TestPromptRouterLeavesARenamedSessionAlone(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	stdout, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Dave"), "hook", "prompt-router")
	if strings.Contains(stdout, "sessionTitle") || strings.HasPrefix(stdout, "{") {
		t.Fatalf("a renamed session's prompt set a title: %q", stdout)
	}
}

// TestPromptRouterJSONCarriesTheSessionTitle: the --json envelope names the
// title on the prompt that sets it, and carries no field otherwise.
func TestPromptRouterJSONCarriesTheSessionTitle(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "prompt-router-reset")
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	for i, c := range []struct{ title, want string }{{"", "Alice"}, {"Alice", ""}} {
		want := c.want
		out, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", c.title), "hook", "prompt-router", "--json")
		var env map[string]json.RawMessage
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("prompt %d: not one envelope: %v\n%s", i+1, err, out)
		}
		raw, present := env["session_title"]
		switch {
		case want == "" && present:
			t.Fatalf("prompt %d: the envelope carries session_title %s, want none", i+1, raw)
		case want != "" && string(raw) != `"`+want+`"`:
			t.Fatalf("prompt %d: session_title = %s, want %q", i+1, raw, want)
		}
	}
}

// TestAResumeBeforeTheFirstPromptKeepsTheName through the hooks: a session
// reserved Alice and its host ended before its first prompt; resumed without a
// title, it keeps Alice under its new host, so the next session is Bob and the
// resumed session's first prompt sets Alice.
func TestAResumeBeforeTheFirstPromptKeepsTheName(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	f.launch(2000) // the first host has ended
	stdout, _, _ := runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "resume"}), "hook", "session-start")
	if strings.HasPrefix(stdout, "{") {
		t.Fatalf("resume set a title at start: %q", stdout)
	}
	f.launch(3000)
	f.procs = append(f.procs, machineload.Proc{PID: 2000, PPID: 1, Name: "claude", Age: time.Hour})
	runSessionStart(startJSON(t, "s2", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	for _, c := range []struct{ sid, want string }{{"s2", "Bob"}, {"s1", "Alice"}} {
		out, _ := runHook(t, promptJSON(t, c.sid, f.cwd, "paint a landscape", ""), "hook", "prompt-router")
		got := ""
		if strings.HasPrefix(out, "{") {
			got = decodeTitled(t, out).HookSpecificOutput.SessionTitle
		}
		if got != c.want {
			t.Fatalf("%s was titled %q, want %q", c.sid, got, c.want)
		}
	}
}

// TestPromptRouterRenamesTheLaterOfTwoSessionsWithOneName is
// iss-2611141504101439 through the hooks: s1 is named Alice, its host ends,
// and its resume cannot read the process table, so its hold is not made. A new
// session, s2, starts and is given Alice. s1's next prompt finds s2 holding
// its name and takes Bob: that one prompt sets Bob with the notice, and no
// later prompt of either session sets a title or says anything.
func TestPromptRouterRenamesTheLaterOfTwoSessionsWithOneName(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	f.launch(2000) // s1's first host has ended, and it is resumed here
	f.tableErr = errors.New("ps failed")
	if _, stderr, _ := runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "resume", "session_title": "Alice"}), "hook", "session-start"); !strings.Contains(stderr, "abcd session name:") {
		t.Fatalf("the resume's failed hold was not noted:\n%s", stderr)
	}
	f.tableErr = nil
	on := func(host, other int) {
		f.launch(host)
		f.procs = append(f.procs, machineload.Proc{PID: other, PPID: 1, Name: "claude", Age: time.Hour})
	}
	on(3000, 2000)
	runSessionStart(startJSON(t, "s2", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	out, _ := runHook(t, promptJSON(t, "s2", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	if got := decodeTitled(t, out).HookSpecificOutput.SessionTitle; got != "Alice" {
		t.Fatalf("the new session was titled %q, want Alice", got)
	}

	on(2000, 3000)
	out, _ = runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Alice"), "hook", "prompt-router")
	decodeRenamed(t, out, "Bob", "Alice")
	for _, c := range []struct {
		host, other int
		sid, title  string
	}{{2000, 3000, "s1", "Bob"}, {3000, 2000, "s2", "Alice"}, {2000, 3000, "s1", "Bob"}} {
		on(c.host, c.other)
		out, _ := runHook(t, promptJSON(t, c.sid, f.cwd, "paint a landscape", c.title), "hook", "prompt-router")
		if strings.Contains(out, "sessionTitle") || strings.Contains(out, "abcd session name:") {
			t.Fatalf("a later prompt of %s set a title or carried a notice: %q", c.sid, out)
		}
	}
}

// TestPromptRouterThatCannotReadTheTableChangesNothing: the same two sessions,
// but s1's prompt cannot read the process table. It keeps its title, sets
// none, carries no notice, leaves the register as it was, and says why in one
// line on stderr; the hook still succeeds.
func TestPromptRouterThatCannotReadTheTableChangesNothing(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	f.launch(2000)
	f.tableErr = errors.New("ps failed")
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "resume", "session_title": "Alice"}), "hook", "session-start")
	f.tableErr = nil
	f.launch(3000)
	f.procs = append(f.procs, machineload.Proc{PID: 2000, PPID: 1, Name: "claude", Age: time.Hour})
	runSessionStart(startJSON(t, "s2", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	runHook(t, promptJSON(t, "s2", f.cwd, "paint a landscape", ""), "hook", "prompt-router")

	f.launch(2000)
	f.procs = append(f.procs, machineload.Proc{PID: 3000, PPID: 1, Name: "claude", Age: time.Hour})
	names := abcdhome.Path(f.home, "sessions", "names.json")
	before, err := os.ReadFile(names)
	if err != nil {
		t.Fatal(err)
	}
	f.tableErr = context.DeadlineExceeded
	stdout, stderr := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", "Alice"), "hook", "prompt-router")
	if strings.Contains(stdout, "sessionTitle") || strings.Contains(stdout, "abcd session name:") {
		t.Fatalf("a prompt that could not read the table set a title or carried a notice: %q", stdout)
	}
	if n := strings.Count(stderr, "abcd session name:"); n != 1 || !strings.Contains(stderr, "left as it is") {
		t.Fatalf("stderr carries %d naming notes, want one saying nothing changed:\n%s", n, stderr)
	}
	if after, err := os.ReadFile(names); err != nil || string(after) != string(before) {
		t.Fatalf("the register changed (%v):\n%s\nwant\n%s", err, after, before)
	}
}

// TestPromptRouterLeavesNamingAloneForASubAgent: a prompt payload carrying an
// agent id is a sub-agent's. Its session's title is owed (its start reserved
// Alice), yet the sub-agent's prompt sets no title and writes nothing to the
// register; the session's own first prompt still sets Alice.
func TestPromptRouterLeavesNamingAloneForASubAgent(t *testing.T) {
	f := newNameFixture(t)
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	names := abcdhome.Path(f.home, "sessions", "names.json")
	before, err := os.ReadFile(names)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]string{
		"session_id": "s1", "cwd": f.cwd, "prompt": "paint a landscape",
		"hook_event_name": "UserPromptSubmit", "agent_id": "ag-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out, _ := runHook(t, string(payload), "hook", "prompt-router"); strings.Contains(out, "sessionTitle") {
		t.Fatalf("a sub-agent's prompt set a title: %q", out)
	}
	if after, err := os.ReadFile(names); err != nil || string(after) != string(before) {
		t.Fatalf("a sub-agent's prompt changed the register (%v):\n%s", err, after)
	}
	out, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	if got := decodeTitled(t, out).HookSpecificOutput.SessionTitle; got != "Alice" {
		t.Fatalf("the session's own first prompt was titled %q, want Alice", got)
	}
}

// TestTheTitleCarriesTheVersionInUse is dcn-2612041812481804 at the hook: the
// title the first prompt sets carries the answering copy's version, the
// register keeps the bare name, and a host title already carrying the suffix
// is not read as the person renaming the session.
func TestTheTitleCarriesTheVersionInUse(t *testing.T) {
	for _, suffix := range []string{" (v0.18.1)", " (v0.17.1, outdated)", " (dev 4360bef39482)"} {
		t.Run(suffix, func(t *testing.T) {
			f := newNameFixture(t)
			prev := sessionTitleSuffix
			sessionTitleSuffix = func(context.Context, string) string { return suffix }
			t.Cleanup(func() { sessionTitleSuffix = prev })
			f.launch(1000)
			runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
			out, _ := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
			if got := decodeTitled(t, out).HookSpecificOutput.SessionTitle; got != "Alice"+suffix {
				t.Fatalf("the first prompt set %q, want %q", got, "Alice"+suffix)
			}
			if got := sessionname.NameOf(f.machine(), "s1"); got != "Alice" {
				t.Fatalf("the register holds %q, want the bare name Alice", got)
			}
			// The host now reports the suffixed title: it is abcd's own, so
			// nothing is set again and nothing is noted. A title naming
			// another version is abcd's own too: it is set again with the
			// version in use, still with nothing noted.
			for title, want := range map[string]string{"Alice" + suffix: "", "Alice (v0.16.0)": "Alice" + suffix} {
				again, stderr := runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", title), "hook", "prompt-router")
				got := ""
				if strings.Contains(again, "sessionTitle") {
					got = decodeTitled(t, again).HookSpecificOutput.SessionTitle
				}
				if got != want || strings.Contains(again, "abcd session name:") {
					t.Fatalf("on host title %q the prompt set %q, want %q: %q\n%s", title, got, want, again, stderr)
				}
			}
			if got := sessionname.NameOf(f.machine(), "s1"); got != "Alice" {
				t.Fatalf("after the later prompts the register holds %q, want Alice", got)
			}
		})
	}
}

// TestARenamedSessionsTitleCarriesTheVersionToo: a session that finds its
// name held takes the next free one, and the title it sets carries the
// suffix as well.
func TestARenamedSessionsTitleCarriesTheVersionToo(t *testing.T) {
	f := newNameFixture(t)
	prev := sessionTitleSuffix
	sessionTitleSuffix = func(context.Context, string) string { return " (v0.18.1)" }
	t.Cleanup(func() { sessionTitleSuffix = prev })
	f.launch(1000)
	runSessionStart(startJSON(t, "s1", f.cwd, map[string]string{"source": "startup"}), "hook", "session-start")
	runHook(t, promptJSON(t, "s1", f.cwd, "paint a landscape", ""), "hook", "prompt-router")
	f.launch(2000)
	f.procs = append(f.procs, machineload.Proc{PID: 1000, PPID: 1, Name: "claude", Age: time.Hour})
	// A fork of s1 arrives titled as s1 is, suffix and all.
	runSessionStart(startJSON(t, "s2", f.cwd, map[string]string{"source": "fork", "session_title": "Alice (v0.18.1)"}), "hook", "session-start")
	out, _ := runHook(t, promptJSON(t, "s2", f.cwd, "paint a landscape", "Alice (v0.18.1)"), "hook", "prompt-router")
	var got renamedPrompt
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not one object: %v\n%s", err, out)
	}
	if got.HookSpecificOutput.SessionTitle != "Bob (v0.18.1)" {
		t.Fatalf("the renamed session was titled %q, want Bob (v0.18.1)", got.HookSpecificOutput.SessionTitle)
	}
	if n := sessionname.NameOf(f.machine(), "s2"); n != "Bob" {
		t.Fatalf("the register holds %q for s2, want Bob", n)
	}
}

// TestTheTitleReadsTheCopiesUnderADeadline: the prompt hook carries no
// deadline, so the title's read of the copies takes its own; a git that
// hangs there never holds the host.
func TestTheTitleReadsTheCopiesUnderADeadline(t *testing.T) {
	var bounded bool
	prev := titleCopies
	titleCopies = func(ctx context.Context, _ string) copies.Inventory {
		_, bounded = ctx.Deadline()
		return copies.Inventory{}
	}
	t.Cleanup(func() { titleCopies = prev })
	sessionTitleSuffix(context.Background(), t.TempDir())
	if !bounded {
		t.Fatal("the title read the copies with no deadline")
	}
}
