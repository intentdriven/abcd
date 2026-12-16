package gittest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/shellquote"
)

// HoldLane makes the state a fenced launch leaves in the linked worktree at
// lane: a git directory of the launch's own in the fence folder of abcd's
// home under HOME, a copy of the repository's with the lane's own folder in
// it, and the lane's .git file naming that folder. It returns the launch's
// git directory. git answers in the lane as it did before, so a test that
// sees no git start there sees abcd's doing and not a broken checkout.
//
// The lane's .git file is the caller's own again once the returned restore
// runs, as it is when a launch ends.
func HoldLane(t *testing.T, lane string) (gitDir string, restore func()) {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil || !testOwnedHome(home) {
		t.Fatalf("gittest: HoldLane needs a HOME the test owns, not %q (%v)", home, err)
	}
	// A suite run inside a launch inherits its variable.
	t.Setenv("ABCD_FENCE_GIT_DIR", "")
	file := filepath.Join(lane, ".git")
	was, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("gittest: %v", err)
	}
	// <common>/worktrees/<name>
	own, ok := strings.CutPrefix(strings.TrimSpace(string(was)), "gitdir: ")
	if !ok || filepath.Base(filepath.Dir(own)) != "worktrees" {
		t.Fatalf("gittest: %s is no linked worktree's .git file: %q", file, was)
	}
	runs := abcdhome.Path(home, "fence", strings.Repeat("a", 40))
	if err := os.MkdirAll(runs, abcdhome.DirMode); err != nil {
		t.Fatalf("gittest: %v", err)
	}
	run, err := os.MkdirTemp(runs, "run-")
	if err != nil {
		t.Fatalf("gittest: %v", err)
	}
	gitDir = filepath.Join(run, "git", filepath.Base(own), ".git")
	ReadTree(t, filepath.Dir(filepath.Dir(own))).Write(t, gitDir)
	point := func(text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatalf("gittest: %v", err)
		}
	}
	point(fmt.Sprintf("gitdir: %s\n", filepath.Join(gitDir, "worktrees", filepath.Base(own))))
	return gitDir, func() { t.Helper(); point(string(was)) }
}

// RecordGit puts a git first on PATH, for the length of t, that records each
// start and then runs the git that was first before. The returned function is
// every start so far, in order: the folder git was started in, a tab and its
// command line (StartsIn). It cannot be used with t.Parallel.
func RecordGit(t *testing.T) (starts func() []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git shim is a POSIX shell script")
	}
	next, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "starts")
	body := "#!/bin/sh\nprintf '%s\\t%s\\n' \"$(pwd -P)\" \"$*\" >> " + shellquote.Single(log) + "\nexec " + shellquote.Single(next) + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		raw, err := os.ReadFile(log)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	}
}

// StartsIn is each of RecordGit's starts that ran in dir or below it, whether
// by the folder git was started in or by one its command line names, in either
// spelling of dir.
func StartsIn(starts []string, dir string) []string {
	spellings := []string{filepath.Clean(dir)}
	if real, err := filepath.EvalSymlinks(dir); err == nil && real != spellings[0] {
		spellings = append(spellings, real)
	}
	var in []string
	for _, s := range starts {
		// Each folder a start names ends at a separator, a tab or a space.
		if slices.ContainsFunc(spellings, func(d string) bool {
			return strings.Contains(s+" ", d+"/") || strings.Contains(s+" ", d+"\t") || strings.Contains(s+" ", d+" ")
		}) {
			in = append(in, s)
		}
	}
	return in
}
