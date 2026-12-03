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
// requires the queue's own Linux check on the released commit. That check is a
// trust boundary: a green check run is admitted only from GitHub Actions, on
// this repository, at the released sha, from a merge_group run of ci.yml, and
// only when its latest attempt completed with success. These tests hold the
// job's shape and execute the step's own script against a fake gh answering the
// one GraphQL read it makes.

// queueGateStep is the name of verify's merge-queue step; the release-gate
// runbook lists it as a deterministic gate (gate_lockstep).
const queueGateStep = "Merge queue check passed on the released commit (fail-closed)"

// verifyCeilingMinutes is the timeout-minutes of release.yml's verify job. It
// runs no test now: the gate's one API read, the record and docs lints, the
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

	// Least privilege: the checkout, and the two read scopes the GraphQL read
	// of check suites and their workflow runs needs. Nothing writes.
	perms := regexp.MustCompile(`(?m)^    permissions:\n((?:      \S.*\n)+)`).FindStringSubmatch(verify + "\n")
	if perms == nil {
		t.Fatalf("%s declares no job-level permissions", where)
	}
	var scopes []string
	for _, l := range strings.Split(strings.TrimSpace(perms[1]), "\n") {
		scopes = append(scopes, strings.TrimSpace(strings.SplitN(l, "#", 2)[0]))
	}
	if want := []string{"contents: read", "checks: read", "actions: read"}; strings.Join(scopes, ",") != strings.Join(want, ",") {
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
	for _, want := range []string{"checks: read", "actions: read"} {
		if !regexp.MustCompile(`(?m)^      ` + regexp.QuoteMeta(want) + `\b`).MatchString(caller) {
			t.Errorf("auto-release.yml job release does not grant %s, which release.yml's verify job asks for", want)
		}
	}
}

// fakeQueueGH answers the two reads the step makes. `gh api graphql` is served
// from $FAKE_DIR/response.json, and refused unless it asks for the released
// commit in the repository the run belongs to. `gh api` of a run's latest jobs
// is served from $FAKE_DIR/jobs-<run id>.json, and records that it was read in
// $FAKE_DIR/jobs-read. Each applies the step's own --jq filter.
const fakeQueueGH = `set -euo pipefail
[ "$1" = api ] || { echo "fake gh: $1 is not faked" >&2; exit 99; }
shift
if [ "$1" != graphql ]; then
  path="$1"; shift; expr=""
  while [ $# -gt 0 ]; do
    case "$1" in
      --jq) expr="$2"; shift 2 ;;
      --paginate) shift ;;
      *) echo "fake gh: unexpected argument $1" >&2; exit 96 ;;
    esac
  done
  case "$path" in
    "repos/$GITHUB_REPOSITORY/actions/runs/"*"/jobs?filter=latest&per_page=100") ;;
    *) echo "fake gh: unexpected path $path" >&2; exit 95 ;;
  esac
  run="${path#repos/$GITHUB_REPOSITORY/actions/runs/}"; run="${run%%/*}"
  : >"$FAKE_DIR/jobs-read"
  if [ -f "$FAKE_DIR/jobs-fail" ]; then echo "gh: HTTP 502: Server Error" >&2; exit 1; fi
  [ -f "$FAKE_DIR/jobs-$run.json" ] || { echo "gh: HTTP 404: Not Found" >&2; exit 1; }
  jq -r "$expr" "$FAKE_DIR/jobs-$run.json"
  exit 0
fi
shift
expr=""; owner=""; name=""; sha=""; query=""
while [ $# -gt 0 ]; do
  case "$1" in
    -f|-F)
      case "$2" in
        owner=*) owner="${2#owner=}" ;;
        name=*) name="${2#name=}" ;;
        sha=*) sha="${2#sha=}" ;;
        query=*) query="${2#query=}" ;;
        *) echo "fake gh: unexpected field $2" >&2; exit 96 ;;
      esac
      shift 2 ;;
    --jq) expr="$2"; shift 2 ;;
    *) echo "fake gh: unexpected argument $1" >&2; exit 96 ;;
  esac
done
if [ "$owner/$name" != "$GITHUB_REPOSITORY" ] || [ "$sha" != "$GATED_COMMIT" ]; then
  echo "fake gh: read not scoped to $GITHUB_REPOSITORY at $GATED_COMMIT (owner=$owner name=$name sha=$sha)" >&2; exit 97
fi
case "$query" in
  *'appId: 15368'*'checkName: "check (ubuntu-latest)"'*'checkType: LATEST'*) ;;
  *) echo "fake gh: the query does not filter to GitHub Actions and the latest check (ubuntu-latest)" >&2; exit 98 ;;
esac
if [ -f "$FAKE_DIR/fails" ]; then echo "gh: Resource not accessible by integration" >&2; exit 1; fi
jq -r "$expr" "$FAKE_DIR/response.json"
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
		repo  = "intentdriven/abcd"
		sha   = "0123456789abcdef0123456789abcdef01234567"
		other = "89abcdef0123456789abcdef0123456789abcdef"
		runID = "4709"   // the merge_group run of ci.yml
		jobID = "144199" // its check (ubuntu-latest) job, which is also that job's check run
		apiID = "144777" // a check run made through the Checks API: no job of the run
	)
	// suite is one check suite as the GraphQL read returns it, with the id of
	// its workflow run and of the check run it holds.
	type suite struct {
		app, repo, oid, event, path, check, status, conclusion string
		run, checkRun                                          string
		noRun                                                  bool // a suite no workflow run owns
	}
	good := suite{app: "15368", repo: repo, oid: sha, event: "merge_group", path: ".github/workflows/ci.yml",
		check: "check (ubuntu-latest)", status: "COMPLETED", conclusion: "SUCCESS", run: runID, checkRun: jobID}
	render := func(total string, suites []suite) string {
		var nodes []string
		for _, s := range suites {
			run := `{"databaseId":` + s.run + `,"event":"` + s.event + `","file":{"path":"` + s.path + `"},"url":"https://example.invalid/run"}`
			if s.noRun {
				run = "null"
			}
			conclusion := `"` + s.conclusion + `"`
			if s.conclusion == "" {
				conclusion = "null"
			}
			nodes = append(nodes, `{"app":{"databaseId":`+s.app+`},"repository":{"nameWithOwner":"`+s.repo+
				`"},"commit":{"oid":"`+s.oid+`"},"workflowRun":`+run+
				`,"checkRuns":{"nodes":[{"databaseId":`+s.checkRun+`,"name":"`+s.check+`","status":"`+s.status+`","conclusion":`+conclusion+`}]}}`)
		}
		return `{"data":{"repository":{"object":{"checkSuites":{"totalCount":` + total +
			`,"nodes":[` + strings.Join(nodes, ",") + `]}}}}}`
	}
	with := func(f func(*suite)) suite { s := good; f(&s); return s }

	// job is one entry of the run's latest jobs, as the Actions API lists it.
	type job struct{ id, name, run, sha, status, conclusion, checkRunURL string }
	goodJob := job{id: jobID, name: "check (ubuntu-latest)", run: runID, sha: sha, status: "completed", conclusion: "success",
		checkRunURL: "https://api.github.com/repos/" + repo + "/check-runs/" + jobID}
	withJob := func(f func(*job)) job { j := goodJob; f(&j); return j }
	jobs := func(js ...job) string {
		var out []string
		for _, j := range js {
			out = append(out, `{"id":`+j.id+`,"run_id":`+j.run+`,"name":"`+j.name+`","head_sha":"`+j.sha+
				`","status":"`+j.status+`","conclusion":"`+j.conclusion+`","check_run_url":"`+j.checkRunURL+`"}`)
		}
		return `{"total_count":` + strconv.Itoa(len(js)) + `,"jobs":[` + strings.Join(out, ",") + `]}`
	}
	ciJobs := jobs(job{id: "144198", name: "changes", run: runID, sha: sha, status: "completed", conclusion: "success",
		checkRunURL: "https://api.github.com/repos/" + repo + "/check-runs/144198"}, goodJob)
	// The forgery: a check run of the right name and outcome, made through the
	// Checks API into the merge_group suite, while the run's own job failed.
	forged := with(func(s *suite) { s.checkRun = apiID })
	failedJob := jobs(withJob(func(j *job) { j.conclusion = "failure" }))

	cases := []struct {
		name      string
		response  string // "" with fails set: the read errors
		jobs      string // the run's latest jobs; "" serves none (a 404)
		commit    string
		fails     bool
		jobsFail  bool
		admit     bool
		readsJobs bool // the step must have read the run's jobs
	}{
		{name: "the queue's check passed", response: render("2", []suite{with(func(s *suite) { s.event = "push" }), good}), jobs: ciJobs, admit: true, readsJobs: true},
		{name: "a job-matched check run is admitted", response: render("1", []suite{good}), jobs: jobs(goodJob), admit: true, readsJobs: true},
		{name: "an API-made check run with no matching job", response: render("1", []suite{forged}), jobs: failedJob, readsJobs: true},
		{name: "an API-made check run beside the job's own success", response: render("1", []suite{forged}), jobs: ciJobs, readsJobs: true},
		{name: "the run's job failed", response: render("1", []suite{good}), jobs: failedJob},
		{name: "the run's job is still running", response: render("1", []suite{good}), jobs: jobs(withJob(func(j *job) { j.status = "in_progress"; j.conclusion = "" }))},
		{name: "the run has no job of that name", response: render("1", []suite{good}), jobs: jobs(withJob(func(j *job) { j.name = "check (macos-latest)" }))},
		{name: "the job belongs to another run", response: render("1", []suite{good}), jobs: jobs(withJob(func(j *job) { j.run = "999" }))},
		{name: "the job ran on another commit", response: render("1", []suite{good}), jobs: jobs(withJob(func(j *job) { j.sha = other }))},
		{name: "the job names another check run", response: render("1", []suite{good}), jobs: jobs(withJob(func(j *job) {
			j.checkRunURL = "https://api.github.com/repos/" + repo + "/check-runs/" + apiID
		}))},
		{name: "the job's check run is another repository's", response: render("1", []suite{good}), jobs: jobs(withJob(func(j *job) {
			j.checkRunURL = "https://api.github.com/repos/someone/abcd/check-runs/" + jobID
		}))},
		{name: "the run's jobs cannot be read", response: render("1", []suite{good}), jobs: ciJobs, jobsFail: true},
		{name: "the run's jobs are not found", response: render("1", []suite{good})},
		{name: "no check suite at all (a commit the queue never tested)", response: render("0", nil)},
		{name: "the commit is not in the repository", response: `{"data":{"repository":{"object":null}}}`},
		{name: "the check came from a pull_request run", response: render("1", []suite{with(func(s *suite) { s.event = "pull_request" })}), jobs: ciJobs},
		{name: "the check came from a dispatched run", response: render("1", []suite{with(func(s *suite) { s.event = "workflow_dispatch" })}), jobs: ciJobs},
		{name: "the check came from another workflow file", response: render("1", []suite{with(func(s *suite) { s.path = ".github/workflows/other.yml" })}), jobs: ciJobs},
		{name: "the check came from another repository", response: render("1", []suite{with(func(s *suite) { s.repo = "someone/abcd" })}), jobs: ciJobs},
		{name: "the check ran on another commit", response: render("1", []suite{with(func(s *suite) { s.oid = other })}), jobs: ciJobs},
		{name: "the check came from another app", response: render("1", []suite{with(func(s *suite) { s.app = "99" })}), jobs: ciJobs},
		{name: "the suite belongs to no workflow run", response: render("1", []suite{with(func(s *suite) { s.noRun = true })}), jobs: ciJobs},
		{name: "another check of that suite", response: render("1", []suite{with(func(s *suite) { s.check = "check (macos-latest)" })}), jobs: ciJobs},
		{name: "the check failed", response: render("1", []suite{with(func(s *suite) { s.conclusion = "FAILURE" })}), jobs: ciJobs},
		{name: "the check was skipped", response: render("1", []suite{with(func(s *suite) { s.conclusion = "SKIPPED" })}), jobs: ciJobs},
		{name: "the check is still running", response: render("1", []suite{with(func(s *suite) { s.status = "IN_PROGRESS"; s.conclusion = "" })}), jobs: ciJobs},
		{name: "more suites than one read lists", response: render("101", []suite{good}), jobs: ciJobs},
		{name: "the read fails", fails: true},
		{name: "the released commit is not a full sha", commit: "0123456", response: render("1", []suite{good}), jobs: ciJobs},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := t.TempDir()
			write := func(name, body string) {
				if err := os.WriteFile(filepath.Join(fake, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if c.fails {
				write("fails", "")
			} else {
				write("response.json", c.response)
			}
			if c.jobs != "" {
				write("jobs-"+runID+".json", c.jobs)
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
			if _, err := os.Stat(filepath.Join(fake, "jobs-read")); c.readsJobs && err != nil {
				t.Errorf("the step never read the run's jobs, so nothing tied the check run to a job of that run:\n%s", out)
			}
			if c.admit && code != 0 {
				t.Fatalf("the step refused a commit the queue's check passed (exit %d):\n%s", code, out)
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
