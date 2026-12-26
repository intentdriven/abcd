package lint_test

// The order of make preflight's stages and the run's clock, each tried with
// this repository's own lines in a stand-in Makefile of a temporary folder,
// whose recipes only print. No target of this repository is run.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// conditionalHolding is the Makefile's `ifneq ... endif` block holding line.
func conditionalHolding(t *testing.T, makefile, line string) string {
	t.Helper()
	lines := strings.Split(makefile, "\n")
	at := slices.Index(lines, line)
	if at < 0 {
		return ""
	}
	from, to := at, at
	for from > 0 && !strings.HasPrefix(lines[from], "ifneq ") {
		from--
	}
	for to < len(lines)-1 && lines[to] != "endif" {
		to++
	}
	return strings.Join(lines[from:to+1], "\n") + "\n"
}

// standInMake writes makefile to a folder of its own, with files beside it, and
// makes target there as a person who asked make for jobs at once.
func standInMake(t *testing.T, makefile, target string, files map[string]string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	files["Makefile"] = makefile
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("make", "--no-print-directory", target)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "MAKEFLAGS=-j"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make %s: %v\n%s", target, err, out)
	}
	return dir, string(out)
}

// TestParallelMakeKeepsTheProofFirst: what puts the proof ahead of the stages
// that run tests is their order in one line, which a make running jobs at once
// does not keep.
func TestParallelMakeKeepsTheProofFirst(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	prereqs := targetPrereqs(t, root, preflightStages)
	body := conditionalHolding(t, readRepoFile(t, root, "Makefile"), ".NOTPARALLEL:")
	body += preflightStages + ": " + strings.Join(prereqs, " ") + "\n"
	for _, p := range prereqs {
		// The proof takes a moment, so that whatever starts beside it ends first.
		wait := ""
		if p == writeProofTarget {
			wait = "sleep 1; "
		}
		body += p + ":\n\t@" + wait + "echo " + p + "\n"
	}
	_, out := standInMake(t, body, preflightStages, map[string]string{})
	if got := strings.Fields(out); !slices.Equal(got, prereqs) {
		t.Errorf("the stages' prerequisites ran as %q, want %q", got, prereqs)
	}
}

// TestTheWallTestsAreNotCountedAsWaiting: the load gate's wait ends where its
// first make starts, which is the wall tests', so their time is checking.
func TestTheWallTestsAreNotCountedAsWaiting(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	const opened = "PREFLIGHT_GATE_OPENED := $(shell scripts/preflight-receipt.sh clock opened)"
	block := conditionalHolding(t, readRepoFile(t, root, "Makefile"), opened)
	if block == "" {
		t.Fatalf("the Makefile does not declare %q", opened)
	}
	for _, target := range []string{"preflight-wall-tests", preflightStages, "other"} {
		body := block + target + ":\n\t@:\n"
		dir, _ := standInMake(t, body, target, map[string]string{
			"scripts/preflight-receipt.sh": "#!/bin/sh\necho \"$@\" >> noted\n",
		})
		noted, err := os.ReadFile(filepath.Join(dir, "noted"))
		if want := target != "other"; (err == nil && string(noted) == "clock opened\n") != want {
			t.Errorf("make %s noted %q, want the gate's opening noted: %v", target, noted, want)
		}
	}
}

// TestTheTestStagesReadTheProofsRecord: the stages keep a proven run's reused
// results apart by the record the proof writes, so both name it the same way.
func TestTheTestStagesReadTheProofsRecord(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	const record = `"$${ABCD_PREFLIGHT_CLOCK:+$(PROTECTION_RECORDS)/$${ABCD_PREFLIGHT_CLOCK##*/}}"`
	for name, line := range map[string]string{
		"the proof":       `(?m)^\tgo run \./cmd/write-proof -record (.*)$`,
		"the test stages": `(?m)^CHECK_TESTS_FLAGS = .* -protection-record (\S+)$`,
	} {
		if m := regexp.MustCompile(line).FindStringSubmatch(string(raw)); m == nil || m[1] != record {
			t.Errorf("%s does not name the run's record %s", name, record)
		}
	}
}
