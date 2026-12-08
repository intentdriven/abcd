package lint_test

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The race lane's time budget is declared, not inherited (iss-2609260319483365).
//
// `go test` kills a test binary that runs past -timeout, and with no flag the
// ceiling is ten minutes per package. internal/surface/cli under -race on the
// macOS runner measured 417.9s, 472.0s and 567.9s on three passing runs, and
// a merge-group run on a slow runner crossed 600s with no test hung and ejected
// an unrelated pull request from the queue. The lane's ceiling was the default
// rather than a budget anyone had sized, so it is written down here, in three
// places: the merge gate (ci.yml's race lane on ubuntu), the macOS suite (the
// race pass of macos-suite.yml's shards, nightly and on each release cut) and
// the local pre-push gate (make preflight). The merge gate and the macOS suite
// each carry a longer budget than the local gate's, because a limit there only
// frees a stuck runner and does not judge speed (dcn-2611062201286033). Each
// stays at or above the local gate's, so what the local gate passes has room in
// CI, and inside its job's clock, so a hang in a package that starts with the
// step still fails at its own timeout. release.yml's verify job runs no Linux
// test: it reads the merge gate's check on the released commit instead
// (iss-2612031238180751, TestReleaseVerifyTrustsTheMergeQueueCheck).
//
// The enclosing ceilings are the other half, and they differ by job.
//
// ci.yml's check and check-macos jobs report required contexts, and on a
// merge-group run the merge queue fails the group when a required check has not
// concluded within the ruleset's check_response_timeout_minutes. That cap is the
// outer ceiling on the event the lane was ejected on, and a job ceiling above it
// is unreachable there: the queue gives up first, with no job failure to read.
// So each ubuntu test job's timeout-minutes stays below the cap the ruleset mirror
// records, and it carries 115 (dcn-2612060940111236), after 85
// (dcn-2611062201286033), 60
// (iss-2611061904457784), 45 from 2026-10-28 (dcn-2610280635092222), a first
// spell at 45 from 2026-10-17 (dcn-2610171803056931) and 30 between
// (iss-2610171803053186).
//
// The macOS suite's shards stand down on a merge-queue entry, so neither they nor
// any wait for a macOS runner run on the queue's clock. Off the queue a shard's
// own timeout-minutes is its ceiling. On an entry `check (macos-latest)` reports
// at once from its stand-in, so the aggregator's own ceiling is the whole of that
// context's time, and it may not pass the queue's cap either. The queue's cap was
// 90 minutes from 2026-10-11 and is 120 since the person raised it on 2026-12-06.
// Raising it is an admin act on the live ruleset; this test reads the mirror, so
// the ubuntu jobs' ceiling can rise only after the mirror records the raise. The step's
// -timeout still earns its place under that cap: it lifts the ten-minute
// per-package default, so a slow package runs on rather than failing at ten
// minutes.
//
// The commands also name one package list, in one order. go test starts
// packages in the order its arguments list them, a few at a time on a runner
// with few cores, so the slowest packages are named ahead of the pattern and
// start first instead of last (iss-2609281715083637). The order may change; the
// set may not: go list must resolve the command's packages to exactly the ones
// ./internal/... matches. The merge gate splits that set over two ubuntu jobs,
// since internal/core/implement/loop's race run alone took 3378 to 3592 seconds
// beside every other package and the job met its watchdog with no test failing:
// the suite job names preflight's packages less that one, in the same order,
// with the rest of ./internal/... computed in the step, and the loop job names
// that one alone. The step's own script is run here to prove the two add up to
// the pattern with nothing run twice. A macOS shard is the other exception, by
// design: it tests what cmd/ci-shard assigns it, heaviest first, and the shards
// together are the whole module (TestMacOSSuiteShardsCoverTheModule).
func TestRaceLaneBudgetIsDeclaredAndFitsItsJob(t *testing.T) {
	root := filepath.Join("..", "..", "..")

	recipe, ok := makeRecipe(readRepoFile(t, root, "Makefile"), preflightStages)
	if !ok {
		t.Fatalf("Makefile declares no `%s:` recipe", preflightStages)
	}
	local := raceTimeout(t, "Makefile preflight", recipe)
	localPkgs := racePackages(t, "Makefile preflight", recipe)
	sameRacePackageSet(t, root, "Makefile preflight", localPkgs, raceLanePattern)

	// raceStep finds a job's race step by name and holds its -timeout to budget
	// and its package list to want, in order.
	raceStep := func(where, block, name string, budget time.Duration, want []string) (time.Duration, bool) {
		step, ok := workflowStepBlock(block, name)
		if !ok {
			t.Errorf("%s: no `%s` step", where, name)
			return 0, false
		}
		pkg := raceTimeout(t, where, step)
		if pkg != budget {
			t.Errorf("%s step %q runs under -timeout %s; want %s", where, name, pkg, budget)
		}
		if pkg < local {
			t.Errorf("%s step %q runs under -timeout %s, below make preflight's %s; CI would "+
				"fail a package the local gate passes", where, name, pkg, local)
		}
		if pkgs := racePackages(t, where, step); !slices.Equal(pkgs, want) {
			t.Errorf("%s step %q runs over %q; want %q: local and CI start the same "+
				"packages in the same order", where, name, pkgs, want)
		}
		return pkg, true
	}
	// The merge gate's race lane is two ubuntu jobs: the suite's race step runs
	// every internal package but internal/core/implement/loop, in preflight's
	// order, and a job of its own runs that one. Each runs on the queue's clock
	// under the same budget and ceiling, and between them they run exactly what
	// preflight's race stage runs.
	queue := mergeQueueResponseTimeout(t, root)
	ci := readRepoFile(t, root, ".github/workflows/ci.yml")
	suiteWant, loopWant := ubuntuRaceLists(localPkgs)
	suiteStep := ""
	for _, lane := range []struct {
		job, step string
		want      []string
	}{
		{ubuntuSuiteJob, ubuntuRaceStep, suiteWant},
		{ubuntuLoopJob, ubuntuLoopRaceStep, loopWant},
	} {
		where := ".github/workflows/ci.yml job " + lane.job
		block, ok := workflowJobBlock(ci, lane.job)
		if !ok {
			t.Errorf("%s: no such job; the parser or the workflow changed shape", where)
			continue
		}
		pkg, ok := raceStep(where, block, lane.step, checkPackageTimeoutMinutes*time.Minute, lane.want)
		if !ok {
			continue
		}
		if lane.job == ubuntuSuiteJob {
			suiteStep, _ = workflowStepBlock(block, lane.step)
		}
		capMin := jobTimeoutMinutes(t, where, block)
		if capMin >= queue {
			t.Errorf("%s: timeout-minutes is %s, not below the merge queue's %s check response timeout in "+
				"%s; on a merge-group run the queue fails the group first, so the job ceiling is "+
				"unreachable there and any budget sized against it is false. Raise the live "+
				"ruleset's cap (an admin act) before the job's", where, capMin, queue, rulesetMirror)
		}
		// It carries 115 (dcn-2612060940111236).
		if capMin != checkUbuntuCeilingMinutes*time.Minute {
			t.Errorf("%s: timeout-minutes is %s; want %dm, the ubuntu job's ceiling", where, capMin, checkUbuntuCeilingMinutes)
		}
		packageTimeoutFitsItsWatchdog(t, root, ".github/workflows/ci.yml", where, pkg, capMin)
	}
	if suiteStep != "" {
		ubuntuRaceLanesRunThePattern(t, root, suiteStep)
	}

	where := macOSSuiteWorkflow + " job " + macOSShardJob
	if suite, ok := workflowJobBlock(readRepoFile(t, root, macOSSuiteWorkflow), macOSShardJob); !ok {
		t.Errorf("%s: no such job; the parser or the workflow changed shape", where)
	} else {
		// A shard's race pass: its own budget, over what cmd/ci-shard assigns it,
		// and nothing but that.
		pkg, ok := raceStep(where, suite, macOSRaceStep, macOSPackageTimeoutMinutes*time.Minute, []string{macOSShardPackages})
		if ok {
			step, _ := workflowStepBlock(suite, macOSRaceStep)
			if !regexp.MustCompile(`(?m)^\s+ABCD_TEST_SKIP_FLUSH: "1"\s*$`).MatchString(step) {
				t.Errorf("%s step %q does not set ABCD_TEST_SKIP_FLUSH; every synced write on the "+
					"macOS runner is then an F_FULLFSYNC no test asserts anything about", where, macOSRaceStep)
			}
		}
		// A shard's ceiling, which nothing on the queue's clock adds up with.
		suiteCap := jobTimeoutMinutes(t, where, suite)
		if suiteCap != checkMacOSCeilingMinutes*time.Minute {
			t.Errorf("%s: timeout-minutes is %s; want %dm", where, suiteCap, checkMacOSCeilingMinutes)
		}
		if ok {
			packageTimeoutFitsItsWatchdog(t, root, macOSSuiteWorkflow, where, pkg, suiteCap)
		}
		if aggregator, ok := workflowJobBlock(ci, macOSCheckJob); !ok {
			t.Errorf(".github/workflows/ci.yml job %s: no such job", macOSCheckJob)
		} else {
			// All of the required context's time on a queue entry, where the
			// shards stand down (TestMacOSLegRunsItsSuiteOnlyNightlyAndOnDemand).
			aggCap := jobTimeoutMinutes(t, ".github/workflows/ci.yml job "+macOSCheckJob, aggregator)
			if aggCap > queue {
				t.Errorf(".github/workflows/ci.yml job %s: timeout-minutes is %s, above the merge queue's %s "+
					"cap in %s", macOSCheckJob, aggCap, queue, rulesetMirror)
			}
		}
	}
}

// ci.yml's Linux jobs. The required context `check (ubuntu-latest)` is reported
// by ubuntuCheckJob from the result of the two that test: the suite job, which
// builds, vets, runs the record gates and every test but one package's race run,
// and the loop job, which runs that one.
const (
	// ubuntuCheckJob reports `check (ubuntu-latest)` from both jobs' results.
	ubuntuCheckJob = "check"
	// ubuntuSuiteJob is the job that was the check job until the loop package's
	// race run moved out of it.
	ubuntuSuiteJob = "ubuntu-suite"
	// ubuntuLoopJob runs ubuntuLoopPackage under -race, and nothing else.
	ubuntuLoopJob = "ubuntu-loop-race"
	// ubuntuRaceStep is the suite job's race step.
	ubuntuRaceStep = "Test (race, internal)"
	// ubuntuLoopRaceStep is the loop job's race step.
	ubuntuLoopRaceStep = "Test (race, internal/core/implement/loop)"
	// ubuntuLoopPackage is the package the loop job races and the suite's race
	// step leaves out.
	ubuntuLoopPackage = "./internal/core/implement/loop"
	// ubuntuRestWord is the word the suite's race step names the rest of
	// ./internal/... by, which its script computes with go list.
	ubuntuRestWord = "$rest"
)

// ubuntuRaceLists derives what the two ubuntu race steps name from preflight's
// race list: the suite's is preflight's in its order, less ubuntuLoopPackage and
// with the pattern replaced by ubuntuRestWord; the loop job's is
// ubuntuLoopPackage alone.
func ubuntuRaceLists(local []string) (suite, loop []string) {
	for _, p := range local {
		if p != ubuntuLoopPackage && p != raceLanePattern {
			suite = append(suite, p)
		}
	}
	return append(suite, ubuntuRestWord), []string{ubuntuLoopPackage}
}

// ubuntuRaceLanesRunThePattern runs the suite's race step's own script, with its
// go test line printing the packages it would hand go test instead, and holds
// what it prints, as go list resolves it, to ./internal/... less
// ubuntuLoopPackage: so the suite and the loop job run every package the
// pattern matches, and none of them twice.
func ubuntuRaceLanesRunThePattern(t *testing.T, root, step string) {
	t.Helper()
	const where = ".github/workflows/ci.yml job " + ubuntuSuiteJob + " step " + ubuntuRaceStep
	script := jobStep{body: step}.script()
	cmd := raceCommand(t, where, script)
	pkgs := racePackages(t, where, script)
	probe := strings.Replace(script, cmd, `printf '%s\n' `+strings.Join(pkgs, " "), 1)
	run := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", probe)
	run.Dir = root
	out, err := run.Output()
	if err != nil {
		t.Fatalf("%s: its script failed with its go test line printing the packages instead: %v\n%s", where, err, probe)
	}
	list := func(args ...string) []string {
		c := exec.Command("go", append([]string{"list"}, args...)...)
		c.Dir = root
		o, err := c.Output()
		if err != nil {
			t.Fatalf("%s: go list %s: %v", where, strings.Join(args, " "), err)
		}
		return strings.Fields(string(o))
	}
	printed := strings.Fields(string(out))
	if len(printed) == 0 {
		t.Fatalf("%s: its script hands go test no packages", where)
	}
	got := list(printed...)
	loop := list(ubuntuLoopPackage)
	if slices.Contains(got, loop[0]) {
		t.Errorf("%s: the suite's race step runs %s, which the %s job runs; it would run twice, on the "+
			"runner it was moved off", where, ubuntuLoopPackage, ubuntuLoopJob)
	}
	want := slices.DeleteFunc(list(raceLanePattern), func(p string) bool { return p == loop[0] })
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		missing, extra := setDiff(got, setOf(want))
		t.Errorf("%s: the suite's race step and the %s job do not add up to %s:\n  missing: %q\n  extra: %q",
			where, ubuntuLoopJob, raceLanePattern, missing, extra)
	}
}

// setOf is ss as a set.
func setOf(ss []string) map[string]bool {
	m := make(map[string]bool, len(ss))
	for _, s := range ss {
		m[s] = true
	}
	return m
}

// checkMacOSCeilingMinutes is the timeout-minutes of each shard of the macOS suite,
// on the nightly run and on a release cut alike. The suite ran as one job until 2026-11-04, whose ceiling rose from
// 45 to 85 as its runs grew (dcn-2610181756328249, dcn-2610282036219503) and which
// still reached that ceiling on slow runners (iss-2610181757540736). A third of
// the slowest passing run was about 30 minutes, so it was 50, half as much again.
// It was 90 once internal/core/implement/loop took 2137 to 2189 seconds on its own
// shard, on the reading that runners vary about twofold. On 17 Nov 2026 that shard
// ran past its 80-minute package timeout on two runners in a row, a release cut's
// both times, with every test still moving and no test failed, while the package
// took 1976 seconds on the ubuntu runner and about 1830 on a local machine. A slow
// runner may not fail a cut with no failing test (dcn-2611062201286033), and no
// shard runs on the merge queue's clock, so the ceiling is 160 and the shard's
// runner is held that long only by a run that is stuck (dcn-2611170900489974).
const checkMacOSCeilingMinutes = 160

// macOSPackageTimeoutMinutes is the -timeout of a macOS shard's race pass: the
// ceiling less the watchdog's margin and the set-up, so a hang still fails at this
// timeout with the stuck test named, ahead of the watchdog.
const macOSPackageTimeoutMinutes = 150

// checkUbuntuCeilingMinutes is the check job's ceiling on the ubuntu runner: 30
// under ruling Z; 45 from 2026-10-17, when the drain bundle
// (spc-2610161044461448) grew the loop package's race run past 30
// (dcn-2610171803056931); 30 when the plain pass stopped rerunning the race
// lane's tests (iss-2610171803053186); 45 again from 2026-10-28, when
// merge-group runs took 29 minutes and one was cancelled at 30 a second after
// its race tests passed (dcn-2610280635092222); 60 since the job clock's watchdog,
// at 40 under that cap, ended queue runs with no test failed
// (iss-2611061904457784); 85 from dcn-2611062201286033, because the limit only
// frees a stuck queue, so it sat just under the queue's own 90. It is 115 since
// the person raised the queue's cap to 120 on 2026-12-06 (dcn-2612060940111236),
// in both ubuntu test jobs, leaving the check (ubuntu-latest) aggregator its five
// minutes under that cap.
const checkUbuntuCeilingMinutes = 115

// checkPackageTimeoutMinutes is the -timeout of the ubuntu jobs' go test steps. A
// slow package is not failed at the local gate's 40 minutes when the job has room,
// and a hang in a package that starts early in the job still fails at this
// timeout, ahead of the watchdog at 110 (dcn-2611062201286033,
// dcn-2612060940111236).
const checkPackageTimeoutMinutes = 70

// packageTimeoutFitsItsWatchdog holds a job's package -timeout inside the job
// clock's watchdog, the job's cap less the workflow's margin. A timeout past that
// deadline can never fire, in any package, and a hang would always read as the job
// running out of time.
func packageTimeoutFitsItsWatchdog(t *testing.T, root, file, where string, pkg, capMin time.Duration) {
	t.Helper()
	m := regexp.MustCompile(`(?m)^  ` + watchdogMarginVar + `: (\d+)\s*$`).FindStringSubmatch(readRepoFile(t, root, file))
	if m == nil {
		t.Errorf("%s: the workflow's env declares no %s", file, watchdogMarginVar)
		return
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		t.Errorf("%s: %s %q: %v", file, watchdogMarginVar, m[1], err)
		return
	}
	if deadline := capMin - time.Duration(n)*time.Minute; pkg >= deadline {
		t.Errorf("%s: the package -timeout %s does not fit inside the watchdog's %s; it could never fire "+
			"first, even in a package that starts with the step", where, pkg, deadline)
	}
}

// checkWarnLeadMinutes is how far ahead of each test job's ceiling the warning
// step fires: ten minutes under the cap, set on 2026-09-28 and kept when the rule
// that a second cancellation stops a pull request was withdrawn
// (dcn-2611062201286033), so a slow suite is reported before anything is cancelled.
const checkWarnLeadMinutes = 10

// checkWarnStep is the name of that warning step in each test job.
const checkWarnStep = "Warn when the check nears its job's cap"

// checkClockStep is the step that records the job's start for the warning.
const checkClockStep = "Record the job's start"

// Each test job warns before its cap cancels it. A cancellation at the cap carries
// nothing but the cancellation, and the cap only frees a stuck run: it does not
// judge speed, so a slow suite is reported here and answered by speed work, and a
// queue entry dropped with no failing test is re-armed until it lands
// (dcn-2611062201286033). It is a
// warning and nothing else: it may not fail the job, it runs however the steps
// before it ended, and each job's threshold sits below that job's ceiling, or it
// could never fire before the cancellation it announces. The check job's line also
// sits below the merge queue's cap, the clock it runs on there. The jobs carry one
// script, so what the warning says cannot differ between them, and it has to hold
// on both: the macOS suite gates no pull request.
func TestEachTestJobWarnsBeforeItsCap(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	queue := mergeQueueResponseTimeout(t, root)
	lead := time.Duration(checkWarnLeadMinutes) * time.Minute
	var script string
	for _, testJob := range ciTestJobs {
		jobName := testJob.job
		where := testJob.file + " job " + jobName
		job, ok := workflowJobBlock(readRepoFile(t, root, testJob.file), jobName)
		if !ok {
			t.Fatalf("%s: no such job; the parser or the workflow changed shape", where)
		}
		step, ok := workflowStepBlock(job, checkWarnStep)
		if !ok {
			t.Fatalf("%s: no %q step; it would reach its cap with no warning ahead of the "+
				"cancellation", where, checkWarnStep)
		}
		ceiling := jobTimeoutMinutes(t, where, job)
		stepEnv := func(key string) (time.Duration, bool) {
			m := regexp.MustCompile(`(?m)^\s+` + key + `: (\d+)\s*$`).FindStringSubmatch(step)
			if m == nil {
				return 0, false
			}
			n, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatalf("%s step %q: %s %q: %v", where, checkWarnStep, key, m[1], err)
			}
			return time.Duration(n) * time.Minute, true
		}
		warnAfter, ok := stepEnv("WARN_AFTER_MINUTES")
		if !ok {
			t.Fatalf("%s step %q: no WARN_AFTER_MINUTES of whole minutes in its env", where, checkWarnStep)
		}
		if ceiling-warnAfter != lead {
			t.Errorf("%s step %q warns after %s, %s before the job's %s ceiling; the line sits %s before it",
				where, checkWarnStep, warnAfter, ceiling-warnAfter, ceiling, lead)
		}
		if testJob.file == ".github/workflows/ci.yml" {
			if warnAfter >= queue {
				t.Errorf("%s step %q warns after %s, not below the merge queue's %s cap in %s",
					where, checkWarnStep, warnAfter, queue, rulesetMirror)
			}
			// Each ubuntu test job warns at 105, ten minutes under its 115
			// (dcn-2612060940111236).
			if want := checkUbuntuCeilingMinutes*time.Minute - lead; warnAfter != want {
				t.Errorf("%s step %q warns after %s; want %s, ten minutes under the ubuntu jobs' %dm ceiling",
					where, checkWarnStep, warnAfter, want, checkUbuntuCeilingMinutes)
			}
		}
		// The cap the message names comes from the step's own env, held to the
		// job's ceiling here, so the message cannot name a cap the job no longer
		// has (dcn-2610181756328249).
		if named, ok := stepEnv("CEILING_MINUTES"); !ok {
			t.Errorf("%s step %q: no CEILING_MINUTES in its env; the message would name the cap from a "+
				"number no test holds to the job's ceiling", where, checkWarnStep)
		} else if named != ceiling {
			t.Errorf("%s step %q: CEILING_MINUTES is %s; want %s, the job's ceiling", where, checkWarnStep, named, ceiling)
		}

		// It runs however the steps before it ended, on every event the job runs on.
		if ifLine := regexp.MustCompile(`(?m)^\s+if: (.*)$`).FindStringSubmatch(step); ifLine == nil || strings.TrimSpace(ifLine[1]) != "always()" {
			t.Errorf("%s step %q: want `if: always()`, so it runs however the steps before it ended", where, checkWarnStep)
		}
		// The warning reads its clock from the step that records the job's start,
		// so that step runs wherever the warning does: on a skip the warning has
		// no start time and stays silent.
		if clock, ok := workflowStepBlock(job, checkClockStep); !ok {
			t.Errorf("%s: no %q step; the warning has no clock", where, checkClockStep)
		} else if m := regexp.MustCompile(`(?m)^\s+if: (.*)$`).FindStringSubmatch(clock); m != nil {
			t.Errorf("%s step %q carries `if: %s`; the warning runs on every event the job does, so the "+
				"clock must too, or the warning finds no start time and never fires", where, checkClockStep, m[1])
		}
		if !regexp.MustCompile(`(?m)^\s+continue-on-error: true\s*$`).MatchString(step) {
			t.Errorf("%s step %q: want `continue-on-error: true`; a warning may never fail the job", where, checkWarnStep)
		}
		// Its own script, without the comments that follow it in the file.
		run := ""
		for _, s := range jobSteps(job) {
			if s.label == checkWarnStep {
				run = s.script()
			}
		}
		if run == "" {
			t.Fatalf("%s step %q has no run: script", where, checkWarnStep)
		}
		if !strings.Contains(run, "${CEILING_MINUTES}-minute cap") {
			t.Errorf("%s step %q: its script does not name the cap as ${CEILING_MINUTES}-minute cap; a "+
				"cap written any other way can drift from the ceiling", where, checkWarnStep)
		}
		if strings.Contains(run, "macos") || strings.Contains(run, "ubuntu") {
			t.Errorf("%s step %q: its script names a job; it names ${%s}, the job it ran in", where, checkWarnStep, watchdogLegVar)
		}
		for _, withdrawn := range []string{"stops the pull request", "stops any pull request", "speed lane", "rerun it once", "do not raise"} {
			if strings.Contains(run, withdrawn) {
				t.Errorf("%s step %q: its script still says %q, which dcn-2611062201286033 withdrew",
					where, checkWarnStep, withdrawn)
			}
		}
		for _, want := range []string{"::warning", "GITHUB_STEP_SUMMARY", "speed work", "re-armed", "real failure gets fixed", "${" + watchdogLegVar + "}"} {
			if !strings.Contains(run, want) {
				t.Errorf("%s step %q: its script never mentions %q; the warning says what answers a slow "+
					"run and a dropped entry, in the log and the step summary", where, checkWarnStep, want)
			}
		}
		if strings.Contains(run, "${{") {
			t.Errorf("%s step %q interpolates an expression inside run:; pass values through env", where, checkWarnStep)
		}
		if script == "" {
			script = run
		} else if run != script {
			t.Errorf("%s step %q: its script differs from the other test job's; the jobs carry one warning", where, checkWarnStep)
		}
	}
}

// ciTestJob names one job that runs go test, by its workflow file.
type ciTestJob struct{ file, job string }

// ciTestJobs are the jobs that run go test under the job clock's watchdog: ci.yml's
// two ubuntu test jobs and the shard job both of the macOS suite's callers reach.
var ciTestJobs = []ciTestJob{
	{".github/workflows/ci.yml", ubuntuSuiteJob},
	{".github/workflows/ci.yml", ubuntuLoopJob},
	{macOSSuiteWorkflow, macOSShardJob},
}

// rulesetMirror is the tree's record of the live branch ruleset on main.
const rulesetMirror = ".abcd/work/rulesets/main-protection.json"

// mergeQueueResponseTimeout reads the merge_queue rule's
// check_response_timeout_minutes from the ruleset mirror, failing the test
// when the mirror declares no merge queue or no positive cap.
func mergeQueueResponseTimeout(t *testing.T, root string) time.Duration {
	t.Helper()
	var ruleset struct {
		Rules []struct {
			Type       string `json:"type"`
			Parameters struct {
				CheckResponseTimeoutMinutes int `json:"check_response_timeout_minutes"`
			} `json:"parameters"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(readRepoFile(t, root, rulesetMirror)), &ruleset); err != nil {
		t.Fatalf("decoding %s: %v", rulesetMirror, err)
	}
	for _, r := range ruleset.Rules {
		if r.Type != "merge_queue" {
			continue
		}
		if r.Parameters.CheckResponseTimeoutMinutes <= 0 {
			t.Fatalf("%s: the merge_queue rule declares no positive check_response_timeout_minutes", rulesetMirror)
		}
		return time.Duration(r.Parameters.CheckResponseTimeoutMinutes) * time.Minute
	}
	t.Fatalf("%s declares no merge_queue rule; the check job's ceiling is sized against it", rulesetMirror)
	return 0
}

// raceCommand returns the one `go test -race` command in text, failing the
// test when there is not exactly one.
func raceCommand(t *testing.T, where, text string) string {
	t.Helper()
	var cmds []string
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "run:"))
		if strings.HasPrefix(l, "go test -race") {
			cmds = append(cmds, l)
		}
	}
	if len(cmds) != 1 {
		t.Fatalf("%s: want one `go test -race` command, found %d", where, len(cmds))
	}
	return cmds[0]
}

// racePackages returns the package arguments of the one `go test -race`
// command in text, in the order written: every word after `go test` that is
// neither a flag nor a flag's value. make preflight's -p is the derived
// parallelism (`-p "$$p"`, cmd/test-parallelism), whose value is a word too.
func racePackages(t *testing.T, where, text string) []string {
	t.Helper()
	var pkgs []string
	words := strings.Fields(raceCommand(t, where, text))[2:]
	for i := 0; i < len(words); i++ {
		switch w := words[i]; {
		case w == "-timeout" || w == "-p":
			i++ // its value is the next word
		case strings.HasPrefix(w, "-"):
		default:
			pkgs = append(pkgs, w)
		}
	}
	if len(pkgs) == 0 {
		t.Fatalf("%s: the `go test -race` command names no packages", where)
	}
	return pkgs
}

// raceLanePattern is the package set the race lane covers. The command may
// name packages ahead of it, so go test starts the slowest first on a runner
// with few cores, but it may neither add nor drop one.
const raceLanePattern = "./internal/..."

// modulePattern is the whole module: what the check job's plain pass runs on an
// inert change, and what the macOS suite's shards add up to.
const modulePattern = "./..."

// ci.yml's jobs for the macOS suite, and the step of macos-suite.yml that races.
const (
	// macOSSuiteJob calls the suite's workflow, one matrix leg per shard.
	macOSSuiteJob = "macos-suite"
	// macOSCheckJob reports `check (macos-latest)` from the shards' result.
	macOSCheckJob = "check-macos"
	// macOSRaceStep is a shard's race pass.
	macOSRaceStep = "Test (race, this shard)"
	// macOSShardPackages is the word the race pass names its packages by, which
	// the step assigns from cmd/ci-shard.
	macOSShardPackages = "$pkgs"
)

// sameRacePackageSet holds a race pass's packages to exactly the ones pattern
// matches, as go list resolves both: the slowest-first order
// (iss-2609281715083637) names packages twice, once explicitly and once in the
// pattern, and go test runs each once, so the order is free while the set is
// not.
func sameRacePackageSet(t *testing.T, root, where string, pkgs []string, pattern string) {
	t.Helper()
	if pkgs[len(pkgs)-1] != pattern {
		t.Errorf("%s: the race lane's packages are %q; want %s last, so every package it matches runs",
			where, pkgs, pattern)
	}
	seen := map[string]bool{}
	for _, p := range pkgs {
		if seen[p] {
			t.Errorf("%s: the race lane names %s twice", where, p)
		}
		seen[p] = true
	}
	list := func(args ...string) []string {
		cmd := exec.Command("go", append([]string{"list"}, args...)...)
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: go list %s: %v", where, strings.Join(args, " "), err)
		}
		return strings.Fields(string(out))
	}
	got, want := list(pkgs...), list(pattern)
	if len(got) != len(want) {
		t.Errorf("%s: go list resolves the race lane to %d packages, %s to %d", where, len(got), pattern, len(want))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s: the race lane's packages differ from %s's:\n  lane: %q\n  want: %q", where, pattern, got, want)
	}
}

// raceTimeout returns the -timeout the one `go test -race` command in text
// carries, failing the test when there is none.
func raceTimeout(t *testing.T, where, text string) time.Duration {
	t.Helper()
	cmd := raceCommand(t, where, text)
	m := regexp.MustCompile(`\s-timeout[ =](\S+)`).FindStringSubmatch(cmd)
	if m != nil && m[1] == `"$$t"` {
		// make preflight's stage scales its base with the load as it starts
		// (timeoutCall); the base is the local gate's budget.
		m = nil
		before := text
		if i := strings.Index(text, cmd); i >= 0 {
			before = text[:i]
		}
		for _, l := range strings.Split(before, "\n") {
			if b := timeoutCall.FindStringSubmatch(strings.TrimSpace(l)); b != nil {
				m = b
			}
		}
	}
	if m == nil {
		t.Fatalf("%s: `%s` sets no -timeout, so the lane inherits go test's 10m default "+
			"per package, which internal/surface/cli under -race has already crossed", where, cmd)
	}
	d, err := time.ParseDuration(m[1])
	if err != nil {
		t.Fatalf("%s: -timeout %q: %v", where, m[1], err)
	}
	return d
}

// jobTimeoutMinutes reads the job-level `timeout-minutes:` (four-space indent,
// directly under the job key), failing the test when the job declares none.
func jobTimeoutMinutes(t *testing.T, where, job string) time.Duration {
	t.Helper()
	m := regexp.MustCompile(`(?m)^    timeout-minutes: (\d+)\s*$`).FindStringSubmatch(job)
	if m == nil {
		t.Fatalf("%s declares no job-level timeout-minutes", where)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		t.Fatalf("%s: timeout-minutes %q: %v", where, m[1], err)
	}
	return time.Duration(n) * time.Minute
}

// outsideInternalPattern is the plain pass the check job runs beside its race
// lane: every package ./... matches that ./internal/... does not.
const outsideInternalPattern = "./cmd/..."

// TestTheOutsideInternalStepRunsWhatTheRaceLaneDoesNot: where the race lane
// runs, the check job's plain pass covers only the packages it does not
// (iss-2610171803053186), and exactly those: go list resolves the step's
// pattern to the module's packages less the race lane's.
func TestTheOutsideInternalStepRunsWhatTheRaceLaneDoesNot(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	const where = ".github/workflows/ci.yml job " + ubuntuSuiteJob
	check, ok := workflowJobBlock(readRepoFile(t, root, ".github/workflows/ci.yml"), ubuntuSuiteJob)
	if !ok {
		t.Fatalf("%s: no such job; the parser or the workflow changed shape", where)
	}
	const name = "Test (outside internal)"
	step, ok := workflowStepBlock(check, name)
	if !ok {
		t.Fatalf("%s: no %q step", where, name)
	}
	if cmd, want := oneGoTest(t, where+" step "+name, step), "go test -count=1 "+outsideInternalPattern; cmd != want {
		t.Fatalf("%s step %q runs `%s`; want `%s`", where, name, cmd, want)
	}
	list := func(pattern string) []string {
		cmd := exec.Command("go", "list", pattern)
		cmd.Dir = root
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list %s: %v", pattern, err)
		}
		return strings.Fields(string(out))
	}
	internal := list(raceLanePattern)
	var want []string
	for _, p := range list(modulePattern) {
		if !slices.Contains(internal, p) {
			want = append(want, p)
		}
	}
	if got := list(outsideInternalPattern); !slices.Equal(got, want) {
		t.Errorf("%s step %q: %s resolves to %q; the packages outside the race lane are %q",
			where, name, outsideInternalPattern, got, want)
	}
}

// TestPlainTestStepRunsTheWholeModule: the check job's plain pass on an inert
// change, where the race lane stands down and it is the job's only test pass,
// names its slowest packages ahead of ./..., so they start with the step
// instead of behind every faster package, and it still runs exactly the module:
// ./... last, no package named twice, and the same set go list resolves ./... to.
// Its -timeout is the check job's own budget, never below make preflight's
// unit-stage base, declared rather than go test's ten-minute
// default: internal/core/implement/loop ran 466s to 593s here and crossed 600s
// on 2026-10-30 with no test hung (iss-2610302058222905).
func TestPlainTestStepRunsTheWholeModule(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	const where = ".github/workflows/ci.yml job " + ubuntuSuiteJob
	check, ok := workflowJobBlock(readRepoFile(t, root, ".github/workflows/ci.yml"), ubuntuSuiteJob)
	if !ok {
		t.Fatalf("%s: no such job; the parser or the workflow changed shape", where)
	}
	step, ok := workflowStepBlock(check, "Test")
	if !ok {
		t.Fatalf("%s: no `Test` step", where)
	}
	var cmds []string
	for _, l := range strings.Split(step, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "run:"))
		if strings.HasPrefix(l, "go test ") {
			cmds = append(cmds, l)
		}
	}
	if len(cmds) != 1 {
		t.Fatalf("%s step Test: want one `go test` command, found %d", where, len(cmds))
	}
	pkgs, timeout, err := plainTestStepWords(cmds[0])
	if err != nil {
		t.Fatalf("%s step Test: %v", where, err)
	}
	if len(pkgs) == 0 {
		t.Fatalf("%s step Test: `%s` names no packages", where, cmds[0])
	}
	sameRacePackageSet(t, root, where+" step Test", pkgs, modulePattern)

	recipe, ok := makeRecipe(readRepoFile(t, root, "Makefile"), preflightStages)
	if !ok {
		t.Fatalf("Makefile declares no `%s:` recipe", preflightStages)
	}
	local := unitStageTimeout(t, "Makefile preflight", recipe)
	if timeout == "" {
		t.Fatalf("%s step Test: `%s` sets no -timeout, so each package inherits go test's 10m "+
			"default, which internal/core/implement/loop has already crossed; make preflight's "+
			"unit stage scales from %s", where, cmds[0], local)
	}
	d, err := time.ParseDuration(timeout)
	if err != nil {
		t.Fatalf("%s step Test: -timeout %q: %v", where, timeout, err)
	}
	if want := checkPackageTimeoutMinutes * time.Minute; d != want {
		t.Errorf("%s step Test runs under -timeout %s; want %s, as the job's race step", where, d, want)
	}
	if d < local {
		t.Errorf("%s step Test runs under -timeout %s, below the %s make preflight's unit stage scales "+
			"from; CI would fail a package the local gate passes", where, d, local)
	}
}

// plainTestStepWords reads the plain test step's `go test` command into the
// packages it names and its -timeout value. The step's flags are pinned: one
// -count=1 and one -timeout, and every other word starting with - is refused,
// so a -short, -run or -skip that narrows the required lane's only test pass
// cannot hide behind a package set that still reads as the whole module
// (iss-2610151050411986).
func plainTestStepWords(cmd string) (pkgs []string, timeout string, err error) {
	words := strings.Fields(cmd)[2:]
	counts, timeouts := 0, 0
	for i := 0; i < len(words); i++ {
		switch w := words[i]; {
		case w == "-count=1":
			counts++
		case w == "-timeout":
			if i+1 >= len(words) {
				return nil, "", fmt.Errorf("`%s` ends on -timeout, with no value", cmd)
			}
			i++
			timeout = words[i]
			timeouts++
		case strings.HasPrefix(w, "-timeout="):
			timeout = strings.TrimPrefix(w, "-timeout=")
			timeouts++
		case strings.HasPrefix(w, "-"):
			return nil, "", fmt.Errorf("`%s` carries %s; the plain step's flags are -count=1 and "+
				"-timeout alone, so nothing narrows or reshapes the required lane's only test pass", cmd, w)
		default:
			pkgs = append(pkgs, w)
		}
	}
	if counts > 1 || timeouts > 1 {
		return nil, "", fmt.Errorf("`%s` repeats a flag; the plain step carries -count=1 and -timeout once each", cmd)
	}
	return pkgs, timeout, nil
}

// TestPlainTestStepRefusesAnUnpinnedFlag: the plain step is the required
// lane's only test pass on an inert change, so a flag that narrows it (-short,
// -run, -skip) or reshapes it (-p, -race, another -count) is refused, as the
// exact match was before the step named its slowest packages first
// (iss-2610151050411986). The step's own command is read clean.
func TestPlainTestStepRefusesAnUnpinnedFlag(t *testing.T) {
	const pinned = "go test -count=1 -timeout 70m ./internal/core/implement/loop ./internal/surface/cli ./..."
	pkgs, timeout, err := plainTestStepWords(pinned)
	if err != nil {
		t.Fatalf("`%s` is refused: %v", pinned, err)
	}
	if want := []string{"./internal/core/implement/loop", "./internal/surface/cli", "./..."}; !slices.Equal(pkgs, want) || timeout != "70m" {
		t.Fatalf("`%s` reads as packages %q under -timeout %q; want %q under 70m", pinned, pkgs, timeout, want)
	}
	if _, timeout, err := plainTestStepWords("go test -count=1 -timeout=70m ./..."); err != nil || timeout != "70m" {
		t.Errorf("-timeout=70m reads as %q, %v; want 70m", timeout, err)
	}
	for _, cmd := range []string{
		"go test -short -run=TestA -count=1 -timeout 70m ./...",
		"go test -count=1 -short -timeout 70m ./...",
		"go test -count=1 -timeout 70m -run TestA ./...",
		"go test -count=1 -timeout 70m -run=TestA ./...",
		"go test -count=1 -timeout 70m -skip=TestA ./...",
		"go test -count=1 -timeout 70m ./... -short",
		"go test -count=1 -timeout 70m -p 1 ./...",
		"go test -count=1 -timeout 70m -race ./...",
		"go test -count=2 -timeout 70m ./...",
		"go test -count 1 -timeout 70m ./...",
		"go test --short -count=1 -timeout 70m ./...",
		"go test -count=1 -timeout 70m -timeout 1s ./...",
		"go test -count=1 -count=1 -timeout 70m ./...",
		"go test -count=1 ./... -timeout",
	} {
		if pkgs, _, err := plainTestStepWords(cmd); err == nil {
			t.Errorf("`%s` is read as a run of %q; want it refused for its flags", cmd, pkgs)
		}
	}
}

// TestPreflightUnitStageRunsWhatCIPlainPassRuns: make preflight judges what the
// check job judges where its race lane runs, and no more. Its race stage runs
// every internal test, so its unit stage runs only what that cannot assert: the
// packages outside internal/ and the tests that assert only without the race
// detector, the same two passes as the check job's "Test (outside internal)"
// and "Test (plain-only guards)". A plain rerun of every internal test was a
// third of a preflight's test time for a verdict CI does not hold it to
// (iss-2610171803053186 took the same pass out of CI). The guards' flags are
// read from the check job's step, so a guard added there reaches preflight with
// no second list, and this test expands the recipe to prove it did.
func TestPreflightUnitStageRunsWhatCIPlainPassRuns(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	recipe, ok := makeRecipe(readRepoFile(t, root, "Makefile"), preflightStages)
	if !ok {
		t.Fatalf("Makefile declares no `%s:` recipe", preflightStages)
	}
	cmd := exec.Command("make", "-n", "--no-print-directory", preflightStages)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("make -n %s: %v", preflightStages, err)
	}
	const flags = `go test -p "$p" -timeout "$t" `
	var plain []string
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSuffix(strings.TrimSpace(l), " && \\")
		l = expandedCheckTests.ReplaceAllString(l, "")
		if strings.HasPrefix(l, flags) {
			plain = append(plain, strings.TrimPrefix(l, flags))
		}
	}
	check, ok := workflowJobBlock(readRepoFile(t, root, ".github/workflows/ci.yml"), ubuntuSuiteJob)
	if !ok {
		t.Fatal(".github/workflows/ci.yml: no " + ubuntuSuiteJob + " job; the parser or the workflow changed shape")
	}
	guards, ok := workflowStepBlock(check, "Test (plain-only guards)")
	if !ok {
		t.Fatal(".github/workflows/ci.yml job " + ubuntuSuiteJob + `: no "Test (plain-only guards)" step`)
	}
	want := []string{outsideInternalPattern, strings.TrimPrefix(oneGoTest(t, "the check job's guards", guards), "go test -count=1 ")}
	if !slices.Equal(plain, want) {
		t.Errorf("preflight's unit stage runs %q; want the check job's two plain passes %q, under its derived -p and -timeout:\n%s", plain, want, recipe)
	}
}

// expandedCheckTests is cmd/check-tests before a stage's go test, as make -n
// prints it with its flags filled in.
var expandedCheckTests = regexp.MustCompile(`^go run \./cmd/check-tests .*?(?:unit|race) `)

// unitStageTimeout is the base -timeout make preflight's unit stage scales
// from: the `t=$$(go run ./cmd/test-parallelism -timeout <base>)` line last
// before the recipe's plain `go test` command, the one without -race.
func unitStageTimeout(t *testing.T, where, recipe string) time.Duration {
	t.Helper()
	base := ""
	for _, l := range strings.Split(recipe, "\n") {
		l = strings.TrimSpace(l)
		if m := timeoutCall.FindStringSubmatch(l); m != nil {
			base = m[1]
			continue
		}
		if strings.HasPrefix(l, "go test ") && !strings.Contains(l, "-race") {
			if base == "" {
				t.Fatalf("%s: `%s` takes no base -timeout from cmd/test-parallelism", where, l)
			}
			d, err := time.ParseDuration(base)
			if err != nil {
				t.Fatalf("%s: unit stage -timeout %q: %v", where, base, err)
			}
			return d
		}
	}
	t.Fatalf("%s: no plain `go test` command", where)
	return 0
}
