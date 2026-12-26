package cli

// The stand-in home of a gated go test (iss-2612232316506102): where
// ABCD_TEST_HOME names a folder nobody can make, `implement load --wait` gives
// it as HOME to a go test and to nothing else. Every test here pins HOME to a
// folder of its own first, and the go test it starts is the probe of
// internal/abcdhome.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/gittest"
)

// standInPath is the stand-in this repository's scripts/abcd.sh and Makefile name.
const standInPath = "/a-test-must-set-its-own-HOME"

// standInFixture opens the gate on a quiet fake machine for a person whose home
// is a folder of the test's own, with Go's folders pinned at what they are now,
// so the probe compiles nothing afresh, and ABCD_TEST_HOME naming standIn.
func standInFixture(t *testing.T, standIn string) (person, probe string) {
	t.Helper()
	probe, err := filepath.Abs(filepath.Join("..", "..", "abcdhome"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := exec.Command("go", "env", "-json", "GOCACHE", "GOMODCACHE", "GOPATH", "GOENV").Output()
	if err != nil {
		t.Fatal(err)
	}
	var folders map[string]string
	if err := json.Unmarshal(raw, &folders); err != nil {
		t.Fatal(err)
	}
	waitFixture(t, machine(3, 3, 3))
	reexecFixture(t)
	person = os.Getenv("HOME")
	for name, v := range folders {
		t.Setenv(name, v)
	}
	// The gate that runs this test leaves its own narrow GOFLAGS behind, which
	// would turn the inner waiter into a whole run.
	t.Setenv("GOFLAGS", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("GIT_CONFIG_COUNT", "")
	t.Setenv("ABCD_LOAD_CHECK_HOME", "")
	t.Setenv("ABCD_TEST_HOME", standIn)
	return person, probe
}

// gatedProbe runs the probe in mode as a narrow go test through the gate.
func gatedProbe(t *testing.T, probe, mode string, flags ...string) (int, string, string) {
	t.Helper()
	t.Setenv("ABCD_TEST_PROBE", mode)
	cmd := append([]string{"go", "-C", probe, "test", "-trimpath", "-run", "^TestStandInProbe$", "-v"}, flags...)
	return implementCLI(t, narrowArgs(append(cmd, ".")...)...)
}

// wantProbeLines holds the probe's output to each line.
func wantProbeLines(t *testing.T, out string, lines ...string) {
	t.Helper()
	for _, want := range lines {
		if !strings.Contains(out, "PROBE "+want+"\n") {
			t.Errorf("the probe did not say %q:\n%s", want, out)
		}
	}
}

// TestImplementLoadWaitGivesAGoTestTheStandInHome: the go test's HOME is the
// stand-in, Go's folders are the ones the real home answered, the names that
// lead back to the person are gone and git is told to make up no name.
func TestImplementLoadWaitGivesAGoTestTheStandInHome(t *testing.T) {
	person, probe := standInFixture(t, standInPath)
	// As under a walled stage: the person's home is named apart from HOME.
	other := t.TempDir()
	t.Setenv("ABCD_PERSON_HOME", other)
	t.Setenv("ABCD_STAGE_HOME", person)
	// The fixture's git environment has set XDG_CONFIG_HOME and XDG_DATA_HOME.
	t.Setenv("XDG_STATE_HOME", filepath.Join(person, "state"))
	for _, name := range []string{"XDG_BIN_HOME", "GIT_CONFIG_GLOBAL", "CLAUDE_CONFIG_DIR", "GH_CONFIG_DIR"} {
		t.Setenv(name, filepath.Join(t.TempDir(), "own"))
	}
	code, out, errOut := gatedProbe(t, probe, "print", "-count=1")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	wantProbeLines(t, out,
		"XDG_CONFIG_HOME unset",
		"XDG_DATA_HOME unset",
		"XDG_STATE_HOME unset",
		"XDG_BIN_HOME unset",
		"GIT_CONFIG_GLOBAL unset",
		"CLAUDE_CONFIG_DIR unset",
		"GH_CONFIG_DIR unset",
		"HOME="+standInPath,
		"MachineHome="+standInPath+" err=false",
		"GOCACHE="+os.Getenv("GOCACHE"),
		"GOMODCACHE="+os.Getenv("GOMODCACHE"),
		"GOPATH="+os.Getenv("GOPATH"),
		"GOENV="+os.Getenv("GOENV"),
		"XDG_CACHE_HOME="+filepath.Join(person, ".cache"),
		"ABCD_PERSON_HOME unset",
		"ABCD_STAGE_HOME unset",
		"ABCD_LOAD_CHECK_HOME="+other,
		"ABCD_TEST_HOME unset",
		"useConfigOnly=true",
	)
}

// TestImplementLoadWaitWithoutTheVariableChangesNothing: no ABCD_TEST_HOME, and
// the go test finds what it found before.
func TestImplementLoadWaitWithoutTheVariableChangesNothing(t *testing.T) {
	person, probe := standInFixture(t, "")
	other := t.TempDir()
	t.Setenv("ABCD_PERSON_HOME", other)
	t.Setenv("ABCD_STAGE_HOME", person)
	code, out, errOut := gatedProbe(t, probe, "print", "-count=1")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	wantProbeLines(t, out,
		"HOME="+person,
		"MachineHome="+other+" err=false",
		"XDG_CACHE_HOME=",
		"XDG_CONFIG_HOME="+filepath.Join(person, ".config"),
		"XDG_DATA_HOME="+filepath.Join(person, ".local", "share"),
		"ABCD_PERSON_HOME="+other,
		"ABCD_STAGE_HOME="+person,
		"ABCD_LOAD_CHECK_HOME=",
		"useConfigOnly=",
	)
}

// TestImplementLoadWaitLeavesAnotherCommandsHomeAlone: a make or a script keeps
// the real home, since a preflight's stages ask the gate again.
func TestImplementLoadWaitLeavesAnotherCommandsHomeAlone(t *testing.T) {
	person, _ := standInFixture(t, standInPath)
	other := t.TempDir()
	t.Setenv("ABCD_PERSON_HOME", other)
	code, out, errOut := implementCLI(t, "implement", "load", "--wait", "--timeout", "1m", "--", "env")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	for _, want := range []string{"HOME=" + person, "ABCD_PERSON_HOME=" + other, "ABCD_TEST_HOME=" + standInPath, "GIT_CONFIG_COUNT="} {
		if !strings.Contains("\n"+out, "\n"+want+"\n") {
			t.Errorf("the command's environment has no line %q", want)
		}
	}
}

// TestImplementLoadWaitFailsATestThatWritesIntoHOME: the write fails, and what
// it says names the folder, which says what to do.
func TestImplementLoadWaitFailsATestThatWritesIntoHOME(t *testing.T) {
	_, probe := standInFixture(t, standInPath)
	code, out, errOut := gatedProbe(t, probe, "write", "-count=1")
	if code == 0 {
		t.Fatalf("the write went through:\n%s%s", out, errOut)
	}
	for _, want := range []string{"write: open " + standInPath, "mkdir: mkdir " + standInPath} {
		if !strings.Contains(out, want) {
			t.Errorf("the failure lacks %q:\n%s%s", want, out, errOut)
		}
	}
}

// TestImplementLoadWaitStandInResultsAreStored: the stand-in is one path in
// every run, so go serves the second run from its store.
func TestImplementLoadWaitStandInResultsAreStored(t *testing.T) {
	_, probe := standInFixture(t, standInPath)
	code, out, errOut := gatedProbe(t, probe, "print")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	code, out, errOut = gatedProbe(t, probe, "print")
	if code != 0 || !strings.Contains(out, "(cached)") {
		t.Fatalf("exit %d; the second run was not served from the store:\n%s%s", code, out, errOut)
	}
	wantProbeLines(t, out, "HOME="+standInPath)
}

// TestImplementLoadWaitRefusesAStandInThatIsNone: a relative path, one that
// exists and one that can be made are refused with the reason, nothing started,
// and the probe for the last leaves nothing behind.
func TestImplementLoadWaitRefusesAStandInThatIsNone(t *testing.T) {
	makable := filepath.Join(t.TempDir(), "nobody", "home")
	for name, c := range map[string]struct{ value, reason string }{
		"relative": {"relative/home", "is not an absolute path"},
		"exists":   {t.TempDir(), "exists"},
		"makable":  {makable, "can be made"},
	} {
		t.Run(name, func(t *testing.T) {
			_, probe := standInFixture(t, c.value)
			code, out, errOut := gatedProbe(t, probe, "print", "-count=1")
			if code != 2 || !strings.Contains(errOut, "ABCD_TEST_HOME") || !strings.Contains(errOut, c.reason) {
				t.Errorf("exit %d, want 2 naming ABCD_TEST_HOME and %q:\n%s%s", code, c.reason, out, errOut)
			}
			if strings.Contains(out, "TestStandInProbe") {
				t.Errorf("the go test started:\n%s", out)
			}
		})
	}
	if _, err := os.Lstat(filepath.Dir(makable)); err == nil {
		t.Error("the check for a folder that can be made left one behind")
	}
}

// TestImplementLoadWaitSaysTheStandInWasMade: a run that makes the folder, as
// root can, is told so, since the next one is refused.
func TestImplementLoadWaitSaysTheStandInWasMade(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes past the mode this test closes its parent with")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	made := filepath.Join(locked, "home")
	_, probe := standInFixture(t, made)
	t.Setenv("ABCD_TEST_PROBE_MAKE", made)
	code, out, errOut := gatedProbe(t, probe, "make", "-count=1")
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "exists after the go test") {
		t.Fatalf("nothing said the folder now exists:\n%s%s", out, errOut)
	}
}

// TestTheStandInEnvKeepsWhatWasThere: git's new entry goes after any already
// there, a XDG_CACHE_HOME the person set stands, and with no variable the
// environment is the one handed in and no go is asked.
func TestTheStandInEnvKeepsWhatWasThere(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	home, cache := t.TempDir(), t.TempDir()
	env := []string{"HOME=" + home, "XDG_CACHE_HOME=" + cache, "PATH=" + os.Getenv("PATH"),
		"GOCACHE=" + filepath.Join(home, "build"), "GOPATH=" + filepath.Join(home, "gopath"),
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.abbrev", "GIT_CONFIG_VALUE_0=12"}
	// TestEnv asks this go under env's fresh HOME where its folders are.
	gittest.GoTelemetryOff(t, env)
	got, err := implement.TestEnv(append(env, implement.TestHomeEnv+"="+standInPath), goBin)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"HOME=" + standInPath, "XDG_CACHE_HOME=" + cache, "GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=core.abbrev", "GIT_CONFIG_VALUE_0=12",
		"GIT_CONFIG_KEY_1=user.useConfigOnly", "GIT_CONFIG_VALUE_1=true"} {
		if !slices.Contains(got, want) {
			t.Errorf("the environment has no %q", want)
		}
	}
	same, err := implement.TestEnv(env, filepath.Join(home, "no-go-here"))
	if err != nil || !slices.Equal(same, env) {
		t.Errorf("with no variable: %v, %v", same, err)
	}
}
