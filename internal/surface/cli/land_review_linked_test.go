package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The folders above the scan settings are folders, on disk and in the base
// commit, or nothing is sent.
func TestLandReviewRefusesALinkedScanSettingFolder(t *testing.T) {
	link := func(t *testing.T, dir, at, to string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(at))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(to, path); err != nil {
			t.Fatal(err)
		}
	}
	// linkedOnMain has main hold at as a link to a folder holding the setting
	// held, which the branch then removes, and the link with it when unlink.
	linkedOnMain := func(at, target, held string, unlink bool) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) {
			gitCmd(t, dir, "checkout", "-q", "main")
			link(t, dir, at, target)
			onMain(t, dir, map[string]string{held: "{}\n"})
			gitCmd(t, dir, "rm", "-q", held)
			if unlink {
				gitCmd(t, dir, "rm", "-q", at)
			}
			gitCommit(t, dir, "commit", "-q", "-m", "the change")
		}
	}
	for name, c := range map[string]struct {
		folder  string
		arrange func(t *testing.T, dir string)
	}{
		"the config folder, its link kept": {".abcd/config",
			linkedOnMain(".abcd/config", "../settings", "settings/pii.json", false)},
		"the config folder in the base alone": {".abcd/config",
			linkedOnMain(".abcd/config", "../settings", "settings/pii.json", true)},
		"the abcd folder in the base alone": {".abcd",
			linkedOnMain(".abcd", "kept", "kept/config/pii.json", true)},
		"on disk and in no commit": {".abcd/config", func(t *testing.T, dir string) {
			writeRel(t, dir, ".git/info/exclude", ".abcd/config\n")
			link(t, dir, ".abcd/config", "nowhere")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			c.arrange(t, dir)
			out := filepath.Join(t.TempDir(), "return.md")
			f, code, _, stderr := reviewParts(t, dir, "--out", out)
			want := c.folder + ", a folder of the scan settings, is a symbolic link"
			if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, want) || !strings.Contains(stderr, "nothing was sent") {
				t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
			}
		})
	}
}
