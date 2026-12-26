package gitutil_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// runGit runs an isolated git command in repo and returns its combined output.
func runGit(t *testing.T, repo string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	cmd.Env = gittest.Env(t)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// newRepo makes an isolated git repo with the given .gitignore body. Global and
// system config are neutralised so a developer's ~/.gitignore cannot change the
// result.
func newRepo(t *testing.T, gitignore string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if gitignore != "" {
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(gitignore), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestIsIgnored(t *testing.T) {
	repo := newRepo(t, ".abcd/.work.local/\n*.log\n")

	tests := []struct {
		name string
		path string
		want bool
	}{
		{"ignored directory", ".abcd/.work.local/", true},
		{"ignored by glob", "debug.log", true},
		{"tracked path", ".abcd/work/decisions/README.md", false},
		{"tracked source", "internal/core/repolint.go", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gitutil.IsIgnored(repo, tt.path); got != tt.want {
				t.Errorf("IsIgnored(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

// A negation pattern un-ignores a path: `!keep.log` must NOT read as ignored,
// even though `*.log` matches it. git reports the match with a leading `!`.
func TestIsIgnoredNegationIsNotIgnored(t *testing.T) {
	repo := newRepo(t, "*.log\n!keep.log\n")

	if gitutil.IsIgnored(repo, "keep.log") {
		t.Error("IsIgnored(keep.log) = true; a negation pattern must not count as ignored")
	}
	if !gitutil.IsIgnored(repo, "other.log") {
		t.Error("IsIgnored(other.log) = false, want true")
	}
}

// A tracked (committed) file is never ignored, even when it was force-added
// against a matching .gitignore pattern: git consults the index for its real
// ignore decision, and CheckIgnored must not invert that answer (which would
// falsely flag a committed file as non-durable / drop it from a release bundle).
func TestCheckIgnoredTrackedFileNotIgnored(t *testing.T) {
	repo := newRepo(t, ".abcd/\n")

	dir := filepath.Join(repo, ".abcd", "work", "decisions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Force-add the path even though .abcd/ is ignored, then commit it.
	if out, err := runGit(t, repo, "add", "-f", ".abcd/work/decisions/README.md"); err != nil {
		t.Fatalf("git add -f: %v: %s", err, out)
	}
	commitAll(t, repo)

	if gitutil.IsIgnored(repo, ".abcd/work/decisions/README.md") {
		t.Error("IsIgnored(tracked force-added file) = true; git never ignores a tracked file")
	}
	// A genuinely untracked path under the same pattern is still ignored.
	if !gitutil.IsIgnored(repo, ".abcd/scratch.txt") {
		t.Error("IsIgnored(untracked ignored path) = false, want true")
	}
}

func TestCheckIgnoredBatch(t *testing.T) {
	repo := newRepo(t, "ignored/\n")

	got := gitutil.CheckIgnored(repo, []string{"ignored/a.txt", "kept/b.txt"})
	if _, ok := got["ignored/a.txt"]; !ok {
		t.Error("CheckIgnored: ignored/a.txt missing from the ignored set")
	}
	if _, ok := got["kept/b.txt"]; ok {
		t.Error("CheckIgnored: kept/b.txt must not be in the ignored set")
	}
}

// Fails open: outside a git repo nothing is reported ignored, and no error is
// raised. An audit rule must not claim "not gitignored" is a violation just
// because git is absent.
func TestCheckIgnoredOutsideRepoFailsOpen(t *testing.T) {
	dir := t.TempDir() // not a git repo

	got := gitutil.CheckIgnored(dir, []string{"anything.txt"})
	if len(got) != 0 {
		t.Errorf("CheckIgnored outside a repo = %v, want empty", got)
	}
}

func TestCheckIgnoredEmptyCandidates(t *testing.T) {
	repo := newRepo(t, "*.log\n")

	got := gitutil.CheckIgnored(repo, nil)
	if len(got) != 0 {
		t.Errorf("CheckIgnored(nil) = %v, want empty", got)
	}
}

// ignoreHome gives the test a home of its own holding the only global settings
// git reads, so the person's ignore file of a case is the case's own.
func ignoreHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	return home
}

func writeFileAt(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

const ignoreProbe = ".abcd/work/issues/open/iss-0000000000000000-probe.md"

func ignoreRules(t *testing.T, root string, paths ...string) map[string]gitutil.IgnoreRule {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	got, err := gitutil.IgnoreRules(ctx, root, paths)
	if err != nil {
		t.Fatalf("IgnoreRules: %v", err)
	}
	return got
}

// TestIgnoreRulesNamesTheDecidingFileAndLine: each place git reads ignore
// rules from is answered with that file, the line and the pattern, for a path
// whose folders are not there yet.
func TestIgnoreRulesNamesTheDecidingFileAndLine(t *testing.T) {
	t.Run("gitignore", func(t *testing.T) {
		ignoreHome(t)
		repo := newRepo(t, "# first\n/.abcd/\n")
		got := ignoreRules(t, repo, ignoreProbe, "README.md")
		want := gitutil.IgnoreRule{File: ".gitignore", Line: 2, Pattern: "/.abcd/"}
		if len(got) != 1 || got[ignoreProbe] != want {
			t.Fatalf("got %+v, want only %s -> %+v", got, ignoreProbe, want)
		}
	})
	t.Run("the person's core.excludesFile", func(t *testing.T) {
		home := ignoreHome(t)
		writeFileAt(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesFile = ~/myignore\n")
		writeFileAt(t, filepath.Join(home, "myignore"), "issues/\n")
		repo := newRepo(t, "")
		got := ignoreRules(t, repo, ignoreProbe)[ignoreProbe]
		if got.File != filepath.Join(home, "myignore") || got.Line != 1 || got.Pattern != "issues/" {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("an optional core.excludesFile that is there", func(t *testing.T) {
		home := ignoreHome(t)
		writeFileAt(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesFile = :(optional)~/myignore\n")
		writeFileAt(t, filepath.Join(home, "myignore"), "# mine\nissues/\n")
		repo := newRepo(t, "")
		// An older git reads the prefix as part of a file name.
		out, err := exec.Command("git", "-C", repo, "config", "--type=path", "--get", "core.excludesFile").Output()
		if err != nil || strings.TrimSpace(string(out)) != filepath.Join(home, "myignore") {
			t.Skip("this git does not read an optional path")
		}
		got := ignoreRules(t, repo, ignoreProbe)[ignoreProbe]
		if got.File != filepath.Join(home, "myignore") || got.Line != 2 || got.Pattern != "issues/" {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("an optional core.excludesFile that is not there", func(t *testing.T) {
		home := ignoreHome(t)
		writeFileAt(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesFile = :(optional)~/none\n")
		repo := newRepo(t, "/.abcd/\n")
		got := ignoreRules(t, repo, ignoreProbe)[ignoreProbe]
		if got != (gitutil.IgnoreRule{File: ".gitignore", Line: 1, Pattern: "/.abcd/"}) {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("git's default global file", func(t *testing.T) {
		home := ignoreHome(t)
		writeFileAt(t, filepath.Join(home, ".config", "git", "ignore"), "work/\n")
		repo := newRepo(t, "")
		got := ignoreRules(t, repo, ignoreProbe)[ignoreProbe]
		if got.File != filepath.Join(home, ".config", "git", "ignore") || got.Pattern != "work/" {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("an empty core.excludesFile switches the default file off", func(t *testing.T) {
		home := ignoreHome(t)
		writeFileAt(t, filepath.Join(home, ".config", "git", "ignore"), "work/\n")
		writeFileAt(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesFile =\n")
		repo := newRepo(t, "")
		if got := ignoreRules(t, repo, ignoreProbe); len(got) != 0 {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("info/exclude of the main checkout, asked in a linked worktree", func(t *testing.T) {
		ignoreHome(t)
		repo := newRepo(t, "")
		writeFileAt(t, filepath.Join(repo, ".git", "info", "exclude"), ".abcd/\n")
		wt := addWorktree(t, repo)
		got := ignoreRules(t, wt, ignoreProbe)[ignoreProbe]
		if !strings.HasSuffix(got.File, filepath.Join(".git", "info", "exclude")) || got.Pattern != ".abcd/" {
			t.Fatalf("got %+v", got)
		}
	})
}

// TestIgnoreRulesAPatternThatTakesThePathBackIsNotIgnored: git reports the
// `!` pattern that decided, and that path is not ignored.
func TestIgnoreRulesAPatternThatTakesThePathBackIsNotIgnored(t *testing.T) {
	ignoreHome(t)
	repo := newRepo(t, "*.md\n!iss-*.md\n")
	if got := ignoreRules(t, repo, ignoreProbe); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

// TestIgnoreRulesReportsAGitThatCannotAnswer: a failed git is an error, never
// read as nothing ignored.
func TestIgnoreRulesReportsAGitThatCannotAnswer(t *testing.T) {
	ask := func(t *testing.T, root string, ctx context.Context) {
		t.Helper()
		got, err := gitutil.IgnoreRules(ctx, root, []string{ignoreProbe})
		if err == nil {
			t.Fatalf("want an error, got %+v", got)
		}
	}
	bounded := func(t *testing.T) context.Context {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		t.Cleanup(cancel)
		return ctx
	}
	t.Run("not a repository", func(t *testing.T) {
		ignoreHome(t)
		ask(t, t.TempDir(), bounded(t))
	})
	t.Run("a setting git cannot read", func(t *testing.T) {
		home := ignoreHome(t)
		repo := newRepo(t, "")
		writeFileAt(t, filepath.Join(home, ".gitconfig"), "[core]\n\texcludesFile = ~no-such-account-here/x\n")
		ask(t, repo, bounded(t))
	})
	t.Run("a context that has ended", func(t *testing.T) {
		ignoreHome(t)
		repo := newRepo(t, "/.abcd/\n")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		ask(t, repo, ctx)
	})
}

// TestIgnoreRulesDoesNotRunARepositorysFsmonitor: the ask reads the index, and
// a checkout's own core.fsmonitor is a program git would start for that.
func TestIgnoreRulesDoesNotRunARepositorysFsmonitor(t *testing.T) {
	ignoreHome(t)
	repo := newRepo(t, "ignored/\n")
	writeFileAt(t, filepath.Join(repo, "tracked.txt"), "x")
	sentinel := filepath.Join(repo, "fsmonitor-fired")
	script := filepath.Join(t.TempDir(), "fsmonitor.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntouch '"+sentinel+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "tracked.txt"}, {"config", "core.fsmonitor", script}} {
		if out, err := runGit(t, repo, args...); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	_ = os.Remove(sentinel)
	if got := ignoreRules(t, repo, "ignored/a.txt"); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	if _, err := os.Stat(sentinel); err == nil {
		t.Fatal("core.fsmonitor ran")
	}
}

// addWorktree commits once in repo and adds a linked worktree of it.
func addWorktree(t *testing.T, repo string) string {
	t.Helper()
	wt := filepath.Join(t.TempDir(), "lane")
	for _, args := range [][]string{
		{"-c", "user.email=t@example.invalid", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "root"},
		{"worktree", "add", "-q", "-b", "lane", wt},
	} {
		if out, err := runGit(t, repo, args...); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	return wt
}
