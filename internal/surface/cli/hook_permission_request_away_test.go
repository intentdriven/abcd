package cli

import (
	"encoding/json"
	"strings"
	"testing"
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
