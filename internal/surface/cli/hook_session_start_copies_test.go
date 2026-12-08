package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// copiesFixture lays the host's record of 4 Dec 2026 under a hermetic HOME:
// the plugin at user scope one release behind the plugin at project scope,
// each root with its manifest and a hooks folder, and returns the user root.
func copiesFixture(t *testing.T, project, userVersion, projectVersion string) (userRoot string) {
	t.Helper()
	home := os.Getenv("HOME")
	cache := filepath.Join(home, ".claude", "plugins", "cache", "abcd-marketplace", "abcd")
	root := func(v string) string {
		r := filepath.Join(cache, v)
		for _, d := range []string{".claude-plugin", "hooks"} {
			if err := os.MkdirAll(filepath.Join(r, d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(r, ".claude-plugin", "plugin.json"), []byte(`{"name":"abcd","version":"`+v+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		return r
	}
	u, p := root(userVersion), root(projectVersion)
	rec := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + u + `", "version": "` + userVersion + `"},
 {"scope": "project", "projectPath": "` + project + `", "installPath": "` + p + `", "version": "` + projectVersion + `"}]}}`
	if err := os.WriteFile(filepath.Join(home, ".claude", "plugins", "installed_plugins.json"), []byte(rec), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	return u
}

// sessionStartObject is the hook's output when it shows the person a line.
type sessionStartObject struct {
	SystemMessage      string `json:"systemMessage"`
	HookSpecificOutput struct {
		HookEventName     string `json:"hookEventName"`
		AdditionalContext string `json:"additionalContext"`
	} `json:"hookSpecificOutput"`
}

// TestSessionStartTellsThePersonTheCopyIsOlder is the third criterion of
// itd-2611251834407931 and dcn-2612041812481804: a session that starts on a
// copy older than another installed one shows the person one line, as the
// host's systemMessage, naming the copy answering, the newer one and abcd
// update; what the model is handed carries no such notice and no command, and
// the host's record is left as it was.
func TestSessionStartTellsThePersonTheCopyIsOlder(t *testing.T) {
	repo, _ := sessionEndRepo(t)
	noAmbientPluginRoot(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("CLAUDE_PLUGIN_ROOT", user)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	record := filepath.Join(os.Getenv("HOME"), ".claude", "plugins", "installed_plugins.json")
	before, _ := os.ReadFile(record)

	stdout, stderr, code := runSessionStart(startPayload("s1", repo), "hook", "session-start")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stderr)
	}
	dec := json.NewDecoder(strings.NewReader(stdout))
	var obj sessionStartObject
	if err := dec.Decode(&obj); err != nil || dec.More() {
		t.Fatalf("stdout is not one hook object (%v):\n%s", err, stdout)
	}
	for _, want := range []string{"v0.17.1", "this session's plugin", "v0.18.1", "abcd update", "/plugin updates one scope", "new session"} {
		if !strings.Contains(obj.SystemMessage, want) {
			t.Errorf("the person's line %q lacks %q", obj.SystemMessage, want)
		}
	}
	if obj.HookSpecificOutput.HookEventName != "SessionStart" {
		t.Errorf("hookEventName = %q", obj.HookSpecificOutput.HookEventName)
	}
	for _, leak := range []string{"v0.17.1", "v0.18.1", "abcd update"} {
		if strings.Contains(obj.HookSpecificOutput.AdditionalContext, leak) {
			t.Errorf("the model's context carries %q: %q", leak, obj.HookSpecificOutput.AdditionalContext)
		}
	}
	if after, _ := os.ReadFile(record); string(after) != string(before) {
		t.Fatal("the hook changed the host's record")
	}

	// The line is shown at each start while the copies differ.
	again, _, _ := runSessionStart(startPayload("s2", repo), "hook", "session-start")
	if !strings.Contains(again, "systemMessage") {
		t.Fatalf("the second start said nothing: %q", again)
	}
}

// TestSessionStartSaysNothingWhenTheCopiesAgree: copies at one version leave
// the hook's output as it was, plain text with no object.
func TestSessionStartSaysNothingWhenTheCopiesAgree(t *testing.T) {
	repo, _ := sessionEndRepo(t)
	noAmbientPluginRoot(t)
	user := copiesFixture(t, repo, "0.18.1", "0.18.1")
	t.Setenv("CLAUDE_PLUGIN_ROOT", user)
	t.Setenv("ABCD_PLUGIN_ROOT", "")
	stdout, _, _ := runSessionStart(startPayload("s1", repo), "hook", "session-start")
	if strings.Contains(stdout, "systemMessage") || strings.HasPrefix(strings.TrimSpace(stdout), "{") {
		t.Fatalf("agreeing copies produced a notice: %q", stdout)
	}
}
