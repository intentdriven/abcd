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

// A release cut needs a macOS suite that passed on exactly the commit it releases
// before anything is tagged or published (iss-2611042224527148,
// iss-2612170911516772). With macOS out of the merge queue, a macOS-only regression
// merged after a nightly run would otherwise be tagged on Linux checks alone.
//
// release.yml runs the suite as one job per shard, each calling the same reusable
// workflow ci.yml's matrix calls, so a shard's steps are one definition. Its
// macos-gate job reads every shard's result by name and passes when each
// succeeded, or could not run while a passed ci.yml run of the same commit stands
// in (cmd/ci-macos-standin, which release.yml builds from the released commit and
// whose own tests hold the decision). Every job that holds a write scope needs
// that job.

const (
	macOSSuiteWorkflow  = ".github/workflows/macos-suite.yml"
	macOSShardJob       = "shard"
	releaseWorkflowFile = ".github/workflows/release.yml"
	releaseMacOSGateJob = "macos-gate"
	releaseStandInJob   = "macos-stand-in"
	standInCommand      = "ci-macos-standin"
)

// releaseMacOSShardJob is the id of release.yml's job for one shard.
func releaseMacOSShardJob(shard int) string { return "macos-suite-" + strconv.Itoa(shard) }

// nonSuccessResults is every result a shard or the gate can be read as that must
// stop a release, a result that reads as nothing and one nobody has met among them.
// abandoned is what a shard that never got a runner reads as (run 41901793293).
var nonSuccessResults = []string{"failure", "cancelled", "skipped", "abandoned", "", "neutral"}

// workflowJobIDs lists a workflow's job ids in the order written.
func workflowJobIDs(workflow string) []string {
	_, jobs, ok := strings.Cut(workflow, "\njobs:\n")
	if !ok {
		return nil
	}
	var out []string
	for _, m := range regexp.MustCompile(`(?m)^  ([A-Za-z][A-Za-z0-9_-]*):\s*$`).FindAllStringSubmatch(jobs, -1) {
		out = append(out, m[1])
	}
	return out
}

// jobNeeds reads a job's needs, in either the bare or the list form.
func jobNeeds(job string) []string {
	raw, ok := jobKey(job, "needs")
	if !ok {
		return nil
	}
	raw = strings.TrimSuffix(strings.TrimPrefix(raw, "["), "]")
	var out []string
	for _, f := range strings.Split(raw, ",") {
		out = append(out, strings.TrimSpace(f))
	}
	return out
}

// jobGrantsWrite reports whether a job's own permissions hold a write scope. Every
// tag, Release and asset in this chain is made with the built-in token, so a job
// with no write scope can make none of them.
func jobGrantsWrite(job string) bool {
	return regexp.MustCompile(`(?m)^      [a-z-]+: write\b`).MatchString(job)
}

// jobPublishes reports whether a job can tag or publish: it holds a write scope, or
// it hands a called workflow anything beyond the macOS suite.
func jobPublishes(job string) bool {
	if jobGrantsWrite(job) {
		return true
	}
	uses, ok := jobKey(job, "uses")
	return ok && uses != "./"+macOSSuiteWorkflow
}

// releaseRun is one way release.yml starts, stated as the contexts its jobs read.
type releaseRun struct {
	name      string
	event     string
	refType   string
	createTag bool
	ref       string
	// publishes reports whether a green run of this kind reaches the publish jobs.
	publishes []string
	// stoodDown are the shards the asking job stood down.
	stoodDown []int
}

var releaseRuns = []releaseRun{
	{name: "auto-release, fresh tag", event: "push", refType: "branch", createTag: true, publishes: []string{"tag", "release", "site"}},
	{name: "auto-release, heal", event: "push", refType: "branch", ref: strings.Repeat("a", 40), publishes: []string{"release", "site"}},
	{name: "rehearsal", event: "workflow_dispatch", refType: "branch"},
	{name: "pushed tag", event: "push", refType: "tag"},
	// A stood-down shard is a skipped ancestor of every job after the gate.
	{name: "auto-release, one shard stood down", event: "push", refType: "branch", createTag: true, publishes: []string{"tag", "release", "site"}, stoodDown: []int{3}},
	{name: "auto-release, every shard stood down", event: "push", refType: "branch", createTag: true, publishes: []string{"tag", "release", "site"}, stoodDown: []int{1, 2, 3, 4, 5}},
	{name: "auto-release heal, every shard stood down", event: "push", refType: "branch", ref: strings.Repeat("a", 40), publishes: []string{"release", "site"}, stoodDown: []int{1, 2, 3, 4, 5}},
}

// standInOutputs is what the asking job answers for a run, as the jobs that need
// it read it.
func standInOutputs(ctx map[string]any, stoodDown []int) {
	for n := 1; n <= macOSShardCount; n++ {
		say := "run"
		if slices.Contains(stoodDown, n) {
			say = "stand-down"
		}
		ctx["needs."+releaseStandInJob+".outputs.shard_"+strconv.Itoa(n)] = say
	}
}

// simulateRelease evaluates every job's if: in the order written, the way GitHub
// does: a job that names no status function runs only when every job it depends on,
// directly or not, succeeded. verify and the gate conclude as stated, and any other
// job that runs concludes success. Only a job's direct needs are in its context, so
// a condition reading any other job's result fails closed. It reports each job's
// result, or an error when a condition cannot be evaluated.
func simulateRelease(workflow string, run releaseRun, gateResult string) (map[string]string, error) {
	results := map[string]string{}
	ancestors := map[string][]string{}
	ids := workflowJobIDs(workflow)
	// Written order is not dependency order, so go round until every job is placed.
	for pass := 0; pass <= len(ids) && len(results) < len(ids); pass++ {
	nextJob:
		for _, id := range ids {
			if _, done := results[id]; done {
				continue
			}
			block, _ := workflowJobBlock(workflow, id)
			needs := jobNeeds(block)
			var all []string
			for _, need := range needs {
				if !slices.Contains(ids, need) {
					return nil, fmt.Errorf("job %s needs %s, which the workflow does not define", id, need)
				}
				if _, placed := results[need]; !placed {
					continue nextJob
				}
				all = append(append(all, need), ancestors[need]...)
			}
			ancestors[id] = all
			failed, skippedOrWorse := false, false
			for _, a := range all {
				if results[a] != "success" {
					skippedOrWorse = true
				}
				if results[a] == "failure" {
					failed = true
				}
			}
			ctx := map[string]any{
				"github.event_name": run.event,
				"github.ref_type":   run.refType,
				"github.ref_name":   "v1.2.3",
				"inputs.tag":        "v1.2.3",
				"inputs.create_tag": run.createTag,
				"inputs.ref":        run.ref,
				"success()":         !skippedOrWorse,
				"failure()":         failed,
				"cancelled()":       false,
			}
			for _, need := range needs {
				ctx["needs."+need+".result"] = results[need]
				if need == releaseStandInJob {
					standInOutputs(ctx, run.stoodDown)
				}
			}
			cond, ok := jobKey(block, "if")
			if !ok {
				cond = "success()"
			}
			will, err := actionsexpr.EvalIf(cond, ctx)
			if err != nil {
				return nil, fmt.Errorf("job %s: if %q: %w", id, cond, err)
			}
			switch {
			case !will:
				results[id] = "skipped"
			case id == releaseMacOSGateJob:
				results[id] = gateResult
			default:
				results[id] = "success"
			}
		}
	}
	if len(results) < len(ids) {
		return nil, fmt.Errorf("the jobs' needs form a cycle: placed %d of %d", len(results), len(ids))
	}
	return results, nil
}

// publishBypasses returns every way a tag, a Release or an asset could be made in
// release.yml without the macOS suite having passed on the released commit.
func publishBypasses(workflow string) []string {
	var found []string
	bad := func(format string, args ...any) { found = append(found, fmt.Sprintf(format, args...)) }

	head, _, ok := strings.Cut(workflow, "\njobs:\n")
	if !ok {
		return []string{"no jobs: key; the parser or the workflow changed shape"}
	}
	if regexp.MustCompile(`(?m)^  [a-z-]+: write\b`).MatchString(head) {
		bad("the workflow's own permissions hold a write scope, so a job declaring none could publish")
	}
	gate, ok := workflowJobBlock(workflow, releaseMacOSGateJob)
	if !ok {
		return []string{"release.yml has no " + releaseMacOSGateJob + " job"}
	}
	if _, ok := jobKey(gate, "continue-on-error"); ok {
		bad("the gate carries continue-on-error, so a failure reads as success to the jobs that need it")
	}
	if needs := jobNeeds(gate); len(needs) != macOSShardCount {
		bad("the gate needs %q; want all %d shards", needs, macOSShardCount)
	} else {
		for n := 1; n <= macOSShardCount; n++ {
			if !slices.Contains(needs, releaseMacOSShardJob(n)) {
				bad("the gate does not need shard job %s", releaseMacOSShardJob(n))
			}
		}
	}
	// The gate must run when a shard did not succeed, or it says nothing.
	if cond, ok := jobKey(gate, "if"); !ok {
		bad("the gate carries no if; with the implicit success() it is skipped when a shard fails, and says nothing")
	} else if run, err := actionsexpr.EvalIf(cond, map[string]any{
		"github.event_name": "push", "github.ref_type": "branch",
		"success()": false, "failure()": true, "cancelled()": false,
	}); err != nil {
		bad("the gate's if %q cannot be evaluated: %v", cond, err)
	} else if !run {
		bad("the gate's if %q skips it when a shard failed, so no message names the shard", cond)
	}

	var publishers []string
	for _, id := range workflowJobIDs(workflow) {
		block, _ := workflowJobBlock(workflow, id)
		if !jobPublishes(block) {
			continue
		}
		publishers = append(publishers, id)
		if !slices.Contains(jobNeeds(block), releaseMacOSGateJob) {
			bad("job %s can publish and does not need %s", id, releaseMacOSGateJob)
		}
		if _, ok := jobKey(block, "continue-on-error"); ok {
			bad("job %s can publish and carries continue-on-error", id)
		}
		// Its own condition stops it, with every other need green: a job must not
		// lean on another publishing job to stop it, since that job can move.
		cond, ok := jobKey(block, "if")
		if !ok {
			cond = "success()"
		}
		for _, result := range nonSuccessResults {
			ctx := map[string]any{
				"github.event_name": "push",
				"github.ref_type":   "branch",
				"inputs.create_tag": true,
				"success()":         false,
				"failure()":         result == "failure",
				"cancelled()":       false,
			}
			for _, need := range jobNeeds(block) {
				ctx["needs."+need+".result"] = "success"
			}
			ctx["needs."+releaseMacOSGateJob+".result"] = result
			run, err := actionsexpr.EvalIf(cond, ctx)
			if err != nil {
				bad("job %s: if %q: %v", id, cond, err)
			} else if run {
				bad("job %s's if %q runs it with the gate reading %q and every other need green", id, cond, result)
			}
		}
	}
	for _, want := range []string{"tag", "release", "site"} {
		if !slices.Contains(publishers, want) {
			bad("job %s is no longer read as publishing; the parser or the workflow changed shape", want)
		}
	}

	for _, run := range releaseRuns {
		for _, result := range append([]string{"success"}, nonSuccessResults...) {
			got, err := simulateRelease(workflow, run, result)
			if err != nil {
				bad("%s, gate %q: %v", run.name, result, err)
				continue
			}
			for _, id := range publishers {
				ran := got[id] == "success"
				want := result == "success" && slices.Contains(run.publishes, id)
				if ran != want {
					bad("%s: job %s runs=%v with the gate reading %q; want %v", run.name, id, ran, result, want)
				}
			}
		}
	}
	return found
}

// TestEveryPublishingJobNeedsTheMacOSGate holds release.yml's publishing jobs to
// the gate twice over: each names it in its needs, and each condition is evaluated
// with the gate reading every result, on every way the workflow starts. Evaluated
// rather than matched, since a clause can be present and mean something else, and a
// job whose if: names a status function runs past a need that failed.
//
// A job counts as publishing by what it can do, not by name, so a job added later
// that holds a write scope is held to the same rule.
func TestEveryPublishingJobNeedsTheMacOSGate(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, releaseWorkflowFile)
	for _, finding := range publishBypasses(workflow) {
		t.Error(finding)
	}

	// Each way of bypassing it, applied to the real file, must be caught: a check
	// that passes on the tree says nothing until it has been seen to refuse.
	replaceInJob := func(job, from, to string) func(string) string {
		return func(wf string) string {
			block, ok := workflowJobBlock(wf, job)
			if !ok {
				t.Fatalf("no %s job", job)
			}
			if !strings.Contains(block, from) {
				t.Fatalf("job %s does not read %q", job, from)
			}
			return strings.Replace(wf, block, strings.Replace(block, from, to, 1), 1)
		}
	}
	const extraJob = "  extra-publish:\n    needs: verify\n    runs-on: ubuntu-latest\n" +
		"    permissions:\n      contents: write\n    steps:\n      - run: gh release upload\n\n"
	for name, mutate := range map[string]func(string) string{
		"the tag job does not need the gate":          replaceInJob("tag", "needs: [verify, "+releaseMacOSGateJob+"]", "needs: verify"),
		"the release job does not need the gate":      replaceInJob("release", "needs: [verify, "+releaseMacOSGateJob+", tag]", "needs: [verify, tag]"),
		"the release job's if ignores the gate":       replaceInJob("release", " && needs."+releaseMacOSGateJob+".result == 'success'", ""),
		"the site job does not need the gate":         replaceInJob("site", "needs: [release, "+releaseMacOSGateJob+"]", "needs: release"),
		"the site job's if ignores the gate":          replaceInJob("site", " && needs."+releaseMacOSGateJob+".result == 'success'", ""),
		"the gate leaves a shard out":                 replaceInJob(releaseMacOSGateJob, ", "+releaseMacOSShardJob(macOSShardCount)+"]", "]"),
		"the tag job leans on the implicit success()": replaceInJob("tag", "!cancelled() && needs.verify.result == 'success' && needs."+releaseMacOSGateJob+".result == 'success' && ", ""),
		"the gate is skipped when a shard fails":      replaceInJob(releaseMacOSGateJob, "always() && ", ""),
		"the gate's failure reads as success":         replaceInJob(releaseMacOSGateJob, "    timeout-minutes:", "    continue-on-error: true\n    timeout-minutes:"),
		"a new job publishes round the gate": func(wf string) string {
			return strings.Replace(wf, "  # The manual rehearsal (workflow_dispatch).", extraJob+"  # The manual rehearsal (workflow_dispatch).", 1)
		},
		"the workflow's floor can write": func(wf string) string {
			return strings.Replace(wf, "permissions:\n  contents: read\n\njobs:", "permissions:\n  contents: write\n\njobs:", 1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			if len(publishBypasses(mutate(workflow))) == 0 {
				t.Errorf("publishBypasses found nothing wrong once %s", name)
			}
		})
	}
}

// TestNothingOutsideReleaseYMLTagsOrPublishes closes the other way round the gate:
// another workflow that tags, creates a Release or starts the production site path
// would never meet release.yml's needs. Only auto-release calls release.yml, on its
// one job with a write scope, and only release.yml asks site.yml for production.
func TestNothingOutsideReleaseYMLTagsOrPublishes(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	paths, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	for _, p := range paths {
		name := filepath.Base(p)
		wf := readRepoFile(t, root, ".github/workflows/"+name)
		steps, err := workflowSteps(wf)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, s := range steps {
			// A comment may name a verb: site.yml's say what made the Release it reads.
			for _, line := range strings.Split(s.body, "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "#") {
					continue
				}
				for _, verb := range []string{"git tag -a", `git push origin "refs/tags/`, "gh release create"} {
					if strings.Contains(line, verb) && name != "release.yml" {
						t.Errorf("%s step %q runs %q; a tag or a Release is made in release.yml alone, behind its macOS gate", name, s.name, verb)
					}
				}
			}
		}
		if strings.Contains(wf, "uses: ./.github/workflows/release.yml") && name != "auto-release.yml" {
			t.Errorf("%s calls release.yml; only auto-release does", name)
		}
		if regexp.MustCompile(`(?m)^\s+mode: production\s*$`).MatchString(wf) && name != "release.yml" {
			t.Errorf("%s asks site.yml for production; only release.yml does, behind its macOS gate", name)
		}
	}
}

// TestReleaseMacOSShardsRunTheReleasedCommit holds the shard jobs to the commit the
// tag job tags, to the suite's one shard count, and to no more than they need: read
// access to the code, no secrets, no cache (this path publishes, and a cache a
// branch could have written has no business in it). Each is its own job with no
// fail-fast, so a shard that fails leaves the others running to a verdict and a
// re-run repeats only what failed. A shard stands down only on the asking job's
// word: a failed or silent asking job leaves it running.
func TestReleaseMacOSShardsRunTheReleasedCommit(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, releaseWorkflowFile)

	tag, ok := workflowJobBlock(workflow, "tag")
	if !ok {
		t.Fatal("release.yml has no tag job")
	}
	commit, ok := regexpFirst(tag, `(?m)^\s+COMMIT: (.+?)\s*$`)
	if !ok {
		t.Fatal("the tag job's step no longer reads COMMIT; the test or the workflow changed shape")
	}
	verify, ok := workflowJobBlock(workflow, "verify")
	if !ok {
		t.Fatal("release.yml has no verify job")
	}
	verifyIf, _ := jobKey(verify, "if")

	for n := 1; n <= macOSShardCount; n++ {
		id := releaseMacOSShardJob(n)
		job, ok := workflowJobBlock(workflow, id)
		if !ok {
			t.Errorf("release.yml has no %s job", id)
			continue
		}
		if got, _ := jobKey(job, "uses"); got != "./"+macOSSuiteWorkflow {
			t.Errorf("%s uses %q; want ./%s, the steps ci.yml's suite runs", id, got, macOSSuiteWorkflow)
		}
		for key, want := range map[string]string{
			"shard":  strconv.Itoa(n),
			"shards": strconv.Itoa(macOSShardCount),
			"ref":    commit,
			"cache":  "false",
		} {
			if got, _ := regexpFirst(job, `(?m)^      `+key+`: (.+?)\s*$`); got != want {
				t.Errorf("%s passes %s: %q; want %q", id, key, got, want)
			}
		}
		checkShardCondition(t, id, job, n, verifyIf)
		if jobGrantsWrite(job) {
			t.Errorf("%s holds a write scope; it reads the code and publishes nothing", id)
		}
		if !strings.Contains(job, "\n    permissions:\n      contents: read\n") {
			t.Errorf("%s does not state `contents: read`, the one scope it needs", id)
		}
		if _, ok := jobKey(job, "secrets"); ok {
			t.Errorf("%s passes secrets; the suite reads none", id)
		}
		if needs := jobNeeds(job); !slices.Equal(needs, []string{releaseStandInJob}) {
			t.Errorf("%s needs %q; want %s alone", id, needs, releaseStandInJob)
		}
		if strings.Contains(job, "strategy:") {
			t.Errorf("%s carries a strategy; each shard is one job, so the gate can read it by name", id)
		}
	}
	if extra := fmt.Sprintf("  %s:", releaseMacOSShardJob(macOSShardCount+1)); strings.Contains(workflow, "\n"+extra+"\n") {
		t.Errorf("release.yml defines %s, past the %d shards the suite runs", extra, macOSShardCount)
	}

	suite := readRepoFile(t, root, macOSSuiteWorkflow)
	head, _, _ := strings.Cut(suite, "\njobs:\n")
	if regexp.MustCompile(`(?m)^  [a-z-]+: write\b`).MatchString(head) {
		t.Errorf("%s's own permissions hold a write scope", macOSSuiteWorkflow)
	}
	shard, ok := workflowJobBlock(suite, macOSShardJob)
	if !ok {
		t.Fatalf("%s has no %s job", macOSSuiteWorkflow, macOSShardJob)
	}
	if jobGrantsWrite(shard) {
		t.Errorf("%s job %s holds a write scope", macOSSuiteWorkflow, macOSShardJob)
	}
	if !strings.Contains(shard, "\n    permissions:\n      contents: read\n") {
		t.Errorf("%s job %s does not state `contents: read`", macOSSuiteWorkflow, macOSShardJob)
	}
	if _, ok := jobKey(shard, "continue-on-error"); ok {
		t.Errorf("%s job %s carries continue-on-error, so a failed shard reads as success", macOSSuiteWorkflow, macOSShardJob)
	}
	if strings.Contains(shard, "secrets.") {
		t.Errorf("%s job %s reads a secret", macOSSuiteWorkflow, macOSShardJob)
	}
	checkout := ""
	for _, s := range jobSteps(shard) {
		if strings.HasPrefix(s.uses, "actions/checkout@") {
			checkout = s.body
		}
		if strings.HasPrefix(s.uses, "actions/setup-go@") && !strings.Contains(s.body, "cache: ${{ inputs.cache }}") {
			t.Errorf("%s: setup-go does not take its cache setting from inputs.cache, so the release path would "+
				"read a cache:\n%s", macOSSuiteWorkflow, s.body)
		}
	}
	if !strings.Contains(checkout, "ref: ${{ inputs.ref }}") {
		t.Errorf("%s: the checkout does not read inputs.ref, so a shard could test another commit than the one tagged:\n%s",
			macOSSuiteWorkflow, checkout)
	}
	if !strings.Contains(checkout, "persist-credentials: false") {
		t.Errorf("%s: the checkout persists its credentials:\n%s", macOSSuiteWorkflow, checkout)
	}
}

// TestMacOSSuiteCallersPassItsDeclaredInputs pins the reusable workflow's inputs to
// both callers' with: blocks. A mismatch is a parse-time failure that fails the
// whole calling run before any job starts, so it would stop ci.yml on every event,
// the merge queue's included, and no needs: can contain it. A job that calls a
// reusable workflow may not carry steps, runs-on or timeout-minutes either.
func TestMacOSSuiteCallersPassItsDeclaredInputs(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	suite := readRepoFile(t, root, macOSSuiteWorkflow)
	head, _, ok := strings.Cut(suite, "\njobs:\n")
	if !ok {
		t.Fatalf("%s: no jobs: key", macOSSuiteWorkflow)
	}
	if got := workflowTriggers(suite); !slices.Equal(got, []string{"workflow_call"}) {
		t.Errorf("%s triggers on %q; it runs only when called, on what the caller names", macOSSuiteWorkflow, got)
	}
	_, inputsPart, ok := strings.Cut(head, "\n    inputs:\n")
	if !ok {
		t.Fatalf("%s declares no workflow_call inputs", macOSSuiteWorkflow)
	}
	var declared []string
	for _, l := range strings.Split(inputsPart, "\n") {
		if m := regexp.MustCompile(`^      ([a-z_]+):\s*$`).FindStringSubmatch(l); m != nil {
			declared = append(declared, m[1])
		}
		if topLevelKeyRe.MatchString(l) {
			break
		}
	}
	slices.Sort(declared)
	if !slices.Equal(declared, []string{"cache", "ref", "shard", "shards"}) {
		t.Fatalf("%s declares inputs %q", macOSSuiteWorkflow, declared)
	}
	if n := strings.Count(inputsPart, "        required: true\n"); n != len(declared) {
		t.Errorf("%s: %d of its %d inputs are required; a caller states each, so none is had by omission",
			macOSSuiteWorkflow, n, len(declared))
	}

	withKeys := func(job string) []string {
		_, rest, ok := strings.Cut(job, "\n    with:\n")
		if !ok {
			return nil
		}
		var keys []string
		for _, l := range strings.Split(rest, "\n") {
			if m := regexp.MustCompile(`^      ([a-z_]+):`).FindStringSubmatch(l); m != nil {
				keys = append(keys, m[1])
			} else if l != "" && !strings.HasPrefix(l, "      ") && !strings.HasPrefix(strings.TrimSpace(l), "#") {
				break
			}
		}
		slices.Sort(keys)
		return keys
	}
	callers := map[string][]string{".github/workflows/ci.yml": {macOSSuiteJob}}
	for n := 1; n <= macOSShardCount; n++ {
		callers[releaseWorkflowFile] = append(callers[releaseWorkflowFile], releaseMacOSShardJob(n))
	}
	for file, jobs := range callers {
		wf := readRepoFile(t, root, file)
		for _, id := range jobs {
			job, ok := workflowJobBlock(wf, id)
			if !ok {
				t.Errorf("%s has no %s job", file, id)
				continue
			}
			if got, _ := jobKey(job, "uses"); got != "./"+macOSSuiteWorkflow {
				t.Errorf("%s job %s uses %q; want ./%s", file, id, got, macOSSuiteWorkflow)
			}
			if got := withKeys(job); !slices.Equal(got, declared) {
				t.Errorf("%s job %s passes %q; %s declares %q", file, id, got, macOSSuiteWorkflow, declared)
			}
			for _, key := range []string{"runs-on", "steps", "timeout-minutes", "env"} {
				if regexp.MustCompile(`(?m)^    ` + key + `:`).MatchString(job) {
					t.Errorf("%s job %s carries %s:, which GitHub refuses on a job that calls a workflow, "+
						"failing the whole run before any job starts", file, id, key)
				}
			}
		}
	}

	// Every other workflow leaves it alone: a caller this test does not read would
	// hold none of the above.
	paths, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		rel := ".github/workflows/" + filepath.Base(p)
		if _, known := callers[rel]; known {
			continue
		}
		if strings.Contains(readRepoFile(t, root, rel), "./"+macOSSuiteWorkflow) {
			t.Errorf("%s calls %s; add it to this test's callers", rel, macOSSuiteWorkflow)
		}
	}

	ci, ok := workflowJobBlock(readRepoFile(t, root, ".github/workflows/ci.yml"), macOSSuiteJob)
	if !ok {
		t.Fatal("ci.yml has no macOS suite job")
	}
	for key, want := range map[string]string{
		"shard":  "${{ matrix.shard }}",
		"shards": "${{ strategy.job-total }}",
		"ref":    "${{ github.sha }}",
		"cache":  "true",
	} {
		if got, _ := regexpFirst(ci, `(?m)^      `+key+`: (.+?)\s*$`); got != want {
			t.Errorf("ci.yml job %s passes %s: %q; want %q", macOSSuiteJob, key, got, want)
		}
	}
}

// checkShardCondition evaluates one shard job's if: a shard runs wherever verify
// does unless the asking job stood it down, however that job ended, and never on a
// cancelled run.
func checkShardCondition(t *testing.T, id, job string, shard int, verifyIf string) {
	t.Helper()
	cond, _ := jobKey(job, "if")
	output := "needs." + releaseStandInJob + ".outputs.shard_" + strconv.Itoa(shard)
	for _, run := range releaseRuns {
		for _, say := range []string{"run", "", "stand-down", "anything else"} {
			for _, askFailed := range []bool{false, true} {
				for _, cancelled := range []bool{false, true} {
					// verify has no need, so a failed asking job is no ancestor of it.
					ctx := map[string]any{
						"github.event_name": run.event, "github.ref_type": run.refType,
						"success()": !cancelled, "failure()": false, "cancelled()": cancelled,
					}
					verifyRuns, err := actionsexpr.EvalIf(verifyIf, ctx)
					if err != nil {
						t.Fatalf("verify's if %q: %v", verifyIf, err)
					}
					ctx["success()"], ctx["failure()"], ctx[output] = !askFailed && !cancelled, askFailed, say
					got, err := actionsexpr.EvalIf(cond, ctx)
					if err != nil {
						t.Fatalf("%s: if %q: %v", id, cond, err)
					}
					// verify has no status function, so on these contexts its if
					// says only which starts it runs on.
					if want := verifyRuns && say != "stand-down" && !cancelled; got != want {
						t.Errorf("%s: %s, asked %q, asking job failed=%v, cancelled=%v: runs=%v; want %v",
							id, run.name, say, askFailed, cancelled, got, want)
					}
				}
			}
		}
	}
}

// standInJobProblems holds the two jobs that read the forge and run the
// command to actions: read and contents: read and nothing else, no secret, no
// cache, the released commit and no action but the two the workflow already uses.
func standInJobProblems(job, commit string) []string {
	var found []string
	bad := func(format string, args ...any) { found = append(found, fmt.Sprintf(format, args...)) }
	perms := regexp.MustCompile(`(?m)^    permissions:\n((?:      .*\n)+)`).FindStringSubmatch(job)
	var scopes []string
	if perms != nil {
		for _, l := range strings.Split(strings.TrimSpace(perms[1]), "\n") {
			scope, _, _ := strings.Cut(strings.TrimSpace(l), "#")
			scopes = append(scopes, strings.TrimSpace(scope))
		}
	}
	slices.Sort(scopes)
	if !slices.Equal(scopes, []string{"actions: read", "contents: read"}) {
		bad("its permissions are %q; want actions: read and contents: read alone", scopes)
	}
	if strings.Contains(job, "secrets") {
		bad("it reads a secret")
	}
	var uses []string
	for _, s := range jobSteps(job) {
		if s.uses != "" {
			uses = append(uses, strings.SplitN(s.uses, "@", 2)[0])
		}
		switch {
		case strings.HasPrefix(s.uses, "actions/checkout@"):
			if !strings.Contains(s.body, "ref: "+commit) || !strings.Contains(s.body, "persist-credentials: false") {
				bad("its checkout is not of the released commit %s without credentials", commit)
			}
		case strings.HasPrefix(s.uses, "actions/setup-go@"):
			if !strings.Contains(s.body, "cache: false") {
				bad("its setup-go may restore a cache")
			}
		}
		if strings.Contains(s.script(), "${{") {
			bad("step %q interpolates an expression inside run:", s.label)
		}
	}
	if !slices.Equal(uses, []string{"actions/checkout", "actions/setup-go"}) {
		bad("it uses %q; want checkout and setup-go alone", uses)
	}
	if !strings.Contains(job, `go build -trimpath -o "$RUNNER_TEMP/`+standInCommand+`" ./cmd/`+standInCommand) {
		bad("it does not build %s from its checkout", standInCommand)
	}
	return found
}

// fakeForge is a gh that answers the two lists the command asks for from files.
const fakeForge = `#!/bin/bash
echo "$*" >>"$FAKE/asked"
[ "$1 $2 $3" = "api --method GET" ] || { echo "not a GET: $*" >&2; exit 1; }
case "$4" in
  *'/actions/runs?head_sha='*) cat "$FAKE/runs.json" ;;
  */actions/runs/*/jobs*) id="${4%/jobs*}"; cat "$FAKE/${id##*/}.json" ;;
  *) echo "unexpected: $4" >&2; exit 1 ;;
esac
`

// TestMacOSGateStopsTheReleaseAndSaysWhich runs the two jobs' own scripts, read
// from the committed workflow, with the command built from this tree and a fake
// gh: the gate passes on five successes without asking anything, passes when a
// passed nightly run of the commit stands in, and otherwise names the shard, in
// the log and the step summary, with the command to run next. A gate whose
// command was not built refuses.
func TestMacOSGateStopsTheReleaseAndSaysWhich(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	workflow := readRepoFile(t, root, releaseWorkflowFile)
	tag, ok := workflowJobBlock(workflow, "tag")
	if !ok {
		t.Fatal("release.yml has no tag job")
	}
	commitExpr, ok := regexpFirst(tag, `(?m)^\s+COMMIT: (.+?)\s*$`)
	if !ok {
		t.Fatal("the tag job's step no longer reads COMMIT")
	}

	scripts := map[string]jobStep{}
	for _, id := range []string{releaseStandInJob, releaseMacOSGateJob} {
		job, ok := workflowJobBlock(workflow, id)
		if !ok {
			t.Fatalf("release.yml has no %s job", id)
		}
		if got, _ := jobKey(job, "runs-on"); got != "ubuntu-latest" {
			t.Errorf("%s runs on %q", id, got)
		}
		for _, p := range standInJobProblems(job, commitExpr) {
			t.Errorf("%s: %s", id, p)
		}
		steps := jobSteps(job)
		if len(steps) != 4 {
			t.Fatalf("%s has %d steps; want checkout, setup-go, build and the command", id, len(steps))
		}
		// A heal of a tag older than the command has no source for it: the build
		// step builds nothing and passes, and the last step needs all five.
		bare := t.TempDir()
		build := exec.Command("bash", "-e", "-c", steps[2].script())
		build.Dir = bare
		build.Env = append(os.Environ(), "RUNNER_TEMP="+bare)
		if out, err := build.CombinedOutput(); err != nil {
			t.Errorf("%s: the build step fails on a commit without the command: %v\n%s", id, err, out)
		}
		last := steps[len(steps)-1]
		for key, want := range map[string]string{
			"GH_TOKEN": "${{ github.token }}", "COMMIT": commitExpr,
			"DEFAULT_BRANCH": "${{ github.event.repository.default_branch }}",
		} {
			if got, _ := regexpFirst(last.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
				t.Errorf("%s: %s is %q; want %q", id, key, got, want)
			}
		}
		if id == releaseMacOSGateJob {
			// A job whose steps are all skipped concludes success.
			for _, s := range steps {
				if s.cond != "always()" {
					t.Errorf("the gate's step %q reads `if: %s`; want always()", s.label, s.cond)
				}
			}
			for n := 1; n <= macOSShardCount; n++ {
				key, want := fmt.Sprintf("SHARD_%d_RESULT", n), "${{ needs."+releaseMacOSShardJob(n)+".result }}"
				if got, _ := regexpFirst(last.body, `(?m)^\s+`+key+`: (.+?)\s*$`); got != want {
					t.Errorf("the gate's step: %s is %q; want %q", key, got, want)
				}
			}
		}
		scripts[id] = last
	}
	outputs, ok := workflowJobBlock(workflow, releaseStandInJob)
	for n := 1; ok && n <= macOSShardCount; n++ {
		want := fmt.Sprintf("shard_%d: ${{ steps.ask.outputs.shard_%d }}", n, n)
		if !strings.Contains(outputs, want) {
			t.Errorf("%s does not hand on %q", releaseStandInJob, want)
		}
	}

	built := t.TempDir()
	build := exec.Command("go", "build", "-o", filepath.Join(built, standInCommand), "./cmd/"+standInCommand)
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building %s: %v\n%s", standInCommand, err, out)
	}

	const commit = "0bc12bb83981d0616c5ce25d5b1737097d485239"
	const repo = "intentdriven/abcd"
	shardJobs := func(name func(int) string, ids int) string {
		var jobs []string
		for n := 1; n <= macOSShardCount; n++ {
			jobs = append(jobs, fmt.Sprintf(`{"id":%d,"name":%q,"run_attempt":1,"status":"completed","conclusion":"success","head_sha":%q,"runner_id":7,"labels":["macos-latest"]}`,
				ids+n, name(n), commit))
		}
		return strings.Join(jobs, ",")
	}
	ciShard := func(n int) string { return fmt.Sprintf("%s (%d) / %s", macOSSuiteJob, n, macOSShardJob) }
	nightly := fmt.Sprintf(`{"total_count":1,"workflow_runs":[{"id":52274261206,"path":".github/workflows/ci.yml","event":"schedule","head_branch":"main","head_sha":%q,"status":"completed",
		"repository":{"full_name":%q},"head_repository":{"full_name":%q},
		"referenced_workflows":[{"path":"%s/%s@%s","sha":%q,"ref":"refs/heads/main"}]}]}`,
		commit, repo, repo, repo, macOSSuiteWorkflow, commit, commit)
	nightlyJobs := fmt.Sprintf(`{"total_count":6,"jobs":[%s,{"id":99,"name":%q,"run_attempt":1,"status":"completed","conclusion":"success","head_sha":%q,"labels":["ubuntu-latest"]}]}`,
		shardJobs(ciShard, 100), macOSContext, commit)

	type result struct {
		out, summary, outputs, asked string
		err                          error
	}
	// runSHA is the run's own commit: the released one, but where a case says.
	runSHA := commit
	// ownJobs is the release's run at its first attempt: shard stoodDown, if any,
	// is its caller job alone, skipped, and the rest ran.
	run := func(t *testing.T, script jobStep, results [macOSShardCount]string, withNightly bool, stoodDown int, noCommand bool) result {
		t.Helper()
		dir := t.TempDir()
		temp, fake := filepath.Join(dir, "temp"), filepath.Join(dir, "fake")
		for _, d := range []string{temp, fake, filepath.Join(dir, "bin")} {
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if !noCommand {
			if err := os.Symlink(filepath.Join(built, standInCommand), filepath.Join(temp, standInCommand)); err != nil {
				t.Fatal(err)
			}
		}
		own := shardJobs(releaseShardName, 200)
		if stoodDown > 0 {
			own = strings.Replace(own, fmt.Sprintf(`%q,"run_attempt":1,"status":"completed","conclusion":"success"`, releaseShardName(stoodDown)),
				fmt.Sprintf(`%q,"run_attempt":1,"status":"completed","conclusion":"skipped"`, autoReleaseCallerJob+" / "+releaseMacOSShardJob(stoodDown)), 1)
		}
		files := map[string]string{
			"runs.json":        `{"total_count":0,"workflow_runs":[]}`,
			"4242.json":        fmt.Sprintf(`{"total_count":5,"jobs":[%s]}`, own),
			"52274261206.json": nightlyJobs,
		}
		if withNightly {
			files["runs.json"] = nightly
		}
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(fake, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "bin", "gh"), []byte(fakeForge), 0o755); err != nil {
			t.Fatal(err)
		}
		summary, out := filepath.Join(dir, "summary"), filepath.Join(dir, "output")
		// The flags the runner gives bash for a step that names no shell.
		cmd := exec.Command("bash", "-e", "-c", script.script())
		cmd.Env = append(os.Environ(),
			"PATH="+filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
			"FAKE="+fake, "RUNNER_TEMP="+temp, "GITHUB_STEP_SUMMARY="+summary, "GITHUB_OUTPUT="+out,
			"GITHUB_REPOSITORY="+repo, "GITHUB_RUN_ID=4242", "GITHUB_RUN_ATTEMPT=1", "GITHUB_SHA="+runSHA,
			"COMMIT="+commit, "DEFAULT_BRANCH=main", "GH_TOKEN=x")
		for i, r := range results {
			cmd.Env = append(cmd.Env, fmt.Sprintf("SHARD_%d_RESULT=%s", i+1, r))
		}
		b, err := cmd.CombinedOutput()
		read := func(p string) string { got, _ := os.ReadFile(p); return string(got) }
		return result{out: string(b), summary: read(summary), outputs: read(out), asked: read(filepath.Join(fake, "asked")), err: err}
	}

	allGreen := func() [macOSShardCount]string {
		var results [macOSShardCount]string
		for i := range results {
			results[i] = "success"
		}
		return results
	}
	gate, ask := scripts[releaseMacOSGateJob], scripts[releaseStandInJob]

	if got := run(t, gate, allGreen(), false, 0, false); got.err != nil || got.asked != "" {
		t.Errorf("five successes: %v, asked %q\n%s", got.err, got.asked, got.out)
	}
	stood := allGreen()
	stood[2] = "skipped"
	if got := run(t, gate, stood, true, 3, false); got.err != nil ||
		!strings.Contains(got.out, "stood in for shard(s) 3 of 5") || !strings.Contains(got.summary, "stood in for shard(s) 3 of 5") {
		t.Errorf("a passed nightly run of the commit did not stand in: %v\n%s", got.err, got.out)
	}
	if got := run(t, gate, stood, false, 3, false); got.err == nil {
		t.Errorf("the gate passed a stood-down shard with no run to stand in:\n%s", got.out)
	}
	// A released commit that is not the run's own: nothing stands in.
	runSHA = strings.Repeat("b", 40)
	if got := run(t, gate, stood, true, 3, false); got.err == nil || !strings.Contains(got.out, "is not this run's own commit") {
		t.Errorf("another run stood in for a released commit that is not the run's own: %v\n%s", got.err, got.out)
	}
	if got := run(t, ask, allGreen(), true, 0, false); got.err != nil || strings.Contains(got.outputs, "stand-down") {
		t.Errorf("a shard stood down for a released commit that is not the run's own: %v, outputs %q\n%s", got.err, got.outputs, got.out)
	}
	runSHA = commit
	// A released commit older than the command has none to build: the run's own
	// five successes release it, and nothing stands in.
	if got := run(t, gate, allGreen(), true, 0, true); got.err != nil || got.asked != "" {
		t.Errorf("no command, five successes: %v, asked %q\n%s", got.err, got.asked, got.out)
	}
	for n := 1; n <= macOSShardCount; n++ {
		results := allGreen()
		results[n-1] = "skipped"
		got := run(t, gate, results, true, n, true)
		if !strings.Contains(got.out, "This attempt tags and publishes nothing") || strings.Contains(got.out, "made no tag") {
			t.Errorf("no command, shard %d: the refusal's word on the tag is not true of a later attempt:\n%s", n, got.out)
		}
		if says := fmt.Sprintf("shard %d of %d", n, macOSShardCount); got.err == nil || got.asked != "" ||
			!strings.Contains(got.out, "::error") || !strings.Contains(got.out, says) || !strings.Contains(got.summary, says) {
			t.Errorf("no command, shard %d not passed: %v\n%s", n, got.err, got.out)
		}
	}
	if got := run(t, ask, allGreen(), true, 0, true); got.err != nil || got.outputs != "" {
		t.Errorf("asking with no command: %v, outputs %q; want every shard left to run\n%s", got.err, got.outputs, got.out)
	}

	for n := 1; n <= macOSShardCount; n++ {
		for _, r := range nonSuccessResults {
			results := allGreen()
			results[n-1] = r
			got := run(t, gate, results, false, 0, false)
			if got.err == nil {
				t.Fatalf("the gate passed with shard %d reading %q:\n%s", n, r, got.out)
			}
			for _, says := range []string{fmt.Sprintf("shard %d of %d", n, macOSShardCount), "gh run rerun 4242", "This attempt tags and publishes nothing"} {
				if !strings.Contains(got.out, says) || !strings.Contains(got.summary, says) {
					t.Errorf("shard %d reading %q: the refusal does not say %q in both the log and the summary:\n%s", n, r, says, got.out)
				}
			}
		}
	}

	for _, withNightly := range []bool{true, false} {
		got := run(t, ask, allGreen(), withNightly, 0, false)
		say := "run"
		if withNightly {
			say = "stand-down"
		}
		for n := 1; n <= macOSShardCount; n++ {
			if want := fmt.Sprintf("shard_%d=%s\n", n, say); got.err != nil || !strings.Contains(got.outputs, want) {
				t.Errorf("asking with a nightly run=%v: %v, outputs %q lack %q\n%s", withNightly, got.err, got.outputs, want, got.out)
			}
		}
	}
}

// TestWorkflowsKeepTheForgesCacheWriteRules: a nightly run's result may stand in for a
// release shard although it restored the Go build cache, because only a run on
// the default branch, started by a trusted event, writes the cache such a run
// restores. A cache-mode declaration is how a workflow lifts that (GitHub,
// "Cache access for low-trust workflow triggers").
func TestWorkflowsKeepTheForgesCacheWriteRules(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	paths, err := filepath.Glob(filepath.Join(root, ".github", "workflows", "*.yml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	declares := regexp.MustCompile(`(?m)^\s*cache-mode\s*:`)
	for _, p := range paths {
		rel := ".github/workflows/" + filepath.Base(p)
		if declares.MatchString(readRepoFile(t, root, rel)) {
			t.Errorf("%s declares cache-mode, so who can write the default branch's cache is no longer "+
				"GitHub's default, which the stand-in's acceptance of a cached nightly run rests on", rel)
		}
	}
}

// TestASkippedShardSkipsNoJobOfTheSiteRun: a stood-down shard is a skipped
// ancestor of release.yml's site job, and a job that leans on the implicit
// success() reads it. Every job of the called site.yml therefore names a status
// function and reads its own needs.
func TestASkippedShardSkipsNoJobOfTheSiteRun(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	site := readRepoFile(t, root, ".github/workflows/site.yml")
	ids := workflowJobIDs(site)
	if len(ids) < 5 {
		t.Fatalf("site.yml has jobs %q; the parser or the workflow changed shape", ids)
	}
	for _, id := range ids {
		job, _ := workflowJobBlock(site, id)
		cond, ok := jobKey(job, "if")
		if !ok || !strings.Contains(cond+job, "!cancelled()") {
			t.Errorf("site.yml job %s leans on the implicit success(), which a stood-down shard turns false", id)
			continue
		}
		for _, need := range jobNeeds(job) {
			if !strings.Contains(job, "needs."+need+".result == ") {
				t.Errorf("site.yml job %s does not read the result of its need %s", id, need)
			}
		}
	}
}
