package cli

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

// TestBareAhoyNamesAStaleMainCheckout (iss-2612022220481334): the gap is
// report-only, so the text board is where a person meets it, and its title
// alone would not say how far behind the checkout is or what to do. The
// board's `checkout:` line carries both.
func TestBareAhoyNamesAStaleMainCheckout(t *testing.T) {
	hermeticEnv(t)
	r := gittest.NewRepo(t)
	r.Write("cmd/abcd/main.go", "package main\n")
	r.Commit("base")
	base := r.Git("rev-parse", "HEAD")
	// Two changes land on origin's default branch three days ago, by their
	// committer time, which is what the gap reads.
	landed := fmt.Sprintf("@%d +0000", time.Now().Add(-3*24*time.Hour).Unix())
	for _, msg := range []string{"landed first", "landed since"} {
		cmd := exec.Command("git", "-C", r.Root(), "-c", "user.email=fixture@example.invalid", "-c", "user.name=Fixture",
			"-c", "commit.gpgsign=false", "commit", "--quiet", "--allow-empty", "-m", msg)
		cmd.Env = append(gittest.Env(t), "GIT_AUTHOR_DATE="+landed, "GIT_COMMITTER_DATE="+landed)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git commit: %v\n%s", err, out)
		}
	}
	r.Git("remote", "add", "origin", "https://example.invalid/abcd.git")
	r.Git("update-ref", "refs/remotes/origin/main", r.Git("rev-parse", "HEAD"))
	r.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	r.Git("reset", "--quiet", "--hard", base)
	t.Chdir(r.Root())

	out, err := runCLIErr(t, "ahoy", "--list")
	if err != nil {
		t.Fatalf("ahoy: %v\n%s", err, out)
	}
	var line string
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(l, "  checkout:    ") {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("bare ahoy carries no checkout: line for a main checkout three days behind:\n%s", out)
	}
	for _, want := range []string{"is 3 days behind origin/main as last fetched", "2 changes landed there that it lacks", "scripts/abcd.sh ahoy worktree add", "abcd only reports it"} {
		if !strings.Contains(line, want) {
			t.Errorf("the checkout line lacks %q:\n%s", want, line)
		}
	}
	if strings.Count(string(out), "abcd only reports it") != 1 {
		t.Errorf("the gap's way on is printed more than once:\n%s", out)
	}
}
