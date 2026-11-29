package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
)

// While the person is away, nobody is at the terminal to answer the host's
// approval prompt, whatever runs: the prompt is refused at once with the
// host's deny, telling the agent to rewrite the command or skip the step, and
// never granted. The same prompt sent again is refused again; outside the
// away mode the hook says nothing.
func TestPermissionRequestIsRefusedWhileThePersonIsAway(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	if stdout, stderr, code := runPermissionHook(t, permissionPayload("Bash", root)); code != 0 || stdout != "" {
		t.Fatalf("precondition: nobody away and no run: exit %d stdout %q (stderr %q)", code, stdout, stderr)
	}
	setAwayHere(t)
	for i := 0; i < 2; i++ {
		stdout, stderr, code := runPermissionHook(t, permissionPayload("Bash", root))
		if code != 0 {
			t.Fatalf("exit %d (stderr %q)", code, stderr)
		}
		var out permissionRequestOutput
		if err := json.Unmarshal([]byte(stdout), &out); err != nil {
			t.Fatalf("refusal %d is not one JSON object: %v\n%s", i, err, stdout)
		}
		d := out.HookSpecificOutput.Decision
		if out.HookSpecificOutput.HookEventName != "PermissionRequest" || d.Behavior != "deny" {
			t.Fatalf("refusal %d: %+v", i, out)
		}
		for _, want := range []string{"away", "Rewrite the command", "skip it"} {
			if !strings.Contains(d.Message, want) {
				t.Errorf("refusal %d: message lacks %q: %q", i, want, d.Message)
			}
		}
		if strings.Contains(stdout, `"allow"`) {
			t.Errorf("refusal %d grants something: %s", i, stdout)
		}
	}
	if stdout, _, _ := runPermissionHook(t, permissionPayload("Write", root)); stdout != "" {
		t.Errorf("another tool's prompt is left to the host while away: %q", stdout)
	}
}

// A run state that cannot be read does not hide the away mode: while the
// person is away, the prompt is refused all the same, and the unread state
// is named on stderr.
func TestPermissionRequestIsRefusedWhileAwayOverAnUnreadableRun(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	dir := filepath.Join(root, filepath.FromSlash(loop.RunRelDir), "run-0000000000000009")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, loop.StateFileName), []byte("{not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	setAwayHere(t)
	stdout, stderr, code := runPermissionHook(t, permissionPayload("Bash", root))
	if code != 0 || !strings.Contains(stdout, `"deny"`) || !strings.Contains(stdout, "away") {
		t.Fatalf("exit %d stdout %q; want the away refusal (stderr %q)", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "run state could not be read") {
		t.Errorf("the unread run state is not named: %q", stderr)
	}
}
