package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

// Every approval prompt for a shell command the PermissionRequest hook sees is
// recorded, whatever the hook decides, in the checkout's local tier
// (iss-2612010917136757): one JSON line, so the command shapes that still
// reach a person can be counted. The record never changes the decision.

// permissionPayloadFor is a shell prompt's payload for command, with the
// agent type the host names a sub-agent's call by ("" for the main session's).
func permissionPayloadFor(t *testing.T, cwd, command, agentType string) string {
	t.Helper()
	p := map[string]any{
		"session_id": "s-rec", "hook_event_name": "PermissionRequest", "permission_mode": "default",
		"tool_name": "Bash", "tool_input": map[string]string{"command": command, "description": "run it"}, "cwd": cwd,
	}
	if agentType != "" {
		p["agent_type"], p["agent_id"] = agentType, "a-1"
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// promptRecord reads every line of the checkout's record of shell prompts.
func promptRecord(t *testing.T, root string) []autonomy.PermissionPrompt {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(autonomy.PermissionPromptsRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	var out []autonomy.PermissionPrompt
	for _, line := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		var p autonomy.PermissionPrompt
		if err := json.Unmarshal([]byte(line), &p); err != nil {
			t.Fatalf("line %q does not decode: %v", line, err)
		}
		out = append(out, p)
	}
	return out
}

// TestPermissionRequestRecordsEveryShellPrompt: a prompt the hook leaves to
// the host and one it refuses are each one line, with the session, the agent
// type the payload names, the decision and the command; the file is 0600, and
// another tool's prompt is not recorded.
func TestPermissionRequestRecordsEveryShellPrompt(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	command := "args=(${=cmd}); args=(\"${(@)args[2,-1]}\")"
	if stdout, stderr, code := runPermissionHook(t, permissionPayloadFor(t, root, command, "general-purpose")); code != 0 || stdout != "" {
		t.Fatalf("nobody away: exit %d stdout %q (stderr %q)", code, stdout, stderr)
	}
	setAwayHere(t)
	stdout, stderr, code := runPermissionHook(t, permissionPayloadFor(t, root, "git status", ""))
	if code != 0 || !strings.Contains(stdout, `"deny"`) {
		t.Fatalf("away: exit %d stdout %q (stderr %q)", code, stdout, stderr)
	}
	if stdout, _, _ := runPermissionHook(t, permissionPayload("Write", root)); stdout != "" {
		t.Fatalf("another tool's prompt: %q", stdout)
	}
	got := promptRecord(t, root)
	if len(got) != 2 {
		t.Fatalf("%d lines, want 2 (one per shell prompt): %+v", len(got), got)
	}
	if p := got[0]; p.Schema != autonomy.PermissionPromptsSchema || p.Session != "s-rec" || p.AgentType != "general-purpose" ||
		p.Decision != autonomy.PermissionDecisionNone || p.Reason != "" || p.Command != command || p.At.IsZero() {
		t.Errorf("the prompt left to the host = %+v", p)
	}
	if p := got[1]; p.Decision != autonomy.PermissionDecisionDeny || p.Reason != autonomy.PromptReasonAway ||
		p.AgentType != "" || p.Command != "git status" {
		t.Errorf("the refused prompt = %+v", p)
	}
	fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(autonomy.PermissionPromptsRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if mode := fi.Mode().Perm(); mode != 0o600 {
		t.Errorf("the record is %v, want 0600", mode)
	}
}

// TestPermissionRequestRecordIsRedactedAndCut: a token in the command never
// reaches the record, and a long command keeps its first 2,000 characters.
func TestPermissionRequestRecordIsRedactedAndCut(t *testing.T) {
	root := managedCheckout(t)
	ghToken := "ghp_" + strings.Repeat("A1", 18)
	runPermissionHook(t, permissionPayloadFor(t, root, "GITHUB_TOKEN="+ghToken+" gh api user", ""))
	runPermissionHook(t, permissionPayloadFor(t, root, "echo "+strings.Repeat("y", 5000), ""))
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(autonomy.PermissionPromptsRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), ghToken) || strings.Contains(string(raw), "A1A1A1") {
		t.Fatalf("the record keeps the token:\n%s", raw)
	}
	got := promptRecord(t, root)
	if len(got) != 2 {
		t.Fatalf("%d lines, want 2", len(got))
	}
	if !strings.Contains(got[0].Command, "gh api user") {
		t.Errorf("the redacted command lost its words: %q", got[0].Command)
	}
	if n := utf8.RuneCountInString(got[1].Command); n != autonomy.MaxPermissionPromptCommand || !got[1].Truncated {
		t.Errorf("a 5,005-character command is kept as %d characters, truncated %v; want %d, marked", n, got[1].Truncated, autonomy.MaxPermissionPromptCommand)
	}
}

// TestPermissionRequestRecordFailureChangesNoDecision: a record that cannot
// be written leaves the hook's answer exactly as it was, the refusal while
// the person is away and nothing otherwise, still exit 0, with one line on
// stderr saying the prompt was not recorded.
func TestPermissionRequestRecordFailureChangesNoDecision(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(autonomy.PermissionPromptsRelPath)), 0o700); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runPermissionHook(t, permissionPayloadFor(t, root, "git status", ""))
	if code != 0 || stdout != "" {
		t.Fatalf("nobody away, record unwritable: exit %d stdout %q; want exit 0 and nothing (stderr %q)", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "not recorded") {
		t.Errorf("the unwritten record is not named on stderr: %q", stderr)
	}
	setAwayHere(t)
	stdout, stderr, code = runPermissionHook(t, permissionPayloadFor(t, root, "git status", ""))
	if code != 0 {
		t.Fatalf("away, record unwritable: exit %d (stderr %q)", code, stderr)
	}
	var out permissionRequestOutput
	if err := json.Unmarshal([]byte(stdout), &out); err != nil || out.HookSpecificOutput.Decision.Behavior != "deny" {
		t.Fatalf("away, record unwritable: stdout %q is not the refusal (%v)", stdout, err)
	}
	if !strings.Contains(stderr, "not recorded") {
		t.Errorf("the unwritten record is not named on stderr: %q", stderr)
	}
}

// TestPermissionRequestRecordsNothingWithoutALocalTier: a checkout abcd does
// not manage gets no tier and no record, and no word on stderr about it.
func TestPermissionRequestRecordsNothingWithoutALocalTier(t *testing.T) {
	root := managedCheckout(t)
	if err := os.RemoveAll(filepath.Join(root, ".abcd")); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runPermissionHook(t, permissionPayloadFor(t, root, "git status", ""))
	if code != 0 || stdout != "" {
		t.Fatalf("exit %d stdout %q (stderr %q)", code, stdout, stderr)
	}
	if _, err := os.Lstat(filepath.Join(root, ".abcd")); !os.IsNotExist(err) {
		t.Errorf("the hook made .abcd/ in a checkout without it: %v", err)
	}
	if strings.Contains(stderr, "not recorded") {
		t.Errorf("a checkout without the tier is told the prompt was not recorded: %q", stderr)
	}
}
