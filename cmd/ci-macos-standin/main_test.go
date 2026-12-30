package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The forge's answers below are made up from the real shape of the runs and jobs
// of auto-release run 52247055254 and nightly ci run 52274261206, both of commit
// 0bc12bb839: the field names, the job names, the step names, a job no runner
// took (runner_id 0, no steps), one cancelled mid-test (the test step
// "cancelled"), a skipped caller job (no " / shard") and the carried-over copies
// a later attempt lists. A carried copy of a job no runner took has runner_id
// null (auto-release's and ci's runs 50259246458 and 52208197655, attempt 2).

const (
	testRepo   = "intentdriven/abcd"
	commit     = "0bc12bb83981d0616c5ce25d5b1737097d485239"
	otherSHA   = "b92aa8812dec6a4579bd6d8b2bf5496701454248"
	ownID      = int64(52247055254)
	nightlyID  = int64(52274261206)
	otherRunID = int64(52280000001)
	thirdRunID = int64(52280000002)
)

type obj = map[string]any

// fakeRun is one run and every job of every attempt of it.
type fakeRun struct {
	run  obj
	jobs []obj
}

type world struct {
	runs map[int64]*fakeRun
	// listed are the runs the commit's list names, newest first.
	listed []int64
	// fail answers a request whose path holds the key with that error, and raw
	// with that body.
	fail map[string]error
	raw  map[string]string
	// short makes the named list claim one more than it serves.
	short string
	asked []string
}

func (w *world) get(_ context.Context, path string) ([]byte, error) {
	w.asked = append(w.asked, path)
	for part, err := range w.fail {
		if strings.Contains(path, part) {
			return nil, err
		}
	}
	for part, body := range w.raw {
		if strings.Contains(path, part) {
			return []byte(body), nil
		}
	}
	u, err := url.Parse(path)
	if err != nil {
		return nil, err
	}
	page, err := strconv.Atoi(u.Query().Get("page"))
	if err != nil || u.Query().Get("per_page") != "100" {
		return nil, fmt.Errorf("a list was asked for without paging it: %s", path)
	}
	var items []obj
	var key string
	switch {
	case u.Path == "repos/"+testRepo+"/actions/runs":
		if u.Query().Get("head_sha") != commit {
			return nil, fmt.Errorf("the runs of another commit were asked for: %s", path)
		}
		key = "workflow_runs"
		for _, id := range w.listed {
			items = append(items, w.runs[id].run)
		}
	default:
		m := regexp.MustCompile(`^repos/` + testRepo + `/actions/runs/([0-9]+)/jobs$`).FindStringSubmatch(u.Path)
		if m == nil || u.Query().Get("filter") != "all" {
			return nil, fmt.Errorf("unexpected request: %s", path)
		}
		id, _ := strconv.ParseInt(m[1], 10, 64)
		r, ok := w.runs[id]
		if !ok {
			return nil, fmt.Errorf("no run %d", id)
		}
		key, items = "jobs", r.jobs
	}
	total := len(items)
	if w.short != "" && strings.Contains(path, w.short) {
		total++
	}
	from, to := min((page-1)*100, len(items)), min(page*100, len(items))
	return json.Marshal(obj{"total_count": total, key: append([]obj{}, items[from:to]...)})
}

func runObj(id int64, path, event, branch, sha string, attempt int) obj {
	return obj{
		"id": id, "path": path, "event": event, "head_branch": branch, "head_sha": sha,
		"status": "completed", "conclusion": "success", "run_attempt": attempt,
		"repository": obj{"full_name": testRepo}, "head_repository": obj{"full_name": testRepo},
		"referenced_workflows": []obj{{
			"path": testRepo + "/.github/workflows/macos-suite.yml@" + sha,
			"sha":  sha, "ref": "refs/heads/" + branch,
		}},
	}
}

var nextJobID = int64(161569600000)

func steps(race, plain string) []obj {
	step := func(name, conclusion string) obj {
		return obj{"name": name, "status": "completed", "conclusion": conclusion}
	}
	return []obj{step("Set up job", "success"), step("Set up Go", "success"), step("Build", "skipped"),
		step("Test (race, this shard)", race), step("Test (plain-only guards, macOS)", plain),
		step("Complete job", "success")}
}

// job makes one job; kind is how it ended.
func job(name, kind string, attempt int) obj {
	nextJobID++
	j := obj{"id": nextJobID, "name": name, "run_attempt": attempt, "head_sha": commit,
		"status": "completed", "conclusion": "success", "runner_id": 1000073926,
		"labels": []string{"macos-latest"}, "steps": steps("success", "skipped")}
	// The aggregating jobs run on Linux.
	if name == checkJob || strings.HasSuffix(name, "macos-gate") {
		j["labels"] = []string{"ubuntu-latest"}
	}
	switch kind {
	case "pass":
	case "fail":
		j["conclusion"], j["steps"] = "failure", steps("failure", "skipped")
	case "timeout":
		j["conclusion"] = "timed_out"
	case "strange":
		j["conclusion"] = "neutral"
	case "noending":
		j["conclusion"] = nil
	case "nomachine":
		j["conclusion"], j["runner_id"], j["steps"] = "cancelled", 0, []obj{}
	case "carried":
		j["conclusion"], j["runner_id"], j["steps"] = "cancelled", nil, []obj{}
	case "notrun":
		j["conclusion"], j["steps"] = "cancelled", steps("skipped", "skipped")
	case "began":
		j["conclusion"], j["steps"] = "cancelled", steps("cancelled", "skipped")
	case "plainbegan":
		j["conclusion"], j["steps"] = "cancelled", steps("skipped", "cancelled")
	case "cancelfailed":
		j["conclusion"], j["steps"] = "cancelled", steps("failure", "skipped")
	case "nosteps":
		j["conclusion"], j["steps"] = "cancelled", []obj{}
	case "norace":
		j["conclusion"], j["steps"] = "cancelled", []obj{{"name": "Set up job", "status": "completed", "conclusion": "success"}}
	case "skipped":
		j["conclusion"], j["runner_id"], j["steps"], j["labels"] = "skipped", nil, []obj{}, []string{}
	case "running":
		j["status"], j["conclusion"] = "in_progress", nil
	case "oddstatus":
		j["status"] = "paused"
	default:
		panic(kind)
	}
	return j
}

func ciShard(n int) string      { return fmt.Sprintf("macos-suite (%d) / shard", n) }
func releaseShard(n int) string { return fmt.Sprintf("release / macos-suite-%d / shard", n) }

// base is the v0.19.3 shape: the release's own run, whose shards passed, and the
// nightly run of the same commit, all five and check (macos-latest) green.
func base() *world {
	w := &world{runs: map[int64]*fakeRun{}}
	own := &fakeRun{run: runObj(ownID, ".github/workflows/auto-release.yml", "push", "main", commit, 1)}
	own.run["status"], own.run["conclusion"] = "in_progress", nil
	night := &fakeRun{run: runObj(nightlyID, ".github/workflows/ci.yml", "schedule", "main", commit, 1)}
	for n := 1; n <= 5; n++ {
		own.jobs = append(own.jobs, job(releaseShard(n), "pass", 1))
		night.jobs = append(night.jobs, job(ciShard(n), "pass", 1))
	}
	own.jobs = append(own.jobs, job("release / macos-gate", "running", 1))
	night.jobs = append(night.jobs, job(checkJob, "pass", 1))
	w.add(own)
	w.add(night)
	return w
}

func (w *world) add(r *fakeRun) {
	id := r.run["id"].(int64)
	w.runs[id] = r
	w.listed = append([]int64{id}, w.listed...)
}

func (w *world) own() *fakeRun     { return w.runs[ownID] }
func (w *world) nightly() *fakeRun { return w.runs[nightlyID] }

// set replaces the job of that name and attempt, or appends it.
func (r *fakeRun) set(name, kind string, attempt int) obj {
	j := job(name, kind, attempt)
	for i, old := range r.jobs {
		if old["name"] == name && old["run_attempt"] == attempt {
			r.jobs[i] = j
			return j
		}
	}
	r.jobs = append(r.jobs, j)
	return j
}

func (r *fakeRun) drop(name string) {
	r.jobs = slices.DeleteFunc(r.jobs, func(j obj) bool { return j["name"] == name })
}

// ownShard sets what became of one shard in the release's own run: a stood-down
// shard is the caller job alone, skipped.
func (w *world) ownShard(n int, kind string, attempt int) {
	if kind == "skipped" {
		w.own().drop(releaseShard(n))
		w.own().set(fmt.Sprintf("release / macos-suite-%d", n), kind, attempt)
		return
	}
	w.own().set(releaseShard(n), kind, attempt)
}

// other adds a second run of the commit holding one shard job.
func (w *world) other(id int64, path, event, branch, name, kind string) *fakeRun {
	r := &fakeRun{run: runObj(id, path, event, branch, commit, 1)}
	r.run["conclusion"] = "failure"
	r.set(name, kind, 1)
	w.add(r)
	return r
}

// secondAttempt carries a world's own run into attempt 2 as the listing does:
// every job of attempt 1 is listed again.
func (w *world) secondAttempt() {
	for _, j := range slices.Clone(w.own().jobs) {
		c := obj{}
		for k, v := range j {
			c[k] = v
		}
		nextJobID++
		c["id"], c["run_attempt"] = nextJobID, 2
		if c["runner_id"] == 0 {
			c["runner_id"] = nil
		}
		w.own().jobs = append(w.own().jobs, c)
	}
}

// outcome is one run of the command.
type outcome struct {
	code                  int
	out, outputs, summary string
}

func runCommand(t *testing.T, w *world, args ...string) outcome {
	t.Helper()
	dir := t.TempDir()
	outputs, summary := filepath.Join(dir, "output"), filepath.Join(dir, "summary")
	var out strings.Builder
	code := command(context.Background(), args, env{get: w.get, stdout: &out, outputFile: outputs, summaryFile: summary})
	o := outcome{code: code, out: out.String()}
	b, _ := os.ReadFile(outputs)
	o.outputs = string(b)
	b, _ = os.ReadFile(summary)
	o.summary = string(b)
	return o
}

func args(verb string, attempt int, results ...string) []string {
	a := []string{verb, "-repo", testRepo, "-commit", commit, "-run-commit", commit, "-branch", "main",
		"-run-id", strconv.FormatInt(ownID, 10), "-run-attempt", strconv.Itoa(attempt)}
	if verb == "gate" {
		a = append(a, "-results", strings.Join(results, ","))
	}
	return a
}

// results is the five needs results, each success but those named.
func results(not map[int]string) []string {
	r := []string{"success", "success", "success", "success", "success"}
	for n, v := range not {
		r[n-1] = v
	}
	return r
}

type gateCase struct {
	name  string
	setup func(w *world)
	not   map[int]string // the shards whose result is not success
	// pass, and then stands names the shards another run stood in for.
	pass    bool
	stands  string
	attempt int
	says    []string
	// runCommit is the run's own commit, where it is not the released one.
	runCommit string
}

const (
	stoodDown = "skipped"
	lost      = "cancelled"
)

func gateCases() []gateCase {
	unrun := func(kind string) func(*world) { return func(w *world) { w.ownShard(3, kind, 1) } }
	// elsewhere is shard 3 unrun here and failed in another run of the commit.
	elsewhere := func(path, event, branch, name, kind string) func(*world) {
		return func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.other(otherRunID, path, event, branch, name, kind)
		}
	}
	nightlyEdit := func(edit func(n *fakeRun)) func(*world) {
		return func(w *world) { w.ownShard(3, "nomachine", 1); edit(w.nightly()) }
	}
	field := func(k string, v any) func(*world) { return nightlyEdit(func(n *fakeRun) { n.run[k] = v }) }
	refused := func(name string, setup func(*world), says ...string) gateCase {
		return gateCase{name: name, setup: setup, not: map[int]string{3: lost}, says: says}
	}
	accepted := func(name, kind, result string) gateCase {
		return gateCase{name: name, setup: unrun(kind), not: map[int]string{3: result}, pass: true, stands: "3"}
	}
	notAccepted := func(name string, setup func(*world), why string) gateCase {
		return refused("no stand-in: "+name, setup, "no other run stands in", why)
	}
	release := ".github/workflows/release.yml"
	ci := ".github/workflows/ci.yml"
	return []gateCase{
		{name: "G1 its own five successes pass", pass: true},
		accepted("G2 a stood-down shard", "skipped", stoodDown),
		accepted("G3 a shard no machine took", "nomachine", lost),
		accepted("G3 a shard no machine took, read as abandoned", "nomachine", "abandoned"),
		accepted("G4 a shard cancelled before its tests ran", "notrun", lost),
		{name: "G3 a shard no machine took, carried into a later attempt", setup: func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.secondAttempt()
		}, not: map[int]string{3: "abandoned"}, attempt: 2, pass: true, stands: "3"},
		{name: "G3 every shard no machine took, carried into a later attempt", setup: func(w *world) {
			for n := 1; n <= 5; n++ {
				w.ownShard(n, "nomachine", 1)
			}
			w.secondAttempt()
		}, not: map[int]string{1: "abandoned", 2: "abandoned", 3: "abandoned", 4: "abandoned", 5: "abandoned"}, attempt: 2, pass: true, stands: "1, 2, 3, 4, 5"},
		{name: "G2 every shard stood down", setup: func(w *world) {
			for n := 1; n <= 5; n++ {
				w.ownShard(n, "skipped", 1)
			}
		}, not: map[int]string{1: stoodDown, 2: stoodDown, 3: stoodDown, 4: stoodDown, 5: stoodDown}, pass: true, stands: "1, 2, 3, 4, 5"},
		refused("G5 a shard cancelled after its tests began", unrun("began"), "after its tests began"),
		refused("G5 a shard cancelled in its plain-only tests", unrun("plainbegan"), "after its tests began"),
		refused("G5 a cancelled shard that lists no race step", unrun("norace"), "after its tests began"),
		refused("G5 a cancelled shard with a runner and no steps", unrun("nosteps"), "after its tests began"),
		refused("G6 a cancelled shard with a failed step", unrun("cancelfailed"), "it failed in this run at attempt 1"),
		{name: "G7 a shard that failed", setup: unrun("fail"), not: map[int]string{3: "failure"}, says: []string{"it failed in this run at attempt 1"}},
		{name: "G8 a shard that failed earlier and got no machine", setup: func(w *world) {
			w.ownShard(3, "fail", 1)
			w.secondAttempt()
			w.ownShard(3, "nomachine", 2)
		}, not: map[int]string{3: lost}, attempt: 2, says: []string{"it failed in this run at attempt 1"}},
		{name: "G9 a shard that failed and has since passed", setup: func(w *world) {
			w.ownShard(3, "fail", 1)
			w.secondAttempt()
			w.ownShard(3, "pass", 2)
		}, attempt: 2, pass: true},
		{name: "G10 a shard whose tests began earlier and got no machine", setup: func(w *world) {
			w.ownShard(3, "began", 1)
			w.secondAttempt()
			w.ownShard(3, "nomachine", 2)
		}, not: map[int]string{3: lost}, attempt: 2, says: []string{"after its tests began", "attempt 1"}},
		{name: "G10 tests that began before a pass hold nothing", setup: func(w *world) {
			w.ownShard(3, "began", 1)
			w.ownShard(3, "pass", 2)
			w.ownShard(3, "nomachine", 3)
		}, not: map[int]string{3: lost}, attempt: 3, pass: true, stands: "3"},
		refused("G11 a failure in a rehearsal", elsewhere(release, "workflow_dispatch", "main", "macos-suite-3 / shard", "fail"), "failed in run 52280000001 at attempt 1"),
		refused("G12 a failure in a run dispatched from another branch", elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "fail"), "failed in run 52280000001 at attempt 1"),
		refused("G12 a failure in an earlier release of the commit", elsewhere(release, "push", "main", releaseShard(3), "timeout"), "52280000001"),
		refused("G12 a cancelled shard with a failed step elsewhere", elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "cancelfailed"), "failed in run 52280000001"),
		refused("G12 an ending that cannot be read counts as a failure", elsewhere(ci, "pull_request", "topic", ciShard(3), "strange"), "52280000001"),
		refused("G12 a completed job with no ending counts as a failure", elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "noending"), "52280000001"),
		{name: "G13 a failure passed at a later attempt of its run", setup: func(w *world) {
			elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "fail")(w)
			w.runs[otherRunID].set(ciShard(3), "pass", 2)
		}, not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "G13 a failure after that pass holds", setup: func(w *world) {
			elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "pass")(w)
			w.runs[otherRunID].set(ciShard(3), "fail", 2)
		}, not: map[int]string{3: lost}, says: []string{"attempt 2"}},
		{name: "G14 a pass in a third run does not settle", setup: func(w *world) {
			elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "fail")(w)
			w.other(thirdRunID, ci, "workflow_dispatch", "topic", ciShard(3), "pass")
		}, not: map[int]string{3: lost}, says: []string{"failed in run 52280000001"}},
		{name: "G14 a failure in the accepted run's own earlier attempt is settled by its pass", setup: nightlyEdit(func(n *fakeRun) {
			n.set(ciShard(3), "fail", 1)
			n.set(ciShard(3), "pass", 2)
			n.run["run_attempt"] = 2
		}), not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "G15 the own run's success settles a failure elsewhere", setup: func(w *world) {
			w.other(otherRunID, ci, "workflow_dispatch", "topic", ciShard(2), "fail")
			w.ownShard(3, "nomachine", 1)
		}, not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "G15 an earlier own success settles a failure elsewhere", setup: func(w *world) {
			w.other(otherRunID, ci, "workflow_dispatch", "topic", ciShard(3), "fail")
			w.secondAttempt()
			w.ownShard(3, "nomachine", 2)
		}, not: map[int]string{3: lost}, attempt: 2, pass: true, stands: "3"},
		{name: "G16 no nightly run", setup: func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.listed = []int64{ownID}
		}, not: map[int]string{3: lost}, says: []string{"no other run stands in"}},

		notAccepted("a run still going", field("status", "in_progress"), "still going"),
		notAccepted("a run short of a shard", nightlyEdit(func(n *fakeRun) { n.drop(ciShard(5)) }), "shard 5"),
		notAccepted("a shard skipped", nightlyEdit(func(n *fakeRun) { n.set(ciShard(5), "skipped", 1) }), "shard 5"),
		notAccepted("a shard cancelled", nightlyEdit(func(n *fakeRun) { n.set(ciShard(5), "nomachine", 1) }), "shard 5"),
		notAccepted("a shard failed at its latest attempt", nightlyEdit(func(n *fakeRun) { n.set(ciShard(5), "fail", 2) }), "shard 5"),
		notAccepted("check (macos-latest) failed", nightlyEdit(func(n *fakeRun) { n.set("check (macos-latest)", "fail", 1) }), "check (macos-latest)"),
		notAccepted("check (macos-latest) missing", nightlyEdit(func(n *fakeRun) { n.drop("check (macos-latest)") }), "check (macos-latest)"),
		notAccepted("a job on another commit", nightlyEdit(func(n *fakeRun) { n.set(ciShard(2), "pass", 1)["head_sha"] = otherSHA }), "shard 2"),
		notAccepted("another commit", field("head_sha", otherSHA), "another commit"),
		notAccepted("another branch", field("head_branch", "topic"), "another branch"),
		notAccepted("a push", field("event", "push"), "no other run stands in"),
		notAccepted("a pull request", field("event", "pull_request"), "no other run stands in"),
		notAccepted("a merge-queue entry", field("event", "merge_group"), "no other run stands in"),
		notAccepted("another workflow", field("path", ".github/workflows/other.yml"), "no other run stands in"),
		notAccepted("a workflow named at a ref", field("path", ci+"@refs/heads/topic"), "no other run stands in"),
		notAccepted("another repository", field("repository", obj{"full_name": "someone/abcd"}), "another repository"),
		notAccepted("a fork's head", field("head_repository", obj{"full_name": "someone/abcd"}), "another repository"),
		notAccepted("a tag named like the branch", field("referenced_workflows", []obj{{
			"path": testRepo + "/.github/workflows/macos-suite.yml@" + commit, "sha": commit, "ref": "refs/tags/main"}}), "not the branch"),
		notAccepted("no word of the ref it ran on", field("referenced_workflows", []obj{}), "not shown to have run"),
		notAccepted("a suite from another commit", field("referenced_workflows", []obj{{
			"path": testRepo + "/.github/workflows/macos-suite.yml@" + otherSHA, "sha": otherSHA, "ref": "refs/heads/main"}}), "not shown to have run"),
		{name: "U a released commit that is not the run's own", setup: unrun("nomachine"), not: map[int]string{3: lost}, runCommit: otherSHA,
			says: []string{"the released commit " + commit + " is not this run's own commit", "no other run stands in"}},
		{name: "a dispatched run stands in", setup: field("event", "workflow_dispatch"), not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "a nightly run whose Linux jobs failed stands in", setup: field("conclusion", "failure"), not: map[int]string{3: lost}, pass: true, stands: "3"},

		refused("U the runs cannot be listed", func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.fail = map[string]error{"actions/runs?": errors.New("HTTP 502")}
		}, "the runs of the commit", "HTTP 502"),
		refused("U a run's jobs cannot be listed", func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.fail = map[string]error{fmt.Sprintf("runs/%d/jobs", nightlyID): errors.New("HTTP 502")}
		}, "the jobs of run 52274261206"),
		refused("U its own jobs cannot be listed", func(w *world) {
			w.fail = map[string]error{fmt.Sprintf("runs/%d/jobs", ownID): errors.New("HTTP 403")}
		}, "the jobs of run 52247055254"),
		refused("U an answer that does not parse", func(w *world) {
			w.raw = map[string]string{"actions/runs?": "<html>"}
		}, "did not parse"),
		refused("U an answer with no list", func(w *world) {
			w.raw = map[string]string{"actions/runs?": `{"message":"Server Error"}`}
		}, "holds no list"),
		refused("U a list short of its count", func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.short = fmt.Sprintf("runs/%d/jobs", nightlyID)
		}, "of 7"),
		refused("U a job with an unknown status", elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "oddstatus"), "status"),
		refused("U a failed Mac job it cannot place", elsewhere(ci, "workflow_dispatch", "topic", "a new mac job", "fail"), "a new mac job"),
		refused("U a failed Mac job of its own run it cannot place", func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.own().set("release / a new mac job", "fail", 1)
		}, "the macOS job release / a new mac job failed in this run at attempt 1"),
		{name: "U that job passed at a later attempt holds nothing", setup: func(w *world) {
			w.own().set("release / a new mac job", "fail", 1)
			w.ownShard(3, "nomachine", 2)
			w.own().set("release / a new mac job", "pass", 2)
		}, not: map[int]string{3: lost}, attempt: 2, pass: true, stands: "3"},
		refused("U a failed shard past the five", elsewhere(ci, "workflow_dispatch", "topic", ciShard(6), "fail"), "macos-suite (6)"),
		refused("U a shard missing from its own run", func(w *world) { w.own().drop(releaseShard(3)) }, "shard 3", "does not list"),
		{name: "U a listing without this attempt", setup: unrun("nomachine"), not: map[int]string{3: lost}, attempt: 2, says: []string{"does not list"}},
		refused("U a result the listing contradicts", unrun("pass"), "lists it as passed"),
		{name: "U a failure over a listing with no machine", setup: unrun("nomachine"), not: map[int]string{3: "failure"}, says: []string{"its result 'failure' does not fit", "lists it as given no machine"}},
		{name: "U a failure over a listing of a stood-down shard", setup: unrun("skipped"), not: map[int]string{3: "failure"}, says: []string{"does not fit", "lists it as skipped"}},
		{name: "U a skipped result over a listing with no machine", setup: unrun("nomachine"), not: map[int]string{3: stoodDown}, says: []string{"its result 'skipped' does not fit", "lists it as given no machine"}},
		{name: "U a cancelled result over a listing of a stood-down shard", setup: unrun("skipped"), not: map[int]string{3: lost}, says: []string{"its result 'cancelled' does not fit", "lists it as skipped"}},
		{name: "U an abandoned result over a listing of a stood-down shard", setup: unrun("skipped"), not: map[int]string{3: "abandoned"}, says: []string{"does not fit", "lists it as skipped"}},
		{name: "U an unknown result over a listing with no machine", setup: unrun("nomachine"), not: map[int]string{3: "neutral"}, says: []string{"does not fit"}},
		{name: "U a skipped result over a listing cancelled before its tests", setup: unrun("notrun"), not: map[int]string{3: stoodDown}, says: []string{"does not fit", "lists it as cancelled before its tests ran"}},
		refused("U a shard listed twice in one attempt", func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.own().jobs = append(w.own().jobs, job("release / macos-suite-3", "skipped", 1))
		}, "twice"),
		{name: "a job still running elsewhere is not a failure", setup: elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "running"), not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "a run cancelled elsewhere mid-test is not a failure", setup: elsewhere(ci, "workflow_dispatch", "topic", ciShard(3), "began"), not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "a skipped matrix on a queue entry is nothing", setup: elsewhere(ci, "merge_group", "gh-readonly-queue/main/pr-1", "macos-suite", "skipped"), not: map[int]string{3: lost}, pass: true, stands: "3"},
		{name: "P a failure on the jobs' second page is read", setup: func(w *world) {
			w.ownShard(3, "nomachine", 1)
			r := w.other(otherRunID, ci, "workflow_dispatch", "topic", "lint", "pass")
			for i := range 120 {
				r.set(fmt.Sprintf("linux %d", i), "pass", 1)["labels"] = []string{"ubuntu-latest"}
			}
			r.set(ciShard(3), "fail", 1)
		}, not: map[int]string{3: lost}, says: []string{"52280000001"}},
		{name: "P a run on the runs' second page is read", setup: func(w *world) {
			w.ownShard(3, "nomachine", 1)
			w.other(otherRunID, ci, "workflow_dispatch", "topic", ciShard(3), "fail")
			for i := range 110 {
				id := int64(53000000000 + i)
				w.add(&fakeRun{run: runObj(id, ".github/workflows/queue-sweep.yml", "merge_group", "main", commit, 1)})
			}
		}, not: map[int]string{3: lost}, says: []string{"52280000001"}},
	}
}

// TestTheGateOverEveryCase is the design's decision table: each row a recorded
// answer and the gate's verdict. A refusal names why, says what the run did not
// do and what to run next.
func TestTheGateOverEveryCase(t *testing.T) {
	for _, c := range gateCases() {
		t.Run(c.name, func(t *testing.T) {
			w := base()
			if c.setup != nil {
				c.setup(w)
			}
			a := args("gate", max(c.attempt, 1), results(c.not)...)
			if c.runCommit != "" {
				a = append(a, "-run-commit", c.runCommit)
			}
			o := runCommand(t, w, a...)
			if c.pass {
				if o.code != 0 || strings.Contains(o.out, "::error") {
					t.Fatalf("exit %d; want a pass:\n%s", o.code, o.out)
				}
				if c.stands == "" {
					if len(w.asked) != 0 {
						t.Errorf("five successes need no answer from the forge; asked %q", w.asked)
					}
					return
				}
				for _, says := range []string{
					"ci run " + strconv.FormatInt(nightlyID, 10), commit,
					"stood in for shard(s) " + c.stands + " of 5",
					"https://github.com/" + testRepo + "/actions/runs/" + strconv.FormatInt(nightlyID, 10),
				} {
					if !strings.Contains(o.out, says) || !strings.Contains(o.summary, says) {
						t.Errorf("the notice does not say %q:\n%s\nsummary:\n%s", says, o.out, o.summary)
					}
				}
				return
			}
			if o.code != 1 {
				t.Fatalf("exit %d; want a refusal:\n%s", o.code, o.out)
			}
			says := append([]string{"::error title=The macOS suite stopped this release::",
				"This attempt tags and publishes nothing", "where no tag was made yet", "gh run rerun " + strconv.FormatInt(ownID, 10)}, c.says...)
			for _, s := range says {
				if !strings.Contains(o.out, s) {
					t.Errorf("the refusal does not say %q:\n%s", s, o.out)
				}
			}
			if strings.Contains(o.out, "made no tag") {
				t.Errorf("an earlier attempt may have made the tag:\n%s", o.out)
			}
			if !strings.Contains(o.summary, "This attempt tags and publishes nothing") {
				t.Errorf("the refusal is not in the step summary:\n%s", o.summary)
			}
		})
	}
}

// The history of scheduled ci run 52496067570, carried into a release's own run:
// each row is one attempt's listing of shards 1 to 5, the passes of an earlier
// attempt listed again. Shard 1 got no machine three times (cancelled after 15
// minutes with no step) and passed at the fourth attempt, which ran it alone.
var run52496067570 = [][shardCount]string{
	{"nomachine", "nomachine", "pass", "nomachine", "nomachine"},
	{"nomachine", "nomachine", "pass", "pass", "pass"},
	{"nomachine", "pass", "pass", "pass", "pass"},
	{"pass", "pass", "pass", "pass", "pass"},
}

// A shard lost to no machine, attempt after attempt, holds nothing once it can
// be run: the passed shards count, only the lost one is named or stood in for,
// and re-running the failed jobs is enough.
func TestAShardLostThreeTimesLeavesThePassedShardsCounted(t *testing.T) {
	after := func(attempts int) *world {
		w := base()
		for a, shards := range run52496067570[:attempts] {
			for i, kind := range shards {
				w.ownShard(i+1, kind, a+1)
			}
		}
		return w
	}
	lostOne := results(map[int]string{1: "abandoned"})

	t.Run("at attempt 3 with no run to stand in, the lost shard alone stops it", func(t *testing.T) {
		w := after(3)
		w.listed = []int64{ownID}
		o := runCommand(t, w, args("gate", 3, lostOne...)...)
		again := "gh run rerun " + strconv.FormatInt(ownID, 10) + " --failed"
		if o.code != 1 || !strings.Contains(o.out, "shard 1 of 5 concluded 'abandoned'") || !strings.Contains(o.out, again) {
			t.Fatalf("exit %d; want shard 1 refused and %q:\n%s", o.code, again, o.out)
		}
		for n := 2; n <= 5; n++ {
			if strings.Contains(o.out, fmt.Sprintf("shard %d of 5", n)) {
				t.Errorf("passed shard %d is named as stopping the release:\n%s", n, o.out)
			}
		}
	})
	t.Run("at attempt 3 a run of the commit stands in for the lost shard alone", func(t *testing.T) {
		o := runCommand(t, after(3), args("gate", 3, lostOne...)...)
		if o.code != 0 || !strings.Contains(o.out, "stood in for shard(s) 1 of 5") {
			t.Fatalf("exit %d; want a pass standing in for shard 1:\n%s", o.code, o.out)
		}
	})
	t.Run("at attempt 4 the lost shard ran alone and the gate passes", func(t *testing.T) {
		w := after(4)
		o := runCommand(t, w, args("gate", 4, results(nil)...)...)
		if o.code != 0 || len(w.asked) != 0 {
			t.Fatalf("exit %d, asked %q; want a pass with nothing asked:\n%s", o.code, w.asked, o.out)
		}
	})
}

// Every result that is not success stops a release that has nothing to stand in,
// naming the shard and only that one.
func TestTheGateNamesEachShardThatStoppedIt(t *testing.T) {
	for n := 1; n <= 5; n++ {
		for _, result := range []string{"failure", "cancelled", "skipped", "abandoned", "", "neutral"} {
			w := base()
			w.listed = []int64{ownID}
			kind := map[string]string{"failure": "fail", "skipped": "skipped"}[result]
			if kind == "" {
				kind = "nomachine"
			}
			w.ownShard(n, kind, 1)
			o := runCommand(t, w, args("gate", 1, results(map[int]string{n: result})...)...)
			if o.code != 1 {
				t.Fatalf("shard %d reading %q: exit %d:\n%s", n, result, o.code, o.out)
			}
			for other := 1; other <= 5; other++ {
				names := strings.Contains(o.out, fmt.Sprintf("shard %d of 5", other))
				if names != (other == n) {
					t.Errorf("shard %d reading %q: names shard %d = %v:\n%s", n, result, other, names, o.out)
				}
			}
			// A stood-down shard stays skipped when only the failed jobs are re-run.
			again := "gh run rerun " + strconv.FormatInt(ownID, 10) + " --failed"
			if result == "skipped" {
				if strings.Contains(o.out, again) || !strings.Contains(o.out, "re-run all its jobs") {
					t.Errorf("a stood-down shard's remedy must re-run all jobs:\n%s", o.out)
				}
			} else if !strings.Contains(o.out, again) {
				t.Errorf("shard %d reading %q: the remedy is not %q:\n%s", n, result, again, o.out)
			}
		}
	}
}

// A request the forge answers with an error is tried again, and the last error
// is reported cleaned.
func TestARequestIsTriedAgain(t *testing.T) {
	dir := t.TempDir()
	// Fails once, then answers; a path holding "never" always fails.
	tried := filepath.Join(dir, "tried")
	gh := strings.Join([]string{
		"#!/bin/sh",
		`case "$4" in *never*) echo '::error::boom' >&2; exit 1 ;; esac`,
		"if [ -e '" + tried + "' ]; then echo ok; exit 0; fi",
		": >'" + tried + "'",
		"exit 1",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	get := ghGet([]time.Duration{0, 0})
	if out, err := get(context.Background(), "repos/o/r"); err != nil || string(out) != "ok\n" {
		t.Errorf("a request that failed once: %q, %v", out, err)
	}
	if _, err := get(context.Background(), "repos/o/never"); err == nil || strings.Contains(err.Error(), "::") {
		t.Errorf("a request that keeps failing: %v", err)
	}
}

// The command names the jobs, the steps and the shard count the workflows
// declare; a rename there must be seen here.
func TestTheCommandReadsTheWorkflowsAsTheyAre(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	suite, raced := read(suiteWorkflow), false
	for _, step := range strings.Split(suite, "\n      - ")[1:] {
		name, _, _ := strings.Cut(strings.TrimPrefix(step, "name: "), "\n")
		raced = raced || name == raceStep
		var runs strings.Builder
		for _, line := range strings.Split(step, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") {
				runs.WriteString(line + "\n")
			}
		}
		if strings.Contains(runs.String(), "go test ") && !strings.HasPrefix(name, testStep) {
			t.Errorf("%s step %q runs tests and is not named %q...", suiteWorkflow, name, testStep)
		}
	}
	if !raced {
		t.Errorf("%s has no step named %q", suiteWorkflow, raceStep)
	}
	release := read(".github/workflows/release.yml")
	for n := 1; n <= shardCount+1; n++ {
		if has := strings.Contains(release, fmt.Sprintf("\n  macos-suite-%d:\n", n)); has != (n <= shardCount) {
			t.Errorf("release.yml defines macos-suite-%d = %v", n, has)
		}
	}
	ci := read(ciWorkflow)
	var matrix []string
	for n := 1; n <= shardCount; n++ {
		matrix = append(matrix, strconv.Itoa(n))
	}
	if !strings.Contains(ci, "shard: ["+strings.Join(matrix, ", ")+"]\n") {
		t.Errorf("%s's macOS matrix is not %d shards", ciWorkflow, shardCount)
	}
	if !strings.Contains(ci, "name: "+checkJob+"\n") {
		t.Errorf("%s has no job named %q", ciWorkflow, checkJob)
	}
}

// TestTheAskingJob: which shards stand down. It never fails the run: an answer it
// cannot read leaves every shard running, and says why.
func TestTheAskingJob(t *testing.T) {
	all := []int{1, 2, 3, 4, 5}
	for _, c := range []struct {
		name    string
		setup   func(w *world)
		attempt int
		down    []int
		says    string
		// runCommit is the run's own commit, where it is not the released one.
		runCommit string
	}{
		{name: "K1 a nightly run of the commit", down: all, says: "ci run 52274261206"},
		{name: "K2 a released commit that is not the run's own", runCommit: otherSHA, says: "is not this run's own commit"},
		{name: "K2 no run of the commit", setup: func(w *world) { w.listed = []int64{ownID} }, says: "no other run stands in"},
		{name: "K2 a nightly run still going", setup: func(w *world) { w.nightly().run["status"] = "queued" }, says: "still going"},
		{name: "K3 a shard with a failure not yet settled", setup: func(w *world) {
			w.other(otherRunID, ".github/workflows/ci.yml", "workflow_dispatch", "topic", ciShard(3), "fail")
		}, down: []int{1, 2, 4, 5}, says: "shard 3 of 5 runs"},
		{name: "K3 a failed Mac job it cannot place", setup: func(w *world) {
			w.other(otherRunID, ".github/workflows/ci.yml", "workflow_dispatch", "topic", "a new mac job", "fail")
		}, says: "a new mac job"},
		{name: "K4 its own earlier attempt failed a shard", setup: func(w *world) {
			w.ownShard(2, "fail", 1)
		}, attempt: 2, down: []int{1, 3, 4, 5}, says: "shard 2 of 5 runs"},
		{name: "K4 its own earlier attempt cancelled a shard's tests", setup: func(w *world) {
			w.ownShard(4, "began", 1)
		}, attempt: 2, down: []int{1, 2, 3, 5}, says: "shard 4 of 5 runs"},
		{name: "K1 its own shard carried with no machine", setup: func(w *world) {
			w.own().set(releaseShard(5), "nomachine", 1)
			w.own().set(releaseShard(5), "carried", 2)
		}, attempt: 3, down: all},
		{name: "K3 a failed Mac job of its own run it cannot place", setup: func(w *world) {
			w.own().set("release / a new mac job", "fail", 1)
		}, attempt: 2, says: "release / a new mac job failed in this run"},
		{name: "a run that lists no job of its own yet", setup: func(w *world) { w.own().jobs = nil }, down: all},
		{name: "K5 the forge cannot be read", setup: func(w *world) {
			w.fail = map[string]error{"actions/runs": errors.New("HTTP 502")}
		}, says: "HTTP 502"},
		{name: "K5 one run's jobs cannot be read", setup: func(w *world) {
			w.other(otherRunID, ".github/workflows/ci.yml", "workflow_dispatch", "topic", ciShard(3), "pass")
			w.fail = map[string]error{fmt.Sprintf("runs/%d/jobs", otherRunID): errors.New("HTTP 502")}
		}, says: "every shard runs"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := base()
			// At the asking job's first attempt no shard of its run is listed yet.
			for n := 1; n <= 5; n++ {
				w.own().drop(releaseShard(n))
			}
			if c.setup != nil {
				c.setup(w)
			}
			a := args("ask", max(c.attempt, 1))
			if c.runCommit != "" {
				a = append(a, "-run-commit", c.runCommit)
			}
			o := runCommand(t, w, a...)
			if o.code != 0 {
				t.Fatalf("exit %d; the asking job never fails the run:\n%s", o.code, o.out)
			}
			var want strings.Builder
			for n := 1; n <= 5; n++ {
				say := "run"
				if slices.Contains(c.down, n) {
					say = "stand-down"
				}
				fmt.Fprintf(&want, "shard_%d=%s\n", n, say)
			}
			if o.outputs != want.String() {
				t.Errorf("outputs:\n%swant:\n%s\n%s", o.outputs, want.String(), o.out)
			}
			if !strings.Contains(o.out, c.says) {
				t.Errorf("it does not say %q:\n%s", c.says, o.out)
			}
		})
	}
}

// A call the workflow did not write stops before anything is asked: each value
// that reaches a request is held to its shape.
func TestAWrongCallAsksNothing(t *testing.T) {
	good := args("gate", 1, results(map[int]string{3: lost})...)
	with := func(flag, value string) []string {
		a := slices.Clone(good)
		a[slices.Index(a, flag)+1] = value
		return a
	}
	for name, a := range map[string][]string{
		"no verb":               {},
		"another verb":          {"explain"},
		"a repository with a ?": with("-repo", "intentdriven/abcd?x=1"),
		"a repository with ..":  with("-repo", "../.."),
		"a short commit":        with("-commit", "0bc12bb"),
		"a short run commit":    with("-run-commit", "0bc12bb"),
		"no run commit":         slices.Delete(slices.Clone(good), slices.Index(good, "-run-commit"), slices.Index(good, "-run-commit")+2),
		"an empty branch":       with("-branch", ""),
		"a run id of zero":      with("-run-id", "0"),
		"a run id with a path":  with("-run-id", "1/cancel"),
		"an attempt of zero":    with("-run-attempt", "0"),
		"four results":          with("-results", "success,success,success,success"),
		"six results":           with("-results", "success,success,success,success,success,success"),
		"an argument left over": append(slices.Clone(good), "more"),
	} {
		t.Run(name, func(t *testing.T) {
			w := base()
			o := runCommand(t, w, a...)
			if o.code != 2 || len(w.asked) != 0 {
				t.Errorf("exit %d, asked %q; want 2 and nothing asked:\n%s", o.code, w.asked, o.out)
			}
		})
	}
}

// What the forge says is data: a job's name reaches the log cleaned and bounded,
// so it can start no workflow command.
func TestAForgeNameIsPrintedCleaned(t *testing.T) {
	w := base()
	w.ownShard(3, "nomachine", 1)
	name := "x\n::add-mask::y%0A" + strings.Repeat("z", 500)
	w.other(otherRunID, ".github/workflows/ci.yml", "workflow_dispatch", "topic", name, "fail")
	o := runCommand(t, w, args("gate", 1, results(map[int]string{3: lost})...)...)
	if o.code != 1 {
		t.Fatalf("exit %d:\n%s", o.code, o.out)
	}
	if strings.Contains(o.out, "::add-mask") || strings.Contains(o.out, "%0A") || strings.Contains(o.out, strings.Repeat("z", 100)) {
		t.Errorf("the job's name reached the log as written:\n%s", o.out)
	}
	for _, line := range strings.Split(strings.TrimSpace(o.out), "\n") {
		if strings.HasPrefix(line, "::") && !strings.HasPrefix(line, "::error title=") && !strings.HasPrefix(line, "::notice title=") {
			t.Errorf("a line the command did not mean as a workflow command: %q", line)
		}
	}
}
