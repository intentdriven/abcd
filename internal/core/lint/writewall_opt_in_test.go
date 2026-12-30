package lint_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeProofTarget is the prerequisite of preflight's stages that proves the
// write wall. It is no gate of the record's: precheck and the records-only run,
// which start no wall around themselves, have none.
const writeProofTarget = "preflight-write-proof"

// TestThisRepositoryAsksForTheWriteWall (iss-2612240110361325,
// iss-2612241040255608): the load gate protects a command only where the
// repository's own scripts ask, so both ways in ask; and the preflight proves
// the wall before any prerequisite that runs a test, which is every one but the
// load check.
func TestThisRepositoryAsksForTheWriteWall(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	makefile := readRepoFile(t, root, "Makefile")
	lines := strings.Split(makefile, "\n")
	if !slices.Contains(lines, "export ABCD_PROTECT_RUNS := 1") {
		t.Error("the Makefile does not ask the gate to protect its commands")
	}
	if !slices.Contains(strings.Split(readRepoFile(t, root, "scripts/abcd.sh"), "\n"), "export ABCD_PROTECT_RUNS=1") {
		t.Error("scripts/abcd.sh does not ask the gate to protect its commands")
	}
	prereqs := targetPrereqs(t, root, preflightStages)
	if len(prereqs) < 2 || prereqs[0] != "load-check" || prereqs[1] != writeProofTarget {
		t.Errorf("the write wall is not proven straight after the load check: %v", prereqs)
	}
	// Each run's record is its own, named after its clock, in the folder the
	// receipt script reads; the mint is told the same name.
	const records = ".abcd/.work.local/preflight-protection"
	if !slices.Contains(lines, "PROTECTION_RECORDS := "+records) {
		t.Errorf("the Makefile does not keep the proof's records in %s", records)
	}
	if !strings.Contains(readRepoFile(t, root, "scripts/preflight-receipt.sh"), `protection_rel="`+records+`"`) {
		t.Errorf("the receipt script does not read the proof's records in %s", records)
	}
	recipe, ok := makeRecipe(makefile, writeProofTarget)
	const proof = `go run ./cmd/write-proof -record "$${ABCD_PREFLIGHT_CLOCK:+$(PROTECTION_RECORDS)/$$(basename "$$ABCD_PREFLIGHT_CLOCK")}"`
	if !ok || strings.TrimSpace(recipe) != proof {
		t.Errorf("%s does not run the proof with a record of this run's own: %q", writeProofTarget, recipe)
	}
	const mint = `@scripts/preflight-receipt.sh mint "$(PREFLIGHT_BEGAN)" proof "$${ABCD_PREFLIGHT_CLOCK##*/}"`
	if recipe, ok := makeRecipe(makefile, "preflight"); !ok || !strings.Contains(recipe, "\t"+mint) {
		t.Errorf("preflight's mint is not told this run's record:\n%s", recipe)
	}
}

// TestTheRealWallTestsAreRequiredUnlessTheRunIsLeftUnprotected runs the
// target's line with a stand-in go that says what it was given: inside a
// sandbox no wall can be started, so a run the person left unprotected does not
// require one, and every other run does.
func TestTheRealWallTestsAreRequiredUnlessTheRunIsLeftUnprotected(t *testing.T) {
	line := realWallLine(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\necho \"required=$ABCD_REQUIRE_REAL_WALL\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	for skipped, want := range map[string]string{"": "required=1\n", "1": "required=\n"} {
		cmd := exec.Command("/bin/sh", "-c", strings.ReplaceAll(line, "$$", "$"))
		cmd.Env = []string{"PATH=" + dir, "ABCD_PROTECT_SKIPPED=" + skipped}
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != want {
			t.Errorf("skipped=%q: %q, %v; want %q", skipped, out, err, want)
		}
	}
}

// realWallLine is the Makefile's REAL_WALL_TESTS where there is a wall.
func realWallLine(t *testing.T) string {
	t.Helper()
	for _, l := range strings.Split(readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile"), "\n") {
		if rest, ok := strings.CutPrefix(l, "REAL_WALL_TESTS = "); ok && rest != "@:" {
			return rest
		}
	}
	t.Fatal("the Makefile sets no REAL_WALL_TESTS")
	return ""
}

// TestPreflightRunsEveryRealWallTest: a test of the real wall starts a sandbox,
// which skips inside the one around preflight's stages. So the gate runs the
// target holding them before it puts the stages under the wall, in the place the
// run already holds: preflight waits at the load gate no more often for them.
// The target requires the wall and names every package holding one, or, for a
// file tagged fence, runs the fenced lane, which names it.
func TestPreflightRunsEveryRealWallTest(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	makefile := readRepoFile(t, root, "Makefile")
	recipe, ok := makeRecipe(makefile, "preflight")
	if !ok || !strings.Contains(recipe, " --before-the-wall=preflight-wall-tests -- ") {
		t.Errorf("preflight's gate does not run the real-wall tests in its own place:\n%s", recipe)
	}
	if n := strings.Count(recipe, "implement load --wait"); n != 1 {
		t.Errorf("preflight's recipe waits at the load gate %d times, want once:\n%s", n, recipe)
	}
	// The fenced lane runs beside them: it starts a sandbox of its own.
	const outside = "$(REAL_WALL_TESTS)\n\t$(MAKE) --no-print-directory fence"
	if tests, ok := makeRecipe(makefile, "preflight-wall-tests"); !ok || strings.TrimSpace(tests) != outside {
		t.Errorf("preflight-wall-tests does not run the real-wall tests and the fenced lane and nothing else: %q", tests)
	}
	line := realWallLine(t)
	for _, want := range []string{"ABCD_REQUIRE_REAL_WALL=", " go test ", " -run '^TestRealWall' "} {
		if !strings.Contains(line, want) {
			t.Fatalf("the Makefile's REAL_WALL_TESTS lacks %q: %q", want, line)
		}
	}
	named := strings.Fields(line)
	// A file tagged fence is built by the fenced lane alone, so the lane's
	// recipe, run beside these, is what has to name its package.
	lane, ok := makeRecipe(makefile, "fence")
	if !ok {
		t.Fatal("the Makefile has no fence target")
	}
	fenced := strings.Fields(lane)
	held := 0
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		src := readRepoFile(t, root, rel)
		if !strings.Contains(src, "\nfunc TestRealWall") {
			return nil
		}
		held++
		runBy := named
		if strings.HasPrefix(src, "//go:build fence") {
			runBy = fenced
		}
		if !slices.Contains(runBy, "./"+filepath.ToSlash(filepath.Dir(rel))) {
			t.Errorf("%s holds a real-wall test, and preflight does not run it", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if held == 0 {
		t.Fatal("no file holds a real-wall test")
	}
}

// TestTheFencedLaneRunsItsOwnPackageAloud: the lane runs outside preflight's
// write protection, so what it runs is held exactly: its own package and no
// other, with -v, which is what shows the line saying it was skipped.
func TestTheFencedLaneRunsItsOwnPackageAloud(t *testing.T) {
	const lane = "$(PRECHECK_GATE) go test -tags fence -count=1 -timeout $(EVAL_TIMEOUT) -v ./internal/core/fence/srt"
	recipe, ok := makeRecipe(readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile"), "fence")
	if !ok || strings.TrimSpace(recipe) != lane {
		t.Errorf("the fenced lane's recipe is %q, want %q", recipe, lane)
	}
}
