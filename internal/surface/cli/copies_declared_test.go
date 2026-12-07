package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// declaredSettings enables abcd's plugin from its own marketplace, as this
// repository's committed .claude/settings.json does for hosted sessions.
const declaredSettings = `{"enabledPlugins": {"abcd@abcd-marketplace": true}}`

// TestADeclaredProjectCopyIsNoGap is dcn-2612071544547822: a project-scope
// copy the project's committed settings enable is declared by the repository,
// so neither the board nor ahoy prints the host's uninstall for it, which the
// host would undo and which would edit a tracked file. The same settings in
// the working tree alone declare nothing: a host install writes that file too,
// and the copy stays a gap whose removal works.
func TestADeclaredProjectCopyIsNoGap(t *testing.T) {
	root := managedCheckout(t)
	statusRecord(t, root)
	user := copiesFixture(t, root, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	setBoardWidth(t, 80)
	t.Setenv("NO_COLOR", "1")
	settings := filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte(declaredSettings), 0o644); err != nil {
		t.Fatal(err)
	}
	gaps := func() int {
		t.Helper()
		var env struct {
			Copies struct {
				Gaps []json.RawMessage `json:"gaps"`
			} `json:"copies"`
		}
		if err := json.Unmarshal(runCLI(t, "ahoy", "--json"), &env); err != nil {
			t.Fatal(err)
		}
		return len(env.Copies.Gaps)
	}
	if n := gaps(); n != 1 {
		t.Fatalf("settings only in the working tree: %d gaps, want the project copy", n)
	}

	runGitT(t, root, "add", ".claude/settings.json")
	runGitT(t, root, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "enable the plugin")
	if n := gaps(); n != 0 {
		t.Fatalf("committed settings declare the copy: %d gaps, want none", n)
	}
	for _, args := range [][]string{nil, {"--view", "facilitator"}, {"--format", "markdown"}, {"ahoy"}} {
		out := string(runCLI(t, args...))
		if strings.Contains(out, "plugin uninstall") || strings.Contains(out, "second plugin copy") {
			t.Errorf("%v: a declared copy is offered for removal:\n%s", args, out)
		}
		if !strings.Contains(out, "abcd update") {
			t.Errorf("%v: the copies differ and abcd update is not named:\n%s", args, out)
		}
	}
}
