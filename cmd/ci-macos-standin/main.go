// Command ci-macos-standin reads whether a macOS suite that passed on exactly
// the commit a release tags may stand in for shards of the release's own run
// that could not run (iss-2612170911516772).
//
// release.yml builds it from the released commit and calls it twice. The job
// before the shards runs
//
//	ci-macos-standin ask -repo "$GITHUB_REPOSITORY" -commit "$COMMIT" \
//		-run-commit "$GITHUB_SHA" -branch "$DEFAULT_BRANCH" \
//		-run-id "$GITHUB_RUN_ID" -run-attempt "$GITHUB_RUN_ATTEMPT"
//
// which writes shard_1 to shard_5 to the step's outputs, each stand-down or run.
// macos-gate runs the same with `gate` and -results, the five needs results in
// shard order. The gate asks the forge again: it takes nothing from the asking
// job.
//
// A run stands in when it is a run of .github/workflows/ci.yml in this
// repository, started by the schedule or by hand on the default branch, of the
// released commit, completed, whose five macOS shards and check (macos-latest)
// each concluded success at their latest attempt. It stands in only for a shard
// that stood down, got no machine, or was cancelled before its tests ran. A shard
// that failed, in any run of this repository on the commit, holds the release
// until that shard passes at a later attempt of the run it failed in, or in the
// release's own run: a pass in a third run settles nothing.
//
// Nothing stands in for a released commit that is not the run's own, since the
// forge lists a run under its own commit and a failure in a run that tested the
// released commit from a later one would not be found.
//
// Both requests are GET, through gh with the job's actions: read token: the runs
// of the commit, and the jobs of each at every attempt, every page. What the
// forge answers is data: compared with fixed words, printed cleaned and bounded,
// never put into a request but as a run's number. An answer it cannot read, page
// to its end or recognise is never a pass.
//
// It is developer tooling of abcd's own release, never part of one.
//
// Exit codes: 0 the gate passes, or, for ask, the outputs are written (every
// shard runs where an answer cannot be read); 1 the gate refuses; 2 a wrong call.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// shardCount is the macOS suite's shards, the ones release.yml and ci.yml
	// declare; a lint test holds the two to it.
	shardCount = 5

	ciWorkflow    = ".github/workflows/ci.yml"
	suiteWorkflow = ".github/workflows/macos-suite.yml"
	checkJob      = "check (macos-latest)"
)

// acceptedEvents are the events whose ci runs may stand in.
var acceptedEvents = []string{"schedule", "workflow_dispatch"}

// env is what the command reads and writes besides its arguments.
type env struct {
	get                     getter
	stdout                  io.Writer
	outputFile, summaryFile string
}

type call struct {
	verb, repo, commit, branch string
	runCommit                  string
	runID                      int64
	attempt                    int
	results                    []string
}

var (
	repoRe   = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*/[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)
	commitRe = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
)

func parse(args []string) (call, error) {
	var c call
	if len(args) == 0 || (args[0] != "ask" && args[0] != "gate") {
		return c, fmt.Errorf("the first argument is ask or gate")
	}
	c.verb = args[0]
	fs := flag.NewFlagSet(c.verb, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var runID, attempt, results string
	fs.StringVar(&c.repo, "repo", "", "")
	fs.StringVar(&c.commit, "commit", "", "")
	fs.StringVar(&c.runCommit, "run-commit", "", "")
	fs.StringVar(&c.branch, "branch", "", "")
	fs.StringVar(&runID, "run-id", "", "")
	fs.StringVar(&attempt, "run-attempt", "", "")
	if c.verb == "gate" {
		fs.StringVar(&results, "results", "", "")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return c, err
	}
	var err error
	switch {
	case fs.NArg() != 0:
		return c, fmt.Errorf("an argument is left over")
	case !repoRe.MatchString(c.repo):
		return c, fmt.Errorf("-repo is not owner/name")
	case !commitRe.MatchString(c.commit):
		return c, fmt.Errorf("-commit is not a full commit sha")
	case !commitRe.MatchString(c.runCommit):
		return c, fmt.Errorf("-run-commit is not a full commit sha")
	case c.branch == "":
		return c, fmt.Errorf("-branch names no branch")
	}
	if c.runID, err = strconv.ParseInt(runID, 10, 64); err != nil || c.runID <= 0 {
		return c, fmt.Errorf("-run-id is not a run's number")
	}
	if c.attempt, err = strconv.Atoi(attempt); err != nil || c.attempt <= 0 {
		return c, fmt.Errorf("-run-attempt is not an attempt's number")
	}
	if c.verb == "gate" {
		if c.results = strings.Split(results, ","); len(c.results) != shardCount {
			return c, fmt.Errorf("-results holds %d results, not %d", len(c.results), shardCount)
		}
	}
	return c, nil
}

func command(ctx context.Context, args []string, e env) int {
	c, err := parse(args)
	if err != nil {
		fmt.Fprintf(e.stdout, "ci-macos-standin: %s\n", clean(err.Error()))
		return 2
	}
	if c.verb == "ask" {
		return ask(ctx, c, e)
	}
	return gate(ctx, c, e)
}

// ask decides which shards stand down.
func ask(ctx context.Context, c call, e env) int {
	var outputs, lines []string
	var f *facts
	var err error
	foreign := c.foreign()
	if foreign == "" {
		f, err = read(ctx, c, e.get)
	}
	for n := 1; n <= shardCount; n++ {
		say := "run"
		if foreign == "" && err == nil {
			if why := f.holds(n, c.results); why != "" {
				lines = append(lines, fmt.Sprintf("shard %d of %d runs: %s", n, shardCount, why))
			} else if f.accepted != nil {
				say = "stand-down"
			}
		}
		outputs = append(outputs, fmt.Sprintf("shard_%d=%s", n, say))
	}
	switch {
	case foreign != "":
		lines = []string{"every shard runs: " + foreign}
	case err != nil:
		lines = []string{fmt.Sprintf("every shard runs, since the forge's answer could not be read: %v", err)}
	case f.accepted == nil:
		lines = append(lines, "every shard runs: "+f.noStandIn())
	default:
		lines = append(lines, fmt.Sprintf("ci run %d (%s) passed all %d shards on %s; the shards it may stand in for stand down",
			f.accepted.ID, runPage(c.repo, f.accepted.ID), shardCount, c.commit))
	}
	for _, l := range lines {
		fmt.Fprintf(e.stdout, "::notice title=macOS stand-in::%s\n", l)
	}
	if err := appendTo(e.outputFile, strings.Join(outputs, "\n")+"\n"); err != nil {
		fmt.Fprintf(e.stdout, "ci-macos-standin: the outputs could not be written, so every shard runs: %s\n", clean(err.Error()))
	}
	return 0
}

// gate passes when each shard passed in this run or another run stands in for it.
func gate(ctx context.Context, c call, e env) int {
	var open []int
	for i, r := range c.results {
		fmt.Fprintf(e.stdout, "macOS shard %d concluded '%s'\n", i+1, clean(r))
		if r != "success" {
			open = append(open, i+1)
		}
	}
	// Five successes of this run settle every failure of these shards, so
	// nothing is asked and no forge outage can hold them back.
	if len(open) == 0 {
		fmt.Fprintln(e.stdout, "every macOS shard of this run passed")
		return 0
	}
	var f *facts
	var err error
	foreign := c.foreign()
	if foreign == "" {
		f, err = read(ctx, c, e.get)
	}
	var stopped []string
	var down []string
	rerunAll := false
	for _, n := range open {
		result := clean(c.results[n-1])
		var why string
		switch {
		case foreign != "":
			why = foreign
		case err != nil:
			why = fmt.Sprintf("the forge's answer could not be read, so no other run stands in: %v", err)
		default:
			if why = f.holds(n, c.results); why == "" && f.accepted == nil {
				why = f.noStandIn()
			}
		}
		if why == "" {
			down = append(down, strconv.Itoa(n))
			continue
		}
		rerunAll = rerunAll || c.results[n-1] == "skipped"
		stopped = append(stopped, fmt.Sprintf("shard %d of %d concluded '%s': %s. ", n, shardCount, result, why))
	}
	if len(stopped) == 0 {
		msg := fmt.Sprintf("Accepted ci run %d (%s) of commit %s: it stood in for shard(s) %s of %d.",
			f.accepted.ID, runPage(c.repo, f.accepted.ID), c.commit, strings.Join(down, ", "), shardCount)
		report(e, "notice", "Another run stands in for macOS shards", msg)
		return 0
	}
	remedy := fmt.Sprintf("The remedy is to re-run the failed jobs of this run: gh run rerun %d --failed.", c.runID)
	if rerunAll {
		// Re-running the failed jobs leaves a skipped shard skipped.
		remedy = fmt.Sprintf("A shard that stood down stays skipped when only the failed jobs are re-run, so re-run all its jobs: gh run rerun %d.", c.runID)
	}
	report(e, "error", "The macOS suite stopped this release", strings.Join(stopped, "")+
		"This attempt tags and publishes nothing, and what an earlier attempt of this run made stays. "+remedy+
		" If a test fails again, land its fix: where no tag was made yet, the push that lands it starts the release again.")
	return 1
}

// report writes one workflow annotation and the step summary's copy of it.
func report(e env, level, title, msg string) {
	fmt.Fprintf(e.stdout, "::%s title=%s::%s\n", level, title, msg)
	if err := appendTo(e.summaryFile, fmt.Sprintf("### %s\n\n%s\n", title, msg)); err != nil {
		fmt.Fprintf(e.stdout, "ci-macos-standin: the step summary could not be written: %s\n", clean(err.Error()))
	}
}

func appendTo(path, text string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func runPage(repo string, id int64) string {
	return fmt.Sprintf("https://github.com/%s/actions/runs/%d", repo, id)
}

var unsafe = regexp.MustCompile(`[^A-Za-z0-9 ._,()/-]`)

// maxPrinted bounds a value of the forge's in a line.
const maxPrinted = 80

// clean is a value of the forge's as a line may carry it: nothing that could end
// the line or start a workflow command, and no longer than maxPrinted.
func clean(s string) string {
	s = unsafe.ReplaceAllString(s, "?")
	if len(s) > maxPrinted {
		s = s[:maxPrinted] + "..."
	}
	return s
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	code := command(ctx, slices.Clone(os.Args[1:]), env{
		get:         ghGet(retryWaits),
		stdout:      os.Stdout,
		outputFile:  os.Getenv("GITHUB_OUTPUT"),
		summaryFile: os.Getenv("GITHUB_STEP_SUMMARY"),
	})
	cancel()
	os.Exit(code)
}
