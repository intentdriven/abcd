package cli

// The tests of the load gate's write protection: when the gate puts its command
// under the wall and when it does not, the make target it runs before the wall,
// what the preflight receipt says of a run, when a release cut is refused, and,
// on macOS, the gate against the true sandbox.
//
// The person these tests protect is never the real one. protectedGate gives
// each test a temporary HOME, names it as the only home to protect and as the
// account's home, where protect.off is read, and most tests put a fake wall in
// place of the system's. A test that has the true sandbox around a shell
// command also has it refuse the account's own home whole
// (realWallShielded), so a fault in the command cannot reach it. The test that
// runs a go test under the true sandbox does not: it keeps Go's own folders
// where they really are, so that it compiles nothing afresh.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/gittest"
)

// fakeWall marks a command it wraps with WALLED=1, through env, which starts
// the command in its own place.
type fakeWall struct {
	err  error
	argv [][]string
	got  []writewall.Protection
}

func (f *fakeWall) Wrap(_ context.Context, p writewall.Protection, argv []string) ([]string, error) {
	f.argv, f.got = append(f.argv, argv), append(f.got, p)
	if f.err != nil {
		return nil, f.err
	}
	return append([]string{"/usr/bin/env", "WALLED=1"}, argv...), nil
}

// protectedGate opens the gate on a fake machine for a repository that asks for
// protection, with wall as this system's and the fixture's home as the only one.
func protectedGate(t *testing.T, wall writewall.Wall, snap ...machineload.Snapshot) string {
	t.Helper()
	if len(snap) == 0 {
		snap = []machineload.Snapshot{machine(3, 3, 3)}
	}
	waitFixture(t, snap...)
	reexecFixture(t)
	home, err := filepath.EvalSymlinks(os.Getenv("HOME"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	prevWall, prevHomes := loadWall, loadHomes
	loadWall = func() writewall.Wall { return wall }
	loadHomes = func() ([]string, error) { return []string{home}, nil }
	t.Cleanup(func() { loadWall, loadHomes = prevWall, prevHomes })
	t.Setenv(writewall.ProtectEnv, "1")
	t.Setenv(writewall.SkippedEnv, "")
	t.Setenv("WALLED", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GOENV", "")
	t.Setenv("GIT_CONFIG_GLOBAL", "")
	t.Setenv("ZDOTDIR", "")
	for _, name := range []string{"XDG_DATA_HOME", "CLAUDE_CONFIG_DIR", "CODEX_HOME", "CARGO_HOME", "DOCKER_CONFIG",
		"GH_CONFIG_DIR", "GNUPGHOME", "CLOUDSDK_CONFIG", "AWS_CONFIG_FILE", "AWS_SHARED_CREDENTIALS_FILE", "NETRC",
		"NPM_CONFIG_USERCONFIG", "npm_config_userconfig", "KUBECONFIG",
		// A folder of these that lies in this checkout would be said.
		"GIT_TEMPLATE_DIR", "CLAUDE_CODE_PLUGIN_CACHE_DIR", "CLAUDE_CODE_PLUGIN_SEED_DIR", "CLAUDE_CODE_PLUGIN_DIRS",
		"CODEX_SQLITE_HOME", "OPENCODE_CONFIG_DIR", "OPENCODE_TEST_HOME", "OPENCODE_TEST_MANAGED_CONFIG_DIR",
		"DOCKER_CERT_PATH", "AWS_DATA_PATH", "PNPM_CONFIG_HOME", "BASH_COMPLETION_USER_DIR", "VSCODE_EXTENSIONS",
		"VSCODE_PORTABLE", writewall.WorksEnv} {
		t.Setenv(name, "")
	}
	accountHomeIs(t, home)
	return home
}

// accountHomeIs names home as the one the account database names, where the
// person's protect.off is read.
func accountHomeIs(t *testing.T, home string) {
	t.Helper()
	prev := writewall.AccountHome
	writewall.AccountHome = func() (string, error) { return home, nil }
	t.Cleanup(func() { writewall.AccountHome = prev })
}

// shieldedWall is the real wall also refusing the account's own home whole, so
// that a fault in a test's command cannot reach it.
type shieldedWall struct {
	wall    writewall.Wall
	account string
}

func (s shieldedWall) Wrap(ctx context.Context, p writewall.Protection, argv []string) ([]string, error) {
	p.Folders = append(slices.Clone(p.Folders), s.account)
	return s.wall.Wrap(ctx, p, argv)
}

// gate runs command through the first gate with flags.
func gate(t *testing.T, flags []string, command ...string) (int, string, string) {
	t.Helper()
	args := append([]string{"implement", "load", "--wait", "--timeout", "1m"}, flags...)
	return implementCLI(t, append(append(args, "--"), command...)...)
}

const sayMarks = `echo walled=$WALLED skipped=$ABCD_PROTECT_SKIPPED`

func TestTheGateProtectsItsCommandWhereTheRepositoryAsks(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, home string, wall *fakeWall)
		flags []string
		out   string
		said  string
		calls int
	}{
		{"not asked", func(t *testing.T, _ string, _ *fakeWall) { t.Setenv(writewall.ProtectEnv, "") }, nil, "walled= skipped=\n", "", 0},
		{"asked", nil, nil, "walled=1 skipped=\n", "", 1},
		{"a mark in the environment", func(t *testing.T, _ string, _ *fakeWall) { t.Setenv(writewall.SkippedEnv, "1") }, nil, "walled=1 skipped=\n", "", 1},
		{"no wall can be started", func(_ *testing.T, _ string, w *fakeWall) {
			w.err = &writewall.CannotError{Reason: "already inside one"}
		}, nil, "walled= skipped=\n", "not protected by the gate: already inside one", 1},
		{"the person turned it off", func(t *testing.T, home string, _ *fakeWall) {
			protectOff(t, home)
		}, nil, "walled= skipped=\n", "not protected by the gate: protect.off", 0},
		{"off for this run", nil, []string{"--unprotected"}, "walled= skipped=1\n", "NOT PROTECTED: --unprotected", 0},
		{"a mark inherited where nothing is asked", func(t *testing.T, _ string, _ *fakeWall) {
			t.Setenv(writewall.ProtectEnv, "")
			t.Setenv(writewall.SkippedEnv, "1")
		}, nil, "walled= skipped=\n", "", 0},
		{"a mark inherited where the person turned it off", func(t *testing.T, home string, _ *fakeWall) {
			t.Setenv(writewall.SkippedEnv, "1")
			protectOff(t, home)
		}, nil, "walled= skipped=\n", "not protected by the gate: protect.off", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			wall := &fakeWall{}
			home := protectedGate(t, wall)
			if c.setup != nil {
				c.setup(t, home, wall)
			}
			code, out, errOut := gate(t, c.flags, "/bin/sh", "-c", sayMarks)
			if code != 0 || !strings.Contains(out, c.out) {
				t.Fatalf("exit %d, want %q:\n%s%s", code, c.out, out, errOut)
			}
			if len(wall.got) != c.calls {
				t.Errorf("the wall was asked %d times, want %d", len(wall.got), c.calls)
			}
			if c.said == "" {
				if strings.Contains(errOut, "protect") {
					t.Errorf("stderr speaks of protection:\n%s", errOut)
				}
			} else if !strings.Contains(errOut, c.said) {
				t.Errorf("stderr lacks %q:\n%s", c.said, errOut)
			}
			if c.name == "asked" && !slices.Contains(wall.got[0].Files, filepath.Join(home, ".gitconfig")) {
				t.Errorf("the protection does not cover the home's .gitconfig: %q", wall.got[0].Files)
			}
		})
	}
}

// TestTheGateSaysWhenTheAccountHasNoKnownHome: the list then lacks the
// account's own home wherever HOME is another, which the gate's reader is told.
func TestTheGateSaysWhenTheAccountHasNoKnownHome(t *testing.T) {
	home := protectedGate(t, &fakeWall{})
	loadHomes = func() ([]string, error) { return []string{home}, errors.New("no entry") }
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", sayMarks)
	if code != 0 || !strings.Contains(out, "walled=1") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "the account database names no home") {
		t.Errorf("stderr does not say that the account's home is not known:\n%s", errOut)
	}
}

// protectOff writes the person's own protect.off into the fixture's home.
func protectOff(t *testing.T, home string) {
	t.Helper()
	dir := abcdhome.Path(home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"protect":{"off":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheGateRunsNothingUnderABrokenWall(t *testing.T) {
	home := protectedGate(t, &fakeWall{err: errors.New("the write protection's rules do not load")})
	made := filepath.Join(home, "ran")
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", `: > "$1"`, "sh", made)
	if code != 127 || !strings.Contains(errOut, "the command was not run") || !strings.Contains(errOut, "UNPROTECTED=1") {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
	if gateGaveUpIn([]byte(errOut)) != "" {
		t.Errorf("a broken wall reads as a gate that gave up:\n%s", errOut)
	}
	if _, err := os.Lstat(made); err == nil {
		t.Error("the command ran")
	}
}

func TestAProtectedCommandThatFailsSaysItWasProtected(t *testing.T) {
	protectedGate(t, &fakeWall{})
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", "exit 3")
	if !strings.Contains(protectedFailureNote, "setuid") {
		t.Error("the closing line does not name a program the wall will not start")
	}
	if code != 3 || !strings.Contains(errOut, protectedFailureNote) {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "UNPROTECTED=1") {
		t.Errorf("the closing line names no switch that make takes:\n%s", errOut)
	}
}

// TestATrialThatDidNotEndReadsAsAGateGivingUp: the computer's load, not the
// lane, so a drive opens no fix round for it.
func TestATrialThatDidNotEndReadsAsAGateGivingUp(t *testing.T) {
	protectedGate(t, &fakeWall{err: fmt.Errorf("could not be tried: %w within 30s", writewall.ErrTrialTimedOut)})
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", sayMarks)
	if code == 0 || strings.Contains(out, "walled=") {
		t.Fatalf("exit %d, want the command not run:\n%s%s", code, out, errOut)
	}
	if line := gateGaveUpIn([]byte(errOut)); !strings.Contains(line, "the trial did not end") {
		t.Errorf("a drive reads no gate giving up in %q", errOut)
	}
}

// TestAProtectedGoTestStaysInTheNarrowQueue: the gate judges the command as it
// was given and puts the wall around it only as it starts, so a go test a
// repository asks to protect opens past a live race run, which holds a whole
// run shut.
func TestAProtectedGoTestStaysInTheNarrowQueue(t *testing.T) {
	t.Setenv(implement.TestHomeEnv, standInPath)
	wall := &fakeWall{}
	protectedGate(t, wall, machine(3, 3, 3, liveRace))
	t.Setenv(implement.TestHomeEnv, "")
	fakeGo(t, "", 0)
	code, out, errOut := implementCLI(t, narrowArgs("go", "test", "-count=1", "./internal/core/spec")...)
	if code != 0 || !strings.Contains(out, "narrow gate open") || strings.Contains(out, "waiting for capacity") {
		t.Fatalf("exit %d, want the narrow gate:\n%s%s", code, out, errOut)
	}
	if len(wall.argv) != 1 || !slices.Equal(wall.argv[0][1:], []string{"test", "-count=1", "./internal/core/spec"}) {
		t.Errorf("the wall was given %q", wall.argv)
	}
}

// TestTheGateLeavesACommandThatStartsItsOwnSandbox: macOS starts no sandbox
// inside another, so the hand-made forms of a protected run keep working.
func TestTheGateLeavesACommandThatStartsItsOwnSandbox(t *testing.T) {
	for _, c := range []struct {
		argv []string
		own  bool
	}{
		{[]string{"/usr/bin/sandbox-exec", "-f", "p.sb", "sh", "runs"}, true},
		{[]string{"env", "HOME=/x", "sandbox-exec", "-f", "p.sb", "true"}, true},
		{[]string{"go", "test", "-exec", "sandbox-exec -f p.sb", "./a"}, true},
		{[]string{"go", "test", "-exec=env HOME=/x /usr/bin/sandbox-exec -f p.sb", "./a"}, true},
		{[]string{"go", "test", "-exec", "env HOME=/x", "./a"}, false},
		{[]string{"go", "test", "-run", "sandbox-exec", "./a"}, false},
		{[]string{"sh", "-c", "sandbox-exec -f p.sb true"}, false},
		{[]string{"echo", "sandbox-exec"}, false},
		{[]string{"env", "-i", "-u", "X", "/usr/bin/sandbox-exec", "true"}, true},
		{[]string{"env", "A=1", "go", "test", "-exec", "sandbox-exec -f p.sb", "./a"}, true},
		{[]string{"env", "go", "test", "-run", "sandbox-exec", "./a"}, false},
		{[]string{"env", "echo", "sandbox-exec"}, false},
		{[]string{"env", "A=sandbox-exec", "true"}, false},
		{[]string{"env", "-u", "sandbox-exec", "true"}, false},
		// The words after -args are the test binary's, not go's.
		{[]string{"go", "test", "./a", "-args", "-exec", "sandbox-exec"}, false},
		{[]string{"go", "test", "./a", "--args", "-exec=sandbox-exec"}, false},
		{[]string{"go", "test", "--exec", "sandbox-exec -f p.sb", "./a"}, true},
		{[]string{"go", "test", "--exec=sandbox-exec -f p.sb", "./a"}, true},
		{[]string{"env", "-S", "sandbox-exec -f p.sb", "true"}, true},
		{[]string{"env", "--split-string", "A=1 sandbox-exec -f p.sb", "true"}, true},
		{[]string{"env", "-S", "A=1 sh", "-c", "sandbox-exec"}, false},
	} {
		if got := startsASandbox(c.argv); got != c.own {
			t.Errorf("startsASandbox(%q) = %v, want %v", c.argv, got, c.own)
		}
	}
	wall := &fakeWall{}
	protectedGate(t, wall)
	fakeGo(t, "", 0)
	code, out, errOut := gate(t, nil, "go", "test", "-exec", "sandbox-exec -f p.sb", "./a")
	if code != 0 || len(wall.got) != 0 || !strings.Contains(errOut, "a sandbox of its own") {
		t.Errorf("exit %d, wall asked %d times:\n%s%s", code, len(wall.got), out, errOut)
	}
}

func TestLaunchShipRefusesWhileTheProtectionIsOff(t *testing.T) {
	home := protectedGate(t, &fakeWall{})
	protectOff(t, home)
	t.Chdir(t.TempDir())
	asJSON := false
	if help := newLaunchShipCommand(&asJSON).Long; !strings.Contains(help, "protect.off") || !strings.Contains(help, writewall.ProtectEnv+"=1") {
		t.Errorf("the help does not say when the verb is refused for the protection:\n%s", help)
	}
	code, out, errOut := implementCLI(t, "launch", "ship")
	if code != 2 || !strings.Contains(errOut, "protect.off") {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
	t.Setenv(writewall.ProtectEnv, "")
	if _, _, errOut := implementCLI(t, "launch", "ship"); strings.Contains(errOut, "protect.off") {
		t.Errorf("a repository that asks for nothing is refused for it:\n%s", errOut)
	}
}

// TestAGoTestIsNotToldToProtect: the variables are the gate's and the proof's,
// and a test sees the same environment with them as without.
func TestAGoTestIsNotToldToProtect(t *testing.T) {
	goBin, err := gatedProgram("go")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	env, err := implement.TestEnv(append(os.Environ(), implement.TestHomeEnv+"="+standInPath,
		writewall.ProtectEnv+"=1", writewall.SkippedEnv+"=1", "ABCD_REQUIRE_REAL_WALL=1"), goBin)
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range env {
		if name, _, _ := strings.Cut(kv, "="); name == writewall.ProtectEnv || name == writewall.SkippedEnv {
			t.Errorf("a go test is given %s", kv)
		}
	}
	if !slices.Contains(env, "ABCD_REQUIRE_REAL_WALL=1") {
		t.Error("a go test lost a variable that is not the gate's")
	}
}

func TestTheReceiptSaysHowTheRunWasProtected(t *testing.T) {
	script, err := filepath.Abs(filepath.Join(implementPkgDir, "..", "..", "..", "scripts", "preflight-receipt.sh"))
	if err != nil {
		t.Fatal(err)
	}
	// Two runs at one commit in one worktree, each with a record of its own.
	const run, other = "1700000000-11", "1700000000-22"
	skipped := "commit HEAD\nprotection skipped\n"
	proven := "commit HEAD\nprotection proven\n"
	for _, c := range []struct {
		name    string
		records map[string]string
		args    []string
		line    string
		refused string
	}{
		{"proven, beside another run's", map[string]string{run: proven, other: skipped}, []string{"proof", run}, "\nprotection proven\n", ""},
		{"off by the person", map[string]string{run: "commit HEAD\nprotection unprotected\n"}, []string{"proof", run}, "\nprotection unprotected\n", ""},
		{"a listed folder left off", map[string]string{run: "commit HEAD\nprotection partial\n"}, []string{"proof", run}, "\nprotection partial\n", ""},
		{"no wall on this system", map[string]string{run: "commit HEAD\nprotection none\n"}, []string{"proof", run}, "", ""},
		{"off for this run, beside another's", map[string]string{run: skipped, other: proven}, []string{"proof", run}, "", "switched off for it"},
		{"a record of another commit", map[string]string{run: "commit 0123\nprotection proven\n"}, []string{"proof", run}, "", "no record"},
		{"only another run's record", map[string]string{other: proven}, []string{"proof", run}, "", "no record"},
		{"a run with no name", map[string]string{run: proven}, []string{"proof", ""}, "", "no record"},
		{"a name that is a path", map[string]string{run: proven}, []string{"proof", "../preflight-protection/" + run}, "", "no record"},
		{"minted by hand", map[string]string{run: skipped}, nil, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			// A preflight around this test names its own clock.
			t.Setenv("ABCD_PREFLIGHT_CLOCK", "")
			repo := newRepo(t)
			repo.Write(".gitignore", ".abcd/.work.local/\n")
			repo.Write("a.txt", "one\n")
			repo.Commit("one")
			head, tree := repo.Git("rev-parse", "HEAD"), repo.Git("rev-parse", "HEAD^{tree}")
			tier := filepath.Join(repo.Root(), ".abcd", ".work.local")
			write := func(path, body string) {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, stage := range []string{"unit", "race"} {
				write(filepath.Join(tier, "preflight-reuse", head, stage+"-aaaaaaaaaaaa"),
					"commit "+head+"\ntree "+tree+"\nstage "+stage+"\nmode reuse\nreused 1\npackages 1\nresult pass\n")
			}
			for name, record := range c.records {
				write(filepath.Join(tier, "preflight-protection", name), strings.ReplaceAll(record, "HEAD", head))
			}
			sh := func(args ...string) string {
				cmd := exec.Command("bash", append([]string{script}, args...)...)
				cmd.Dir, cmd.Env = repo.Root(), gittest.Env(t)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
				return strings.TrimSpace(string(out))
			}
			out := sh(append([]string{"mint", sh("state")}, c.args...)...)
			receipt, err := os.ReadFile(filepath.Join(tier, "preflight-receipts", head))
			if minted := err == nil; minted != (c.refused == "") {
				t.Fatalf("minted = %v:\n%s", minted, out)
			}
			if c.refused != "" && !strings.Contains(out, c.refused) {
				t.Errorf("the reason %q is not given:\n%s", c.refused, out)
			}
			if c.line != "" && !strings.Contains(string(receipt), c.line) {
				t.Errorf("the receipt lacks %q:\n%s", c.line, receipt)
			}
			if c.line == "" && strings.Contains(string(receipt), "\nprotection ") {
				t.Errorf("the receipt speaks of protection:\n%s", receipt)
			}
			// Another run's record is left for that run to read.
			if _, has := c.records[other]; has {
				if _, err := os.Lstat(filepath.Join(tier, "preflight-protection", other)); err != nil {
					t.Errorf("another run's record is gone: %v", err)
				}
			}
		})
	}
}

// realWallShielded is realWallHere with the account's own home refused too.
func realWallShielded(t *testing.T) writewall.Wall {
	t.Helper()
	return shieldedWall{wall: realWallHere(t), account: ownHome(t)}
}

// ownHome is the home the account database names for this account.
func ownHome(t *testing.T) string {
	t.Helper()
	u, err := user.Current()
	if err != nil || u.HomeDir == "" {
		t.Fatalf("the account's home is not known, so nothing is run: %v", err)
	}
	return u.HomeDir
}

// realWallHere skips, or fails where the run requires it, where no sandbox can
// be started.
func realWallHere(t *testing.T) writewall.Wall {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("abcd has no write wall on " + runtime.GOOS)
	}
	return startedWall(t, writewall.Here(), ownHome(t), gittest.SystemTemp)
}

// startedWall is wall once a trial shows it starts here, with the folders the
// test is yet to make moved out of home, which the tests under it refuse whole.
func startedWall(t *testing.T, wall writewall.Wall, home string, elsewhere func() (string, error)) writewall.Wall {
	t.Helper()
	if _, err := wall.Wrap(context.Background(), writewall.Protection{}, []string{"/usr/bin/true"}); err != nil {
		if os.Getenv("ABCD_REQUIRE_REAL_WALL") == "1" {
			t.Fatalf("this run requires the real wall and cannot start one: %v", err)
		}
		t.Skipf("no wall can be started here: %v", err)
	}
	gittest.TempOutside(t, home, elsewhere)
	return wall
}

// TestTheCLIWallTestsMakeStandInsOutsideTheHome: a stand-in made below the home
// those tests refuse whole would be refused with nothing listed. The wall is a
// fake one and every folder a stand-in.
func TestTheCLIWallTestsMakeStandInsOutsideTheHome(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home, elsewhere := filepath.Join(base, "home"), filepath.Join(base, "elsewhere")
	for _, dir := range []string{filepath.Join(home, "tmp"), elsewhere} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("TMPDIR", filepath.Join(home, "tmp"))
	t.Setenv("GOTMPDIR", "")
	// A subtest, since a test's folders all lie below the first one it made.
	t.Run("under the wall", func(t *testing.T) {
		startedWall(t, &fakeWall{}, home, func() (string, error) { return elsewhere, nil })
		made, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(made, elsewhere+string(filepath.Separator)) {
			t.Errorf("a test's folder is made at %s, below the home it refuses", made)
		}
	})
}

// TestRealWallTheGateRefusesAWriteBelowTheHome: a command the gate starts
// writes below a stand-in home and is refused.
func TestRealWallTheGateRefusesAWriteBelowTheHome(t *testing.T) {
	home := protectedGate(t, realWallShielded(t))
	config := filepath.Join(home, ".gitconfig")
	if err := os.WriteFile(config, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	// The path is given whole, from the fixture's home, never read from HOME.
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", `echo changed >> "$1"`, "sh", config)
	if code == 0 || !strings.Contains(errOut, "Operation not permitted") || !strings.Contains(errOut, protectedFailureNote) {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
	if raw, err := os.ReadFile(config); err != nil || string(raw) != "keep" {
		t.Errorf(".gitconfig holds %q, %v", raw, err)
	}
}

// TestRealWallAGatedCommandKeepsItsPlaceInTheProcessTable: the sandbox program
// replaces itself with the command, so the gate and every other run read the
// command's own name and parent, as without a wall.
func TestRealWallAGatedCommandKeepsItsPlaceInTheProcessTable(t *testing.T) {
	protectedGate(t, realWallShielded(t))
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", `echo parent=$PPID; /bin/ps -o comm= -p $$; :`)
	if code != 0 || !strings.Contains(out, "parent="+itoa(os.Getpid())+"\n") || !strings.Contains(out, "/bin/sh\n") {
		t.Errorf("exit %d, want the command a child of this process by its own name:\n%s%s", code, out, errOut)
	}
}

// TestRealWallAGatedGoTestRuns: an ordinary go test passes under the wall.
func TestRealWallAGatedGoTestRuns(t *testing.T) {
	wall := realWallHere(t)
	person, probe := standInFixture(t, standInPath)
	prevWall, prevHomes := loadWall, loadHomes
	loadWall = func() writewall.Wall { return wall }
	loadHomes = func() ([]string, error) { return []string{person}, nil }
	t.Cleanup(func() { loadWall, loadHomes = prevWall, prevHomes })
	t.Setenv(writewall.ProtectEnv, "1")
	code, out, errOut := gatedProbe(t, probe, "print", "-count=1")
	if code != 0 || strings.Contains(errOut, "not protected") {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
}

const insideHelperEnv = "ABCD_CLI_TEST_INSIDE_A_SANDBOX"

// TestHelperTheGateInsideASandbox is no test of its own: the test below starts
// this binary under a sandbox of the hand-made kind.
func TestHelperTheGateInsideASandbox(t *testing.T) {
	if os.Getenv(insideHelperEnv) != "1" {
		t.Skip("started by TestRealWallAGateInsideASandboxStillRuns")
	}
	protectedGate(t, writewall.Here())
	code, out, errOut := gate(t, nil, "/bin/echo", "the command ran")
	_, _ = io.WriteString(os.Stdout, "HELPER exit="+itoa(code)+"\n"+out+errOut)
}

// TestRealWallAGateInsideASandboxStillRuns: a gate already inside a sandbox, as
// a run wrapped by hand is, runs its command and says it is not protected.
func TestRealWallAGateInsideASandboxStillRuns(t *testing.T) {
	realWallHere(t)
	cmd := exec.Command("/usr/bin/sandbox-exec", "-p",
		`(version 1)(allow default)(allow process-exec* (with no-sandbox) (literal "/bin/ps"))(deny file-write* (literal "/nonexistent/x"))`,
		os.Args[0], "-test.run=^TestHelperTheGateInsideASandbox$", "-test.v")
	cmd.Env = append(os.Environ(), insideHelperEnv+"=1")
	out, err := cmd.CombinedOutput()
	for _, want := range []string{"HELPER exit=0", "the command ran\n", "not protected by the gate"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("lacks %q (%v):\n%s", want, err, out)
		}
	}
}

// TestBeforeTheWallRunsFirstInTheSamePlace: --before-the-wall runs its make
// target with no wall around it, then the command under it; a target that fails
// stops the run.
func TestBeforeTheWallRunsFirstInTheSamePlace(t *testing.T) {
	wall := &fakeWall{}
	protectedGate(t, wall)
	dir := t.TempDir()
	makefile := "first:\n\t@echo first walled=$$WALLED\nbroken:\n\t@exit 3\n"
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte(makefile), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	code, out, errOut := gate(t, []string{"--before-the-wall=first"}, "/bin/sh", "-c", sayMarks)
	first, then := strings.Index(out, "first walled=\n"), strings.Index(out, "walled=1 ")
	if code != 0 || first < 0 || then < first {
		t.Fatalf("exit %d, want the target outside the wall and then the command inside it:\n%s%s", code, out, errOut)
	}
	if len(wall.argv) != 1 || filepath.Base(wall.argv[0][0]) != "sh" {
		t.Errorf("the wall was put around %q, want the command alone", wall.argv)
	}
	if said := "make first runs first, outside the write protection"; !strings.Contains(errOut, said) {
		t.Errorf("stderr lacks %q:\n%s", said, errOut)
	}

	code, out, errOut = gate(t, []string{"--before-the-wall=broken"}, "/bin/sh", "-c", sayMarks)
	if code == 0 || strings.Contains(out, "walled=1") {
		t.Errorf("exit %d after a target that failed, want the command not run:\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "so the command was not run") {
		t.Errorf("stderr does not say the command was not run:\n%s", errOut)
	}
}

// TestBeforeTheWallRefusesWhatItCannotRun: it goes with a gated command alone,
// and takes a target's name and nothing make would read as more.
func TestBeforeTheWallRefusesWhatItCannotRun(t *testing.T) {
	protectedGate(t, &fakeWall{})
	const goes, takes = "--before-the-wall goes with", "--before-the-wall takes a bare make target name"
	for _, c := range []struct {
		args []string
		said string
	}{
		{[]string{"--wait", "--before-the-wall=first"}, goes},
		{[]string{"--before-the-wall=first"}, goes},
		{[]string{"--wait", "--narrow", "--before-the-wall=first", "--", "go", "test", "./x"}, goes},
		{[]string{"--wait", "--before-the-wall=A=1", "--", "/usr/bin/true"}, takes},
		{[]string{"--wait", "--before-the-wall=-f", "--", "/usr/bin/true"}, takes},
		{[]string{"--wait", "--before-the-wall=", "--", "/usr/bin/true"}, takes},
	} {
		code, _, errOut := implementCLI(t, append([]string{"implement", "load"}, c.args...)...)
		if code != 2 || !strings.Contains(errOut, c.said) {
			t.Errorf("%q: exit %d, want 2 saying %q:\n%s", c.args, code, c.said, errOut)
		}
	}
}

// makefileHere makes body the Makefile of a folder of its own and moves there.
func makefileHere(t *testing.T, body string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
}

// gatesItselfMakefile has a target whose recipe asks a gate of its own for the
// protection (--before-the-wall), and one that does not.
const gatesItselfMakefile = "preflight:\n\t@echo walled=$$WALLED\n\t@: --before-the-wall=x\nother:\n\t@echo walled=$$WALLED\n"

// TestTheGatePutsNothingAroundAPreflightThatGatesItself: its recipe asks its
// own gate for the protection, and the tests that gate runs first start a
// sandbox, which macOS starts in no other. So `--wait -- make preflight` leaves
// it to that gate.
func TestTheGatePutsNothingAroundAPreflightThatGatesItself(t *testing.T) {
	for _, c := range []struct {
		command []string
		walled  bool
	}{
		{[]string{"make", "preflight"}, false},
		{[]string{"make", "--no-print-directory", "preflight", "UNPROTECTED=1"}, false},
		{[]string{"make", "other"}, true},
		{[]string{"make", "preflight", "other"}, true},
		{[]string{"make", "-C", ".", "preflight"}, false},
		{[]string{"make", "--directory=.", "preflight"}, false},
		{[]string{"make", "-j", "4", "preflight"}, false},
		{[]string{"make", "-j4", "preflight"}, false},
		{[]string{"make", "--jobs=4", "preflight"}, false},
		{[]string{"make", "--jobs", "4", "preflight"}, false},
		{[]string{"make", "--jobs", "preflight"}, false},
		{[]string{"make", "--jobs", "4", "other"}, true},
		{[]string{"make", "-l", "4", "preflight"}, false},
		{[]string{"make", "-kj", "4", "preflight"}, false},
		{[]string{"make", "-sl", "2.5", "preflight"}, false},
		{[]string{"make", "-sC", ".", "preflight"}, false},
		{[]string{"make", "-kj", "4", "other"}, true},
		{[]string{"make", "-C", ".", "other"}, true},
		{[]string{"make", "-j", "4", "other"}, true},
		{[]string{"make", "--silent", "preflight"}, false},
		{[]string{"make", "--quiet", "preflight"}, false},
		{[]string{"make", "--keep-going", "preflight"}, false},
		{[]string{"make", "--keep-going", "other"}, true},
	} {
		t.Run(strings.Join(c.command, " "), func(t *testing.T) {
			wall := &fakeWall{}
			protectedGate(t, wall)
			makefileHere(t, gatesItselfMakefile)
			code, out, errOut := gate(t, nil, c.command...)
			if code != 0 || strings.Contains(out, "walled=1") != c.walled {
				t.Errorf("exit %d, want walled %v:\n%s%s", code, c.walled, out, errOut)
			}
			if said := strings.Contains(errOut, "a gate of its own"); said == c.walled {
				t.Errorf("stderr says so %v, want %v:\n%s", said, !c.walled, errOut)
			}
		})
	}
}

// TestTheReasonForLeavingATargetHoldsUnderAConditional: the Makefile is read
// without its conditions, and the line says so.
func TestTheReasonForLeavingATargetHoldsUnderAConditional(t *testing.T) {
	protectedGate(t, &fakeWall{})
	makefileHere(t, "ifeq (1,1)\npreflight:\n\t@echo records\nelse\npreflight:\n\t@: --before-the-wall=x\nendif\n")
	code, out, errOut := gate(t, nil, "make", "preflight")
	if code != 0 || !strings.Contains(errOut, "does not read a Makefile's conditions") {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
}

// TestAMakeMovedByItsOptionsIsReadWhereItRuns: -C moves make, so the Makefile
// read is the one there, and a job count is no goal. It reads files and runs
// nothing.
func TestAMakeMovedByItsOptionsIsReadWhereItRuns(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	if err := os.Mkdir(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "Makefile"), []byte(gatesItselfMakefile), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	for _, c := range []struct {
		argv []string
		want string
	}{
		{[]string{"make", "-C", repo, "preflight"}, "preflight"},
		{[]string{"make", "-Crepo", "preflight"}, "preflight"},
		{[]string{"gmake", "--directory", "repo", "-j", "4", "preflight"}, "preflight"},
		{[]string{"make", "-C", root, "-C", "repo", "preflight", "-j"}, "preflight"},
		{[]string{"make", "preflight"}, ""},
		{[]string{"make", "-C", root, "preflight"}, ""},
		{[]string{"make", "-C", repo, "-j", "4"}, ""},
		{[]string{"make", "-C", repo, "--jobs", "4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "preflight", "--jobs", "4"}, "preflight"},
		{[]string{"make", "-C"}, ""},
		{[]string{"make", "-C", repo, "-f", "other.mk", "preflight"}, ""},
		{[]string{"make", "-C", repo, "-n", "preflight"}, ""},
		// A load limit is no goal either, and make reads short options from one
		// word, the first that takes a word taking the rest of it or the next.
		{[]string{"make", "-C", repo, "-l", "4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "-l", ".5", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "-l4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "-l", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "-kj", "4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "-skj4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "-kl", "2.5", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--load-average", "4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--max-load", "2.5", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--load-average=4", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--max-load=4", "preflight"}, "preflight"},
		{[]string{"make", "-sC", repo, "preflight"}, "preflight"},
		{[]string{"make", "-kCrepo", "preflight"}, "preflight"},
		{[]string{"make", "-sC"}, ""},
		// Silence and keeping going spelt out, and a long option make has that
		// prints the recipes without running them.
		{[]string{"make", "-C", repo, "--silent", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--quiet", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--keep-going", "preflight"}, "preflight"},
		{[]string{"make", "-C", repo, "--just-print", "preflight"}, ""},
		// A word make takes for a second goal, and options that are not read,
		// bundled with ones that are.
		{[]string{"make", "-C", repo, "-j", "2.5", "preflight"}, ""},
		{[]string{"make", "-C", repo, "-l", "other", "preflight"}, ""},
		{[]string{"make", "-C", repo, "-lj", "4", "preflight"}, ""},
		{[]string{"make", "-C", repo, "-kn", "preflight"}, ""},
		{[]string{"make", "-C", repo, "-kf", "other.mk", "preflight"}, ""},
	} {
		if got := selfGatedTarget(c.argv); got != c.want {
			t.Errorf("selfGatedTarget(%q) = %q, want %q", c.argv, got, c.want)
		}
	}
}

// TestUnprotectedSaysOnlyWhatThisGateDoes: a command may start a gate of its
// own, which protects its run and mints its receipt, so this gate speaks for
// the protection it puts around the command and no further.
func TestUnprotectedSaysOnlyWhatThisGateDoes(t *testing.T) {
	protectedGate(t, &fakeWall{})
	code, out, errOut := gate(t, []string{"--unprotected"}, "/bin/sh", "-c", sayMarks)
	for _, want := range []string{"this gate puts no write protection around the command", "a gate the command starts itself decides for itself"} {
		if code != 0 || !strings.Contains(errOut, want) {
			t.Errorf("exit %d, stderr lacks %q:\n%s%s", code, want, out, errOut)
		}
	}
	for _, claim := range []string{"may write your settings", "no preflight receipt is minted for this run"} {
		if strings.Contains(errOut, claim) {
			t.Errorf("stderr claims %q:\n%s", claim, errOut)
		}
	}
	asJSON := false
	usage := newImplementLoadCommand(&asJSON).Flags().Lookup(unprotectedFlag).Usage
	if !strings.Contains(usage, "a gate the command starts itself") {
		t.Errorf("the help does not say a gate the command starts decides for itself: %s", usage)
	}
}

// TestUnprotectedIsRefusedWhereItWouldReachNothing: it turns the protection off
// for the command of this gate, so it is refused where there is none, and for a
// target whose own gate decides.
func TestUnprotectedIsRefusedWhereItWouldReachNothing(t *testing.T) {
	protectedGate(t, &fakeWall{})
	makefileHere(t, gatesItselfMakefile)
	const goes, own = "--unprotected goes with", "a gate of its own"
	for _, c := range []struct {
		args []string
		said string
	}{
		{[]string{"--wait", "--unprotected"}, goes},
		{[]string{"--unprotected"}, goes},
		{[]string{"--race-gate", "--unprotected"}, goes},
		{[]string{"--site", "preflight", "--unprotected"}, goes},
		{[]string{"--wait", "--unprotected", "--", "make", "preflight"}, own},
		{[]string{"--wait", "--unprotected", "--", "make", "-C", ".", "preflight"}, own},
		{[]string{"--wait", "--unprotected", "--", "make", "--jobs", "4", "preflight"}, own},
	} {
		code, out, errOut := implementCLI(t, append([]string{"implement", "load"}, c.args...)...)
		if code != 2 || !strings.Contains(errOut, c.said) {
			t.Errorf("%q: exit %d, want 2 saying %q:\n%s%s", c.args, code, c.said, out, errOut)
		}
	}
}

// TestRealWallAGateLeavesAPreflightThatGatesItself: under the real wall the
// recipe's own sandbox would not start.
func TestRealWallAGateLeavesAPreflightThatGatesItself(t *testing.T) {
	protectedGate(t, realWallShielded(t))
	makefileHere(t, "preflight:\n\t/usr/bin/sandbox-exec -p '(version 1)(allow default)' /usr/bin/true\n\t@: --before-the-wall=x\n")
	code, out, errOut := gate(t, nil, "make", "preflight")
	if code != 0 {
		t.Errorf("exit %d:\n%s%s", code, out, errOut)
	}
}

// TestTheHelpShowsNoValueTheFlagRefuses: the value a flag's help shows is the
// backquoted word of its usage, and a target's name is one word.
func TestTheHelpShowsNoValueTheFlagRefuses(t *testing.T) {
	asJSON := false
	flag := newImplementLoadCommand(&asJSON).Flags().Lookup(beforeWallFlag)
	if name, _ := pflag.UnquoteUsage(flag); !makeTarget.MatchString(name) {
		t.Errorf("the help shows the value %q, which --%s refuses", name, beforeWallFlag)
	}
}

// TestTheTargetBeforeTheWall: its go tests find the stand-in home the
// repository names, as every go test the gate starts does, and it is told
// whether the person left this run unprotected.
func TestTheTargetBeforeTheWall(t *testing.T) {
	for _, c := range []struct {
		name  string
		off   bool
		flags []string
		want  string
	}{
		{"protected, a mark inherited", false, nil, "skipped=\n"},
		{"off for this run", false, []string{"--unprotected"}, "skipped=1\n"},
		{"off by the person", true, nil, "skipped=1\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := protectedGate(t, &fakeWall{})
			t.Setenv(implement.TestHomeEnv, standInPath)
			t.Setenv(writewall.SkippedEnv, "1")
			if c.off {
				protectOff(t, home)
			}
			makefileHere(t, "first:\n\t@echo home=$$HOME\n\t@echo skipped=$$ABCD_PROTECT_SKIPPED\n")
			code, out, errOut := gate(t, append(c.flags, "--before-the-wall=first"), "/usr/bin/true")
			if code != 0 || !strings.Contains(out, "home="+standInPath+"\n") || !strings.Contains(out, c.want) {
				t.Errorf("exit %d, want the stand-in home and %q:\n%s%s", code, c.want, out, errOut)
			}
		})
	}
}

// TestTheOffSettingIsReadUnderTheAccountsHomeAlone: under a HOME that is not
// the account's, a drive's stage home among them, the person's setting still
// counts, and a file under that HOME does not.
func TestTheOffSettingIsReadUnderTheAccountsHomeAlone(t *testing.T) {
	for _, c := range []struct {
		name            string
		atHome, account bool
		asked           int
	}{
		{"a file under another HOME", true, false, 1},
		{"the person's own, under another HOME", false, true, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			wall := &fakeWall{}
			home := protectedGate(t, wall)
			account := t.TempDir()
			accountHomeIs(t, account)
			if c.atHome {
				protectOff(t, home)
			}
			if c.account {
				protectOff(t, account)
			}
			code, out, errOut := gate(t, nil, "/bin/sh", "-c", sayMarks)
			if code != 0 || len(wall.got) != c.asked {
				t.Errorf("exit %d, the wall asked %d times, want %d:\n%s%s", code, len(wall.got), c.asked, out, errOut)
			}
			if refused := releaseUnprotected() != ""; refused != c.account {
				t.Errorf("a release refused %v, want %v", refused, c.account)
			}
		})
	}
}

// TestTheGateSaysWhatItCouldNotList: a protected run whose list is shorter than
// the pages say is told so.
func TestTheGateSaysWhatItCouldNotList(t *testing.T) {
	home := protectedGate(t, &fakeWall{})
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[core\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := gate(t, nil, "/bin/sh", "-c", sayMarks)
	if code != 0 || !strings.Contains(errOut, "git settings") {
		t.Errorf("exit %d, want the list's gap said:\n%s%s", code, out, errOut)
	}
}

// TestThisRepositorysPreflightIsReadAsGatingItself holds the recognizer to the
// Makefile it is for. It reads the file and runs nothing.
func TestThisRepositorysPreflightIsReadAsGatingItself(t *testing.T) {
	t.Chdir(filepath.Join("..", "..", ".."))
	for target, want := range map[string]string{
		"preflight": "preflight", "preflight-stages": "", "preflight-records": "",
		"precheck": "", "test": "",
	} {
		if got := selfGatedTarget([]string{"make", target}); got != want {
			t.Errorf("make %s: recognized %q, want %q", target, got, want)
		}
	}
}

// checkoutAt makes a repository at dir with a stand-in Makefile.
func checkoutAt(t *testing.T, dir string) {
	t.Helper()
	folderWithMakefile(t, dir)
	cmd := exec.Command("git", "-C", dir, "init", "--quiet")
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
}

func folderWithMakefile(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("test:\n\t@echo walled=$$WALLED\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestTheGateLetsThroughTheCheckoutTheCommandNames: started elsewhere, a
// command moved into a checkout inside a personal folder may write it.
func TestTheGateLetsThroughTheCheckoutTheCommandNames(t *testing.T) {
	for _, c := range []struct {
		name     string
		command  func(repo string) []string
		fromHome bool
	}{
		{"make -C", func(repo string) []string { return []string{"make", "-C", repo, "test"} }, false},
		{"make --directory, relative", func(string) []string { return []string{"make", "--directory=Documents/repo", "test"} }, true},
		{"go -C", func(repo string) []string { return []string{"go", "-C", repo, "version"} }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			wall := &fakeWall{}
			home := protectedGate(t, wall)
			repo := filepath.Join(home, "Documents", "repo")
			checkoutAt(t, repo)
			fakeGo(t, "", 0)
			from := t.TempDir()
			if c.fromHome {
				from = home
			}
			t.Chdir(from)
			code, out, errOut := gate(t, nil, c.command(repo)...)
			if code != 0 || len(wall.got) != 1 {
				t.Fatalf("exit %d, the wall asked %d times:\n%s%s", code, len(wall.got), out, errOut)
			}
			for _, want := range []string{repo, filepath.Join(repo, ".git")} {
				if !slices.Contains(wall.got[0].Open, want) {
					t.Errorf("%s is not let through: %q\n%s", want, wall.got[0].Open, errOut)
				}
			}
			if strings.Contains(errOut, "are refused") || strings.Contains(errOut, "could not be looked up") {
				t.Errorf("stderr:\n%s", errOut)
			}
		})
	}
}

// TestTheGateCarriesWhatItLetThroughToTheProof: started in a checkout in a
// folder refused whole and moved by make -C to another, the proof the command
// starts builds the gate's own list.
func TestTheGateCarriesWhatItLetThroughToTheProof(t *testing.T) {
	wall := &fakeWall{}
	home := protectedGate(t, wall)
	first := filepath.Join(home, ".claude", "first")
	checkoutAt(t, first)
	second, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	checkoutAt(t, second)
	recipe := "works:\n\t@printf '%s' \"$$" + writewall.WorksEnv + "\" > works\n"
	if err := os.WriteFile(filepath.Join(second, "Makefile"), []byte(recipe), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(first)
	code, out, errOut := gate(t, nil, "make", "-C", second, "works")
	if code != 0 || len(wall.got) != 1 {
		t.Fatalf("exit %d, the wall asked %d times:\n%s%s", code, len(wall.got), out, errOut)
	}
	works, err := os.ReadFile(filepath.Join(second, "works"))
	if err != nil {
		t.Fatal(err)
	}
	proof := writewall.Protect(writewall.ProofRequest(second, []string{home}, nil, func(name string) string {
		if name == writewall.WorksEnv {
			return string(works)
		}
		return os.Getenv(name)
	}))
	if slices.Contains(wall.got[0].Folders, filepath.Join(home, ".claude")) {
		t.Fatalf("the gate refuses the folder it was started in: %q", wall.got[0].Folders)
	}
	if !slices.Equal(proof.Folders, wall.got[0].Folders) || !slices.Equal(proof.Files, wall.got[0].Files) {
		t.Errorf("the proof's list, carried %q:\n%q\n%q\nand the gate's:\n%q\n%q",
			works, proof.Folders, proof.Files, wall.got[0].Folders, wall.got[0].Files)
	}
}

// TestTheGateSaysWhereTheCommandsFolderStaysRefused: a folder inside the
// person's own that no looked-up checkout holds, or whose checkout cannot be
// looked up, is said; elsewhere there is nothing to say.
func TestTheGateSaysWhereTheCommandsFolderStaysRefused(t *testing.T) {
	const refused, lost = "are refused: it is inside one of your own folders", "could not be looked up"
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, home string) (from string, command []string)
		said  string
	}{
		{"make -C to a plain folder", func(t *testing.T, home string) (string, []string) {
			dir := filepath.Join(home, "Documents", "plain")
			folderWithMakefile(t, dir)
			return t.TempDir(), []string{"make", "-C", dir, "test"}
		}, refused},
		{"started in a plain folder", func(t *testing.T, home string) (string, []string) {
			dir := filepath.Join(home, "Documents", "plain")
			folderWithMakefile(t, dir)
			return dir, []string{"make", "test"}
		}, refused},
		{"a checkout git cannot read", func(t *testing.T, home string) (string, []string) {
			dir := filepath.Join(home, "Documents", "broken")
			folderWithMakefile(t, dir)
			if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: /nonexistent\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			return t.TempDir(), []string{"make", "-C", dir, "test"}
		}, lost},
		{"outside every personal folder", func(t *testing.T, _ string) (string, []string) {
			dir := t.TempDir()
			folderWithMakefile(t, dir)
			return dir, []string{"make", "test"}
		}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			wall := &fakeWall{}
			home := protectedGate(t, wall)
			from, command := c.setup(t, home)
			t.Chdir(from)
			code, out, errOut := gate(t, nil, command...)
			if code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			for _, line := range []string{refused, lost} {
				if want := line == c.said; strings.Contains(errOut, line) != want {
					t.Errorf("stderr says %q: %v, want %v\n%s", line, !want, want, errOut)
				}
			}
		})
	}
}

func TestTheFolderMakeAndGoAreMovedTo(t *testing.T) {
	for _, c := range []struct {
		argv []string
		want string
	}{
		{[]string{"make", "-C", "a", "test"}, "a"},
		{[]string{"gmake", "-Ca", "-C", "b"}, "a/b"},
		{[]string{"make", "-C", "a", "-C", "/b", "-n", "x", "y"}, "/b"},
		{[]string{"make", "-f", "-C", "test"}, ""},
		{[]string{"make", "-knC", "a"}, "a"},
		{[]string{"make", "--directory", "a"}, "a"},
		{[]string{"make", "--directory=a", "-j4"}, "a"},
		{[]string{"make", "--", "-C", "a"}, ""},
		{[]string{"make", "test"}, ""},
		{[]string{"make", "-C"}, ""},
		{[]string{"go", "-C", "a", "test", "./..."}, "a"},
		{[]string{"go", "test", "-C", "a", "./..."}, "a"},
		{[]string{"go", "test", "-C=a", "./..."}, "a"},
		{[]string{"go", "test", "./...", "-C", "a"}, ""},
		{[]string{"go", "test"}, ""},
		{[]string{"go", "-C"}, ""},
		{[]string{"env", "A=1", "make", "-C", "a"}, "a"},
		{[]string{"env", "A=1"}, ""},
		{[]string{"sh", "-C", "a"}, ""},
	} {
		if got := commandDir(c.argv); got != c.want {
			t.Errorf("commandDir(%q) = %q, want %q", c.argv, got, c.want)
		}
	}
}
