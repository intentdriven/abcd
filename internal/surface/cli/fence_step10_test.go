package cli

// fence_step10_test.go is spc-2610161751056096 step 10 at the front doors: what
// the offered install runs and is handed, where the check and the install keep
// out of, and what a fenced run says as it starts.

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/fence"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// installStands puts a stand-in npm and node in a folder of their own, and
// returns that folder and the file the npm writes its environment to.
func installStands(t *testing.T) (bin, log string) {
	t.Helper()
	bin, log = t.TempDir(), filepath.Join(t.TempDir(), "env")
	for name, body := range map[string]string{"npm": "#!/bin/sh\n/usr/bin/env > '" + log + "'\n", "node": "#!/bin/sh\nexit 0\n"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin, log
}

// planted writes a program of each name into dir that records that it ran.
func planted(t *testing.T, dir string, names ...string) (ran func() bool) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "ran")
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n: > '"+marker+"'\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return func() bool { _, err := os.Stat(marker); return err == nil }
}

func installCommand() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.SetOut(&strings.Builder{})
	cmd.SetErr(&strings.Builder{})
	cmd.SetContext(context.Background())
	return cmd
}

// TestTheInstallIsHandedNoKeyAndRunsNothingOfTheRepository.
func TestTheInstallIsHandedNoKeyAndRunsNothingOfTheRepository(t *testing.T) {
	repo := t.TempDir()
	bin, log := installStands(t)
	// A folder of the repository on PATH, ahead of the system's, with no node in it.
	mine := filepath.Join(repo, "bin")
	ran := planted(t, mine, "uname")
	t.Setenv("PATH", strings.Join([]string{bin, mine, "/usr/bin", "/bin"}, string(os.PathListSeparator)))
	for _, name := range []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "OPENAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_APPLICATION_CREDENTIALS"} {
		t.Setenv(name, "a-value")
	}
	// A credential under a name that reads as none, and one inside an address.
	t.Setenv("FORGE_PAT", "a-value")
	t.Setenv("DATABASE_URL", "postgres://u:a-value@db.example/x")
	t.Setenv("HTTPS_PROXY", "http://u:a-value@proxy.example:8080")
	t.Setenv("HTTP_PROXY", "http://proxy.example:8080")
	if err := fenceInstall(context.Background(), installCommand(), repo); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	// A failure says names alone: where this fails, the values may be the
	// developer's own.
	var names, keyed []string
	for _, line := range strings.Split(string(raw), "\n") {
		name, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		names = append(names, name)
		if strings.Contains(value, "a-value") {
			keyed = append(keyed, name)
		}
	}
	if strings.Contains(string(raw), "a-value") {
		t.Errorf("the install was handed a key, under %v", keyed)
	}
	if !strings.Contains(string(raw), "HTTP_PROXY=http://proxy.example:8080\n") {
		t.Errorf("the install was not handed the proxy, only %v", names)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if path, ok := strings.CutPrefix(line, "PATH="); ok && strings.Contains(path, repo) {
			t.Errorf("the install's PATH holds a folder of the repository: %s", path)
		}
	}
	if ran() {
		t.Error("a program of the repository ran")
	}

	// A node of the repository ahead of every other: nothing is installed.
	node := planted(t, mine, "node")
	t.Setenv("PATH", strings.Join([]string{mine, bin}, string(os.PathListSeparator)))
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	if err := fenceInstall(context.Background(), installCommand(), repo); err == nil {
		t.Error("the install ran beside a node of the repository")
	}
	if _, err := os.Stat(log); err == nil || node() {
		t.Error("something ran")
	}
}

// TestFromALinkedWorktreeNothingOfTheMainCheckoutRuns, by the install or by the
// check.
func TestFromALinkedWorktreeNothingOfTheMainCheckoutRuns(t *testing.T) {
	g := gittest.NewRepo(t)
	g.Git("commit", "-q", "--allow-empty", "-m", "first")
	tree := filepath.Join(t.TempDir(), "tree")
	g.Git("worktree", "add", "-q", "--detach", tree)
	mine := filepath.Join(g.Root(), "bin")
	ran := planted(t, mine, "npm", "node", "srt")
	t.Setenv("PATH", mine)
	if err := fenceInstall(context.Background(), installCommand(), tree); err == nil {
		t.Error("the install ran a program of the main checkout")
	}
	if fenceRuntimeMissing(tree) {
		t.Error("a runtime in the main checkout reads as missing, not as refused")
	}
	cfg := &runner.Config{}
	if _, _, err := fenceCheck(context.Background(), cfg, tree, false); err == nil {
		t.Error("the check admitted a runtime in the main checkout")
	}
	if ran() {
		t.Error("a program of the main checkout ran")
	}
}

// TestTheInstallQuestionSaysTheRightsAndTheScripts, before the yes.
func TestTheInstallQuestionSaysTheRightsAndTheScripts(t *testing.T) {
	s := seamFence(t, "darwin")
	seamCaller(t, caller{terminal: true, look: hostLook{state: noHostSession}})
	var said strings.Builder
	cmd := installCommand()
	cmd.SetIn(strings.NewReader("n\n"))
	cmd.SetErr(&said)
	if offerFence(cmd, fenceAsk{prefix: "abcd build", repo: t.TempDir()}) || s.installs != 0 {
		t.Fatal("a no installed")
	}
	question := strings.Index(said.String(), "Install it now?")
	for _, want := range []string{"your own rights", "install scripts of the package and of what it depends on", "only the package's own version is fixed"} {
		if at := strings.Index(said.String(), want); at < 0 || at > question {
			t.Errorf("before the yes it does not say %q:\n%s", want, said.String())
		}
	}
}

// TestAFencedRunSaysOnceWhatIsNotHeld: the full check's line where the run has
// one, the three costs of the port rules where its agents run tests, and the
// line on an older go only then.
func TestAFencedRunSaysOnceWhatIsNotHeld(t *testing.T) {
	lines := []string{"full check runs unfenced", "starts listening on this computer after the agent's fence went up",
		"a computer nearby may connect", "whatever you later send to that port", "older than 1.27"}
	for name, c := range map[string]struct {
		ask   fenceAsk
		oldGo bool
		want  []bool
	}{
		"an interview":          {fenceAsk{prefix: "abcd reflect"}, true, []bool{false, false, false, false, false}},
		"a run with no tests":   {fenceAsk{prefix: "abcd drain", checks: true}, true, []bool{true, false, false, false, false}},
		"a run that runs tests": {fenceAsk{prefix: "abcd build", checks: true, tests: true}, false, []bool{true, true, true, true, false}},
		"and on an older go":    {fenceAsk{prefix: "abcd build", checks: true, tests: true}, true, []bool{true, true, true, true, true}},
	} {
		seamFence(t, "darwin")
		fenceGoOld = func(context.Context, string) bool { return c.oldGo }
		var said strings.Builder
		cmd := installCommand()
		cmd.SetErr(&said)
		fenceSayFenced(cmd, c.ask)
		fenceSayFenced(cmd, c.ask)
		for i, line := range lines {
			want := 0
			if c.want[i] {
				want = 1
			}
			if got := strings.Count(said.String(), line); got != want {
				t.Errorf("%s: %q said %d times, want %d:\n%s", name, line, got, want, said.String())
			}
		}
	}
}

// trialFence records what a check hands the fence.
type trialFence struct {
	fence.Fence
	trial fence.Policy
}

func (f *trialFence) Check(_ context.Context, _ fence.Admit, trial fence.Policy) (fence.Evidence, error) {
	f.trial = trial
	return fence.Evidence{}, nil
}

// TestTheCheckIsHandedWhatALaunchGets: the front door's own check gives the
// fence the system's read list, the credential stores refused and, where tests
// run, the ports kept shut.
func TestTheCheckIsHandedWhatALaunchGets(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("no read list is written for this system")
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gitutil.SwapAccountHomeForTest(func() (string, error) { return home, nil }))
	t.Setenv("CODEX_HOME", "")
	cfg, err := runner.Load(layered.Roots{Home: home})
	if err != nil {
		t.Fatal(err)
	}
	stand := &trialFence{}
	was := fenceAdapter
	t.Cleanup(func() { fenceAdapter = was })
	var writable []string
	fenceAdapter = func(_ string, _, w []string) fence.Fence {
		writable = w
		return stand
	}
	if _, _, err := fenceCheck(context.Background(), cfg, t.TempDir(), true); err != nil {
		t.Fatal(err)
	}
	for _, at := range []string{"worktrees", "fence", "profiles", "stage-homes"} {
		if !slices.Contains(writable, abcdhome.Path(home, at)) {
			t.Errorf("abcd's %s, where a launch writes, is not among %q", at, writable)
		}
	}
	p := stand.trial
	for _, at := range []string{"/bin", "/usr/bin", "/usr/sbin", "/System"} {
		if !slices.Contains(p.Read, at) {
			t.Errorf("%s is not on the check's read list: %q", at, p.Read)
		}
	}
	for _, store := range []string{".ssh", ".aws", ".codex"} {
		if !slices.Contains(p.ReadDeny, filepath.Join(home, store)) {
			t.Errorf("the account's %s is not refused: %q", store, p.ReadDeny)
		}
	}
	if !p.RunsTests || len(p.ListenDeny) == 0 {
		t.Errorf("tests %v, ports kept shut %v", p.RunsTests, p.ListenDeny)
	}
}
