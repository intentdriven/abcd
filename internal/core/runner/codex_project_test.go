package runner

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/gittest"
)

// codex_project_test.go is what a Review given the project holds it to
// (itd-2612090324132384).

// projectGit runs git in dir.
func projectGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=T", "-c", "user.email=t@example.com",
		"-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = gittest.Env(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// treeOf writes a tree object holding entries as they are given, which git's
// own commands would not all write: mode, name and the object's name.
func treeOf(t *testing.T, dir string, entries ...[3]string) string {
	t.Helper()
	var raw []byte
	for _, e := range entries {
		id, err := hex.DecodeString(e[2])
		if err != nil {
			t.Fatal(err)
		}
		raw = append(append(raw, e[0]+" "+e[1]+"\x00"...), id...)
	}
	file := filepath.Join(t.TempDir(), "tree")
	put(t, file, string(raw))
	return projectGit(t, dir, "hash-object", "-w", "--literally", "-t", "tree", file)
}

// The tree is another's to write: a path of it that would lie outside the
// folder, or in a git folder, or on another path's file, gives the project to
// nobody.
func TestACodexProjectPathStaysInTheFolder(t *testing.T) {
	repo := t.TempDir()
	projectGit(t, repo, "init", "-q")
	put(t, filepath.Join(repo, "one"), "one\n")
	blob := projectGit(t, repo, "hash-object", "-w", "one")
	holding := func(name string) string { return treeOf(t, repo, [3]string{"100644", name, blob}) }
	for name, tree := range map[string]string{
		"a parent":            treeOf(t, repo, [3]string{"40000", "..", holding("out")}),
		"a git folder":        treeOf(t, repo, [3]string{"40000", ".git", holding("config")}),
		"one of another case": treeOf(t, repo, [3]string{"40000", ".GIT", holding("config")}),
		"two paths, one file": treeOf(t, repo, [3]string{"100644", "A", blob}, [3]string{"100644", "a", blob}),
	} {
		t.Run(name, func(t *testing.T) {
			rig := newCodexRig(t, codexMachine)
			commit := projectGit(t, repo, "commit-tree", "-m", name, tree)
			within := t.TempDir()
			dir := filepath.Join(within, "work", "project")
			if err := os.Mkdir(filepath.Dir(dir), 0o700); err != nil {
				t.Fatal(err)
			}
			err := rig.codex.layCodexProject(context.Background(), repo, commit, dir)
			if err == nil {
				// A volume that tells the two cases apart holds both.
				if held, readErr := os.ReadDir(dir); name == "two paths, one file" && readErr == nil && len(held) == 2 {
					t.Skip("this volume does not fold case")
				}
				t.Fatalf("the tree was laid out")
			}
			if !strings.Contains(err.Error(), "so the project is not given") {
				t.Errorf("refused with %v", err)
			}
			if _, err := os.Lstat(filepath.Join(within, "work", "out")); err == nil {
				t.Error("a file was written outside the folder")
			}
		})
	}
}

// projectReview is a Review given the commit of a repository of one file, in
// the rig's checkout.
func (r codexRig) projectReview(t *testing.T) CodexReview {
	t.Helper()
	signedInProfile(t, r.home)
	projectGit(t, r.req.Dir, "init", "-q")
	put(t, filepath.Join(r.req.Dir, "one"), "one\n")
	projectGit(t, r.req.Dir, "add", "one")
	projectGit(t, r.req.Dir, "commit", "-q", "-m", "one")
	return CodexReview{Role: r.req.Role, Dir: r.req.Dir, Prompt: "p", Timeout: time.Minute,
		Project: projectGit(t, r.req.Dir, "rev-parse", "HEAD"),
		Admit:   func([]string) (string, error) { return "listed", nil },
		Still:   func(string) error { return nil },
		Judge:   func(CodexReply) (bool, error) { return false, nil }}
}

func (r codexRig) noReviewAndNoFolder(t *testing.T, reply CodexReply) {
	t.Helper()
	if reply.Sent || slices.ContainsFunc(calls(r.record), func(c string) bool { return c != "--version" }) {
		t.Errorf("codex was started: %+v %q", reply, calls(r.record))
	}
	left, err := os.ReadDir(abcdhome.Path(r.home, codexLeaf, codexLaunchesLeaf))
	if err != nil || len(left) != 0 {
		t.Errorf("launch folders left: %v %v", left, err)
	}
}

// atGit puts a git ahead on PATH that, run with the argument word, calls stop
// and then waits to be killed. Every other git is the real one.
func atGit(t *testing.T, word string, stop func()) {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	reached := filepath.Join(bin, "reached")
	if err := syscall.Mkfifo(reached, 0o600); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\nfor a in \"$@\"; do if [ \"$a\" = " + word + " ]; then echo > '" + reached + "'; " +
		"exec /bin/sleep 60; fi; done\nexec '" + git + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	done := make(chan struct{})
	go func() {
		defer close(done)
		if said, err := os.ReadFile(reached); err == nil && len(said) > 0 {
			stop()
		}
	}()
	t.Cleanup(func() {
		// Where git was never asked, the reader still waits for a writer.
		if f, err := os.OpenFile(reached, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_ = f.Close()
		}
		<-done
	})
}

// A stop is named as one wherever it lands, and starts nothing.
func TestACodexLaunchStoppedWithTheProjectSaysItWasStopped(t *testing.T) {
	for name, land := range map[string]func(*testing.T, *CodexReview, context.CancelFunc){
		"before git is asked": func(_ *testing.T, rv *CodexReview, stop context.CancelFunc) {
			rv.Admit = func([]string) (string, error) { stop(); return "listed", nil }
		},
		"while git lists the tree": func(t *testing.T, _ *CodexReview, stop context.CancelFunc) {
			atGit(t, "ls-tree", stop)
		},
		"while git reads the files": func(t *testing.T, _ *CodexReview, stop context.CancelFunc) {
			atGit(t, "--batch", stop)
		},
		"once the files are laid": func(_ *testing.T, rv *CodexReview, stop context.CancelFunc) {
			rv.Still = func(string) error { stop(); return nil }
		},
	} {
		t.Run(name, func(t *testing.T) {
			rig := newCodexRig(t, codexMachine)
			rv := rig.projectReview(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			land(t, &rv, cancel)
			reply, err := rig.codex.Review(ctx, rv)
			if err == nil || errors.Is(err, ErrCodexStopped) || !strings.Contains(err.Error(), "stopped before codex was started") {
				t.Errorf("a launch stopped before codex ran: %v", err)
			}
			rig.noReviewAndNoFolder(t, reply)
		})
	}
}

// Laying the project ends with the time the slot's record states, as the run
// does.
func TestACodexProjectIsNotLaidPastTheLaunchsTime(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rv := rig.projectReview(t)
	// Over by the time the launch's checks have run.
	rv.Timeout = time.Nanosecond
	reply, err := rig.codex.Review(context.Background(), rv)
	if err == nil || !strings.Contains(err.Error(), "project's files were not laid out within the time") {
		t.Errorf("a project laid past the launch's time: %v", err)
	}
	rig.noReviewAndNoFolder(t, reply)
}

// A tree's listing is as long as its expansion, which another chooses and the
// size of its objects does not bound, so it is read by the call that ends git at
// the bound (gitutil holds that it does). The plain capped read goes on to the
// missing folder that comes last, and reports that in place of the bound.
func TestACodexProjectListingIsNotReadPastItsBound(t *testing.T) {
	repo := t.TempDir()
	projectGit(t, repo, "init", "-q")
	put(t, filepath.Join(repo, "one"), "one\n")
	holding := func(n int, mode, object string) string {
		entries := make([][3]string, n)
		for i := range entries {
			entries[i] = [3]string{mode, fmt.Sprintf("%03d", i), object}
		}
		return treeOf(t, repo, entries...)
	}
	// 400,000 paths from three small trees.
	many := holding(40, "40000", holding(100, "40000", holding(100, "100644", projectGit(t, repo, "hash-object", "-w", "one"))))
	tree := treeOf(t, repo, [3]string{"40000", "a", many},
		[3]string{"40000", "z", "0123456789012345678901234567890123456789"})
	commit := projectGit(t, repo, "commit-tree", "-m", "wide", tree)
	rig := newCodexRig(t, codexMachine)
	dir := filepath.Join(t.TempDir(), "project")
	err := rig.codex.layCodexProject(context.Background(), repo, commit, dir)
	if err == nil || !strings.Contains(err.Error(), "the listing of the project's tree at "+commit+" is over the bound") {
		t.Errorf("a listing past its bound: %v", err)
	}
	if _, err := os.Lstat(dir); err == nil {
		t.Error("the folder was made")
	}
}

// A launch that never started gave codex nothing, so its entry names no
// project.
func TestACodexLaunchNotStartedRecordsNoProject(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rv := rig.projectReview(t)
	// The program admitted is gone by the time it is to be started.
	rv.Still = func(string) error {
		bin, err := rig.codex.launch.lookPath(codexBinary)
		if err != nil {
			return err
		}
		return os.Remove(bin)
	}
	reply, err := rig.codex.Review(context.Background(), rv)
	if err == nil || reply.Sent {
		t.Fatalf("a launch whose program is gone: %+v, %v", reply, err)
	}
	entries := readAll(t, rig.home, LedgerQuery{All: true}).Entries
	if len(entries) != 1 || entries[0].Codex == nil {
		t.Fatalf("the launch's entry: %+v", entries)
	}
	if got := entries[0].Codex; got.Project != "" || got.Sent != "nothing: codex was not started" {
		t.Errorf("a launch never started is on record with project %q, sent %q", got.Project, got.Sent)
	}
}

// The model a launch names is admitted on the settings read under the
// profile's slot, not on those read before the wait.
func TestACodexModelNamedIsHeldToTheSettingsOfTheLaunch(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rv := rig.projectReview(t)
	rv.Model = "openai/gpt-9"
	put(t, abcdhome.Path(rig.home, "config.json"), strings.Replace(codexMachine, `{"roles"`,
		`{"oracle":{"denylist":["openai/gpt-9"]},"roles"`, 1))
	reply, err := rig.codex.Review(context.Background(), rv)
	if err == nil || !strings.Contains(err.Error(), "denylist") {
		t.Fatalf("a model the settings now deny: %v", err)
	}
	rig.noReviewAndNoFolder(t, reply)
}

// A run that reads the project prints what its commands printed, which a run
// sent the request alone does not.
func TestACodexRunThatReadsTheProjectMayPrintMore(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rv := rig.projectReview(t)
	codextest.Answered(t, rig.record, "read")
	codextest.Put(t, rig.record, codextest.During, "/usr/bin/head -c 34000000 /dev/zero\necho\n")
	var judged CodexReply
	rv.Judge = func(got CodexReply) (bool, error) { judged = got; return false, nil }
	if _, err := rig.codex.Review(context.Background(), rv); err != nil {
		t.Fatal(err)
	}
	if judged.Broke != "" || string(judged.Text) != "read" {
		t.Fatalf("the run: %q %q", judged.Broke, judged.Text)
	}
}
