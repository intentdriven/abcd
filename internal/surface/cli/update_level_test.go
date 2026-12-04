package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLevelingRunsTheHostsScopedCommand is the leveling criterion of
// itd-2611251834407931 with a fake host: for the user copy one release
// behind, abcd runs `claude plugin update abcd@abcd-marketplace --scope user`
// once, passing no yes, and a second read of the host's record shows the
// scope level.
func TestLevelingRunsTheHostsScopedCommand(t *testing.T) {
	repo := hermeticRepo(t)
	user := copiesFixture(t, repo, "0.17.1", "0.18.1")
	t.Setenv("ABCD_PLUGIN_ROOT", user)
	home := os.Getenv("HOME")
	record := filepath.Join(home, ".claude", "plugins", "installed_plugins.json")
	project := filepath.Join(filepath.Dir(user), "0.18.1")
	leveled := filepath.Join(t.TempDir(), "leveled.json")
	body := `{"version": 2, "plugins": {"abcd@abcd-marketplace": [
 {"scope": "user", "installPath": "` + project + `", "version": "0.18.1"},
 {"scope": "project", "projectPath": "` + repo + `", "installPath": "` + project + `", "version": "0.18.1"}]}}`
	if err := os.WriteFile(leveled, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + log + "'\ncase \"$*\" in *--help*) exit 0 ;; esac\ncp '" + leveled + "' '" + record + "'\necho 'updated (restart required to apply)'\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	cwd, _ := os.Getwd()
	_, steps := planLevel(cwd, "v0.18.1")
	if len(steps) != 1 || steps[0].Command() != "claude plugin update abcd@abcd-marketplace --scope user" {
		t.Fatalf("steps = %+v", steps)
	}
	var stderr bytes.Buffer
	got := applyLevel(cwd, steps, strings.NewReader(""), &stderr)
	args, _ := os.ReadFile(log)
	if strings.TrimSpace(string(args)) != "plugin update abcd@abcd-marketplace --scope user" {
		t.Fatalf("the host was run as %q", args)
	}
	if strings.Contains(string(args), "-y") || strings.Contains(string(args), "accept-command") {
		t.Fatal("abcd passed the host a yes of its own")
	}
	if !strings.Contains(stderr.String(), "restart required") {
		t.Fatalf("the host's words did not reach stderr: %q", stderr.String())
	}
	if len(got.Leveled) != 1 || !got.Leveled[0].Level || got.After.Verdict != "agree" {
		t.Fatalf("after leveling: %+v verdict %q", got.Leveled, got.After.Verdict)
	}
}
