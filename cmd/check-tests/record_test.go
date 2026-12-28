package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testreuse"
)

// TestTheRecordTheFlagNamesDecidesWhatIsReused (iss-2612241040255608): the
// record -protection-record names, given relative to the checkout as the
// recipe gives it, reaches the decision of what a stage takes over: a run it
// calls proven takes over no pass of a run with no record, and the next run
// recorded the same takes over that one's.
func TestTheRecordTheFlagNamesDecidesWhatIsReused(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test in a fixture repository")
	}
	// go keeps the person's caches, not cold ones under the home the fixture's
	// git runs under.
	out, err := exec.Command("go", "env", "GOCACHE", "GOMODCACHE", "GOPATH").Output()
	if err != nil {
		t.Fatal(err)
	}
	for i, value := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		t.Setenv([]string{"GOCACHE", "GOMODCACHE", "GOPATH"}[i], value)
	}
	t.Setenv(testreuse.ClockEnv, "")
	script, err := os.ReadFile(filepath.Join("..", "..", "scripts", "preflight-receipt.sh"))
	if err != nil {
		t.Fatal(err)
	}

	repo := gittest.NewRepo(t)
	origin := filepath.Join(t.TempDir(), "origin.git")
	gittest.InitBare(t, origin)
	repo.Write("go.mod", "module example.com/fixture\n\ngo 1.21\n")
	repo.Write("scripts/preflight-receipt.sh", string(script))
	repo.Write(".gitignore", ".abcd/.work.local/\n")
	repo.Write(testreuse.ListPath, "# nothing declared\n")
	// A token keeps this run's result apart from every earlier run's in the
	// person's build cache.
	token := strconv.FormatInt(time.Now().UnixNano(), 10)
	repo.Write("pure/pure_test.go", "package pure\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) { t.Log(\""+token+"\") }\n")
	repo.Commit("the fixture")
	repo.Git("remote", "add", "origin", origin)
	repo.Git("push", "-q", "origin", "main")
	repo.Git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	head := strings.TrimSpace(repo.Git("rev-parse", "HEAD"))

	home := t.TempDir()
	const record = ".abcd/.work.local/preflight-protection/1700000000-42"
	cached := regexp.MustCompile(`(?m)^ok\s+example\.com/fixture/pure\s+\(cached\)`)
	for _, stage := range []struct {
		name, state string
		reused      bool
	}{
		{"the first run, with no record", "", false},
		{"the next with none", "", true},
		{"the first proven run", "proven", false},
		{"the next proven run", "proven", true},
	} {
		if stage.state != "" {
			repo.Write(record, "commit "+head+"\nprotection "+stage.state+"\n")
		}
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"-protection-record", record, "unit", "go", "test", "-timeout", "5m", "./..."},
			repo.Root(), home, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("%s: exit %d\n%s%s", stage.name, code, stdout.String(), stderr.String())
		}
		if got := cached.MatchString(stdout.String()); got != stage.reused {
			t.Errorf("%s: reused = %v, want %v\n%s%s", stage.name, got, stage.reused, stdout.String(), stderr.String())
		}
	}
}
