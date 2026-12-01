package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// shellKeysPayload is a pre-tool-use payload for the shell tool whose
// tool_input is input, written as the test spells it, key order and
// repeats kept.
func shellKeysPayload(t *testing.T, cwd, input string) string {
	t.Helper()
	dir, err := json.Marshal(cwd)
	if err != nil {
		t.Fatal(err)
	}
	return `{"session_id":"s1","hook_event_name":"PreToolUse","cwd":` + string(dir) +
		`,"tool_name":"Bash","tool_input":` + input + `}`
}

// TestGuardHookRefusesAShellCallThatNamesItsCommandMoreThanOnce: the
// payload's decode reads one value of a key the input names twice, or under
// another case, and the host may run the other. So a shell call whose input
// names its command, or its working directory, more than once is refused
// as unreadable, whichever value comes last, and the refusal names the key.
// A call naming each once is judged as before.
func TestGuardHookRefusesAShellCallThatNamesItsCommandMoreThanOnce(t *testing.T) {
	const blocked = `git commit --no-verify -m wip`
	for name, tc := range map[string]struct {
		input, key string
	}{
		"command under another case after a blocked line": {
			`{"command":"` + blocked + `","Command":"true"}`, `"command"`},
		"command twice, a blocked line first": {
			`{"command":"` + blocked + `","command":"true"}`, `"command"`},
		"command twice, a plain line first": {
			`{"command":"true","command":"true"}`, `"command"`},
		"command alone under another case": {
			`{"COMMAND":"true"}`, `"command"`},
		"workdir under another case": {
			`{"command":"true","workdir":"/","WorkDir":"/"}`, `"workdir"`},
		"another key twice": {
			`{"command":"true","description":"a","description":"b"}`, `"description"`},
	} {
		t.Run(name, func(t *testing.T) {
			dir := guardRepo(t)
			stdout, stderr, code := runGuard(shellKeysPayload(t, dir, tc.input), "guard", "hook")
			reason := mustDeny(t, stdout, stderr, code)
			if !strings.Contains(reason, "names the key "+tc.key+" more than once") {
				t.Errorf("the deny must say the input names the key %s more than once; reason = %q", tc.key, reason)
			}
			if !strings.Contains(reason, "Send the call again") {
				t.Errorf("the deny must say how to send the call; reason = %q", reason)
			}
		})
	}
	t.Run("each key once", func(t *testing.T) {
		dir := guardRepo(t)
		stdout, stderr, code := runGuard(shellKeysPayload(t, dir, `{"command":"git status","description":"x","workdir":"`+dir+`"}`), "guard", "hook")
		if code != 0 || stdout != "" {
			t.Fatalf("a plain call: exit %d stdout %q (stderr %q); want an allow", code, stdout, stderr)
		}
		stdout, stderr, code = runGuard(shellKeysPayload(t, dir, `{"command":"`+blocked+`"}`), "guard", "hook")
		if reason := mustDeny(t, stdout, stderr, code); strings.Contains(reason, "more than once") {
			t.Errorf("a blocked line named once is refused for what it does, not its keys; reason = %q", reason)
		}
	})
}

// TestGuardHookRefusesAShellCallWhoseInputDoesNotDecode: a value of the wrong
// type fails the payload's decode while the decode keeps the strings it read,
// so a shell call whose input does not decode is refused, never let run with
// a warning: named more than once with one value not a string, in either
// order, or carrying any field the guard reads with the wrong type.
func TestGuardHookRefusesAShellCallWhoseInputDoesNotDecode(t *testing.T) {
	const blocked = `git commit --no-verify -m wip`
	for name, tc := range map[string]struct {
		input, says string
	}{
		"command under another case, a number after a blocked line": {
			`{"command":"` + blocked + `","Command":1}`, `names the key "command" more than once`},
		"command twice, a number first": {
			`{"command":1,"command":"git push --force origin main"}`, `names the key "command" more than once`},
		"command a number": {
			`{"command":1}`, "does not decode"},
		"a file path of the wrong type": {
			`{"command":"` + blocked + `","file_path":5}`, "does not decode"},
		"a notebook path of the wrong type": {
			`{"command":"true","notebook_path":["x"]}`, "does not decode"},
		"the input not an object": {
			`"` + blocked + `"`, "does not decode"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := guardRepo(t)
			stdout, stderr, code := runGuard(shellKeysPayload(t, dir, tc.input), "guard", "hook")
			reason := mustDeny(t, stdout, stderr, code)
			if !strings.Contains(reason, tc.says) {
				t.Errorf("the deny must say the input %s; reason = %q", tc.says, reason)
			}
		})
	}
}
