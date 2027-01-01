package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/drainrule"
)

// The dry run reads the configuration layers for that load, so it says what
// they say: here, once, that the machine's file was not read.
func TestDrainDryRunSaysWhyTheMachineFileWasNotRead(t *testing.T) {
	drainRuleRepo(t, drainrule.ProposalFrontmatter())
	plantHome(t)
	var out, said strings.Builder
	if code := Run([]string{"drain", "--dry-run", "--json"}, &out, &said); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, &out, &said)
	}
	if got := strings.Count(said.String(), "abcd: HOME lies inside the git working tree"); got != 1 {
		t.Errorf("the note is said %d times, want once:\n%s", got, &said)
	}
}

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
			var out, said strings.Builder
			code := Run([]string{"drain", "--dry-run", "--json"}, &out, &said)
			if code == 0 || !strings.Contains(out.String(), "claud") || said.Len() != 0 {
				t.Fatalf("exit %d, want a refusal on standard output that names the setting:\n%s%s", code, &out, &said)
			}
			// A release that answers so is not taken, and the drive says why.
			answer := filepath.Join(t.TempDir(), "answer")
			if err := os.WriteFile(answer, []byte(out.String()), 0o600); err != nil {
				t.Fatal(err)
			}
			body := `case "$*" in *--help*) exit 0 ;; esac; cat '` + answer + `'; exit 2`
			err := driveRehearse(context.Background(), candidateFor(t, t.TempDir(), rehearsalScript(t, body)),
				[]string{"abcd", "drain", "--drive", "--yes"})
			if err == nil || !strings.Contains(err.Error(), "claud") {
				t.Errorf("got %v, want it to name the setting", err)
			}
		})
	}
}
