package lint_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// release.yml's verify job used to re-run the merge queue's tests (build, vet,
// the plain and race passes, smoke) on a commit the queue had already passed:
// 55 to 85 Linux minutes a release attempt, and the only verify failures in a
// month were flakes on trees the queue had passed (iss-2612031238180751). verify
// now runs only what is particular to a release, and in place of the tests it
// requires the queue's own run on the released commit to have passed. That run
// is a trust boundary: the gate admits only the single merge_group run of
// ci.yml in this repository at the released sha, and only when that run's
// latest attempt holds a check (ubuntu-latest) job and a smoke job, each
// completed with success on that commit and each the job of its own check run.
// These tests hold the job's shape and execute the step's own script against a
// fake gh answering the two reads it makes.

// queueGateStep is the name of verify's merge-queue step; the release-gate
// runbook lists it as a deterministic gate (gate_lockstep).
const queueGateStep = "Merge queue check passed on the released commit (fail-closed)"

// verifyCeilingMinutes is the timeout-minutes of release.yml's verify job. It
// runs no test now: the gate's two API reads, the record and docs lints, the
// reviews charter, the archive render and the tag check, each compiling on a
// runner with no cache. A limit here only frees a stuck runner.
const verifyCeilingMinutes = 20

// verifyRunsNoTest names what verify no longer runs, each proved by the queue's
// check (ubuntu-latest) on the same commit.
var verifyRunsNoTest = regexp.MustCompile(`(?m)^\s+run: .*\b(go test|go build|go vet|make smoke|make fmt-check|make evals-cold-reading)\b`)

func TestReleaseVerifyTrustsTheMergeQueueCheck(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	const file = ".github/workflows/release.yml"
	verify, ok := workflowJobBlock(readRepoFile(t, root, file), "verify")
	if !ok {
		t.Fatalf("%s has no verify job", file)
	}
	const where = file + " job verify"

	if m := verifyRunsNoTest.FindString(verify); m != "" {
		t.Errorf("%s still runs %q; the merge queue's check (ubuntu-latest) ran it on this commit, and verify reads that check instead", where, strings.TrimSpace(m))
	}
	if got := jobTimeoutMinutes(t, where, verify); got != verifyCeilingMinutes*time.Minute {
		t.Errorf("%s: timeout-minutes is %s; want %dm", where, got, verifyCeilingMinutes)
	}

	// Least privilege: the checkout, and the one read scope the list of the
	// commit's runs and the read of a run's jobs need. Nothing writes.
	perms := regexp.MustCompile(`(?m)^    permissions:\n((?:      \S.*\n)+)`).FindStringSubmatch(verify + "\n")
	if perms == nil {
		t.Fatalf("%s declares no job-level permissions", where)
	}
	var scopes []string
	for _, l := range strings.Split(strings.TrimSpace(perms[1]), "\n") {
		scopes = append(scopes, strings.TrimSpace(strings.SplitN(l, "#", 2)[0]))
	}
	if want := []string{"contents: read", "actions: read"}; strings.Join(scopes, ",") != strings.Join(want, ",") {
		t.Errorf("%s permissions are %q; want exactly %q", where, scopes, want)
	}

	step, ok := workflowStepBlock(verify, queueGateStep)
	if !ok {
		t.Fatalf("%s has no %q step", where, queueGateStep)
	}
	// First, so nothing is checked out or compiled while the token is in scope
	// and a refused commit costs no more than the read.
	if first := regexp.MustCompile(`(?m)^      - name: (.+)$`).FindStringSubmatch(verify); first == nil || first[1] != queueGateStep {
		t.Errorf("%s: %q must be the job's first step", where, queueGateStep)
	}
	// Both of the queue's jobs are required, by the name ci.yml gives them.
	if !strings.Contains(step, "\n          want_jobs=('check (ubuntu-latest)' 'smoke')\n") {
		t.Errorf("%s step %q does not require both check (ubuntu-latest) and smoke", where, queueGateStep)
	}
	for _, want := range []string{
		"GH_TOKEN: ${{ github.token }}",
		// The commit verify gates and the tag job tags, resolved the same way.
		"GATED_COMMIT: ${{ inputs.ref || github.sha }}",
	} {
		if !strings.Contains(step, "\n          "+want+"\n") {
			t.Errorf("%s step %q does not set %s in its env", where, queueGateStep, want)
		}
	}
	if script := stepScript(t, findStep(t, verify, file, "GATED_COMMIT: ${{")); strings.Contains(script, "${{") {
		t.Errorf("%s step %q interpolates an expression into its script; values arrive through env", where, queueGateStep)
	}

	// A called workflow is capped by its caller's grants: without these the
	// verify job's request fails the whole run before any job starts.
	caller, ok := workflowJobBlock(readRepoFile(t, root, ".github/workflows/auto-release.yml"), "release")
	if !ok {
		t.Fatal("auto-release.yml has no release job")
	}
	if !regexp.MustCompile(`(?m)^      actions: read\b`).MatchString(caller) {
		t.Error("auto-release.yml job release does not grant actions: read, which release.yml's verify job asks for")
	}
	if regexp.MustCompile(`(?m)^      checks: read\b`).MatchString(caller) {
		t.Error("auto-release.yml job release grants checks: read, which nothing it calls asks for")
	}
}

// fakeQueueGH answers the two reads the step makes, each with the step's own
// --jq filter. The list of the commit's merge_group runs is served from
// $FAKE_DIR/runs.json (or, with --paginate, from runs.json then runs-2.json, as
// two pages), and refused unless it asks for the released commit in the
// repository the run belongs to. A run's latest jobs are served from
// $FAKE_DIR/jobs-<run id>.json, and each such read is recorded in
// $FAKE_DIR/jobs-read.
const fakeQueueGH = `set -euo pipefail
[ "$1" = api ] || { echo "fake gh: $1 is not faked" >&2; exit 99; }
shift
path="$1"; shift; expr=""; paginate=""
while [ $# -gt 0 ]; do
  case "$1" in
    --jq) expr="$2"; shift 2 ;;
    --paginate) paginate=1; shift ;;
    *) echo "fake gh: unexpected argument $1" >&2; exit 96 ;;
  esac
done
[ -n "$paginate" ] || { echo "fake gh: $path is read without --paginate" >&2; exit 94; }
case "$path" in
  "repos/$GITHUB_REPOSITORY/actions/runs?head_sha=$GATED_COMMIT&event=merge_group&per_page=100")
    if [ -f "$FAKE_DIR/runs-fail" ]; then echo "gh: Resource not accessible by integration" >&2; exit 1; fi
    jq -r "$expr" "$FAKE_DIR/runs.json"
    if [ -f "$FAKE_DIR/runs-2.json" ]; then jq -r "$expr" "$FAKE_DIR/runs-2.json"; fi
    exit 0 ;;
  "repos/$GITHUB_REPOSITORY/actions/runs/"*"/jobs?filter=latest&per_page=100") ;;
  *) echo "fake gh: unexpected path $path" >&2; exit 95 ;;
esac
run="${path#repos/$GITHUB_REPOSITORY/actions/runs/}"; run="${run%%/*}"
echo "$run" >>"$FAKE_DIR/jobs-read"
if [ -f "$FAKE_DIR/jobs-fail" ]; then echo "gh: HTTP 502: Server Error" >&2; exit 1; fi
[ -f "$FAKE_DIR/jobs-$run.json" ] || { echo "gh: HTTP 404: Not Found" >&2; exit 1; }
jq -r "$expr" "$FAKE_DIR/jobs-$run.json"
`

func TestReleaseQueueGateAdmitsOnlyTheQueuesOwnCheck(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("jq is required to fake gh's --jq and is missing on a CI runner")
		}
		t.Skip("jq not on PATH; the fake gh needs it to apply the step's --jq filter")
	}
	root := filepath.Join("..", "..", "..")
	const file = ".github/workflows/release.yml"
	verify, ok := workflowJobBlock(readRepoFile(t, root, file), "verify")
	if !ok {
		t.Fatalf("%s has no verify job", file)
	}
	script := stepScript(t, findStep(t, verify, file, "GATED_COMMIT: ${{"))

	const (
		repo     = "intentdriven/abcd"
		sha      = "0123456789abcdef0123456789abcdef01234567"
		other    = "89abcdef0123456789abcdef0123456789abcdef"
		runID    = "4709"   // the merge_group run of ci.yml
		otherRun = "4710"   // a second merge_group run of ci.yml on the same commit
		checkID  = "144199" // its check (ubuntu-latest) job, which is also that job's check run
		smokeID  = "144200" // its smoke job
		apiID    = "144777" // a check run id no job of the run carries
	)
	// run is one workflow run as the Actions API lists it.
	type run struct{ id, attempt, event, path, sha, repo string }
	goodRun := run{id: runID, attempt: "1", event: "merge_group", path: ".github/workflows/ci.yml", sha: sha, repo: repo}
	withRun := func(f func(*run)) run { r := goodRun; f(&r); return r }
	runs := func(rs ...run) string {
		var out []string
		for _, r := range rs {
			out = append(out, `{"id":`+r.id+`,"run_attempt":`+r.attempt+`,"event":"`+r.event+`","path":"`+r.path+
				`","head_sha":"`+r.sha+`","repository":{"full_name":"`+r.repo+`"},"html_url":"https://example.invalid/run/`+strings.Trim(r.id, `"`)+`"}`)
		}
		return `{"total_count":` + strconv.Itoa(len(rs)) + `,"workflow_runs":[` + strings.Join(out, ",") + `]}`
	}

	// job is one entry of a run's latest jobs, as the Actions API lists it.
	type job struct{ id, name, run, sha, status, conclusion, checkRunURL string }
	checkRun := func(id string) string { return "https://api.github.com/repos/" + repo + "/check-runs/" + id }
	checkJob := job{id: checkID, name: "check (ubuntu-latest)", run: runID, sha: sha, status: "completed", conclusion: "success",
		checkRunURL: checkRun(checkID)}
	smokeJob := job{id: smokeID, name: "smoke", run: runID, sha: sha, status: "completed", conclusion: "success",
		checkRunURL: checkRun(smokeID)}
	changesJob := job{id: "144198", name: "changes", run: runID, sha: sha, status: "completed", conclusion: "success",
		checkRunURL: checkRun("144198")}
	withJob := func(j job, f func(*job)) job { f(&j); return j }
	jobs := func(js ...job) string {
		var out []string
		for _, j := range js {
			out = append(out, `{"id":`+j.id+`,"run_id":`+j.run+`,"name":"`+j.name+`","head_sha":"`+j.sha+
				`","status":"`+j.status+`","conclusion":"`+j.conclusion+`","check_run_url":"`+j.checkRunURL+`"}`)
		}
		return `{"total_count":` + strconv.Itoa(len(js)) + `,"jobs":[` + strings.Join(out, ",") + `]}`
	}
	ciJobs := jobs(changesJob, checkJob, smokeJob)
	// Each job is broken in turn below, check (ubuntu-latest) and smoke alike.
	type breakage struct {
		name string
		f    func(*job)
	}
	breakages := []breakage{
		{"failed", func(j *job) { j.conclusion = "failure" }},
		{"was skipped", func(j *job) { j.conclusion = "skipped" }},
		{"was cancelled", func(j *job) { j.conclusion = "cancelled" }},
		{"is still running", func(j *job) { j.status = "in_progress"; j.conclusion = "" }},
		{"belongs to another run", func(j *job) { j.run = "999" }},
		{"ran on another commit", func(j *job) { j.sha = other }},
		{"names another check run", func(j *job) { j.checkRunURL = checkRun(apiID) }},
		{"names another repository's check run", func(j *job) {
			j.checkRunURL = strings.Replace(j.checkRunURL, repo, "someone/abcd", 1)
		}},
	}

	type tc struct {
		name      string
		runs      string // the commit's merge_group runs; "" with runsFail set: the read errors
		runs2     string // a second page of them, when set
		jobs      string // the latest jobs of runID; "" serves none (a 404)
		jobs2     string // the latest jobs of otherRun
		commit    string
		runsFail  bool
		jobsFail  bool
		admit     bool
		readsJobs bool // the step must have read runID's jobs
	}
	cases := []tc{
		{name: "the queue's check and smoke passed", runs: runs(withRun(func(r *run) { r.path = ".github/workflows/other.yml"; r.id = "4000" }), goodRun),
			jobs: ciJobs, admit: true, readsJobs: true},
		{name: "a late re-run of the queue's run passed", runs: runs(withRun(func(r *run) { r.attempt = "3" })), jobs: ciJobs, admit: true, readsJobs: true},
		{name: "the same run listed on two pages", runs: runs(goodRun), runs2: runs(goodRun), jobs: ciJobs, admit: true, readsJobs: true},
		{name: "the run is found on the second page", runs: runs(withRun(func(r *run) { r.path = ".github/workflows/runner-retry.yml"; r.id = "4000" })),
			runs2: runs(goodRun), jobs: ciJobs, admit: true, readsJobs: true},
		{name: "smoke is missing from the run", runs: runs(goodRun), jobs: jobs(changesJob, checkJob), readsJobs: true},
		{name: "check (ubuntu-latest) is missing from the run", runs: runs(goodRun), jobs: jobs(changesJob, smokeJob), readsJobs: true},
		{name: "only another check of that name", runs: runs(goodRun), jobs: jobs(withJob(checkJob, func(j *job) { j.name = "check (macos-latest)" }), smokeJob)},
		{name: "two jobs named smoke", runs: runs(goodRun), jobs: jobs(checkJob, smokeJob, withJob(smokeJob, func(j *job) { j.id = "144201"; j.checkRunURL = checkRun("144201") }))},
		{name: "the run's jobs cannot be read", runs: runs(goodRun), jobs: ciJobs, jobsFail: true},
		{name: "the run's jobs are not found", runs: runs(goodRun)},
		{name: "no merge_group run at all (a commit the queue never tested)", runs: runs()},
		{name: "two distinct ci.yml runs on the commit", runs: runs(goodRun, withRun(func(r *run) { r.id = otherRun })), jobs: ciJobs, jobs2: ciJobs},
		{name: "two distinct ci.yml runs across pages", runs: runs(goodRun), runs2: runs(withRun(func(r *run) { r.id = otherRun })), jobs: ciJobs, jobs2: ciJobs},
		{name: "the run came from a pull_request event", runs: runs(withRun(func(r *run) { r.event = "pull_request" })), jobs: ciJobs},
		{name: "the run was dispatched", runs: runs(withRun(func(r *run) { r.event = "workflow_dispatch" })), jobs: ciJobs},
		{name: "the run is of another workflow file", runs: runs(withRun(func(r *run) { r.path = ".github/workflows/other.yml" })), jobs: ciJobs},
		{name: "the run is another repository's", runs: runs(withRun(func(r *run) { r.repo = "someone/abcd" })), jobs: ciJobs},
		{name: "the run is on another commit", runs: runs(withRun(func(r *run) { r.sha = other })), jobs: ciJobs},
		{name: "the run's id is not a number", runs: runs(withRun(func(r *run) { r.id = `"x"` })), jobs: ciJobs},
		{name: "the runs read fails", runsFail: true},
		{name: "the released commit is not a full sha", commit: "0123456", runs: runs(goodRun), jobs: ciJobs},
	}
	for _, b := range breakages {
		cases = append(cases,
			tc{name: "check (ubuntu-latest) " + b.name, runs: runs(goodRun), jobs: jobs(changesJob, withJob(checkJob, b.f), smokeJob), readsJobs: true},
			tc{name: "smoke " + b.name, runs: runs(goodRun), jobs: jobs(changesJob, checkJob, withJob(smokeJob, b.f)), readsJobs: true})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := t.TempDir()
			write := func(name, body string) {
				if err := os.WriteFile(filepath.Join(fake, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if c.runsFail {
				write("runs-fail", "")
			} else {
				write("runs.json", c.runs)
			}
			if c.runs2 != "" {
				write("runs-2.json", c.runs2)
			}
			if c.jobs != "" {
				write("jobs-"+runID+".json", c.jobs)
			}
			if c.jobs2 != "" {
				write("jobs-"+otherRun+".json", c.jobs2)
			}
			if c.jobsFail {
				write("jobs-fail", "")
			}
			bin := t.TempDir()
			fakeTool(t, bin, "gh", fakeQueueGH)
			summary := filepath.Join(t.TempDir(), "summary")
			commit := sha
			if c.commit != "" {
				commit = c.commit
			}
			out, code := runScript(t, script, t.TempDir(), bin, map[string]string{
				"FAKE_DIR": fake, "GH_TOKEN": "fake", "GITHUB_REPOSITORY": repo, "GITHUB_API_URL": "https://api.github.com",
				"GATED_COMMIT": commit, "TAG": "v1.2.3", "GITHUB_STEP_SUMMARY": summary,
			})
			if strings.Contains(out, "fake gh:") {
				t.Fatalf("the step's read was not what the fake accepts:\n%s", out)
			}
			read, _ := os.ReadFile(filepath.Join(fake, "jobs-read"))
			if c.readsJobs && !strings.Contains(string(read), runID+"\n") {
				t.Errorf("the step never read the run's jobs, so nothing tied the outcome to a job of that run:\n%s", out)
			}
			if c.admit && code != 0 {
				t.Fatalf("the step refused a commit the queue's check and smoke passed (exit %d):\n%s", code, out)
			}
			if !c.admit {
				if code == 0 {
					t.Fatalf("the step admitted it:\n%s", out)
				}
				if !strings.Contains(out, "refusing to release 'v1.2.3'") {
					t.Errorf("the refusal does not name the release:\n%s", out)
				}
			}
		})
	}
}
