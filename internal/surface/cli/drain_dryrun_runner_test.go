package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/drainrule"
)

// The read-only run a drive rehearses a release with loads the runner
// configuration as the drive will, also in a stage's environment, where HOME is
// the stage's: a release that refuses the file is not taken.
func TestDrainDryRunRefusesARunnerConfigurationThatDoesNotLoad(t *testing.T) {
	for name, staged := range map[string]bool{"the person's HOME": false, "a stage's HOME": true} {
		t.Run(name, func(t *testing.T) {
			drainRuleRepo(t, drainrule.ProposalFrontmatter())
			person, home := t.TempDir(), t.TempDir()
			t.Setenv("HOME", home)
			if staged {
				t.Setenv(abcdhome.StageHomeEnv, home)
				t.Setenv(abcdhome.PersonHomeEnv, person)
			} else {
				person = home
			}
			if code, text := runText("drain", "--dry-run", "--json")(); code != 0 {
				t.Fatalf("with no configuration, exit %d:\n%s", code, text)
			}
			file := abcdhome.Path(person, "config.json")
			if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(`{"runner":{"claud":{}}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			code, text := runText("drain", "--dry-run", "--json")()
			if code == 0 || !strings.Contains(text, "claud") {
				t.Errorf("exit %d, want a refusal that names the setting:\n%s", code, text)
			}
		})
	}
}
