package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/autonomy"
)

func storedPrompts(t *testing.T, root string) []autonomy.Prompt {
	t.Helper()
	got, err := awayStore(t, root).Prompts()
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Each prompt the PermissionRequest hook refuses is recorded once: when, the
// session, the tool, the command's first line redacted, which refusal, and
// "refused". A prompt the hook leaves to the host is not recorded.
func TestPermissionRequestRecordsEachRefusedPrompt(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	if stdout, _, code := runPermissionHook(t, permissionPayload("Bash", root)); code != 0 || stdout != "" {
		t.Fatalf("precondition: nobody away: exit %d stdout %q", code, stdout)
	}
	if got := storedPrompts(t, root); len(got) != 0 {
		t.Fatalf("a prompt left to the host was recorded: %+v", got)
	}
	setAwayHere(t)
	home := os.Getenv("HOME")
	payload := `{"session_id":"s-perm","hook_event_name":"PermissionRequest","tool_name":"Bash",` +
		`"tool_input":{"command":"python3 ` + filepath.Join(home, "x.py") + ` - <<EOF\nprint(1)\nEOF"},"cwd":"` + root + `"}`
	before := time.Now().Add(-time.Second)
	stdout, stderr, code := runPermissionHook(t, payload)
	if code != 0 || !strings.Contains(stdout, `"deny"`) {
		t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	got := storedPrompts(t, root)
	if len(got) != 1 {
		t.Fatalf("recorded %d prompts, want 1: %+v", len(got), got)
	}
	p := got[0]
	if p.Session != "s-perm" || p.Tool != "Bash" || p.Outcome != autonomy.PromptRefused || p.Reason != autonomy.PromptReasonAway {
		t.Errorf("entry = %+v", p)
	}
	if p.At.Before(before) || p.At.After(time.Now().Add(time.Second)) {
		t.Errorf("entry at %v, want now", p.At)
	}
	if !strings.HasPrefix(p.Summary, "python3 ~/x.py - <<EOF") || strings.Contains(p.Summary, "print(1)") || strings.Contains(p.Summary, home) {
		t.Errorf("summary = %q, want the first line, the home redacted", p.Summary)
	}
}

// A refusal for a running build is recorded as the unattended run's.
func TestPermissionRequestRecordsTheUnattendedRefusal(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	putFreshRun(t, root, "run-0000000000000007")
	if stdout, _, _ := runPermissionHook(t, permissionPayload("Bash", root)); !strings.Contains(stdout, `"deny"`) {
		t.Fatalf("precondition: the build's refusal: %q", stdout)
	}
	got := storedPrompts(t, root)
	if len(got) != 1 || got[0].Reason != autonomy.PromptReasonUnattended || got[0].Summary != "bash ./script.sh" {
		t.Fatalf("entries = %+v", got)
	}
}

func notificationPayload(kind, message, cwd string) string {
	return `{"session_id":"s-wait","hook_event_name":"Notification","notification_type":"` + kind +
		`","message":"` + message + `","cwd":"` + cwd + `"}`
}

func runNotificationHook(t *testing.T, stdin string) (stdout, stderr string, code int) {
	t.Helper()
	var so, se bytes.Buffer
	code = run([]string{"hook", "notification"}, strings.NewReader(stdin), &so, &se)
	return so.String(), se.String(), code
}

// The host's permission_prompt notification is recorded as a prompt still
// waiting, while the person is away or a build or drain runs; the hook prints
// nothing on stdout and exits 0 whatever it reads.
func TestNotificationRecordsAWaitingPrompt(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	msg := "Claude needs your permission to use Bash"
	for name, stdin := range map[string]string{
		"nobody away":    notificationPayload("permission_prompt", msg, root),
		"unreadable":     "{not json",
		"another kind":   notificationPayload("idle_prompt", msg, root),
		"empty payload":  "",
		"no such folder": notificationPayload("permission_prompt", msg, filepath.Join(root, "gone")),
	} {
		if stdout, stderr, code := runNotificationHook(t, stdin); code != 0 || stdout != "" {
			t.Errorf("%s: exit %d stdout %q stderr %q", name, code, stdout, stderr)
		}
	}
	if got := storedPrompts(t, root); len(got) != 0 {
		t.Fatalf("recorded with nobody away: %+v", got)
	}
	setAwayHere(t)
	if stdout, stderr, code := runNotificationHook(t, notificationPayload("idle_prompt", msg, root)); code != 0 || stdout != "" {
		t.Fatalf("idle_prompt: exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if stdout, stderr, code := runNotificationHook(t, notificationPayload("permission_prompt", msg+"\\u001b[2J", root)); code != 0 || stdout != "" {
		t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	got := storedPrompts(t, root)
	if len(got) != 1 {
		t.Fatalf("recorded %d, want 1: %+v", len(got), got)
	}
	p := got[0]
	if p.Session != "s-wait" || p.Outcome != autonomy.PromptWaiting || p.Reason != autonomy.PromptReasonAway ||
		!strings.HasPrefix(p.Summary, msg) || strings.Contains(p.Summary, "\x1b") {
		t.Errorf("entry = %+v", p)
	}
}

// The manifest runs the notification hook only for the host's
// permission_prompt notification, through hooks/notification.sh.
func TestManifestWiresTheNotificationHookToPermissionPrompts(t *testing.T) {
	entries := decodedHooksManifest(t).Hooks["Notification"]
	if len(entries) != 1 || entries[0].Matcher != "permission_prompt" || len(entries[0].Hooks) != 1 {
		t.Fatalf("Notification entries = %+v, want one, matched on permission_prompt", entries)
	}
	if c := entries[0].Hooks[0].Command; c != `sh "${CLAUDE_PLUGIN_ROOT}/hooks/notification.sh"` {
		t.Errorf("Notification runs %q", c)
	}
}

// While a build runs and nobody is away, a waiting prompt is recorded as the
// unattended run's.
func TestNotificationRecordsUnattendedWhileABuildRuns(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	putFreshRun(t, root, "run-0000000000000007")
	if stdout, stderr, code := runNotificationHook(t, notificationPayload("permission_prompt", "Claude needs your permission to use Write", root)); code != 0 || stdout != "" {
		t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	got := storedPrompts(t, root)
	if len(got) != 1 || got[0].Reason != autonomy.PromptReasonUnattended || got[0].Outcome != autonomy.PromptWaiting {
		t.Fatalf("entries = %+v", got)
	}
}

// The host's notice of a prompt the PermissionRequest hook just refused, from
// the same session, is not listed a second time as waiting.
func TestNotificationSkipsTheNoticeOfARefusedPrompt(t *testing.T) {
	root := awayCheckout(t)
	t.Chdir(root)
	setAwayHere(t)
	if stdout, _, _ := runPermissionHook(t, permissionPayload("Bash", root)); !strings.Contains(stdout, `"deny"`) {
		t.Fatalf("precondition: the away refusal: %q", stdout)
	}
	notice := `{"session_id":"s-perm","hook_event_name":"Notification","notification_type":"permission_prompt",` +
		`"message":"Claude needs your permission to use Bash","cwd":"` + root + `"}`
	if stdout, stderr, code := runNotificationHook(t, notice); code != 0 || stdout != "" {
		t.Fatalf("exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	got := storedPrompts(t, root)
	if len(got) != 1 || got[0].Outcome != autonomy.PromptRefused {
		t.Fatalf("entries = %+v, want the refusal alone", got)
	}
}

// A list that does not parse, or a folder that cannot be written, records
// nothing and says so on stderr; the refusal on stdout is the same, byte for
// byte, as with a sound list.
func TestPermissionRequestRefusesOverABrokenPromptList(t *testing.T) {
	var want bytes.Buffer
	if err := writePermissionDeny(&want, awayPromptRefusal); err != nil {
		t.Fatal(err)
	}
	for name, breakIt := range map[string]func(t *testing.T, st autonomy.Store){
		"unparsable": func(t *testing.T, st autonomy.Store) {
			if err := st.WriteFile(autonomy.PromptsFile, []byte("{not json\n")); err != nil {
				t.Fatal(err)
			}
		},
		"unwritable": func(t *testing.T, st autonomy.Store) {
			if err := os.Chmod(st.Dir(), 0o500); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(st.Dir(), 0o700) })
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := awayCheckout(t)
			t.Chdir(root)
			setAwayHere(t)
			breakIt(t, awayStore(t, root))
			stdout, stderr, code := runPermissionHook(t, permissionPayload("Bash", root))
			if code != 0 || stdout != want.String() {
				t.Fatalf("exit %d stdout %q, want the refusal unchanged %q", code, stdout, want.String())
			}
			if !strings.Contains(stderr, "the prompt was not recorded") {
				t.Errorf("stderr does not say the prompt was not recorded: %q", stderr)
			}
		})
	}
}
