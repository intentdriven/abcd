package lint_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/machineload"
)

// `make precheck` is the pass run before queuing a preflight
// (iss-2610230016523625; a drive lane runs make precheck-gates instead,
// dcn-2612132142279984): preflight's gates and the audit tests that
// read the committed tree, without the full unit and race stages. On 2026-10-22 two lanes
// each lost a preflight slot, queued for over an hour, to a sentence in the
// build brief that TestSurfaceChapterProseStatesNoShape refuses; the precheck
// is what would have said so in minutes, before the queue. These tests hold it
// to preflight and to the audit tests it claims to run.

// precheckPrereqs reads the `precheck:` recipe's prerequisites, as
// preflightPrereqs reads preflight's.
func precheckPrereqs(t *testing.T, root string) []string {
	t.Helper()
	for _, line := range strings.Split(readRepoFile(t, root, "Makefile"), "\n") {
		rest, ok := strings.CutPrefix(line, "precheck:")
		if !ok || strings.HasPrefix(strings.TrimSpace(rest), "export ") {
			continue
		}
		return strings.Fields(rest)
	}
	t.Fatal("Makefile declares no `precheck:` recipe")
	return nil
}

// targetPrereqs reads one Makefile target's prerequisites from its rule line.
func targetPrereqs(t *testing.T, root, target string) []string {
	t.Helper()
	for _, line := range strings.Split(readRepoFile(t, root, "Makefile"), "\n") {
		rest, ok := strings.CutPrefix(line, target+":")
		if !ok || strings.HasPrefix(strings.TrimSpace(rest), "export ") {
			continue
		}
		return strings.Fields(rest)
	}
	t.Fatalf("Makefile declares no `%s:` recipe", target)
	return nil
}

// TestPrecheckRunsEveryPreflightGateButTheLoadCheck: a gate preflight gains is
// a gate precheck runs, so a lane's precheck never passes a tree a preflight
// will refuse at a gate. The load check alone is left out: it reads the
// machine, not the tree, and warns without failing.
func TestPrecheckRunsEveryPreflightGateButTheLoadCheck(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	var want []string
	for _, g := range preflightPrereqs(t, root) {
		if g != "load-check" {
			want = append(want, g)
		}
	}
	// precheck-gates is the one list of precheck's gates, so it stands for them.
	var got []string
	for _, g := range precheckPrereqs(t, root) {
		if g == "precheck-gates" {
			got = append(got, targetPrereqs(t, root, "precheck-gates")...)
			continue
		}
		got = append(got, g)
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("precheck's prerequisites = %v; want preflight's without load-check, %v", got, want)
	}
}

// TestPrecheckAuditPatternCatchesTheLateFailures: the audit tests precheck runs
// in the command package are chosen by what their names say they read (a
// surface, a page, a brief, a committed baseline), so a new audit test is
// picked up without a list to keep. The pattern must still match the tests
// that have failed preflights late.
func TestPrecheckAuditPatternCatchesTheLateFailures(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	m := regexp.MustCompile(`(?m)^PRECHECK_AUDIT_TESTS := (.+)$`).FindStringSubmatch(readRepoFile(t, root, "Makefile"))
	if m == nil {
		t.Fatal("Makefile declares no PRECHECK_AUDIT_TESTS")
	}
	re, err := regexp.Compile(m[1])
	if err != nil {
		t.Fatalf("PRECHECK_AUDIT_TESTS is not a pattern go test -run takes: %v", err)
	}
	for _, name := range []string{
		"TestSurfaceChapterProseStatesNoShape",        // failed two lanes' preflights on 2026-10-22
		"TestReferenceMatchesCommittedPage",           // the generated CLI reference
		"TestSurfaceSnapshotMatchesCommittedBaseline", // the release surface baseline
		"TestSelfProvisionParagraphsMatchTheShippedSets",
		"TestGuardApproveDocsQuoteTheBashCall", // quotes sentences in the guard, build and implement pages
		"TestBakedIdentityInSync",              // the identity block against its generated copy
		"TestInstallSurfacesAgree",             // the site package's install pages
		// Two audits of the command tree that read no file and lost a preflight
		// on 5 December after a clean precheck (iss-2612052215167256).
		"TestEnumFlagAnnotationsAreTheReadersSlices",
		"TestListFlagAnnotationsAreTheReadersSlices",
		// The ratchet on the command package's termsafe writers, held to
		// testdata/terminal-writers-baseline.txt, which failed the cut bundle's
		// race preflight on 10 December after a clean precheck.
		"TestTerminalWritersDrawWholeTextThroughTheSummary",
	} {
		if !re.MatchString(name) {
			t.Errorf("PRECHECK_AUDIT_TESTS does not match %s", name)
		}
	}
}

// TestPrecheckRunsTheAuditTests: the recipe itself runs the audit packages in
// full, the pattern-chosen audit tests of the command and site packages, and
// the audit tests cmd/precheck-audits finds everywhere else, so deleting a test
// line fails here rather than leaving a precheck that passes on gates alone.
func TestPrecheckRunsTheAuditTests(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	makefile := readRepoFile(t, root, "Makefile")
	recipe, ok := makeRecipe(makefile, "precheck")
	if !ok {
		t.Fatal("Makefile declares no `precheck:` recipe")
	}
	gates, ok := makeRecipe(makefile, "precheck-gates")
	if !ok || !slices.Contains(precheckPrereqs(t, root), "precheck-gates") {
		t.Fatal("precheck does not run precheck-gates, where its build and vet are")
	}
	recipe = gates + "\n" + recipe
	for _, want := range []string{
		"go build ./...",
		"go vet ./...",
		"go run ./cmd/precheck-audits -gated -whole '$(PRECHECK_AUDIT_PACKAGES)' -named '$(PRECHECK_NAMED_PACKAGES)' -run '$(PRECHECK_AUDIT_TESTS)' -long '$(PRECHECK_LONG_PACKAGES)'",
	} {
		if !strings.Contains(recipe, want) {
			t.Errorf("the precheck recipe does not run %q:\n%s", want, recipe)
		}
	}
}

// precheckGate is the prefix a precheck prerequisite's go test line takes, and
// gatedPrecheckGate the value precheck gives it: one run through the narrow load
// gate, by cmd/precheck-audits.
const (
	precheckGate      = "$(PRECHECK_GATE) "
	gatedPrecheckGate = "precheck preflight preflight-records: PRECHECK_GATE = go run ./cmd/precheck-audits -gated --"
)

// TestPrecheckRunsNoTestOutsideTheNarrowGate (iss-2612131723222298): every go
// test make precheck runs, in its own recipe and in each prerequisite's, waits at
// the load gate's narrow admission. On 13 December several prechecks ran beside a
// gated preflight with the one-minute load at 238 on sixteen cores, and the gate
// could only name them. So the recipe runs its tests through cmd/precheck-audits
// -gated alone, a prerequisite's go test line carries the gate's prefix, which
// precheck fills, and each such line is one the narrow gate reads as narrow, so it
// never falls back to a whole run queued behind preflights.
func TestPrecheckRunsNoTestOutsideTheNarrowGate(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	makefile := readRepoFile(t, root, "Makefile")
	if !slices.Contains(strings.Split(makefile, "\n"), gatedPrecheckGate) {
		t.Errorf("the Makefile does not give precheck's prerequisites the narrow gate: no line %q", gatedPrecheckGate)
	}
	recipe, ok := makeRecipe(makefile, "precheck")
	if !ok {
		t.Fatal("Makefile declares no `precheck:` recipe")
	}
	audits := 0
	for _, l := range strings.Split(recipe, "\n") {
		l = strings.TrimLeft(strings.TrimSpace(l), "@-")
		if strings.Contains(l, "go test") {
			t.Errorf("the precheck recipe runs a go test outside the narrow gate: %s", l)
		}
		if strings.HasPrefix(l, "go run ./cmd/precheck-audits") {
			audits++
			if !strings.Contains(l, " -gated ") {
				t.Errorf("the precheck recipe runs cmd/precheck-audits without -gated, so its runs skip the narrow gate: %s", l)
			}
		}
	}
	if audits == 0 {
		t.Errorf("the precheck recipe runs no gated test line:\n%s", recipe)
	}
	gated := 0
	for _, target := range precheckPrereqs(t, root) {
		recipe, ok := makeRecipe(makefile, target)
		if !ok {
			continue
		}
		for _, l := range strings.Split(recipe, "\n") {
			l = strings.TrimLeft(strings.TrimSpace(l), "@-")
			if !strings.Contains(l, "go test") {
				continue
			}
			rest, ok := strings.CutPrefix(l, precheckGate)
			if !ok {
				t.Errorf("precheck's prerequisite %s runs a go test outside the narrow gate: %s", target, l)
				continue
			}
			gated++
			words := strings.Fields(strings.ReplaceAll(rest, "$(EVAL_TIMEOUT)", "20m"))
			if !machineload.IsNarrowCommand(words) {
				t.Errorf("precheck's prerequisite %s runs %q, which the narrow gate does not read as narrow, so it would queue behind whole preflights", target, rest)
			}
		}
	}
	if gated == 0 {
		t.Error("no prerequisite of precheck runs a gated go test; the parser or the recipes changed shape")
	}
}

// TestPrecheckGatesRunNoTest (dcn-2612132002106797): make precheck-gates is
// what a drive lane runs inside a harness that ends each command after about ten
// minutes, so it runs precheck's gates, build and vet and no test: no go test
// and no cmd/precheck-audits, in its recipe or any prerequisite's. It runs on the
// declared toolchain run alone, as precheck does, and precheck runs it.
func TestPrecheckGatesRunNoTest(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	makefile := readRepoFile(t, root, "Makefile")
	if !slices.Contains(precheckPrereqs(t, root), "precheck-gates") {
		t.Error("make precheck does not run precheck-gates, so its gates are listed twice or not at all")
	}
	if !regexp.MustCompile(`(?m)^precheck-gates: export GOTOOLCHAIN := go\$\(GO_TOOLCHAIN_VERSION\)$`).MatchString(makefile) {
		t.Error("precheck-gates run alone does not run on the toolchain go.mod declares")
	}
	for _, target := range append([]string{"precheck-gates"}, targetPrereqs(t, root, "precheck-gates")...) {
		recipe, ok := makeRecipe(makefile, target)
		if !ok {
			t.Errorf("Makefile declares no `%s:` recipe", target)
			continue
		}
		for _, l := range strings.Split(recipe, "\n") {
			if strings.Contains(l, "go test") || strings.Contains(l, "precheck-audits") || strings.Contains(l, "PRECHECK_GATE") {
				t.Errorf("precheck-gates runs a test through %s: %s", target, strings.TrimSpace(l))
			}
		}
	}
}

// TestPrecheckDrawsOneSequenceForAllItsGatedRuns (dcn-2612132002106797): one
// precheck stands aside for overdue whole runs for five minutes in all, and it
// starts cmd/precheck-audits -gated once per eval lane and once for its lines,
// so make draws the token once (simply expanded, never per recipe line) and
// exports it to all three, in the shape the gate takes.
func TestPrecheckDrawsOneSequenceForAllItsGatedRuns(t *testing.T) {
	makefile := readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile")
	m := regexp.MustCompile(`(?m)^precheck preflight: export ABCD_PRECHECK_SEQUENCE := \$\(shell (.+)\)$`).FindStringSubmatch(makefile)
	if m == nil {
		t.Fatal("make precheck draws no one sequence token for its gated runs: no `precheck preflight: export ABCD_PRECHECK_SEQUENCE := $(shell ...)` line")
	}
	got, err := exec.Command("/bin/sh", "-c", m[1]).Output()
	if err != nil {
		t.Fatalf("the token's draw %q fails: %v", m[1], err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16,64}$`).Match(got) {
		t.Errorf("the token's draw %q gives %q, not the 16 to 64 lowercase hex digits --narrow-sequence takes", m[1], got)
	}
}

// TestTheEvalLanesTakeNoPrefixFromTheEnvironment: PRECHECK_GATE is the command
// the eval lanes' go test runs under, so outside precheck and the records-only
// preflight it is the Makefile's empty value whatever the environment holds; an
// inherited value never becomes a recipe's command.
func TestTheEvalLanesTakeNoPrefixFromTheEnvironment(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("no make on PATH")
	}
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	probe := filepath.Join(t.TempDir(), "probe.mk")
	if err := os.WriteFile(probe, []byte("gate-probe:\n\t@printf '[%s]\\n' '$(PRECHECK_GATE)'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("make", "--no-print-directory", "-f", "Makefile", "-f", probe, "gate-probe")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PRECHECK_GATE=inherited-prefix")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make gate-probe: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "[]" {
		t.Errorf("with PRECHECK_GATE in the environment a plain make's eval lanes run under %s, want no prefix", got)
	}
}

// TestPrecheckAuditPackagesAreNamedOutright: what cmd/precheck-audits leaves out
// is what the two lines before it run, so both lists are one variable each and
// the packages that failed preflights stay in them.
func TestPrecheckAuditPackagesAreNamedOutright(t *testing.T) {
	makefile := readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile")
	for variable, want := range map[string][]string{
		"PRECHECK_AUDIT_PACKAGES": {
			"./internal/core/lint", "./internal/core/launch/scaffold", "./internal/core/mdrecord",
			"./internal/core/issueschema", "./internal/core/guard", "./internal/core/glossary",
			"./internal/core/reading", "./internal/core/recordid", "./internal/core/changelog",
			"./internal/core/intent", "./internal/core/release", "./internal/core/releasedigest",
			"./internal/core/decisions", "./internal/core/record/match", "./internal/core/lifeboat",
			"./internal/reachaudit", "./internal/abcdhome", "./cmd/precheck-audits",
		},
		"PRECHECK_NAMED_PACKAGES": {"./internal/surface/cli", "./internal/core/site"},
	} {
		m := regexp.MustCompile(`(?m)^` + variable + ` := (.+)$`).FindStringSubmatch(makefile)
		if m == nil {
			t.Errorf("Makefile declares no %s", variable)
			continue
		}
		got := strings.Fields(m[1])
		for _, pkg := range want {
			if !slices.Contains(got, pkg) {
				t.Errorf("%s does not name %s: %v", variable, pkg, got)
			}
		}
	}
}

// TestSiteRenderBuildsInADirectoryOfItsOwn: make precheck and make preflight
// both run site-render, and in one worktree a shared output directory had one
// run removing what the other was writing (`RemoveAll record: directory not
// empty`), which failed a gate on a tree with nothing wrong with it. So each run
// builds under a directory of its own and removes it however the run ends.
func TestSiteRenderBuildsInADirectoryOfItsOwn(t *testing.T) {
	recipe, ok := makeRecipe(readRepoFile(t, filepath.Join("..", "..", ".."), "Makefile"), "site-render")
	if !ok {
		t.Fatal("Makefile declares no `site-render:` recipe")
	}
	for _, want := range []string{"mktemp -d", "trap "} {
		if !strings.Contains(recipe, want) {
			t.Errorf("the site-render recipe does not use %q:\n%s", want, recipe)
		}
	}
	if regexp.MustCompile(`--out \.abcd/`).MatchString(recipe) {
		t.Errorf("the site-render recipe builds into a directory every run shares:\n%s", recipe)
	}
}

// TestPrecheckRunsOnTheDeclaredToolchain: precheck judges with CI's toolchain,
// as preflight does (iss-2609261850045839), or it can pass what preflight fails.
// The export is matched as a whole line, so a commented-out copy does not pass.
func TestPrecheckRunsOnTheDeclaredToolchain(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if !regexp.MustCompile(`(?m)^precheck: export GOTOOLCHAIN := go\$\(GO_TOOLCHAIN_VERSION\)$`).MatchString(readRepoFile(t, root, "Makefile")) {
		t.Fatal("precheck does not run on the toolchain go.mod declares")
	}
}

// TestAgentsTellsALaneToPrecheckBeforeAPreflight: the convention lives where
// every agent reads it, not only in one session's memory.
func TestAgentsTellsALaneToPrecheckBeforeAPreflight(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if !strings.Contains(readRepoFile(t, root, "AGENTS.md"), "make precheck") {
		t.Fatal("AGENTS.md does not tell a lane to run make precheck before queuing a preflight")
	}
}
