package runner

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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

func TestACodexLaunchStoppedBeforeTheProjectIsLaidSendsNothing(t *testing.T) {
	rig := newCodexRig(t, codexMachine)
	rv := rig.projectReview(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rv.Admit = func([]string) (string, error) { cancel(); return "listed", nil }
	reply, err := rig.codex.Review(ctx, rv)
	if err == nil || errors.Is(err, ErrCodexStopped) {
		t.Fatalf("a launch stopped before codex ran: %v", err)
	}
	rig.noReviewAndNoFolder(t, reply)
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
