package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
)

// TestSmallVerbsOpenWithTheSummaryFrame: through the front door each of the
// one-line and short-report verbs (agents, memory, mode, dashboard, inbox,
// site, implement, reading, library) opens with the approved frame (an empty
// line, the title with its grey mode, an empty line) and its first facts,
// and each verb whose rows moved behind --list takes it (memory's rows are
// `abcd memory list`, site drops none, and reading takes no operand at all);
// --list leaves --json as it was.
func TestSmallVerbsOpenWithTheSummaryFrame(t *testing.T) {
	run := func(t *testing.T, args ...string) (int, string, string) {
		t.Helper()
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		return code, out.String(), errb.String()
	}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T)
		args  []string
		want  string
		list  bool
	}{
		{"agents", func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv(runner.HostSessionEnv, "")
			t.Chdir(t.TempDir())
		}, []string{"agents", "--all"}, "\n  abcd agents every launch\n\n  0 launches\n", true},
		{"memory", func(t *testing.T) { memoryFixture(t) }, []string{"memory"}, "\n  abcd memory\n\n  0 notes\n", false},
		{"mode", func(t *testing.T) { t.Chdir(awayCheckout(t)) }, []string{"mode"}, "\n  abcd mode\n\n  managed\n  nobody is waiting\n", true},
		{"dashboard", func(t *testing.T) { dashboardHomeFixture(t) }, []string{"dashboard"},
			"\n  abcd dashboard\n\n  Not running\n\n  Run abcd dashboard start\n", true},
		{"inbox", func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			repo, _ := gitRepoNoStore(t)
			t.Chdir(repo)
		}, []string{"inbox"}, "\n  abcd inbox\n\n  0 reports wait\n", true},
		{"site", func(t *testing.T) {
			hermeticEnv(t)
			repo := newRepo(t)
			repo.Write("README.md", "x\n")
			repo.Commit("init")
			t.Chdir(repo.Root())
		}, []string{"site"}, "\n  abcd site\n\n  No site declared\n  .abcd/site.json\n", false},
		{"implement", func(t *testing.T) { implementRepo(t) }, []string{"implement"},
			"\n  abcd implement no window\n\n  0 sessions\n  0 claims\n", true},
		{"reading", func(t *testing.T) { t.Chdir(readingRepo(t)) }, []string{"reading"}, "\n  abcd reading assembler ", false},
		{"library", func(t *testing.T) { sourceCheckout(t) }, []string{"library"},
			"\n  abcd library\n\n  ! Sources corpus: none\n    abcd library init\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LC_ALL", "en_GB.UTF-8")
			t.Setenv("COLUMNS", "")
			t.Setenv("NO_COLOR", "")
			tc.setup(t)
			code, out, errOut := run(t, tc.args...)
			if code != 0 || !strings.HasPrefix(out, tc.want) {
				t.Errorf("abcd %s: exit %d, want 0 and output opening\n%q\ngot\n%q\n%s", strings.Join(tc.args, " "), code, tc.want, out, errOut)
			}
			for _, line := range strings.Split(out, "\n") {
				if n := len([]rune(line)); n > 52 {
					t.Errorf("abcd %s: a line %d columns wide: %q", strings.Join(tc.args, " "), n, line)
				}
			}
			if !tc.list {
				return
			}
			listArgs := append(append([]string{}, tc.args...), "--list")
			code, out, errOut = run(t, listArgs...)
			if code != 0 || !strings.HasPrefix(out, "\n  abcd "+tc.args[0]) || !strings.Contains(strings.SplitN(out, "\n", 3)[1], "list") {
				t.Errorf("abcd %s: exit %d, want 0 and a list frame:\n%s%s", strings.Join(listArgs, " "), code, out, errOut)
			}
			_, a, _ := run(t, append(append([]string{}, tc.args...), "--json")...)
			_, b, _ := run(t, append(listArgs, "--json")...)
			if a != b {
				t.Errorf("abcd %s: --list changes the --json payload:\n%s\n---\n%s", strings.Join(tc.args, " "), a, b)
			}
		})
	}
}
