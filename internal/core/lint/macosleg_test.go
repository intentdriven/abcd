package lint_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/actionsexpr"
)

// TestMacOSLegRunsItsSuiteOnlyNightlyAndOnDemand holds ci.yml to where it spends a
// macOS runner, and to what each of its test jobs runs (iss-2610110938282654).
//
// macOS is the account's scarcest runner, five jobs at once, and its suite is the
// slowest thing in the workflow. It ran on every pull request as well as on every
// merge-queue entry, so on 2026-10-11 queue entries waited for a slot behind
// pull-request runs that repeated a local `make preflight`, passed the queue's
// timeout and were removed, and nothing merged for five hours. It then ran on
// every event but pull_request, and on 2026-11-04 queue entries kept dropping
// because GitHub had no macOS runner to give, with no test failing. So it stands
// down on a merge-queue entry too, and runs as shard jobs (iss-2610181757540736)
// on the nightly schedule and by hand; the pre-push hook holds a pushed commit
// to `make preflight` locally. `check (macos-latest)` is an aggregator on an ubuntu
// runner: on a pull request and on a queue entry it reports with no shard having
// run, and says so. Where the suite runs, every shard makes one race-enabled pass
// over its packages (iss-2610110938293273), and the build, vet and the tests that
// assert nothing under -race (iss-2610180542030806) run once, in the first shard.
// The ubuntu jobs run no unit or race test on a pull request, and every one of
// them on the other events.
//
// The check is SEMANTIC, like the concurrency and range-base contracts beside
// it: every step's own `if:` and each job's `if:` are evaluated per shard, per
// event the workflow triggers on, and per classifier verdict, so a condition
// rewritten in a spelling nobody anticipated passes and one that merely reads
// right fails. The event set is derived from the workflow's `on:` block. A context
// the job does not have fails the test, which is what catches a step left reading
// `matrix.shard` in the called workflow, which has no matrix: GitHub would read it
// as empty and skip the step in silence. The matrix and the condition are ci.yml's,
// and a shard's runner and steps are macos-suite.yml's, which release.yml calls too.
func TestMacOSLegRunsItsSuiteOnlyNightlyAndOnDemand(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	const rel = ".github/workflows/ci.yml"
	workflow := readRepoFile(t, root, rel)
	events := workflowTriggers(workflow)
	if !slices.Contains(events, "pull_request") || !slices.Contains(events, "merge_group") {
		t.Fatalf("%s triggers on %q; the trigger parser has lost its shape, or the workflow no "+
			"longer gates pull requests and the merge queue", rel, events)
	}
	// The two events the suite exists for: without them it runs nowhere at all.
	if !slices.Contains(events, "schedule") || !slices.Contains(events, "workflow_dispatch") {
		t.Errorf("%s triggers on %q; the macOS suite runs on the schedule and by hand, so it needs both", rel, events)
	}

	t.Run("contexts", func(t *testing.T) { checkRequiredTestContexts(t, root, workflow) })
	t.Run("ubuntu", func(t *testing.T) { checkUbuntuJobPasses(t, workflow, events) })
	t.Run("suite", func(t *testing.T) { checkMacOSSuitePasses(t, workflow, events) })
}

// checkRequiredTestContexts: the ruleset's two test contexts are each reported by
// exactly the job that should, under a name written out, since a context nobody
// reports wedges the queue and a shard reporting one would read as the whole suite.
func checkRequiredTestContexts(t *testing.T, root, workflow string) {
	t.Helper()
	mirror := readRepoFile(t, root, rulesetMirror)
	for job, context := range map[string]string{"check": "check (ubuntu-latest)", macOSCheckJob: macOSContext} {
		if !strings.Contains(mirror, `"context": "`+context+`"`) {
			t.Errorf("%s does not require %q", rulesetMirror, context)
		}
		block, ok := workflowJobBlock(workflow, job)
		if !ok {
			t.Errorf("ci.yml has no %s job, which reports the required context %q", job, context)
			continue
		}
		if got, _ := jobKey(block, "name"); got != context {
			t.Errorf("ci.yml's %s job is named %q; want %q, the context the ruleset requires", job, got, context)
		}
		if n := strings.Count(workflow, "\n    name: "+context+"\n"); n != 1 {
			t.Errorf("ci.yml names %d jobs %q; want one", n, context)
		}
	}
	suite, ok := workflowJobBlock(workflow, macOSSuiteJob)
	if !ok {
		t.Fatalf("ci.yml has no %s job", macOSSuiteJob)
	}
	if got, ok := jobKey(suite, "name"); ok {
		t.Errorf("ci.yml's %s job is named %q; a skipped matrix job reports its name unexpanded, so it "+
			"keeps the name its id and shard give it", macOSSuiteJob, got)
	}
}

// checkUbuntuJobPasses evaluates the ubuntu suite job and the loop job per event
// and classifier verdict.
func checkUbuntuJobPasses(t *testing.T, workflow string, events []string) {
	t.Helper()
	checkUbuntuLoopJobPasses(t, workflow, events)
	job, ok := workflowJobBlock(workflow, ubuntuSuiteJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job", ubuntuSuiteJob)
	}
	if strings.Contains(job, "matrix:") {
		t.Error("the ubuntu suite job carries a matrix; it reports one context, on one runner")
	}
	if r, _ := jobKey(job, "runs-on"); r != "ubuntu-latest" {
		t.Errorf("the ubuntu suite job runs on %q; want ubuntu-latest", r)
	}
	jobIf, _ := jobKey(job, "if")
	items := jobSteps(job)
	if len(items) < 5 {
		t.Fatalf("the ubuntu suite job parsed into %d step(s); the step parser has lost its shape", len(items))
	}
	for _, event := range events {
		// "" is a classifier that wrote no output (it failed or timed out): no
		// verdict may change which tests this job runs.
		verdicts := []string{"false", ""}
		if event == "pull_request" {
			// Only a pull request can be classified inert; every other event
			// runs the full matrix (the changes job's own contract).
			verdicts = append(verdicts, "true")
		}
		for _, inert := range verdicts {
			t.Run(fmt.Sprintf("%s/inert=%s", event, inert), func(t *testing.T) {
				ctx := map[string]any{
					"github.event_name":           event,
					"needs.changes.outputs.inert": inert,
					"success()":                   true,
					"failure()":                   false,
					"cancelled()":                 false,
				}
				if jobIf != "" {
					run, err := actionsexpr.EvalIf(jobIf, ctx)
					if err != nil {
						t.Fatalf("cannot evaluate the job's if %q: %v", jobIf, err)
					}
					if !run {
						t.Fatalf("the ubuntu suite job's if %q skips the whole job here; the required "+
							"context it feeds must report from work that ran", jobIf)
					}
				}
				running := runningSteps(t, items, ctx)
				// The quick parts run on every event, a pull request included.
				for _, cmd := range []string{
					"make fmt-check", "go build ./...", "go vet ./...", "go run ./cmd/record-lint",
					"intent audit --issue-drift --strict", "cmd/abcd lint docs", "cmd/abcd lint site",
				} {
					if !slices.ContainsFunc(running, func(s jobStep) bool { return s.runs(cmd) }) {
						t.Errorf("the ubuntu suite job runs no %q on a %s event", cmd, event)
					}
				}
				passes := goTestPasses(running)
				// On a pull request the long tests stand down, whatever the change
				// touches: the merge queue runs them on the result that lands. On
				// every other event the race lane runs every internal test, so the
				// plain passes run only what it cannot assert (iss-2610171803053186):
				// the packages outside internal/, and the tests that assert only
				// without -race, by name.
				if event == "pull_request" {
					if len(passes) != 0 {
						t.Errorf("the ubuntu suite job on a pull request (inert=%q) runs %q; want no "+
							"go test: the unit and race tests run in the merge queue", inert, passes)
					}
					return
				}
				plainWhole := slices.ContainsFunc(passes, func(p string) bool {
					return !strings.HasPrefix(p, "go test -race ") && strings.HasSuffix(p, " "+modulePattern)
				})
				hasRace := slices.ContainsFunc(passes, func(p string) bool { return strings.HasPrefix(p, "go test -race ") })
				outside := slices.Contains(passes, "go test -count=1 "+outsideInternalPattern)
				guards := slices.ContainsFunc(passes, func(p string) bool {
					return !strings.HasPrefix(p, "go test -race ") && strings.HasPrefix(p, "go test -count=1 -run ")
				})
				if plainWhole || !hasRace || !outside || !guards {
					t.Errorf("the ubuntu suite job on a %s event runs %q; want the race pass, "+
						"`go test -count=1 %s` and the plain-only guards by name, and no plain "+
						"rerun of the whole module", event, passes, outsideInternalPattern)
				}
			})
		}
	}
}

// macOSStandsDown reports whether the suite takes no macOS runner on event. Every
// other event runs it, an event added later included, so a new trigger cannot read
// as a green for a suite nobody ran.
func macOSStandsDown(event string) bool {
	return event == "pull_request" || event == "merge_group"
}

// checkMacOSSuitePasses evaluates the macOS suite per event and shard: no runner
// on a pull request or a queue entry, and otherwise every shard's race pass and
// each one-off once.
func checkMacOSSuitePasses(t *testing.T, workflow string, events []string) {
	t.Helper()
	job, ok := workflowJobBlock(workflow, macOSSuiteJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job", macOSSuiteJob)
	}
	shardJob := macOSShardBlock(t, filepath.Join("..", "..", ".."))
	if r, _ := jobKey(shardJob, "runs-on"); r != "macos-latest" {
		t.Errorf("%s job %s runs on %q; want macos-latest", macOSSuiteWorkflow, macOSShardJob, r)
	}
	// The classifier has no say here: no pull request reaches a shard, and every
	// other event is never inert. A need on it would only add a way to skip a
	// shard, on the classifier's failure, on the only runs the suite has.
	if _, ok := jobKey(job, "needs"); ok {
		t.Errorf("the %s job carries a needs; a failed dependency would skip the suite", macOSSuiteJob)
	}
	if f, _ := regexpFirst(job, `(?m)^      fail-fast: (\S+)\s*$`); f != "true" {
		t.Errorf("the %s job's fail-fast is %q; want true: a shard that failed has decided the run, and "+
			"the rest would hold scarce runners for an answer already known", macOSSuiteJob, f)
	}
	jobIf, ok := jobKey(job, "if")
	if !ok {
		t.Fatalf("the %s job carries no if, so a pull request and a queue entry would take macOS runners", macOSSuiteJob)
	}
	shards := macOSShards(t, job)
	items := jobSteps(shardJob)
	for _, event := range events {
		t.Run(event, func(t *testing.T) {
			ctx := map[string]any{
				"github.event_name": event,
				"success()":         true,
				"failure()":         false,
				"cancelled()":       false,
			}
			run, err := actionsexpr.EvalIf(jobIf, ctx)
			if err != nil {
				t.Fatalf("cannot evaluate the job's if %q: %v", jobIf, err)
			}
			if want := !macOSStandsDown(event); run != want {
				t.Fatalf("the %s job's if %q reads %v on a %s event; want %v", macOSSuiteJob, jobIf, run, event, want)
			}
			if !run {
				return
			}
			count := map[string]int{}
			for _, shard := range shards {
				ctx["inputs.shard"] = float64(shard)
				running := runningSteps(t, items, ctx)
				passes := goTestPasses(running)
				if len(passes) == 0 || passes[0] != "go test -race -count=1 -timeout 150m "+macOSShardPackages {
					t.Errorf("shard %d on a %s event runs %q; want its race pass first, so the slowest "+
						"packages start with the shard's testing", shard, event, passes)
				}
				for i, p := range passes {
					switch {
					case i == 0:
					case strings.HasPrefix(p, "go test -count=1 -run "):
						count["guards"]++
					default:
						t.Errorf("shard %d on a %s event also runs %q; a shard makes one race pass, "+
							"and the plain-only guards by name", shard, event, p)
					}
				}
				for _, cmd := range []string{"go build ./...", "go vet ./..."} {
					if slices.ContainsFunc(running, func(s jobStep) bool { return s.runs(cmd) }) {
						count[cmd]++
					}
				}
			}
			// Everything the single job did besides its race pass, once.
			for _, what := range []string{"go build ./...", "go vet ./...", "guards"} {
				if count[what] != 1 {
					t.Errorf("the macOS suite runs %s in %d shards on a %s event; want exactly one", what, count[what], event)
				}
			}
		})
	}
}

// runningSteps evaluates each step's if: in ctx, failing the test on one it cannot.
func runningSteps(t *testing.T, items []jobStep, ctx map[string]any) []jobStep {
	t.Helper()
	var running []jobStep
	for _, s := range items {
		if s.cond == "" {
			running = append(running, s)
			continue
		}
		run, err := actionsexpr.EvalIf(s.cond, ctx)
		if err != nil {
			t.Fatalf("line %d, step %s: cannot evaluate if %q: %v\n\nThis gate fails "+
				"closed; simplify the condition or teach internal/actionsexpr the shape.",
				s.line, s.label, s.cond, err)
		}
		if run {
			running = append(running, s)
		}
	}
	return running
}

// goTestPasses returns the `go test` lines the steps run, in order, each less
// the `| tee` that keeps a race pass's output for the times step
// (TestTheRaceStepsKeepWhatGoTestPrinted).
func goTestPasses(steps []jobStep) []string {
	var passes []string
	for _, s := range steps {
		for _, l := range strings.Split(s.script(), "\n") {
			if l = strings.TrimSpace(l); strings.HasPrefix(l, "go test ") {
				l, _, _ = strings.Cut(l, " | tee ")
				passes = append(passes, l)
			}
		}
	}
	return passes
}

// macOSShardBlock returns the job that runs one shard of the suite, from the
// reusable workflow ci.yml's matrix and release.yml's shard jobs both call.
func macOSShardBlock(t *testing.T, root string) string {
	t.Helper()
	job, ok := workflowJobBlock(readRepoFile(t, root, macOSSuiteWorkflow), macOSShardJob)
	if !ok {
		t.Fatalf("%s defines no %s job", macOSSuiteWorkflow, macOSShardJob)
	}
	return job
}

// regexpFirst returns the first capture of pattern in text.
func regexpFirst(text, pattern string) (string, bool) {
	m := regexp.MustCompile(pattern).FindStringSubmatch(text)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// macOSContext is the required context the macOS suite's aggregator reports.
const macOSContext = "check (macos-latest)"

// modulePackagePrefix starts every import path cmd/ci-shard prints.
const modulePackagePrefix = "github.com/intentdriven/abcd/"

// macOSShards reads the suite's matrix, failing unless it is 1..n: the step asks
// cmd/ci-shard for shard matrix.shard of strategy.job-total, so a gap or a repeat
// here would leave a shard's packages tested nowhere.
func macOSShards(t *testing.T, suite string) []int {
	t.Helper()
	raw, ok := regexpFirst(suite, `(?m)^        shard: \[([^\]]*)\]\s*$`)
	if !ok {
		t.Fatalf("the %s job declares no `shard: [...]` matrix", macOSSuiteJob)
	}
	var shards []int
	for i, f := range strings.Split(raw, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n != i+1 {
			t.Fatalf("the %s job's matrix is [%s]; want 1, 2, ... n, with no gap", macOSSuiteJob, raw)
		}
		shards = append(shards, n)
	}
	if len(shards) != macOSShardCount {
		t.Fatalf("the %s job runs %d shards; macOSShardCount says %d, the count its budget is sized on",
			macOSSuiteJob, len(shards), macOSShardCount)
	}
	return shards
}

// macOSShardCount is how many shards the suite runs: two that share the module
// but one package, and three that each hold a part of internal/core/implement/loop's
// tests alone (iss-2612021244212147). One run's five take all of the account's five
// macOS runners (the comment on the macos-suite job in ci.yml has the sums).
const macOSShardCount = 5

// macOSSplitPackage is the package whose tests the last shards split between them,
// and macOSSplitParts how many parts it is split into, as cmd/ci-shard assigns it.
const (
	macOSSplitPackage = modulePackagePrefix + "internal/core/implement/loop"
	macOSSplitParts   = 3
)

// macOSPartEnv is the variable the race step hands internal/testshard a shard's
// part in.
const macOSPartEnv = "ABCD_TEST_PART"

// macOSRaceStepScript returns the shard race step's job step, its env values held
// to what asks cmd/ci-shard for this shard of as many as its caller names
// (TestMacOSSuiteCallersPassItsDeclaredInputs holds what each caller names).
func macOSRaceStepScript(t *testing.T, suite string) jobStep {
	t.Helper()
	for _, s := range jobSteps(suite) {
		if s.label != macOSRaceStep {
			continue
		}
		for key, want := range map[string]string{
			"ABCD_CI_SHARD":  "${{ inputs.shard }}",
			"ABCD_CI_SHARDS": "${{ inputs.shards }}",
		} {
			if got, _ := regexpFirst(s.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
				t.Errorf("step %q: %s is %q; want %q, so the count cannot drift from the caller's", macOSRaceStep, key, got, want)
			}
		}
		if s.cond != "" {
			t.Errorf("step %q carries `if: %s`; every shard runs its race pass", macOSRaceStep, s.cond)
		}
		return s
	}
	t.Fatalf("%s has no %q step", macOSSuiteWorkflow, macOSRaceStep)
	return jobStep{}
}

// macOSShardAssign and macOSPartAssign are the lines of the race step that ask
// cmd/ci-shard for the shard's packages and for its part, each its own assignment
// under the shell's -e, and macOSPartExport the line that hands the part to the
// test processes: `export VAR=$(...)` would read export's status, not the helper's.
const (
	macOSShardAssign = `pkgs=$(go run ./cmd/ci-shard -shard "$ABCD_CI_SHARD" -of "$ABCD_CI_SHARDS")`
	macOSPartAssign  = macOSPartEnv + `=$(go run ./cmd/ci-shard -shard "$ABCD_CI_SHARD" -of "$ABCD_CI_SHARDS" -part)`
	macOSPartExport  = "export " + macOSPartEnv
)

// TestMacOSSuiteShardsCoverTheModule runs what the workflow itself asks for, shard
// by shard from its own matrix, and holds the union to the module's packages and
// the shards to disjoint (iss-2610181757540736), but for the one package whose
// tests the last shards split, a part each, which together are the whole of it
// (iss-2612021244212147). cmd/ci-shard's own tests hold its assignment; this one
// holds the matrix and the step to asking for all of it.
func TestMacOSSuiteShardsCoverTheModule(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	suite, ok := workflowJobBlock(readRepoFile(t, root, ".github/workflows/ci.yml"), macOSSuiteJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job", macOSSuiteJob)
	}
	shards := macOSShards(t, suite)
	step := macOSRaceStepScript(t, macOSShardBlock(t, root))
	lines := strings.Split(step.script(), "\n")
	at := func(line string) int {
		return slices.IndexFunc(lines, func(l string) bool { return strings.TrimSpace(l) == line })
	}
	order := []string{macOSShardAssign, macOSPartAssign, macOSPartExport, "go test -race -count=1 -timeout 150m " + macOSShardPackages}
	for i, line := range order {
		if at(line) < 0 {
			t.Fatalf("step %q has no line %s:\n%s", macOSRaceStep, line, step.script())
		}
		if i > 0 && at(line) < at(order[i-1]) {
			t.Errorf("step %q runs %s before %s", macOSRaceStep, line, order[i-1])
		}
	}

	// The packages as a shard's go test -race resolves them.
	list := exec.Command("go", "list", "-tags", "race", modulePattern)
	list.Dir = root
	out, err := list.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	want := strings.Fields(string(out))
	ask := func(shard int, extra ...string) string {
		args := append([]string{"run", "./cmd/ci-shard", "-shard", strconv.Itoa(shard), "-of", strconv.Itoa(len(shards))}, extra...)
		cmd := exec.Command("go", args...)
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("shard %d %q: %v", shard, extra, err)
		}
		return string(out)
	}
	seen := map[string]int{}
	var parts []string
	for _, shard := range shards {
		got := strings.Fields(ask(shard))
		part := strings.TrimSpace(ask(shard, "-part"))
		if len(got) == 0 {
			t.Errorf("shard %d names no packages", shard)
		}
		for _, p := range got {
			seen[p]++
		}
		// The split package's parts are on the last shards, a part on each and
		// nothing beside it: a part narrows every package in its shard that opts in
		// to internal/testshard. The first shard also runs the build, vet and the
		// plain-only guards, so it holds none of them.
		last := shard > len(shards)-macOSSplitParts
		if wantPart := fmt.Sprintf("%d/%d", shard-(len(shards)-macOSSplitParts), macOSSplitParts); last && part != wantPart {
			t.Errorf("shard %d holds part %q; want %q", shard, part, wantPart)
		} else if !last && part != "" {
			t.Errorf("shard %d holds part %q; want none, since it shares", shard, part)
		}
		if last && !slices.Equal(got, []string{macOSSplitPackage}) {
			t.Errorf("shard %d names %q; want %s alone", shard, got, macOSSplitPackage)
		}
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) != macOSSplitParts {
		t.Errorf("the shards hold the parts %q; want %d", parts, macOSSplitParts)
	}
	for _, p := range want {
		wantSeen := 1
		if p == macOSSplitPackage {
			wantSeen = macOSSplitParts
		}
		if seen[p] != wantSeen {
			t.Errorf("%s is in %d shards; want %d", p, seen[p], wantSeen)
		}
	}
	for p := range seen {
		if !slices.Contains(want, p) {
			t.Errorf("a shard names %s, which go list does not", p)
		}
	}
}

// TestPreflightAndPrecheckTestEveryPartOfAPackage holds the Makefile's checks to
// whole packages whatever the shell holds. A shell left with `export
// ABCD_TEST_PART=2/3`, the form cmd/ci-shard documents for a macOS shard, would
// make every package that opts in to internal/testshard run a third of its tests
// under make preflight, which would still pass and mint the push receipt. So
// every target whose recipe mints a receipt, and precheck, which a lane runs in
// a preflight's place, exports the variable empty, which testshard reads as the
// whole package. It is never cleared with a target-specific `unexport`: GNU make
// 3.81, the make macOS ships, reads `target: unexport VAR` as a prerequisite
// named unexport and refuses the target.
func TestPreflightAndPrecheckTestEveryPartOfAPackage(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	lines := strings.Split(readRepoFile(t, root, "Makefile"), "\n")

	cleared := map[string]bool{}
	clear := regexp.MustCompile(`^([A-Za-z][A-Za-z0-9 -]*): export ` + macOSPartEnv + ` :=\s*$`)
	unexport := regexp.MustCompile(`^[A-Za-z][^:=#]*:\s*unexport\b`)
	rule := regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*):(?:[^=]|$)`)
	mints := map[string]bool{"precheck": true}
	target := ""
	for i, l := range lines {
		if m := clear.FindStringSubmatch(l); m != nil {
			for _, name := range strings.Fields(m[1]) {
				cleared[name] = true
			}
		} else if strings.Contains(l, macOSPartEnv) && !strings.HasPrefix(l, "#") {
			t.Errorf("Makefile line %d sets %s otherwise than empty: %q", i+1, macOSPartEnv, l)
		}
		if unexport.MatchString(l) {
			t.Errorf("Makefile line %d is a target-specific unexport (%q), which GNU make 3.81 reads as a "+
				"prerequisite named unexport", i+1, l)
		}
		if m := rule.FindStringSubmatch(l); m != nil && !strings.Contains(l, ": export ") {
			target = m[1]
		}
		if strings.HasPrefix(l, "\t") && strings.Contains(l, "preflight-receipt.sh mint") {
			mints[target] = true
		}
	}
	if !mints["preflight"] {
		t.Fatalf("no recipe under a preflight rule mints a receipt; the rule reader has lost the Makefile's shape (%v)", mints)
	}
	for name := range mints {
		if !cleared[name] {
			t.Errorf("make %s runs with whatever %s the shell holds; want `%s: export %s :=`, so a shell left "+
				"holding a macOS shard's part cannot make it test a part of a package and pass", name, macOSPartEnv, name, macOSPartEnv)
		}
	}
}

// macOSAccountRunners is how many macOS jobs the account runs at once (GitHub
// Free); a job that gets no runner for about 15 minutes is cancelled as "not
// acquired by Runner", which fails the run that holds it.
const macOSAccountRunners = 5

// macOSShardGroup is the concurrency group shard n of the macOS suite waits in,
// whichever workflow called it: it names the shard and nothing about the caller.
const macOSShardGroup = "macos-shard-${{ inputs.shard }}"

// TestMacOSShardsWaitTheirTurnInGroupsBothSuitesShare holds the macOS suite to
// the account's five runners across ci.yml's nightly suite and release.yml's
// cut, and holds a shard that must wait to wait in GitHub's concurrency queue,
// never in the runner queue, where it is cancelled after about 15 minutes and
// fails the gate it belongs to (iss-2612021244212147).
//
// The shard job of macos-suite.yml, which both callers run, is in the group
// macos-shard-<n>, so shard n of a nightly run and shard n of a release cut run
// one at a time: at most one job in progress per group, and one group per shard
// number, so both suites together hold at most macOSShardCount macOS jobs. With
// `queue: max` a waiting shard waits in first-in-first-out order and is never
// cancelled by a later one; under the default `queue: single`, GitHub cancels a
// pending job when a newer one joins its group, so a release shard waiting
// behind a nightly one would be cancelled by a dispatched run or a re-run of the
// nightly's failed jobs. cancel-in-progress is false, which `queue: max`
// requires, so no shard ends another's run either. No caller sets a group of its
// own on the job that calls the suite, the release template included, and no
// other workflow takes a macOS runner, so these groups are every macOS job this
// repository runs.
func TestMacOSShardsWaitTheirTurnInGroupsBothSuitesShare(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	blocks, err := concurrencyBlocks(macOSShardBlock(t, root))
	if err != nil {
		t.Fatalf("%s job %s: %v", macOSSuiteWorkflow, macOSShardJob, err)
	}
	if len(blocks) != 1 {
		t.Fatalf("%s job %s holds %d concurrency blocks; want one, so a shard waits for the same shard of "+
			"the other suite rather than for a runner", macOSSuiteWorkflow, macOSShardJob, len(blocks))
	}
	b := blocks[0]
	for _, c := range []struct{ key, got, want, why string }{
		{"group", b.group, macOSShardGroup, "the same group for shard n of either suite, and one per shard"},
		{"cancel-in-progress", b.cancel, "false", "a shard never ends another suite's shard"},
		{"queue", b.queue, "max", "a waiting shard is never cancelled by one that joins its group later"},
	} {
		if c.got != c.want {
			t.Errorf("%s job %s: concurrency %s is %q; want %q: %s", macOSSuiteWorkflow, macOSShardJob, c.key, c.got, c.want, c.why)
		}
	}
	if macOSShardCount > macOSAccountRunners {
		t.Errorf("the suite runs %d shards, one group each; the account runs %d macOS jobs at once", macOSShardCount, macOSAccountRunners)
	}

	// Each caller asks for shards 1 to macOSShardCount, so the groups coincide, and
	// sets no group of its own around the call.
	ci := readRepoFile(t, root, ".github/workflows/ci.yml")
	suite, ok := workflowJobBlock(ci, macOSSuiteJob)
	if !ok {
		t.Fatalf("ci.yml has no %s job", macOSSuiteJob)
	}
	macOSShards(t, suite)
	callers := map[string]string{"ci.yml job " + macOSSuiteJob: suite}
	tmplRel := "internal/core/launch/scaffold/templates/release.yml.tmpl"
	for _, file := range []string{releaseWorkflowFile, tmplRel} {
		wf := readRepoFile(t, root, file)
		for n := 1; n <= macOSShardCount; n++ {
			job, ok := workflowJobBlock(wf, releaseMacOSShardJob(n))
			if !ok {
				t.Errorf("%s has no %s job", file, releaseMacOSShardJob(n))
				continue
			}
			if got, _ := regexpFirst(job, `(?m)^      shard: (.+?)\s*$`); got != strconv.Itoa(n) {
				t.Errorf("%s job %s passes shard: %q; want %d, so it waits in %s's group", file, releaseMacOSShardJob(n), got, n, strings.Replace(macOSShardGroup, "${{ inputs.shard }}", strconv.Itoa(n), 1))
			}
			callers[file+" job "+releaseMacOSShardJob(n)] = job
		}
	}
	for where, job := range callers {
		if own, err := concurrencyBlocks(job); err != nil || len(own) != 0 {
			t.Errorf("%s carries a concurrency block of its own (%v): the call would wait in a group the "+
				"other suite does not share", where, err)
		}
	}

	// No other workflow takes a macOS runner, or joins a shard's group under
	// rules of its own.
	paths, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	runsOnMacOS := regexp.MustCompile(`(?m)^\s+runs-on:.*macos`)
	for _, p := range paths {
		rel := ".github/workflows/" + filepath.Base(p)
		if rel == macOSSuiteWorkflow {
			continue
		}
		wf := readRepoFile(t, root, rel)
		if runsOnMacOS.MatchString(wf) {
			t.Errorf("%s takes a macOS runner outside %s, so it waits in no shard's group", rel, macOSSuiteWorkflow)
		}
		blocks, err := concurrencyBlocks(wf)
		if err != nil {
			t.Errorf("%s: %v", rel, err)
		}
		for _, b := range blocks {
			if strings.Contains(b.group, "macos-shard") {
				t.Errorf("%s line %d joins a shard's group (%s); only %s's shard job may", rel, b.line, b.group, macOSSuiteWorkflow)
			}
		}
	}
}

// TestAShardThatCannotReadItsPackagesFails runs the race step's own script against
// a stub go: a helper that failed, asked for the packages or for the part, must fail
// the step before go test runs, because go test with no packages tests the working
// directory and reports success, and a part lost on the way would run a whole
// package on a shard sized for a third of it. On the other side, the packages it
// printed must reach go test as separate words, and the part must reach its
// environment.
func TestAShardThatCannotReadItsPackagesFails(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	script := macOSRaceStepScript(t, macOSShardBlock(t, root)).script()
	dir := t.TempDir()
	stub := "#!/bin/sh\nprintf '%s " + macOSPartEnv + "=%s\\n' \"$*\" \"$" + macOSPartEnv + "\" >>\"$STUB_LOG\"\n" +
		"[ \"$1\" = run ] || exit 0\n" +
		"case \" $* \" in *\" -part \"*) [ \"$STUB_FAIL\" != part ] || exit 1; printf '2/3\\n'; exit 0;; esac\n" +
		"[ \"$STUB_FAIL\" != pkgs ] || exit 1\nprintf 'p/a\\np/b\\n'\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(fail string) (string, error) {
		log := filepath.Join(dir, "log"+fail)
		// The flags the step's own shell gives bash, ci-watchdog aside.
		cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script)
		cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
			"STUB_LOG="+log, "STUB_FAIL="+fail, "ABCD_CI_SHARD=1", "ABCD_CI_SHARDS="+strconv.Itoa(macOSShardCount),
			macOSPartEnv+"=")
		err := cmd.Run()
		got, _ := os.ReadFile(log)
		return string(got), err
	}
	ranTest := regexp.MustCompile(`(?m)^test `)
	for _, fail := range []string{"pkgs", "part"} {
		if log, err := run(fail); err == nil {
			t.Errorf("the step passed with cmd/ci-shard failing on the %s; it ran:\n%s", fail, log)
		} else if ranTest.MatchString(log) {
			t.Errorf("the step ran go test with cmd/ci-shard failing on the %s:\n%s", fail, log)
		}
	}
	log, err := run("")
	if err != nil {
		t.Fatalf("the step failed with a working cmd/ci-shard: %v\n%s", err, log)
	}
	if !strings.Contains(log, "\ntest -race -count=1 -timeout 150m p/a p/b "+macOSPartEnv+"=2/3\n") {
		t.Errorf("the step did not hand go test the shard's packages as separate words and its part in %s:\n%s", macOSPartEnv, log)
	}
}

// TestMacOSCheckFailsUnlessEveryShardSucceeded runs the aggregator's own script
// over every result its need can read, per event (loud staging: a green may only
// stand for work that happened). It passes in exactly two cases: every shard
// succeeded on an event the suite runs on, and the shards were deliberately skipped
// on a pull request or a queue entry, where it says that no macOS suite ran and
// where one does. A shard skipped anywhere else, failed, cancelled or abandoned, or
// a result that reads as nothing at all, fails it. needs.<job>.result is a matrix's
// result as a whole: GitHub reads it as success only when every leg succeeded, and
// as abandoned when a shard never got a runner (run 41901793293).
//
// It must also report whatever happened to the shards and the run, so the job and
// its step both read always(): a job's step with the implicit success() is skipped
// when the run has been cancelled, and a job whose steps are all skipped concludes
// success, which is a green for a suite that never finished.
func TestMacOSCheckFailsUnlessEveryShardSucceeded(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, ".github/workflows/ci.yml")
	job, ok := workflowJobBlock(workflow, macOSCheckJob)
	if !ok {
		t.Fatalf("ci.yml defines no %s job, which reports the required %s", macOSCheckJob, macOSContext)
	}
	for key, want := range map[string]string{
		"needs":       macOSSuiteJob,
		"if":          "always()",
		"runs-on":     "ubuntu-latest",
		"permissions": "{}",
	} {
		if got, _ := jobKey(job, key); got != want {
			t.Errorf("the %s job's %s is %q; want %q", macOSCheckJob, key, got, want)
		}
	}
	steps := jobSteps(job)
	if len(steps) != 1 {
		t.Fatalf("the %s job has %d steps; want the one that reads the shards' result", macOSCheckJob, len(steps))
	}
	step := steps[0]
	if step.cond != "always()" {
		t.Errorf("the %s job's step reads `if: %s`; want always(): a step skipped on a cancelled run leaves "+
			"a job that concludes success", macOSCheckJob, step.cond)
	}
	if step.uses != "" {
		t.Errorf("the %s job's step uses %s; it reads one result and takes no action", macOSCheckJob, step.uses)
	}
	script := step.script()
	if m := toolchainCommandRe.FindString(script); m != "" {
		t.Errorf("the %s job's step runs %q; it runs nothing but its verdict", macOSCheckJob, strings.TrimSpace(m))
	}
	if strings.Contains(script, "${{") {
		t.Errorf("the %s job's step interpolates an expression inside run:; pass values through env", macOSCheckJob)
	}
	for key, want := range map[string]string{
		"EVENT_NAME":   "${{ github.event_name }}",
		"SUITE_RESULT": "${{ needs." + macOSSuiteJob + ".result }}",
	} {
		if got, _ := regexpFirst(step.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
			t.Errorf("the %s job's step: %s is %q; want %q", macOSCheckJob, key, got, want)
		}
	}

	results := []string{"success", "failure", "cancelled", "skipped", "abandoned", "", "neutral"}
	// What each stand-in has to say, in the log and the step summary: a green here
	// tested nothing on macOS, and the reader is told where the suite does run.
	standIn := map[string][]string{
		"pull_request": {"this run tested nothing on macOS", "nightly", "on demand"},
		"merge_group":  {"No macOS suite ran on this entry", "The nightly run covers the default branch"},
	}
	for _, event := range append(workflowTriggers(workflow), "an-event-added-later") {
		for _, result := range results {
			t.Run(fmt.Sprintf("%s/%s", event, result), func(t *testing.T) {
				want := result == "success"
				if macOSStandsDown(event) {
					want = result == "skipped"
				}
				summary := filepath.Join(t.TempDir(), "summary")
				// The flags the runner gives bash for a step that names no shell.
				cmd := exec.Command("bash", "-e", "-c", script)
				cmd.Env = append(os.Environ(), "EVENT_NAME="+event, "SUITE_RESULT="+result, "GITHUB_STEP_SUMMARY="+summary)
				out, err := cmd.CombinedOutput()
				if pass := err == nil; pass != want {
					t.Errorf("exit %v on a %s event with result %q; want pass=%v:\n%s", err, event, result, want, out)
				}
				if !want && !strings.Contains(string(out), "::error") {
					t.Errorf("a refusal says nothing on the log:\n%s", out)
				}
				if !macOSStandsDown(event) || !want {
					return
				}
				if !strings.Contains(string(out), "::notice") {
					t.Errorf("the %s stand-in raises no notice in the log:\n%s", event, out)
				}
				written, err := os.ReadFile(summary)
				if err != nil {
					t.Errorf("the %s stand-in writes no step summary: %v", event, err)
				}
				for _, says := range standIn[event] {
					if !strings.Contains(string(out), says) || !strings.Contains(string(written), says) {
						t.Errorf("the %s stand-in does not say %q in both the log and the summary:\n%s\nsummary:\n%s",
							event, says, out, written)
					}
				}
			})
		}
	}
}

// jobStep is one item of a job's `steps:` list, named or not: the checkout and
// set-up steps carry only `uses:`, and they occupy a runner like any other.
type jobStep struct {
	label string // its name, or its uses: value
	line  int    // 1-based within the job block
	cond  string // its if: value, "" when it has none
	uses  string // its uses: value, "" for a run: step
	body  string
}

// runs reports whether the step's script runs cmd.
func (s jobStep) runs(cmd string) bool { return strings.Contains(s.script(), cmd) }

// script is the step's run: value, inline or block, or "" for a uses: step.
func (s jobStep) script() string {
	lines := strings.Split(s.body, "\n")
	for i, l := range lines {
		trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "- "))
		if !strings.HasPrefix(trimmed, "run:") {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "run:"))
		if rest != "|" && rest != ">" {
			return rest
		}
		return strings.Join(lines[i+1:], "\n")
	}
	return ""
}

// toolchainCommandRe finds a line of a script that invokes the Go toolchain or
// make: the work a stand-in may not do.
var toolchainCommandRe = regexp.MustCompile(`(?m)^\s*(go|make)\s.*$`)

var (
	jobStepStartRe = regexp.MustCompile(`^      - (.*)$`)
	jobStepKeyRe   = regexp.MustCompile(`^(?:      - |        )(name|uses|if):\s*(.*)$`)
)

// jobSteps splits a job block's steps list into its items: each starts at a
// `      - ` line and runs to the next one or to the end of the block. Comment
// lines between steps belong to neither.
func jobSteps(job string) []jobStep {
	lines := strings.Split(job, "\n")
	var out []jobStep
	cur := -1
	for i, l := range lines {
		if jobStepStartRe.MatchString(l) {
			out = append(out, jobStep{line: i + 1})
			cur = len(out) - 1
		}
		if cur < 0 {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		out[cur].body += l + "\n"
		if m := jobStepKeyRe.FindStringSubmatch(l); m != nil {
			v := stripComment(m[2])
			switch m[1] {
			case "name":
				out[cur].label = v
			case "uses":
				out[cur].uses = v
				if out[cur].label == "" {
					out[cur].label = v
				}
			case "if":
				out[cur].cond = v
			}
		}
	}
	return out
}

// jobKey returns a job-level key's single-line value (four-space indent).
func jobKey(job, key string) (string, bool) {
	m := regexp.MustCompile(`(?m)^    ` + regexp.QuoteMeta(key) + `:[ \t]*(\S.*)$`).FindStringSubmatch(job)
	if m == nil {
		return "", false
	}
	return stripComment(m[1]), true
}

// workflowTriggers returns the event names under a workflow's block-form `on:`
// key, in the order written.
func workflowTriggers(workflow string) []string {
	lines := strings.Split(workflow, "\n")
	key := regexp.MustCompile(`^  ([a-z_]+):`)
	var out []string
	for i, l := range lines {
		if l != "on:" {
			continue
		}
		for _, n := range lines[i+1:] {
			if topLevelKeyRe.MatchString(n) {
				break
			}
			if m := key.FindStringSubmatch(n); m != nil {
				out = append(out, m[1])
			}
		}
		break
	}
	return out
}
