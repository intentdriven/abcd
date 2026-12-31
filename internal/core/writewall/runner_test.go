package writewall

// What a forge's runner is put under, and how its proof reads it. Everything
// that needs no kernel is tried here on stand-in trees; the one test of the
// true Landlock runs on the forge's Linux runner and says so elsewhere.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// TestTheRulesRefuseEveryHomeButWhatARunWrites: Landlock only grants, so the
// rules name everything outside the homes, one entry at a time on the way to
// each, and the folders a run writes. A link is named by no rule.
func TestTheRulesRefuseEveryHomeButWhatARunWrites(t *testing.T) {
	root, _ := follow(t.TempDir())
	at := func(rel string) string { return filepath.Join(root, rel) }
	for _, dir := range []string{"etc", "tmp", "home/me/work/tree", "home/me/.ssh", "home/other"} {
		mkdir(t, at(dir))
	}
	put(t, at("swap"), "")
	put(t, at("home/me/.gitconfig"), "")
	put(t, at("home/me/output"), "")
	if err := os.Symlink(at("home/me"), at("way-in")); err != nil {
		t.Fatal(err)
	}
	folders, files, err := grants(root, Protection{
		Personal: []string{at("home/me")},
		Open:     []string{at("home/me/work"), at("home/me/output"), at("home/me/not-there")},
	})
	if err != nil {
		t.Fatal(err)
	}
	wantFolders := []string{at("etc"), at("home/me/work"), at("home/other"), at("tmp")}
	wantFiles := []string{at("home/me/output"), at("swap")}
	if !slices.Equal(folders, wantFolders) || !slices.Equal(files, wantFiles) {
		t.Errorf("folders %q\nfiles %q\nwant folders %q\nwant files %q", folders, files, wantFolders, wantFiles)
	}
}

func TestTheRulesAreRefusedWhereTheyWouldGrantAHome(t *testing.T) {
	root, _ := follow(t.TempDir())
	home := filepath.Join(root, "home", "me")
	mkdir(t, home)
	for name, p := range map[string]Protection{
		"a folder written that holds the home": {Personal: []string{home}, Open: []string{filepath.Dir(home)}},
		"the home itself written":              {Personal: []string{home}, Open: []string{home}},
		"no home to refuse":                    {Open: []string{root}},
	} {
		if folders, files, err := grants(root, p); err == nil {
			t.Errorf("%s: rules were given: %q %q", name, folders, files)
		}
	}
}

// TestAKernelWithoutLandlockIsSaid: each way the kernel can have none, or too
// old a one, is an error that says which.
func TestAKernelWithoutLandlockIsSaid(t *testing.T) {
	for _, c := range []struct {
		abi   int
		errno syscall.Errno
		says  string
	}{
		{0, syscall.ENOSYS, "has no Landlock"},
		{0, syscall.EOPNOTSUPP, "turned off"},
		{0, syscall.EPERM, "could not be asked"},
		{2, 0, "version 2"},
	} {
		err := landlockABI(c.abi, c.errno)
		var cannot *CannotError
		if !errors.As(err, &cannot) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("abi %d, %v: %v, want one that says %q", c.abi, c.errno, err, c.says)
		}
	}
	for _, abi := range []int{3, 8} {
		if err := landlockABI(abi, 0); err != nil {
			t.Errorf("version %d: %v", abi, err)
		}
	}
}

// TestLandlocksRefusalIsOneOrdinaryPermissionsWouldNotGive: Landlock answers
// EACCES, as a file's own mode does, so it counts only where the mode would
// have let the write through.
func TestLandlocksRefusalIsOneOrdinaryPermissionsWouldNotGive(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write whatever the mode")
	}
	dir := t.TempDir()
	open, shut := filepath.Join(dir, "open"), filepath.Join(dir, "shut")
	put(t, open, "")
	put(t, shut, "")
	if err := os.Chmod(shut, 0o400); err != nil {
		t.Fatal(err)
	}
	denied := &fs.PathError{Op: "open", Path: "x", Err: syscall.EACCES}
	for _, c := range []struct {
		name  string
		asked string
		err   error
		want  bool
	}{
		{"a file the mode leaves writable", open, denied, true},
		{"a folder the mode leaves writable", dir, denied, true},
		{"a file the mode keeps shut", shut, denied, false},
		{"something not there", filepath.Join(dir, "none"), denied, false},
		{"another error", open, syscall.EPERM, false},
		{"no error", open, nil, false},
	} {
		if got := refusedByLandlock(c.asked, c.err); got != c.want {
			t.Errorf("%s: refused %v, want %v", c.name, got, c.want)
		}
	}
}

// TestWhereEveryHomeIsRefusedWholeEachHomeIsTried: the list is what lies below
// a home and outside what the run writes, then the home itself, so there is
// always a try to make.
func TestWhereEveryHomeIsRefusedWholeEachHomeIsTried(t *testing.T) {
	home := standIn(t)
	mkdir(t, filepath.Join(home, "work"))
	list := []Listed{
		{Path: filepath.Join(home, ".gitconfig"), Kind: File},
		{Path: filepath.Join(home, "work", ".mcp.json"), Kind: File},
		{Path: filepath.Join(filepath.Dir(home), "outside"), Kind: Folder},
	}
	got, left := wholeList(list, []string{home, filepath.Join(filepath.Dir(home), "no-home")}, []string{filepath.Join(home, "work")})
	want := []Listed{list[0], {Path: home, Kind: Folder}}
	if !slices.Equal(got, want) {
		t.Errorf("tried %v, want %v", got, want)
	}
	if len(left) != 2 {
		t.Errorf("left out without saying which: %q", left)
	}
}

// TestAMissingListedFileIsTriedOnARunner: on a machine thrown away after the
// job the proof makes each listed file that is missing, with the folders above
// it, and takes away what it made.
func TestAMissingListedFileIsTriedOnARunner(t *testing.T) {
	home := standIn(t)
	nested := Listed{Path: filepath.Join(home, ".cargo", "inner", "env"), Kind: File}
	outside := Listed{Path: filepath.Join(filepath.Dir(home), "elsewhere", "conf"), Kind: File}
	list := []Listed{outside, nested}

	t.Run("not asked, not made", func(t *testing.T) {
		before := entries(t, home)
		if r := prove(list); r.Outcome() != NotProved || len(r.Untried) != 2 {
			t.Errorf("outcome %v, untried %q", r.Outcome(), r.Untried)
		}
		unchanged(t, home, before)
	})

	t.Run("nothing refuses", func(t *testing.T) {
		var tried string
		made = func(path string) { tried = path }
		t.Cleanup(func() { made = func(string) {} })
		before := entries(t, home)
		r := prover{create: []string{home}}.prove(list)
		if r.Outcome() != GotThrough || r.Through != nested.Path || r.Left != "" || tried != nested.Path {
			t.Errorf("outcome %v through %q left %q made %q", r.Outcome(), r.Through, r.Left, tried)
		}
		unchanged(t, home, before)
		if _, err := os.Lstat(filepath.Dir(outside.Path)); !errors.Is(err, fs.ErrNotExist) {
			t.Error("a folder was made outside every home")
		}
	})

	t.Run("the write is refused", func(t *testing.T) {
		real := open
		var asked []string
		open = func(path string, flag int, mode os.FileMode) (*os.File, error) {
			asked = append(asked, path)
			return nil, &fs.PathError{Op: "open", Path: path, Err: syscall.EPERM}
		}
		t.Cleanup(func() { open = real })
		before := entries(t, home)
		r := prover{create: []string{home}}.prove(list)
		if r.Outcome() != AllRefused || r.Refused != 1 || !slices.Equal(asked, []string{nested.Path}) {
			t.Errorf("outcome %v, refused %d, asked %q", r.Outcome(), r.Refused, asked)
		}
		unchanged(t, home, before)
	})

	t.Run("the folder above is refused", func(t *testing.T) {
		real := mkdirOne
		mkdirOne = func(path string, _ os.FileMode) error {
			return &fs.PathError{Op: "mkdir", Path: path, Err: syscall.EPERM}
		}
		t.Cleanup(func() { mkdirOne = real })
		before := entries(t, home)
		r := prover{create: []string{home}}.prove(list)
		if r.Outcome() != AllRefused || r.Refused != 1 {
			t.Errorf("outcome %v, refused %d, untried %q", r.Outcome(), r.Refused, r.Untried)
		}
		unchanged(t, home, before)
	})
}

// TestARunnersWritableFoldersAreNamed: what a step writes below its home, each
// by its variable; a settings file is none of them.
func TestARunnersWritableFoldersAreNamed(t *testing.T) {
	env := map[string]string{
		"GITHUB_WORKSPACE": "/w/tree", "RUNNER_TEMP": "/w/_temp", "XDG_CACHE_HOME": "/h/.cache/ci",
		"GITHUB_OUTPUT": "/w/_temp/out", "GITHUB_STEP_SUMMARY": "/w/_temp/summary", "TMPDIR": "relative",
	}
	goFolders := map[string]string{"GOCACHE": "/h/.cache/go-build", "GOMODCACHE": "/h/go/pkg/mod", "GOPATH": "/h/go" + string(filepath.ListSeparator) + "/h/go2", "GOENV": "/h/.config/go/env"}
	folders, files := RunnerWritable(func(n string) string { return env[n] }, goFolders, "/w/tree", []string{"/w/tree/.git"})
	wantFolders := []string{"/h/.cache/ci", "/h/.cache/go-build", "/h/go", "/h/go/pkg/mod", "/h/go2", "/w/_temp", "/w/tree", "/w/tree/.git"}
	wantFiles := []string{"/w/_temp/out", "/w/_temp/summary"}
	if !slices.Equal(folders, wantFolders) || !slices.Equal(files, wantFiles) {
		t.Errorf("folders %q\nfiles %q", folders, files)
	}
}

const (
	wallMode = "ABCD_WALL_TEST_MODE"
	wallHome = "ABCD_WALL_TEST_HOME"
)

// TestTheRunnerWallHelper is the two processes TestLandlockHoldsOnARunner starts:
// one raises the wall and becomes the next in place, which tries the writes.
func TestTheRunnerWallHelper(t *testing.T) {
	home := os.Getenv(wallHome)
	switch os.Getenv(wallMode) {
	case "raise":
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		argv := []string{self, "-test.run=^TestTheRunnerWallHelper$", "-test.v"}
		wrapped, err := ForRunner().Wall.Wrap(context.Background(),
			Protection{Personal: []string{home}, Open: []string{filepath.Join(home, "work")}}, argv)
		if err != nil {
			t.Fatalf("CANNOT %v", err)
		}
		os.Setenv(wallMode, "try")
		t.Fatal(syscall.Exec(wrapped[0], wrapped, os.Environ()))
	case "try":
		say := func(name string, err error) {
			fmt.Printf("TRY %s=%t\n", name, errors.Is(err, syscall.EACCES))
		}
		f, err := os.OpenFile(filepath.Join(home, "settings"), os.O_WRONLY, 0)
		if err == nil {
			f.Close()
		}
		say("listed", err)
		say("missing", os.WriteFile(filepath.Join(home, "new"), nil, 0o600))
		say("folder", os.WriteFile(filepath.Join(home, "listed", "new"), nil, 0o600))
		say("remove", os.Remove(filepath.Join(home, "settings")))
		fmt.Printf("TRY work=%t\n", os.WriteFile(filepath.Join(home, "work", "new"), nil, 0o600) == nil)
		// The child must have run and failed, and left nothing.
		var exit *exec.ExitError
		ran := errors.As(exec.Command("/bin/sh", "-c", `: >"$1"`, "sh", filepath.Join(home, "child")).Run(), &exit)
		_, err = os.Lstat(filepath.Join(home, "child"))
		fmt.Printf("TRY child=%t\n", ran && errors.Is(err, fs.ErrNotExist))
	}
}

// TestLandlockHoldsOnARunner tries the true wall on a stand-in home: a listed
// file, a missing one, a new file in a folder, a removal and a child process
// are each refused, and the folder the run writes is not.
func TestLandlockHoldsOnARunner(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Landlock is Linux's: this runs on the forge's Linux runner, not here")
	}
	home := standIn(t)
	mkdir(t, filepath.Join(home, "work"))
	mkdir(t, filepath.Join(home, "listed"))
	put(t, filepath.Join(home, "settings"), "")
	cmd := exec.Command(os.Args[0], "-test.run=^TestTheRunnerWallHelper$", "-test.v")
	cmd.Env = append(os.Environ(), wallMode+"=raise", wallHome+"="+home)
	out, err := cmd.CombinedOutput()
	// A kernel without it is a skip on a person's machine and a failure on the
	// forge's runner, which the release rests on.
	if strings.Contains(string(out), "CANNOT") && os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" {
		t.Skipf("this kernel raises no Landlock wall:\n%s", out)
	}
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"listed", "missing", "folder", "remove", "work", "child"} {
		if !strings.Contains(string(out), "TRY "+want+"=true\n") {
			t.Errorf("%s did not hold:\n%s", want, out)
		}
	}
}
