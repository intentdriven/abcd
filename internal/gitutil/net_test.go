package gitutil_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// TestNetRunsTheRepositorysHooksWithNoPrompt holds the networked runner to its
// contract: the repository's hooks run (the pre-push gate is the point), under
// no terminal prompt, and a failure carries git's own reason.
func TestNetRunsTheRepositorysHooksWithNoPrompt(t *testing.T) {
	r := gittest.NewRepo(t)
	r.Commit("seed")
	bare := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, bare)
	r.Git("remote", "add", "origin", bare)
	hooks := t.TempDir()
	marker := filepath.Join(t.TempDir(), "pre-push-ran")
	hook := "#!/bin/sh\nprintf '%s' \"$GIT_TERMINAL_PROMPT\" > '" + marker + "'\n"
	if err := os.WriteFile(filepath.Join(hooks, "pre-push"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	r.Git("config", "core.hooksPath", hooks)

	if _, err := gitutil.Net(r.Root(), "push", "--porcelain", "origin", "HEAD:refs/heads/main"); err != nil {
		t.Fatalf("Net push: %v", err)
	}
	got, err := os.ReadFile(marker)
	if err != nil || string(got) != "0" {
		t.Fatalf("the pre-push hook saw GIT_TERMINAL_PROMPT=%q (%v); want it run, with prompts off", got, err)
	}

	r.Git("remote", "set-url", "origin", filepath.Join(t.TempDir(), "absent.git"))
	_, err = gitutil.Net(r.Root(), "fetch", "origin")
	if err == nil || !strings.Contains(err.Error(), "git fetch") || !strings.Contains(err.Error(), "absent.git") {
		t.Fatalf("a fetch from a missing origin = %v; want git's reason naming the path", err)
	}
}

// TestNetContextEndsWithItsContext: NetContext runs as Net does but stops when
// its caller's context ends, and says so, so a caller with a deadline of its
// own (the guard's merge-mode read) never outlives it.
func TestNetContextEndsWithItsContext(t *testing.T) {
	dir := gittest.NewRepo(t).Root()
	if _, err := gitutil.NetContext(context.Background(), dir, "rev-parse", "--git-dir"); err != nil {
		t.Fatalf("NetContext with a live context: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := gitutil.NetContext(ctx, dir, "rev-parse", "--git-dir")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("NetContext with an ended context = %v; want it to end with context.Canceled", err)
	}
}

// TestPersonLocalGitRunsInThePersonsOwnEnvironment: with a narrowing set
// (SetHookedEnv) that names another home and global file, LocalGit reads the
// narrowed configuration and PersonLocalGit reads the person's own, from the
// home and the global file the process was given; both ask the check
// SetBeforeHookedGit set before git runs.
func TestPersonLocalGitRunsInThePersonsOwnEnvironment(t *testing.T) {
	repo := gittest.NewRepo(t)
	person := filepath.Join(t.TempDir(), "person.gitconfig")
	stage := filepath.Join(t.TempDir(), "stage.gitconfig")
	for file, who := range map[string]string{person: "person", stage: "stage"} {
		if err := os.WriteFile(file, []byte("[abcdtest]\n\twho = "+who+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", person)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	gitutil.SetHookedEnv(func(env []string) []string {
		var out []string
		for _, kv := range env {
			if !strings.HasPrefix(kv, "GIT_CONFIG_GLOBAL=") {
				out = append(out, kv)
			}
		}
		return append(out, "GIT_CONFIG_GLOBAL="+stage)
	})
	t.Cleanup(func() { gitutil.SetHookedEnv(nil) })
	for name, tc := range map[string]struct {
		run  func(dir string, args ...string) (string, error)
		want string
	}{
		"LocalGit":       {gitutil.LocalGit, "stage"},
		"PersonLocalGit": {gitutil.PersonLocalGit, "person"},
	} {
		got, err := tc.run(repo.Root(), "config", "--get", "abcdtest.who")
		if err != nil || strings.TrimSpace(got) != tc.want {
			t.Errorf("%s reads %q (%v), want %q", name, got, err, tc.want)
		}
		refused := errors.New("held setting changed")
		unset, err := gitutil.SetBeforeHookedGit(func([]string) error { return refused })
		if err != nil {
			t.Fatal(err)
		}
		_, err = tc.run(repo.Root(), "config", "--get", "abcdtest.who")
		unset()
		if !errors.Is(err, refused) {
			t.Errorf("%s does not ask the check first: %v", name, err)
		}
	}
}
