package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// The start's read of the make file lanes land through (iss-2612231233281485,
// dcn-2612231240371273).

// git runs one git command in the drive world's repository.
func (w *driveWorld) git(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", w.repo}, args...)...)
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// write writes each file into the working folder.
func (w *driveWorld) write(t *testing.T, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(w.repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// commit writes the files and commits them, and nothing else, on the branch
// checked out.
func (w *driveWorld) commit(t *testing.T, files map[string]string) {
	t.Helper()
	w.write(t, files)
	for name := range files {
		w.git(t, "add", "--", name)
	}
	w.git(t, "commit", "-q", "-m", "fixture")
}

// refusedAtTheMakeFile starts a drive and holds it to a refusal that left
// nothing behind, at a terminal and before any question.
func (w *driveWorld) refusedAtTheMakeFile(t *testing.T, wants ...string) {
	t.Helper()
	text := refusedDrive(t, "drain", "--drive", "--yes")
	if strings.Contains(text, "set-head") {
		t.Errorf("a repository with no origin is sent to set origin's head:\n%s", text)
	}
	wants = append(wants, `the default branch "main", read as this checkout last fetched it`, `Add the target on "main"`, "`make preflight`",
		"preflight receipt", ".abcd/.work.local/preflight-receipts/<commit id>", "git fetch", "nothing started, nothing reserved")
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
	if w.terminalCalls != 0 {
		t.Error("the loop ran")
	}
	noDrainBegun(t, w.repo)
	if _, err := os.Lstat(filepath.Join(w.repo, filepath.FromSlash(driveLockRel))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a refused drive writes no lock file: %v", err)
	}
}

const (
	noMakeFile        = "has no make file at its root"
	noPreflightTarget = "no preflight target and no include line"
)

func TestADriveWithNoMakeFileOnTheDefaultBranchIsRefused(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no make file":           {"README.md": "a product\n"},
		"one below the root":     {"sub/Makefile": "preflight:\n\t@true\n"},
		"only an included piece": {"rules.mk": "preflight:\n\t@true\n"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			w.commit(t, files)
			w.refusedAtTheMakeFile(t, noMakeFile)
		})
	}
}

func TestADriveWhoseMakeFileCannotHoldPreflightIsRefused(t *testing.T) {
	for name, body := range map[string]string{
		"other targets only": "test:\n\tgo test ./...\n",
		"a pattern rule":     "%.o: %.c\n\tcc -c $<\n",
		"a static pattern":   "$(OBJ): %.o: %.c\n\tcc -c $<\n",
		"a default goal":     ".DEFAULT_GOAL := help\nhelp:\n\t@echo help\n",
		"a longer word":      "preflights:\n\t@true\n",
	} {
		t.Run(name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			w.commit(t, map[string]string{"Makefile": body})
			w.refusedAtTheMakeFile(t, noPreflightTarget, "put the word preflight in a comment")
		})
	}
}

func TestTheDefaultBranchDecidesAndNotTheWorkingFolder(t *testing.T) {
	const target = "preflight:\n\t@true\n"
	t.Run("an uncommitted make file", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		w.commit(t, map[string]string{"README.md": "a product\n"})
		w.write(t, map[string]string{"Makefile": target})
		w.refusedAtTheMakeFile(t, noMakeFile)
	})
	t.Run("another branch checked out", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		w.commit(t, map[string]string{"README.md": "a product\n"})
		w.git(t, "checkout", "-q", "-b", "feature")
		w.commit(t, map[string]string{"Makefile": target})
		w.refusedAtTheMakeFile(t, noMakeFile)
	})
}

const (
	uncheckedLead = "the target could not be checked: "
	noBranchNote  = "there is no default branch to read, or git did not answer"
	includeNote   = `"Makefile" on "main" brings rules in through an include, a catch-all rule or eval, so the target may come from there`
	notAFileNote  = `"Makefile" on "main" is a link, a folder or a submodule`
	pastCapNote   = `"Makefile" on "main" is past 1 MiB or could not be read`
	manyNote      = `there are more make files at the root of "main" than the start reads`
)

func TestADriveThatMayHavePreflightStarts(t *testing.T) {
	const target = "preflight:\n\t@true\n"
	makefile := func(body string) func(*testing.T, *driveWorld) {
		return func(t *testing.T, w *driveWorld) { w.commit(t, map[string]string{"Makefile": body}) }
	}
	// note is what the plan says where the word was not seen, "" where it was.
	for name, c := range map[string]struct {
		lay  func(*testing.T, *driveWorld)
		note string
	}{
		"the target":                {lay: makefile(target)},
		"a shared rule line":        {lay: makefile("all preflight: x\n")},
		"the word in a comment":     {lay: makefile("# preflight is made elsewhere\ntest:\n")},
		"include":                   {makefile("include x.mk\n"), includeNote},
		"an indented include":       {makefile("ifdef CI\n  include x.mk\nendif\n"), includeNote},
		"-include":                  {makefile("-include x.mk\n"), includeNote},
		"sinclude":                  {makefile("sinclude x.mk\n"), includeNote},
		"a match-anything rule":     {makefile("%:\n\t./run $@\n"), includeNote},
		"a percent sign among many": {makefile("all % :: force\n\t./run $@\n"), includeNote},
		".DEFAULT":                  {makefile(".DEFAULT:\n\t./run $@\n"), includeNote},
		"eval":                      {makefile("$(eval $(call rules))\n"), includeNote},
		"eval in braces":            {makefile("${eval ${RULES}}\n"), includeNote},
		"past the cap":              {makefile("#" + strings.Repeat("x", driveLandReadCap) + "\n"), pastCapNote},
		"GNUmakefile": {lay: func(t *testing.T, w *driveWorld) {
			w.commit(t, map[string]string{"GNUmakefile": target})
		}},
		"makefile": {lay: func(t *testing.T, w *driveWorld) {
			w.commit(t, map[string]string{"makefile": target})
		}},
		"one of two make files": {lay: func(t *testing.T, w *driveWorld) {
			w.commit(t, map[string]string{"GNUmakefile": "include x.mk\n", "Makefile": target})
		}},
		"a folder named Makefile": {func(t *testing.T, w *driveWorld) {
			w.commit(t, map[string]string{"Makefile/rules": "test:\n"})
		}, notAFileNote},
		"a link named Makefile": {func(t *testing.T, w *driveWorld) {
			if err := os.Symlink("x.mk", filepath.Join(w.repo, "Makefile")); err != nil {
				t.Fatal(err)
			}
			w.git(t, "add", "--", "Makefile")
			w.git(t, "commit", "-q", "-m", "fixture")
		}, notAFileNote},
		"no commit": {func(*testing.T, *driveWorld) {}, noBranchNote},
	} {
		t.Run(name, func(t *testing.T) {
			w := newDriveWorld(t)
			w.passWalls(t)
			c.lay(t, w)
			var out, errb strings.Builder
			if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			if w.terminalCalls != 1 {
				t.Fatalf("the loop ran %d times", w.terminalCalls)
			}
			logged := driveLogText(t, w.repo)
			switch {
			case c.note == "" && strings.Contains(logged, uncheckedLead):
				t.Errorf("the word was seen, so the plan says nothing of it:\n%s", logged)
			case c.note != "" && !strings.Contains(logged, uncheckedLead+c.note):
				t.Errorf("the plan lacks %q:\n%s", uncheckedLead+c.note, logged)
			}
		})
	}
}

// The person reading the plan before the yes sees why nothing was checked.
func TestThePlanAskedForSaysTheTargetCouldNotBeChecked(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	w.commit(t, map[string]string{"Makefile": "include x.mk\n"})
	withTerminal(t)
	out, err := runCLIPipedStdin(t, "?\nn\n", "drain", "--drive")
	if err != nil {
		t.Fatalf("a no is no failure: %v\n%s", err, out)
	}
	// The plan wraps to the window, so its words are read across the lines.
	shown := strings.Join(strings.Fields(driveEscape.ReplaceAllString(string(out), "")), " ")
	if !strings.Contains(shown, uncheckedLead+includeNote) {
		t.Fatalf("the plan shown lacks %q:\n%s", uncheckedLead+includeNote, out)
	}
	if w.terminalCalls != 0 {
		t.Fatal("a no starts nothing")
	}
}

// A refusal at a resume would read as a release that cannot start, so a drive
// that started itself again is not asked. It passes with no check at all too:
// what it guards is the condition on the check.
func TestAResumingDriveIsNotAskedForAMakeFile(t *testing.T) {
	for name, args := range map[string][]string{
		"after an update": resumeArgs(),
		"a refused one":   {"drain", "--drive", "--yes", "--update-refused", updTo},
	} {
		t.Run(name, func(t *testing.T) {
			w := newUpdateWorld(t)
			if name == "after an update" {
				w.useRelease(updTo)
			}
			w.passWalls(t)
			driveWalls.live = func(context.Context, runner.Profile) error { return nil }
			w.liveDrain(t, 3)
			w.commit(t, map[string]string{"README.md": "a product\n"})
			var out, errb strings.Builder
			if code := Run(args, &out, &errb); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
			}
			if w.terminalCalls != 1 {
				t.Fatalf("the loop ran %d times", w.terminalCalls)
			}
		})
	}
}

// The requirement is in the plan shown before the yes.
func TestThePlanSaysThatEveryLaneLandsThroughPreflight(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	want := "every lane lands through `make preflight`, which must write a receipt"
	if logged := driveLogText(t, w.repo); !strings.Contains(logged, want) {
		t.Fatalf("the plan lacks %q:\n%s", want, logged)
	}
}

// gitSaid runs one git command in the drive world's repository, giving it
// stdin, and returns what it said.
func (w *driveWorld) gitSaid(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", w.repo}, args...)...)
	cmd.Env = gittest.Env(t)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// makeFiles commits n spellings of the make file names at the root, none with
// the word. It writes the tree through git alone, since a disk that ignores
// letter case cannot hold the names side by side.
func (w *driveWorld) makeFiles(t *testing.T, n int) {
	t.Helper()
	w.commit(t, map[string]string{"Makefile": "test:\n"})
	blob := w.gitSaid(t, "", "rev-parse", "HEAD:Makefile")
	tree := w.gitSaid(t, "", "ls-tree", "HEAD") + "\n"
	for _, name := range []string{"makefile", "MAKEFILE", "MakeFile", "MAkefile", "makeFile", "GNUmakefile", "gnumakefile", "GNUMakefile"}[:n-1] {
		tree += "100644 blob " + blob + "\t" + name + "\n"
	}
	commit := w.gitSaid(t, "", "commit-tree", "-p", "HEAD", "-m", "fixture", w.gitSaid(t, tree, "mktree"))
	w.git(t, "update-ref", "HEAD", commit)
}

// Past eight entries under those names the start reads no more, and goes on.
func TestADriveReadsAtMostEightMakeFiles(t *testing.T) {
	t.Run("eight are read", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		w.makeFiles(t, 8)
		w.refusedAtTheMakeFile(t, noPreflightTarget)
	})
	t.Run("nine are more than it reads", func(t *testing.T) {
		w := newDriveWorld(t)
		w.passWalls(t)
		w.makeFiles(t, 9)
		var out, errb strings.Builder
		if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
		}
		if logged := driveLogText(t, w.repo); !strings.Contains(logged, uncheckedLead+manyNote) {
			t.Fatalf("the plan lacks %q:\n%s", uncheckedLead+manyNote, logged)
		}
	})
}

// A branch name is quoted, so it cannot read as abcd's own words, and one read
// under origin names the way past a stale origin/HEAD.
func TestARefusalQuotesAnOddBranchAndNamesTheWayPastAStaleOriginHead(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	w.commit(t, map[string]string{"README.md": "a product\n"})
	const odd = "origin/a\u00a0;b"
	w.git(t, "update-ref", "refs/remotes/"+odd, "HEAD")
	w.git(t, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/"+odd)
	text := refusedDrive(t, "drain", "--drive", "--yes")
	for _, want := range []string{
		`the default branch "origin/a\u00a0;b", read as this checkout last fetched it`,
		`Add the target on "origin/a\u00a0;b"`,
		"or run `git remote set-head origin --auto` if that is not origin's default branch",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, odd) {
		t.Errorf("the branch name is printed bare:\n%s", text)
	}
}

// A start interrupted as it reads is not refused: it says itself that it was.
func TestAnInterruptedStartIsNotRefusedForItsMakeFile(t *testing.T) {
	w := newDriveWorld(t)
	w.commit(t, map[string]string{"README.md": "a product\n"})
	if _, err := driveLandGate(context.Background(), w.repo); err == nil {
		t.Fatal("the fixture is not one the start refuses")
	}
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := driveLandGate(ended, w.repo); err != nil {
		t.Fatalf("a start whose context ended is refused: %v", err)
	}
}

// TestADriveIsRefusedAtTheStartWhereGitIgnoresItsRecords: its lanes' records
// would reach no commit, so nothing is started (iss-2612232149566399).
func TestADriveIsRefusedAtTheStartWhereGitIgnoresItsRecords(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	w.commit(t, map[string]string{"Makefile": "preflight:\n\t@true\n", ".gitignore": publicIgnore})
	text := refusedDrive(t, "drain", "--drive", "--yes")
	for _, want := range []string{"git ignores", ".gitignore line 1",
		"no build or drain can run in this repository until git stops ignoring its records", "--release", "nothing started, nothing reserved"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal does not say %q:\n%s", want, text)
		}
	}
	noDrainBegun(t, w.repo)
	if w.terminalCalls != 0 {
		t.Errorf("the refused drive ran its loop %d times", w.terminalCalls)
	}
	// An interrupted start says so itself, here as for the make file.
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := driveLandGate(ended, w.repo); err != nil {
		t.Fatalf("a start whose context ended is refused: %v", err)
	}
}
