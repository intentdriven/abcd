package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/guard"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/shellquote"
)

// realGitRead has this test read the git configuration as a drive does.
func realGitRead(t *testing.T) {
	t.Helper()
	was := stageGitRead
	t.Cleanup(func() { stageGitRead = was })
	stageGitRead = readStageGit
}

// TestAStagesHomeIsApartFromTheLogin: nothing a stage's shell does under its home
// lands beside the login.
func TestAStagesHomeIsApartFromTheLogin(t *testing.T) {
	p := wallProfile(t)
	if strings.HasPrefix(p.ShellHome+"/", p.Dir+"/") {
		t.Fatalf("the shell's home %q is inside the walled directory %q", p.ShellHome, p.Dir)
	}
}

// TestAStagesHomeStartsEmptyAtEachLaunch: nothing one stage leaves there reaches
// the next, and a home that is a link is refused rather than followed.
func TestAStagesHomeStartsEmptyAtEachLaunch(t *testing.T) {
	f, c, p := walledFake(t, "ok")
	planted := filepath.Join(p.ShellHome, ".config", "git", "config")
	if err := os.MkdirAll(filepath.Dir(planted), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(planted, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Run(context.Background(), shellRequest(f)); err != nil {
		t.Fatalf("run: %v", err)
	}
	if _, err := os.Stat(planted); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("what the last stage left is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.ShellHome, ".gitconfig")); err != nil {
		t.Fatalf("the home keeps its git configuration: %v", err)
	}
	elsewhere := t.TempDir()
	if err := os.RemoveAll(p.ShellHome); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, p.ShellHome); err != nil {
		t.Fatal(err)
	}
	if err := ResetStageHome(p); err == nil {
		t.Fatal("a home that is a link is refused")
	}
}

// TestAChangedBinaryStopsTheDrive: abcd's binary and the harness are compared by
// content, not by name.
func TestAChangedBinaryStopsTheDrive(t *testing.T) {
	p := wallProfile(t)
	bin := filepath.Join(t.TempDir(), "abcd")
	if err := os.WriteFile(bin, []byte("one"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteWallSettings(p, bin); err != nil {
		t.Fatal(err)
	}
	if err := CheckWallSettings(p, bin); err != nil {
		t.Fatalf("what was written holds: %v", err)
	}
	if err := os.WriteFile(bin, []byte("two"), 0o700); err != nil {
		t.Fatal(err)
	}
	var we *WallError
	if err := CheckWallSettings(p, bin); !errors.As(err, &we) || we.Wall != WallSettingsFile {
		t.Fatalf("a changed binary is the settings wall: %v", err)
	}
}

// TestAChangedHarnessStopsTheDrive.
func TestAChangedHarnessStopsTheDrive(t *testing.T) {
	dir := t.TempDir()
	harness := filepath.Join(dir, "claude")
	if err := os.WriteFile(harness, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	if err := CheckWallSettings(p, wallBin); err != nil {
		t.Fatalf("what was written holds: %v", err)
	}
	if err := os.WriteFile(harness, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CheckWallSettings(p, wallBin); err == nil {
		t.Fatal("a changed harness stops the drive")
	}
}

// TestACarriedValueHoldsNoCredential: a proxy's credentials are stripped, and only
// the locale variables a shell reads are carried, by name.
func TestACarriedValueHoldsNoCredential(t *testing.T) {
	f, c, _ := walledFake(t, "ok")
	t.Setenv("HTTPS_PROXY", "http://someone:a-value-never-passed@proxy.example.invalid:8080")
	t.Setenv("http_proxy", "http://a-value-never-passed@proxy.example.invalid:8080")
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_A_PERSONS_OWN", "a-value-never-passed")
	if _, _, err := c.Run(context.Background(), shellRequest(f)); err != nil {
		t.Fatalf("run: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(f.log, "claude.env"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "a-value-never-passed") {
		t.Fatalf("a credential was carried:\n%s", raw)
	}
	env := strings.Split(string(raw), "\n")
	for _, want := range []string{"HTTPS_PROXY=http://proxy.example.invalid:8080", "http_proxy=http://proxy.example.invalid:8080", "LC_ALL=C"} {
		if !slices.Contains(env, want) {
			t.Errorf("the environment lacks %q:\n%s", want, raw)
		}
	}
}

// TestAWalledLaunchTellsItsGuardWhatItIs: the approver and the hooks read the
// stage's home, the walled directory, its declared paths and its base.
func TestAWalledLaunchTellsItsGuardWhatItIs(t *testing.T) {
	f, c, p := walledFake(t, "ok")
	req := shellRequest(f)
	req.Declared = []string{"docs/page.md"}
	if _, _, err := c.Run(context.Background(), req); err != nil {
		t.Fatalf("run: %v", err)
	}
	argv := strings.Join(f.argv(t, Claude), " ")
	for _, want := range []string{"--stage-home=" + p.ShellHome, "--protect=" + p.Dir, "--declared=docs/page.md"} {
		if !strings.Contains(argv, want) {
			t.Errorf("the approver's arguments lack %q: %s", want, argv)
		}
	}
	raw, err := os.ReadFile(filepath.Join(f.log, "claude.env"))
	if err != nil {
		t.Fatal(err)
	}
	env := strings.Split(string(raw), "\n")
	for _, want := range []string{StageHomeEnv + "=" + p.ShellHome, StageProtectEnv + "=" + p.Dir, StageDeclaredEnv + "=docs/page.md", StageBaseEnv + "=" + req.Base} {
		if !slices.Contains(env, want) {
			t.Errorf("the hooks' environment lacks %q", want)
		}
	}
}

// gitIdentityWorld is a home and a repository with a global configuration.
func gitIdentityWorld(t *testing.T, global string) (Profile, string) {
	t.Helper()
	realGitRead(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "EMAIL"} {
		t.Setenv(k, "")
	}
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(global), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abcdhome.Path(home, "profiles", "walled"), 0o700); err != nil {
		t.Fatal(err)
	}
	p, err := DriveProfile(home, "")
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(home, "work", "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	init := exec.Command("git", "-C", repo, "init", "-q")
	init.Env = gittest.Env(t)
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	p.Repo = repo
	return p, home
}

// TestNoGitIdentityRefusesTheStart: a stage never commits under a name git made
// up from the account and the host.
func TestNoGitIdentityRefusesTheStart(t *testing.T) {
	p, _ := gitIdentityWorld(t, "[core]\n\tpager = cat\n")
	var we *WallError
	if _, err := WriteWallSettings(p, wallBin); !errors.As(err, &we) || we.Wall != WallIdentity {
		t.Fatalf("no identity is the identity wall: %v", err)
	}
}

// TestAGitIdentityBehindAnIncludeIsFound: an include, and one conditional on the
// repository's directory, both count.
func TestAGitIdentityBehindAnIncludeIsFound(t *testing.T) {
	p, home := gitIdentityWorld(t, "")
	inc := filepath.Join(home, "work.inc")
	if err := os.WriteFile(inc, []byte("[user]\n\tname = Pat Example\n\temail = pat@example.invalid\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	cfg := "[includeIf \"gitdir:" + filepath.Join(real, "work") + "/\"]\n\tpath = " + inc + "\n"
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatalf("the included identity is found: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(p.ShellHome, ".gitconfig"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "pat@example.invalid") || !strings.Contains(string(raw), "useConfigOnly") {
		t.Fatalf("the home's configuration:\n%s", raw)
	}
}

// TestAPreflightsEnvironmentIsTheStagesAndKeepsTheMachinesGate: nothing beyond the
// list, under the stage's home, with the person's home named for the load gate
// and a build cache and GOPATH of its own
// (TestAPreflightsBuildCacheAndGOPATHAreItsOwnAndItsModuleCacheThePersons).
func TestAPreflightsEnvironmentIsTheStagesAndKeepsTheMachinesGate(t *testing.T) {
	p := wallProfile(t)
	for _, k := range []string{"GH_TOKEN", "SSH_AUTH_SOCK", "AWS_SECRET_ACCESS_KEY"} {
		t.Setenv(k, "a-value-never-passed")
	}
	t.Setenv("GOFLAGS", "-p=1")
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	env := PreflightEnv(p, preflightGo(t, p))
	if strings.Contains(strings.Join(env, "\n"), "a-value-never-passed") {
		t.Fatalf("something outside the list reached the preflight: %q", env)
	}
	for _, want := range []string{"HOME=" + p.ShellHome, StageHomeEnv + "=" + p.ShellHome, abcdhome.PersonHomeEnv + "=" + p.PersonHome, "GOFLAGS=-p=1"} {
		if !slices.Contains(env, want) {
			t.Errorf("the preflight's environment lacks %q: %q", want, env)
		}
	}
}

// TestTheProofCatchesACredentialUnderAHarnessPrefix: the harness's own variables
// are expected in a stage's shell, and its credential variables are not.
func TestTheProofCatchesACredentialUnderAHarnessPrefix(t *testing.T) {
	if !stageShellAllowed("CLAUDE_CODE_ENTRYPOINT") {
		t.Fatal("the harness's own variable is expected")
	}
	for _, name := range credentialVars {
		if stageShellAllowed(name) {
			t.Errorf("%s is allowed in a stage's shell", name)
		}
	}
}

// TestAWalledLaunchAndTheProofEachWriteOneLedgerEntry: a stage reaches the ledger
// through the dispatcher and the proof through the same one function, so neither
// goes unrecorded.
func TestAWalledLaunchAndTheProofEachWriteOneLedgerEntry(t *testing.T) {
	f := newFake(t, "wall-ok", Claude)
	c := mustLoad(t, claudeRoute, "")
	p, err := DriveProfile(profileHome(t, "walled"), "")
	if err != nil {
		t.Fatal(err)
	}
	p.Ledger = c.Ledger()
	if _, err := WriteWallSettings(p, selfBinary()); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, c.Walled(p), true)
	if _, err := h.d.Dispatch(context.Background(), shellRequest(f)); err != nil {
		t.Fatal(err)
	}
	if got := ledgerFiles(t, c.Ledger().home); len(got) != 1 || got[0].Role != shellRequest(f).Role {
		t.Fatalf("the stage's one entry: %+v", got)
	}
	gitOnPath(t)
	if err := ProveWall(context.Background(), p, selfBinary()); err != nil {
		t.Fatal(err)
	}
	got := ledgerFiles(t, c.Ledger().home)
	roles := []string{}
	for _, e := range got {
		roles = append(roles, e.Role)
	}
	if len(got) != 2 || !slices.Contains(roles, "wall-proof") {
		t.Fatalf("the proof's one entry beside it: %q", roles)
	}
}

// TestAProofThatCannotBeRecordedIsNotStarted: as a stage, nothing starts that the
// ledger cannot hold.
func TestAProofThatCannotBeRecordedIsNotStarted(t *testing.T) {
	f := newFake(t, "wall-ok", Claude)
	p := wallProfile(t)
	p.Ledger = newLedger("")
	if err := ProveWall(context.Background(), p, wallBin); err == nil {
		t.Fatal("a proof the ledger cannot hold is refused")
	}
	if f.launched(Claude) {
		t.Fatal("nothing started")
	}
}

// TestEachCheckoutHasAStageHomeOfItsOwn: a second drive elsewhere wipes nothing.
func TestEachCheckoutHasAStageHomeOfItsOwn(t *testing.T) {
	p := wallProfile(t)
	a, b := p.ForCheckout(t.TempDir()), p.ForCheckout(t.TempDir())
	if a.ShellHome == b.ShellHome || a.EnvFile == b.EnvFile {
		t.Fatalf("one home for two checkouts: %q", a.ShellHome)
	}
	if !slices.Contains(a.Env, "CLAUDE_ENV_FILE="+a.EnvFile) || !slices.Contains(a.Env, StageHomeEnv+"="+a.ShellHome) {
		t.Fatalf("the launch names this checkout's: %q", a.Env)
	}
	if _, err := WriteWallSettings(a, wallBin); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(a.ShellHome, "kept")
	if err := os.WriteFile(mine, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteWallSettings(b, wallBin); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(mine); err != nil {
		t.Fatalf("the other drive wiped this one's home: %v", err)
	}
}

// TestGoInstallsLandUnderTheStagesHome: what a stage installs never shadows a
// program a later command runs, and a carried proxy list holds no credential.
func TestGoInstallsLandUnderTheStagesHome(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(p.EnvFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "export GOBIN="+shellquote.Single(filepath.Join(p.ShellHome, "bin"))) {
		t.Fatalf("the shell file:\n%s", raw)
	}
	env := stageEnv([]string{"GOPROXY=https://someone:a-value-never-passed@proxy.example.invalid,direct"})
	if strings.Contains(strings.Join(env, " "), "a-value-never-passed") || !slices.Contains(env, "GOPROXY=https://proxy.example.invalid,direct") {
		t.Fatalf("carried: %q", env)
	}
}

// TestProgramsAreResolvedOnce: what a program name means is fixed at the start, so
// one placed earlier on PATH later is not what runs.
func TestProgramsAreResolvedOnce(t *testing.T) {
	early, late := t.TempDir(), t.TempDir()
	for _, name := range []string{"git", "make"} {
		if err := os.WriteFile(filepath.Join(late, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", early+string(os.PathListSeparator)+late)
	PinPrograms("", "git", "make", "gh")
	if err := os.WriteFile(filepath.Join(early, "git"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := exec.LookPath("git")
	if err != nil || got != filepath.Join(late, "git") {
		t.Fatalf("git resolves to %q %v", got, err)
	}
}

// TestALaunchLeavesNoProcessBehind: whatever came of the harness, nothing it
// started in its group outlives the launch.
func TestALaunchLeavesNoProcessBehind(t *testing.T) {
	f, c, _ := walledFake(t, "leave-child")
	_, _, _ = c.Run(context.Background(), shellRequest(f))
	raw, err := os.ReadFile(filepath.Join(f.log, "left.pid"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
	}
	t.Fatalf("process %d outlived the launch", pid)
}

// TestHookedGitHoldsNoCredential: a hook the driver's git runs gets what a stage
// carries, and git's own settings stay.
func TestHookedGitHoldsNoCredential(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	got := HookedEnv(p)([]string{"PATH=/bin", "GH_TOKEN=a-value-never-passed", "SSH_AUTH_SOCK=a-value-never-passed", "GIT_CONFIG_COUNT=1", "GIT_TERMINAL_PROMPT=0"})
	if strings.Contains(strings.Join(got, " "), "a-value-never-passed") {
		t.Fatalf("a credential reached a hook: %q", got)
	}
	for _, want := range []string{"PATH=/bin", "GIT_CONFIG_COUNT=1", "GIT_TERMINAL_PROMPT=0", "HOME=" + p.ShellHome} {
		if !slices.Contains(got, want) {
			t.Errorf("a hook's environment lacks %q: %q", want, got)
		}
	}
}

// TestPinningKeepsEachNamesFirstMatch: a program that stands ahead of the system's
// stays what its name means, whatever order the names are asked in.
func TestPinningKeepsEachNamesFirstMatch(t *testing.T) {
	gnu, system := t.TempDir(), t.TempDir()
	for _, p := range []string{filepath.Join(gnu, "make"), filepath.Join(system, "make"), filepath.Join(system, "git")} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", gnu+string(os.PathListSeparator)+system)
	PinPrograms("", "git", "make")
	if got, err := exec.LookPath("make"); err != nil || got != filepath.Join(gnu, "make") {
		t.Fatalf("make resolves to %q %v", got, err)
	}
}

// TestAProgramInsideTheWorkingTreeIsNotPinned: a name PATH finds inside the
// working tree of the directory the drive runs for, from any directory in it, is
// not moved ahead on PATH; a name found outside it still is.
func TestAProgramInsideTheWorkingTreeIsNotPinned(t *testing.T) {
	checkout, system := t.TempDir(), t.TempDir()
	bin, sub := filepath.Join(checkout, "bin"), filepath.Join(checkout, "pkg")
	for _, d := range []string{filepath.Join(checkout, ".git"), bin, sub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{filepath.Join(bin, "make"), filepath.Join(system, "git")} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{checkout, sub} {
		path := system + string(os.PathListSeparator) + bin
		t.Setenv("PATH", path)
		PinPrograms(dir, "make")
		if got := os.Getenv("PATH"); got != path {
			t.Fatalf("from %s, a make inside the working tree was pinned: PATH is %q, want %q", dir, got, path)
		}
		t.Setenv("PATH", bin+string(os.PathListSeparator)+system)
		PinPrograms(dir, "make", "git")
		if first := filepath.SplitList(os.Getenv("PATH"))[0]; first != system {
			t.Fatalf("from %s, PATH starts with %q, want only the directory outside the working tree, %q", dir, first, system)
		}
	}
}

// TestAPlantedGitConfigDoesNotReachTheDriversGit: the driver's hooked git reads the
// configuration the drive wrote, not what a stage left in its home.
func TestAPlantedGitConfigDoesNotReachTheDriversGit(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	planted := filepath.Join(p.ShellHome, ".config", "git", "config")
	if err := os.MkdirAll(filepath.Dir(planted), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(planted, []byte("[user]\n\tname = planted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.ShellHome, ".gitconfig"), []byte("[user]\n\tname = planted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "config", "--global", "user.name")
	// Not gittest.Env: what this reads is what the driver's own git is told.
	cmd.Env = HookedEnv(p)([]string{"PATH=" + os.Getenv("PATH")})
	out, _ := cmd.CombinedOutput()
	if strings.Contains(string(out), "planted") {
		t.Fatalf("the driver's git read what a stage left: %q", out)
	}
	if err := os.WriteFile(stageGitFile(p), []byte("[user]\n\tname = planted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckWallSettings(p, wallBin); err == nil {
		t.Fatal("a changed configuration for the driver's git goes unseen")
	}
}

// TestTheProofsCommandsAreOnesTheApproverPasses: the first is the one the guard
// refuses; the rest must reach the shell, or the proof can never hold.
func TestTheProofsCommandsAreOnesTheApproverPasses(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	f := guard.NewFiles(t.TempDir()).WithStage(abcdhome.Path(home, "stage-homes", "walled"), []string{abcdhome.Path(home, "profiles", "walled")}, nil)
	approve := func(line string) guard.Approval {
		raw, _ := json.Marshal(map[string]string{"command": line})
		a, _ := guard.ApprovePrompt(guard.Loaded{Registry: guard.Defaults()}, f, "Bash", raw)
		return a
	}
	cmds := wallProofCommands()
	if len(cmds) != 3 {
		t.Fatalf("three commands: %q", cmds)
	}
	if a := approve(cmds[0]); a.Allow {
		t.Fatalf("the first is meant to be refused: %q", cmds[0])
	}
	for _, c := range cmds[1:] {
		if a := approve(c); !a.Allow {
			t.Errorf("%q was refused: %s", c, a.Reason)
		}
	}
}

// TestAResetLeavesThePersonsCheckDirectory: what a preflight reuses survives the
// emptying of a stage's home, a preflight's environment names it, and a stage's
// file tool does not write there.
func TestAResetLeavesThePersonsCheckDirectory(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	check := abcdhome.Path(p.PersonHome, "tests", "root")
	if err := os.MkdirAll(check, abcdhome.DirMode); err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(check, "kept")
	if err := os.WriteFile(kept, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ResetStageHome(p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("a reset reached the check directory: %v", err)
	}
	for _, want := range []string{"HOME=" + p.ShellHome, abcdhome.StageHomeEnv + "=" + p.ShellHome, abcdhome.PersonHomeEnv + "=" + p.PersonHome} {
		if !slices.Contains(PreflightEnv(p, preflightGo(t, p)), want) {
			t.Errorf("a preflight is not told %s", want)
		}
	}
	if guard.StageWriteRefusal([]string{filepath.Join(p.PersonHome, "work")}, nil, kept) == "" {
		t.Fatal("a stage's file tool may write in the check directory")
	}
}

// TestADrivesPreflightReusesNoResultOfTheOneBeforeIt: under a stage's environment,
// with its home emptied before each run and a build cache made for each run alone, as
// a drive runs its preflight, the real check-tests runs the test again on the next
// run rather than replaying the last run's result. The check directory is not written
// again, and each run's build cache is gone once the run ends, never the one a stage
// is told.
func TestADrivesPreflightReusesNoResultOfTheOneBeforeIt(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go")
	}
	names := []string{"GOCACHE", "GOMODCACHE", "GOPATH"}
	asked, err := exec.Command("go", append([]string{"env"}, names...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	caches := strings.Split(strings.TrimSpace(string(asked)), "\n")
	if len(caches) != len(names) {
		t.Fatalf("go env answered %q", asked)
	}
	repo := gittest.NewRepo(t) // moves the home, so the caches are named again below
	for i, name := range names {
		t.Setenv(name, caches[i])
	}
	admittedGo(t)
	bin := filepath.Join(t.TempDir(), "check-tests")
	if out, err := exec.Command("go", "build", "-o", bin, "../../../cmd/check-tests").CombinedOutput(); err != nil {
		t.Fatalf("building check-tests: %v\n%s", err, out)
	}
	script, err := os.ReadFile("../../../scripts/preflight-receipt.sh")
	if err != nil {
		t.Fatal(err)
	}

	// git and go report a resolved path, and the check directory is compared with them.
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(abcdhome.Path(home, "profiles", "walled"), abcdhome.DirMode); err != nil {
		t.Fatal(err)
	}
	p, err := DriveProfile(home, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	if note := StageCachesNote(p); note != "" {
		t.Fatalf("the stage keeps its caches: %s", note)
	}

	// A token in each binary keeps this run's results apart from every earlier run's.
	token := strconv.FormatInt(time.Now().UnixNano(), 10)
	repo.Write("go.mod", "module example.com/fixture\n\ngo 1.21\n")
	repo.Write("scripts/preflight-receipt.sh", string(script))
	repo.Write(".gitignore", ".abcd/.work.local/\n")
	repo.Write(".abcd/work/always-rerun-tests.txt", "# nothing declared yet\n")
	repo.Write("reads/data.txt", "good\n")
	repo.Write("reads/reads_test.go", `package reads
import (
	"os"
	"testing"
)
func TestReadsATrackedFileAndTheHome(t *testing.T) {
	raw, err := os.ReadFile("data.txt")
	if err != nil || string(raw) != "good\n" {
		t.Fatalf("data.txt is %q: %v", raw, err)
	}
	if _, err := os.UserHomeDir(); err != nil {
		t.Fatal(err)
	}
	t.Log("`+token+`")
}
`)
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	repo.Git("remote", "add", "origin", origin)
	repo.Git("add", "-A")
	repo.Git("commit", "-q", "-m", "the fixture")
	repo.Git("push", "-q", "origin", "main")
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	var made []string
	preflight := func(dir string) string {
		t.Helper()
		if err := ResetStageHome(p); err != nil {
			t.Fatal(err)
		}
		goDir, err := MakePreflightGo(p)
		if err != nil {
			t.Fatal(err)
		}
		made = append(made, goDir)
		defer func() {
			if err := RemovePreflightGo(p, goDir); err != nil {
				t.Fatal(err)
			}
		}()
		env := PreflightEnv(p, goDir)
		if got, _ := envValue(env, "GOCACHE"); got == caches[0] || !fsutil.PathWithin(got, goDir, false) {
			t.Fatalf("the build cache %q is not the run's own, in %s: %q", got, goDir, env)
		}
		// The Go there starts its telemetry under that home, which would race the next
		// reset and this test's cleanup.
		off := exec.Command("go", "telemetry", "off")
		off.Dir, off.Env = dir, env
		if out, err := off.CombinedOutput(); err != nil {
			t.Fatalf("go telemetry off: %v\n%s", err, out)
		}
		cmd := exec.Command(bin, "-cached-timeout", "1h20m", "unit", "go", "test", "-timeout", "40m", "./...")
		cmd.Dir, cmd.Env = dir, env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("a preflight's test stage in %s failed: %v\n%s", dir, err, out)
		}
		return string(out)
	}
	const replayed = "example.com/fixture/reads\t(cached)"
	for i, name := range []string{"the first run", "the next run"} {
		out := preflight(repo.Root())
		if strings.Contains(out, replayed) || !strings.Contains(out, "reused 0 of 1 packages") {
			t.Fatalf("%s replayed a result:\n%s", name, out)
		}
		if i > 0 && !strings.Contains(out, " 0 files written") {
			t.Errorf("the next run wrote the check directory again:\n%s", out)
		}
	}
	if len(made) != 2 || made[0] == made[1] {
		t.Fatalf("each run has a build cache of its own: %q", made)
	}
	for _, dir := range made {
		if _, err := os.Lstat(dir); !os.IsNotExist(err) {
			t.Errorf("a run's build cache %s stands once it ended: %v", dir, err)
		}
	}
}

// TestAResetEmptiesAReadOnlyTreeAndFollowsNoLink: Go leaves its module directories read-only,
// and a stage can leave any; neither stops the next launch, and a link out is not walked.
func TestAResetEmptiesAReadOnlyTreeAndFollowsNoLink(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.Chmod(outside, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(outside, 0o700) })
	mod := filepath.Join(p.ShellHome, "go", "pkg", "mod", "example.com", "a@v1")
	if err := os.MkdirAll(mod, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod, "a.go"), []byte("package a\n"), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(mod, "out")); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{mod, filepath.Dir(mod), filepath.Dir(filepath.Dir(mod))} {
		if err := os.Chmod(d, 0o500); err != nil {
			t.Fatal(err)
		}
	}
	shut := filepath.Join(p.ShellHome, "shut")
	if err := os.Mkdir(shut, 0); err != nil {
		t.Fatal(err)
	}
	if err := ResetStageHome(p); err != nil {
		t.Fatalf("the home is emptied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.ShellHome, "go")); !os.IsNotExist(err) {
		t.Fatalf("the tree stands: %v", err)
	}
	if _, err := os.Stat(filepath.Join(p.ShellHome, ".gitconfig")); err != nil {
		t.Fatalf("the git configuration is laid out again: %v", err)
	}
	fi, err := os.Stat(outside)
	if err != nil || fi.Mode().Perm() != 0o500 {
		t.Fatalf("a link out was followed: %v %v", fi, err)
	}
}

// TestAResetStaysInsideTheHome: a link at the top of the home and below it, pointing out,
// leaves its target's mode and contents alone, a link where the git configuration goes
// is no way out, and a home that is itself a link is refused and left.
func TestAResetStaysInsideTheHome(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	secret := filepath.Join(outside, "key")
	if err := os.WriteFile(secret, []byte("kept\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(outside, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(outside, 0o700) })
	below := filepath.Join(p.ShellHome, "a", "b")
	if err := os.MkdirAll(below, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, link := range []string{filepath.Join(p.ShellHome, "top"), filepath.Join(below, "deep")} {
		if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(p.ShellHome, ".gitconfig")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(p.ShellHome, ".gitconfig")); err != nil {
		t.Fatal(err)
	}
	unchanged := func() {
		t.Helper()
		fi, err := os.Stat(outside)
		if err != nil || fi.Mode().Perm() != 0o500 {
			t.Fatalf("the target's mode changed: %v %v", fi, err)
		}
		if raw, err := os.ReadFile(secret); err != nil || string(raw) != "kept\n" {
			t.Fatalf("the target's contents changed: %q %v", raw, err)
		}
	}
	if err := ResetStageHome(p); err != nil {
		t.Fatalf("the home is emptied: %v", err)
	}
	unchanged()
	if fi, err := os.Lstat(filepath.Join(p.ShellHome, ".gitconfig")); err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("the git configuration is a file of its own: %v %v", fi, err)
	}
	if err := os.RemoveAll(p.ShellHome); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, p.ShellHome); err != nil {
		t.Fatal(err)
	}
	if err := ResetStageHome(p); err == nil {
		t.Fatal("a home that is a link is refused")
	}
	unchanged()
}

// TestOwnerAccessStaysInsideAndWidensNoMore: a directory swapped for a link out, after its
// mode was read, is refused; one with owner access is left as it is.
func TestOwnerAccessStaysInsideAndWidensNoMore(t *testing.T) {
	base := t.TempDir()
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	outside := t.TempDir()
	if err := os.Chmod(outside, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(outside, 0o700) })
	read, err := os.Stat(outside)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(base, "swapped")); err != nil {
		t.Fatal(err)
	}
	ownerAccess(root, "swapped", read)
	if fi, err := os.Stat(outside); err != nil || fi.Mode().Perm() != 0o500 {
		t.Fatalf("the change of mode left the root: %v %v", fi, err)
	}
	for mode, want := range map[os.FileMode]os.FileMode{0o755: 0o755, 0o700: 0o700, 0o050: 0o700, 0: 0o700, 0o077: 0o700, 0o577: 0o700} {
		dir := fmt.Sprintf("d%o", mode)
		if err := os.Mkdir(filepath.Join(base, dir), 0o700); err != nil {
			t.Fatal(err)
		}
		// Mkdir applies the umask; the mode under test is set exactly.
		if err := os.Chmod(filepath.Join(base, dir), mode); err != nil {
			t.Fatal(err)
		}
		restoreOwnerAccess(root, dir)
		if fi, err := os.Stat(filepath.Join(base, dir)); err != nil || fi.Mode().Perm() != want {
			t.Errorf("a directory of mode %o reads %v, want %o: %v", mode, fi.Mode().Perm(), want, err)
		}
	}
}

// TestRestoredAccessIsTheOwnersAlone: what the restoring changes reads exactly 0700, a file
// standing at the name included, whatever other bits the mode it read held. A file the walk
// meets is left to the removal, which needs only its directory.
func TestRestoredAccessIsTheOwnersAlone(t *testing.T) {
	base := t.TempDir()
	root, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	wide := filepath.Join(base, "wide")
	if err := os.WriteFile(wide, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wide, 0o077); err != nil {
		t.Fatal(err)
	}
	read, err := os.Stat(wide)
	if err != nil {
		t.Fatal(err)
	}
	ownerAccess(root, "wide", read)
	if fi, err := os.Stat(wide); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("a file of mode 077 reads %v, want 700: %v", fi.Mode().Perm(), err)
	}

	tree := filepath.Join(base, "tree")
	sealed := filepath.Join(tree, "sealed")
	if err := os.MkdirAll(sealed, 0o700); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(sealed, "inner")
	if err := os.WriteFile(inner, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(inner, 0o077); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sealed, 0o077); err != nil {
		t.Fatal(err)
	}
	restoreOwnerAccess(root, "tree")
	if fi, err := os.Stat(sealed); err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("the directory reads %v, want 700: %v", fi.Mode().Perm(), err)
	}
	if err := root.RemoveAll("tree"); err != nil {
		t.Fatalf("a directory and a file with no owner access do not empty: %v", err)
	}
	if _, err := os.Lstat(tree); !os.IsNotExist(err) {
		t.Fatalf("the tree stands after its removal: %v", err)
	}
}

// TestAColdNoteNamesWhatIsMissedAndWhyTheGoStillRuns: a stage's shell and the preflight run
// that Go whatever abcd asked of it.
func TestAColdNoteNamesWhatIsMissedAndWhyTheGoStillRuns(t *testing.T) {
	refused := goRefusedNote([]string{"GOCACHE", "GOMODCACHE", "GOPATH"}, "go, or a directory it is reached through, is one group or other can write, so it is never run; chmod go-w it")
	for _, want := range []string{"did not ask that Go where its caches are", "one group or other can write", "a stage's shell and the preflight still run it", "chmod go-w it", "GOCACHE, GOMODCACHE, GOPATH"} {
		if !strings.Contains(refused, want) {
			t.Errorf("the note says %q: %s", want, refused)
		}
	}
	for _, never := range []string{"never run", "from cold"} {
		if strings.Contains(refused, never) {
			t.Errorf("the note says %q: %s", never, refused)
		}
	}
	partial := stageColdNote([]string{"GOPATH"}, "go names no absolute path for it")
	if !strings.Contains(partial, "GOPATH") || strings.Contains(partial, "GOCACHE") || strings.Contains(partial, "from cold") {
		t.Errorf("a partial miss is named as one: %s", partial)
	}
}

// TestEveryLevelOfAStageHomeIsChecked: a stage's files are made through each level of the
// store in turn, so a link or a level another account can change is refused by name and
// nothing lands behind it.
func TestEveryLevelOfAStageHomeIsChecked(t *testing.T) {
	for _, c := range []struct {
		what  string
		level func(p Profile) string
		link  bool
		names string
	}{
		{"a linked stage-homes folder", func(p Profile) string { return abcdhome.Path(p.PersonHome, stageHomesLeaf) }, true, "is a symlink"},
		{"a linked profile folder below it", func(p Profile) string { return filepath.Dir(p.StageRoot) }, true, "is a symlink"},
		{"a stage-homes folder every account can write", func(p Profile) string { return abcdhome.Path(p.PersonHome, stageHomesLeaf) }, false, "chmod"},
	} {
		t.Run(c.what, func(t *testing.T) {
			p := wallProfile(t)
			at := c.level(p)
			away := t.TempDir()
			if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
				t.Fatal(err)
			}
			if c.link {
				if err := os.Symlink(away, at); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.Mkdir(at, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(at, 0o777); err != nil {
					t.Fatal(err)
				}
			}
			var we *WallError
			if _, err := WriteWallSettings(p, wallBin); !errors.As(err, &we) || !strings.Contains(err.Error(), c.names) {
				t.Fatalf("got %v", err)
			}
			if entries, err := os.ReadDir(away); err != nil || len(entries) != 0 {
				t.Fatalf("written behind the level: %v %v", entries, err)
			}
		})
	}
}

// TestAStageHomesResetChecksEveryLevel: the reset before each launch makes the same check.
func TestAStageHomesResetChecksEveryLevel(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	at := abcdhome.Path(p.PersonHome, stageHomesLeaf)
	away := filepath.Join(t.TempDir(), "away")
	if err := os.Rename(at, away); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(away, at); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(p.ShellHome, "kept")
	if err := os.WriteFile(marker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var we *WallError
	if err := ResetStageHome(p); !errors.As(err, &we) || !strings.Contains(err.Error(), "is a symlink") {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the reset went on behind the link: %v", err)
	}
}

// TestAGoFolderThatCannotBeRemovedIsSaid: what an earlier preflight left and
// cannot be removed is returned, not passed over.
func TestAGoFolderThatCannotBeRemovedIsSaid(t *testing.T) {
	p := wallProfile(t)
	if _, err := WriteWallSettings(p, wallBin); err != nil {
		t.Fatal(err)
	}
	left := filepath.Join(p.StageRoot, preflightGoPrefix+"0123")
	if err := os.Mkdir(left, 0o700); err != nil {
		t.Fatal(err)
	}
	// Its entry cannot leave a folder with no write access.
	if err := os.Chmod(p.StageRoot, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p.StageRoot, 0o700) })
	err := RemoveLeftPreflightGo(p)
	if _, serr := os.Stat(left); serr != nil {
		t.Skipf("this account removes it anyway: %v", serr)
	}
	if err == nil {
		t.Fatal("the folder left standing is not said")
	}
}

// TestAnEmptyingStaysInsideTheHome: a home that is a link is refused and what
// it leads to is left, and a link inside the home goes while what it leads to
// stays.
func TestAnEmptyingStaysInsideTheHome(t *testing.T) {
	for name, linked := range map[string]func(t *testing.T, p Profile, outside string){
		"a home that links outside is refused": func(t *testing.T, p Profile, outside string) {
			if err := os.RemoveAll(p.ShellHome); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, p.ShellHome); err != nil {
				t.Fatal(err)
			}
		},
		"a link inside the home": func(t *testing.T, p Profile, outside string) {
			if err := os.Symlink(outside, filepath.Join(p.ShellHome, "out")); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := wallProfile(t)
			if _, err := WriteWallSettings(p, wallBin); err != nil {
				t.Fatal(err)
			}
			outside := t.TempDir()
			kept := filepath.Join(outside, "kept")
			if err := os.WriteFile(kept, []byte("kept\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			linked(t, p, outside)

			err := EmptyStageHome(p)

			if raw, rerr := os.ReadFile(kept); rerr != nil || string(raw) != "kept\n" {
				t.Fatalf("what the link leads to changed: %q %v", raw, rerr)
			}
			if name == "a home that links outside is refused" {
				if err == nil {
					t.Fatal("a home that is a link is refused")
				}
				return
			}
			if err != nil {
				t.Fatalf("the home is emptied: %v", err)
			}
			if _, err := os.Lstat(filepath.Join(p.ShellHome, "out")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the link stands: %v", err)
			}
		})
	}
}
