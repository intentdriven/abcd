package main

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// verdict is how one job ended.
type verdict int

const (
	running    verdict = iota // not completed
	passed                    // success
	skipped                   // stood down, or not run on this event
	noMachine                 // cancelled before any runner took it
	notRun                    // cancelled with every test step skipped
	testsBegan                // cancelled, and nothing shows its tests did not run
	failed                    // a failed step, or any other ending
)

// The steps of macos-suite.yml a shard's verdict is read from: the race step
// every shard has, and the prefix of every step that runs tests.
const (
	raceStep = "Test (race, this shard)"
	testStep = "Test "
)

var pendingStatuses = []string{"requested", "queued", "pending", "waiting", "in_progress"}

// shardName is a macOS shard's job: ci.yml's matrix, release.yml's job called by
// auto-release or run by itself. Without " / shard" it is the calling job alone,
// which is how a skipped one is listed.
var shardName = regexp.MustCompile(`^(?:macos-suite \(([0-9]+)\)|(?:release / )?macos-suite-([0-9]+))(?: / shard)?$`)

// shardOf is the shard a job's name is of, 0 where it is none of the five.
func shardOf(name string) int {
	m := shardName.FindStringSubmatch(name)
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1] + m[2])
	if err != nil || n < 1 || n > shardCount {
		return 0
	}
	return n
}

// macJob reports whether a job is of the macOS suite or asked for a macOS runner.
func macJob(j forgeJob) bool {
	return shardName.MatchString(j.Name) || j.Name == "macos-suite" ||
		slices.ContainsFunc(j.Labels, func(l string) bool { return strings.HasPrefix(strings.ToLower(l), "macos") })
}

// classify reads how a job ended. An ending it does not know is a failure, and a
// status it does not know is an error.
func classify(j forgeJob) (verdict, error) {
	if j.Status != "completed" {
		if !slices.Contains(pendingStatuses, j.Status) {
			return 0, fmt.Errorf("job %d carries a status this command does not know", j.ID)
		}
		return running, nil
	}
	switch j.Conclusion {
	case "success":
		return passed, nil
	case "skipped":
		return skipped, nil
	case "cancelled":
	default:
		return failed, nil
	}
	raced, ran := false, false
	for _, s := range j.Steps {
		if s.Conclusion == "failure" || s.Conclusion == "timed_out" {
			return failed, nil
		}
		if strings.HasPrefix(s.Name, testStep) {
			raced = raced || s.Name == raceStep
			ran = ran || s.Conclusion != "skipped"
		}
	}
	switch {
	// A job no runner took lists runner_id 0 and no step, and a later attempt
	// that carries it lists it again with runner_id null. A job a runner took
	// keeps its runner's id and its steps in every later listing.
	case len(j.Steps) == 0 && (j.RunnerID == nil || *j.RunnerID == 0):
		return noMachine, nil
	case raced && !ran:
		return notRun, nil
	}
	return testsBegan, nil
}

// attempt is one job's ending at one attempt.
type attempt struct {
	n int
	v verdict
}

// jobKey is what a run's Mac job is settled by: its shard, or for one that is
// none of the five, its name.
type jobKey struct {
	shard int
	name  string
}

// history is one run's Mac jobs, each at every attempt the run lists.
type history struct {
	run  int64
	jobs map[jobKey][]attempt
}

func historyOf(run int64, jobs []forgeJob) (history, error) {
	h := history{run: run, jobs: map[jobKey][]attempt{}}
	for _, j := range jobs {
		if !macJob(j) {
			continue
		}
		v, err := classify(j)
		if err != nil {
			return h, fmt.Errorf("run %d: %w", run, err)
		}
		if j.Attempt <= 0 {
			return h, fmt.Errorf("run %d lists a job with no attempt", run)
		}
		key := jobKey{}
		if key.shard = shardOf(j.Name); key.shard == 0 {
			key.name = j.Name
		} else if slices.ContainsFunc(h.jobs[key], func(a attempt) bool { return a.n == j.Attempt }) {
			return h, fmt.Errorf("run %d lists shard %d twice at attempt %d", run, key.shard, j.Attempt)
		}
		h.jobs[key] = append(h.jobs[key], attempt{n: j.Attempt, v: v})
	}
	return h, nil
}

// keys are the run's Mac jobs in one order, so a refusal reads the same way.
func (h history) keys() []jobKey {
	return slices.SortedFunc(maps.Keys(h.jobs), func(a, b jobKey) int {
		return cmp.Or(cmp.Compare(a.shard, b.shard), cmp.Compare(a.name, b.name))
	})
}

// latest is the latest attempt that ended in v, 0 where none did.
func latest(at []attempt, v verdict) int {
	n := 0
	for _, a := range at {
		if a.v == v {
			n = max(n, a.n)
		}
	}
	return n
}

// unsettled is the attempt of a failure no later attempt of the same run has
// passed, 0 where there is none.
func unsettled(at []attempt) int {
	if f := latest(at, failed); f > latest(at, passed) {
		return f
	}
	return 0
}

// facts is what the forge said of one commit.
type facts struct {
	c      call
	own    history
	others []history
	// accepted is the newest run that may stand in, nil where none may, and
	// refused says why each candidate may not.
	accepted *forgeRun
	refused  []string
}

// foreign says why nothing stands in for a released commit that is not the run's
// own, "" where they are one. The forge lists a run under its own commit, so a
// failure in a run that tested the released commit from a later one would not be
// found.
func (c call) foreign() string {
	if c.commit == c.runCommit {
		return ""
	}
	return fmt.Sprintf("the released commit %s is not this run's own commit %s, so no other run stands in and every shard has to pass in this run: "+
		"a failure in a run like this one is listed under the run's commit, where it would not be found", c.commit, c.runCommit)
}

// read asks for the commit's runs, and for the jobs of each and of the release's
// own run. Any one it cannot read is an error: a failure it did not see would
// otherwise read as none.
func read(ctx context.Context, c call, get getter) (*facts, error) {
	base := "repos/" + c.repo + "/actions/runs"
	jobsOf := func(id int64) ([]forgeJob, history, error) {
		jobs, err := list(ctx, get, fmt.Sprintf("%s/%d/jobs?filter=all", base, id), "jobs", func(j forgeJob) int64 { return j.ID })
		if err != nil {
			return nil, history{}, fmt.Errorf("the jobs of run %d: %w", id, err)
		}
		h, err := historyOf(id, jobs)
		return jobs, h, err
	}
	runs, err := list(ctx, get, base+"?head_sha="+c.commit, "workflow_runs", func(r forgeRun) int64 { return r.ID })
	if err != nil {
		return nil, fmt.Errorf("the runs of the commit: %w", err)
	}
	f := &facts{c: c}
	if _, f.own, err = jobsOf(c.runID); err != nil {
		return nil, err
	}
	slices.SortFunc(runs, func(a, b forgeRun) int { return cmp.Compare(b.ID, a.ID) })
	for _, r := range runs {
		if r.ID == c.runID {
			continue
		}
		jobs, h, err := jobsOf(r.ID)
		if err != nil {
			return nil, err
		}
		f.others = append(f.others, h)
		if r.Path != ciWorkflow || !slices.Contains(acceptedEvents, r.Event) {
			continue
		}
		if why := notAccepted(c, r, jobs); why != "" {
			f.refused = append(f.refused, fmt.Sprintf("ci run %d %s", r.ID, why))
		} else if f.accepted == nil {
			f.accepted = &r
		}
	}
	return f, nil
}

// notAccepted is why a ci run of the schedule or a dispatch may not stand in, ""
// where it may.
func notAccepted(c call, r forgeRun, jobs []forgeJob) string {
	switch {
	case r.Repository.FullName != c.repo || r.HeadRepository.FullName != c.repo:
		return "is of another repository"
	case r.HeadBranch != c.branch:
		return "ran on another branch"
	case r.HeadSHA != c.commit:
		return "ran on another commit"
	case r.Status != "completed":
		return "is still going"
	}
	// A tag of the branch's name has the same head_branch.
	onBranch := false
	for _, w := range r.Referenced {
		if w.Path != c.repo+"/"+suiteWorkflow+"@"+c.commit {
			continue
		}
		if w.SHA != c.commit || w.Ref != "refs/heads/"+c.branch {
			return "ran on a ref that is not the branch"
		}
		onBranch = true
	}
	if !onBranch {
		return "is not shown to have run this commit's suite on the branch, so it may not be the branch's run"
	}
	want := []string{checkJob}
	for n := 1; n <= shardCount; n++ {
		want = append(want, fmt.Sprintf("macos-suite (%d) / shard", n))
	}
	for i, name := range want {
		var last *forgeJob
		for _, j := range jobs {
			if j.Name == name && (last == nil || j.Attempt > last.Attempt) {
				last = &j
			}
		}
		if last == nil || last.Status != "completed" || last.Conclusion != "success" || last.HeadSHA != c.commit {
			what := checkJob
			if i > 0 {
				what = fmt.Sprintf("shard %d", i)
			}
			return "has no success of " + what + " on this commit at its latest attempt"
		}
	}
	return ""
}

// holds is why no other run may stand in for shard n, "" where one may. results
// are this run's, nil while it is asking.
func (f *facts) holds(n int, results []string) string {
	key := jobKey{shard: n}
	if at := unsettled(f.own.jobs[key]); at != 0 {
		return fmt.Sprintf("it failed in this run at attempt %d and has not passed since, and only a pass of it here settles that", at)
	}
	ownPassed := func(k jobKey) bool {
		return latest(f.own.jobs[k], passed) != 0
	}
	// A failed Mac job that is none of the five could be any of them, in this
	// run as in another.
	for _, k := range f.own.keys() {
		if k.shard != 0 {
			continue
		}
		if a := unsettled(f.own.jobs[k]); a != 0 {
			return fmt.Sprintf("the macOS job %s failed in this run at attempt %d and has not passed since", clean(k.name), a)
		}
	}
	for _, h := range f.others {
		for _, k := range h.keys() {
			// A shard's failure holds that shard; a failed Mac job that is none of
			// the five could be any of them.
			if k.shard != n && k.shard != 0 {
				continue
			}
			if a := unsettled(h.jobs[k]); a != 0 && !(k.shard != 0 && ownPassed(k)) {
				what := "it"
				if k.shard == 0 {
					what = "the macOS job " + clean(k.name)
				}
				return fmt.Sprintf("%s failed in run %d at attempt %d, and neither a later attempt of that run nor this run has passed it", what, h.run, a)
			}
		}
	}
	if began := latest(f.own.jobs[key], testsBegan); began > latest(f.own.jobs[key], passed) {
		return fmt.Sprintf("it was cancelled after its tests began, at attempt %d, so it has to run", began)
	}
	if results == nil {
		return ""
	}
	// The gate: this attempt's own listing says what became of the shard, and the
	// result the jobs that need it read has to fit that.
	now := slices.IndexFunc(f.own.jobs[key], func(a attempt) bool { return a.n == f.c.attempt })
	if now < 0 {
		return "this run's list of jobs does not list it at this attempt"
	}
	v, result := f.own.jobs[key][now].v, results[n-1]
	switch {
	case v == skipped && result == "skipped":
		return ""
	// abandoned is what a shard no machine took reads as.
	case (v == noMachine || v == notRun) && (result == "cancelled" || result == "abandoned"):
		return ""
	}
	return fmt.Sprintf("its result '%s' does not fit this run's list of jobs, which lists it as %s", clean(result), listed[v])
}

// listed is how a refusal words what the listing says of a shard.
var listed = map[verdict]string{
	running:    "still running",
	passed:     "passed",
	skipped:    "skipped",
	noMachine:  "given no machine",
	notRun:     "cancelled before its tests ran",
	testsBegan: "cancelled after its tests began",
	failed:     "failed",
}

// noStandIn says why no run stands in.
func (f *facts) noStandIn() string {
	why := fmt.Sprintf("no other run stands in: no ci run of the schedule or a dispatch on %s has passed all %d shards and %s on commit %s",
		clean(f.c.branch), shardCount, checkJob, f.c.commit)
	if len(f.refused) == 0 {
		return why
	}
	return why + " (" + strings.Join(f.refused[:min(len(f.refused), 3)], "; ") + ")"
}
