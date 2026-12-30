// Command ci-race-times fails a CI job whose race tests became much slower
// (iss-2612281623599846). One change took internal/core/checklist from 103 to
// 3015 seconds and merged: a run that passes says nothing about its times, and
// the next ones met the job's cap.
//
// ci.yml's two Linux test jobs keep what their race step's go test printed, and
// the step after it runs
//
//	go run ./cmd/ci-race-times -job ubuntu-suite -log "$RUNNER_TEMP/race-times.log" \
//		-ran "$RACE_OUTCOME" -run-id "$GITHUB_RUN_ID"
//
// which compares each package's time with the job's line for it in the committed
// reference, .github/race-times.txt. A package on several lines of the log is
// summed. A package run as several test processes (internal/testshard) prints
// go test's one line, the time of the whole run.
//
// Runners differ in speed, so each time is first divided by the run's ratio: the
// median of measured over reference across the packages both name whose reference
// is at least bulkSeconds, where the job has bulkPackages of them. A job with
// fewer, as ubuntu-loop-race with its one package, is compared as measured. A
// package is too slow when it is then more than factor times its reference and
// more than moreSeconds above it. The reference never follows a run, so changes
// that each add less than that fail once the total passes it.
//
// A person or a session does not re-arm a merge-queue entry that leaves on a
// finding: the slowing is repaired, or the package's line raised in the same
// change with its reason. A reference or log that cannot be read names no
// package, and is likewise repaired, not re-armed by hand. The build loop and
// drain still arm such an entry again, at most three times at one head, as
// itd-2611141610201875 says (dcn-2612281846047411).
//
// It reads two files and writes to standard output: no network, no token. It is
// developer tooling, never part of a release.
//
// Exit codes: 0 no package too slow or missing, or, with -ran saying the race
// step did not pass, nothing compared (that step's own result stands); 1 a
// package too slow, or on one side alone; 2 nothing could be compared: a wrong
// call, or a reference or log it cannot read.
package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	suiteJob = "ubuntu-suite"
	loopJob  = "ubuntu-loop-race"
	// modulePrefix starts every package of this module in go test's output, and
	// the reference leaves it out.
	modulePrefix  = "github.com/intentdriven/abcd/"
	referencePath = ".github/race-times.txt"

	factor      = 3.0
	moreSeconds = 300.0

	// Packages shorter than this are mostly start-up, so their ratios say little
	// about the runner, and a median of fewer than bulkPackages ratios could be
	// the slowed package's own.
	bulkSeconds  = 30.0
	bulkPackages = 5
)

var (
	// packagePath holds a package to characters that cannot start a workflow
	// command or break a line where a finding prints it.
	packagePath = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)
	goTestTime  = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?s$`)
	digits      = regexp.MustCompile(`^[0-9]+$`)
)

// figure is one package's line of the reference.
type figure struct {
	seconds float64
	line    int
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ci-race-times", flag.ContinueOnError)
	fs.SetOutput(stderr)
	job := fs.String("job", "", "the job whose lines of the reference apply: "+suiteJob+" or "+loopJob)
	logPath := fs.String("log", "", "the file holding what the race step's go test printed")
	refPath := fs.String("reference", referencePath, "the reference file")
	ran := fs.String("ran", "", "the race step's outcome: success, failure, cancelled or skipped")
	runID := fs.String("run-id", "", "this run's id, named in a finding")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	refuse := func(format string, a ...any) int {
		fmt.Fprintf(stdout, "::error title=race times::"+format+"\n", a...)
		return 2
	}
	if fs.NArg() != 0 || (*job != suiteJob && *job != loopJob) {
		return refuse("usage: ci-race-times -job %s|%s -log <file> -ran <outcome> [-reference <file>] [-run-id <id>]", suiteJob, loopJob)
	}
	switch *ran {
	case "success":
	case "failure", "cancelled", "skipped":
		// A pull request skips the race step, and a failed one has said why.
		fmt.Fprintf(stdout, "race times: the race step's outcome is %s, so nothing was compared\n", *ran)
		return 0
	default:
		return refuse("-ran is %q, not a step's outcome, so whether the race tests passed is unknown", *ran)
	}
	ref, last, err := readReference(*refPath, *job)
	if err != nil {
		return refuse("%v", err)
	}
	measured, err := readLog(*logPath)
	if err != nil {
		return refuse("%v", err)
	}
	this := "this run"
	if digits.MatchString(*runID) {
		this = "run " + *runID
	}
	return compare(stdout, *job, *refPath, this, ref, last, measured)
}

// readReference reads job's figures from the reference, and the number of the
// last line holding one. Every line of the file is checked, the other job's too,
// and a job with no figure is an error.
func readReference(path, job string) (map[string]figure, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("the reference cannot be read: %v", err)
	}
	figures, last, seen := map[string]figure{}, 0, map[string]bool{}
	for i, line := range strings.Split(string(data), "\n") {
		n := i + 1
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		bad := func(why string) error {
			return fmt.Errorf("the reference cannot be read: line %d of %s %s; a line is <job> <package> <seconds>", n, path, why)
		}
		if len(f) != 3 {
			return nil, 0, bad("does not hold three words")
		}
		if f[0] != suiteJob && f[0] != loopJob {
			return nil, 0, bad("names no job this command knows")
		}
		if !packagePath.MatchString(f[1]) {
			return nil, 0, bad("names no package path")
		}
		s, err := strconv.ParseFloat(f[2], 64)
		if err != nil || math.IsNaN(s) || math.IsInf(s, 0) || s <= 0 {
			return nil, 0, bad("holds no number of seconds above zero")
		}
		if seen[f[0]+" "+f[1]] {
			return nil, 0, bad("names a package a second time")
		}
		seen[f[0]+" "+f[1]] = true
		if f[0] == job {
			figures[f[1]], last = figure{seconds: s, line: n}, n
		}
	}
	if len(figures) == 0 {
		return nil, 0, fmt.Errorf("the reference %s holds no figure for job %s", path, job)
	}
	return figures, last, nil
}

// readLog reads each package's seconds from what a passing go test printed: its
// "ok" lines, summed by package. A failed package, or a time that cannot be
// read, is an error, as is a log with no time at all.
func readLog(path string) (map[string]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("the race log cannot be read: %v", err)
	}
	times := map[string]float64{}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || (!strings.HasPrefix(line, "ok  \t") && !strings.HasPrefix(line, "FAIL\t")) {
			continue
		}
		pkg, mine := strings.CutPrefix(f[1], modulePrefix)
		if !mine || !packagePath.MatchString(pkg) {
			continue
		}
		if f[0] == "FAIL" {
			return nil, fmt.Errorf("the race log reports %s as failed, so it is not a passing run's", pkg)
		}
		if len(f) < 3 || !goTestTime.MatchString(f[2]) {
			return nil, fmt.Errorf("the race log gives no time for %s", pkg)
		}
		s, err := strconv.ParseFloat(strings.TrimSuffix(f[2], "s"), 64)
		if err != nil {
			return nil, fmt.Errorf("the race log gives no time for %s: %v", pkg, err)
		}
		times[pkg] += s
	}
	if len(times) == 0 {
		return nil, fmt.Errorf("the race log %s holds no package time", path)
	}
	return times, nil
}

// speed is how much slower this run's runner was than the reference's, and the
// number of packages that says so: 1 and 0 where too few do.
func speed(ref map[string]figure, measured map[string]float64) (float64, int) {
	var ratios []float64
	for pkg, f := range ref {
		if s, ok := measured[pkg]; ok && f.seconds >= bulkSeconds {
			ratios = append(ratios, s/f.seconds)
		}
	}
	n := len(ratios)
	if n < bulkPackages {
		return 1, 0
	}
	slices.Sort(ratios)
	median := (ratios[(n-1)/2] + ratios[n/2]) / 2
	if median <= 0 {
		return 1, 0
	}
	return median, n
}

// compare prints every package too slow or on one side alone, naming the file
// and line to change, and returns the exit status.
func compare(w io.Writer, job, refPath, this string, ref map[string]figure, last int, measured map[string]float64) int {
	ratio, bulk := speed(ref, measured)
	how := fmt.Sprintf("compared as measured: fewer than %d packages of %.0fs or more to tell the runner's speed by", bulkPackages, bulkSeconds)
	if bulk > 0 {
		how = fmt.Sprintf("runner speed %.2f, the median of %d packages of %.0fs or more", ratio, bulk, bulkSeconds)
	}

	var pkgs []string
	for pkg := range ref {
		pkgs = append(pkgs, pkg)
	}
	for pkg := range measured {
		if _, ok := ref[pkg]; !ok {
			pkgs = append(pkgs, pkg)
		}
	}
	slices.Sort(pkgs)

	findings := 0
	finding := func(format string, a ...any) {
		findings++
		fmt.Fprintf(w, "::error title=race times::"+format+"\n", a...)
	}
	for _, pkg := range pkgs {
		f, known := ref[pkg]
		s, ran := measured[pkg]
		even := s / ratio
		switch {
		case !ran:
			finding("%s is on line %d of %s for job %s, and %s measured no time for it: if the package is gone or has no tests left, remove that line in the same change",
				pkg, f.line, refPath, job, this)
		case !known:
			finding("%s took %.0fs in %s, and %s holds no figure for it in job %s: add the line \"%s %s %.3f\" after line %d in the same change",
				pkg, s, this, refPath, job, job, pkg, math.Max(even, 0.001), last)
		case even > factor*f.seconds && even-f.seconds > moreSeconds:
			finding("%s: %.0fs in %s, %.0fs in the reference (%.1f times and %.0fs more, once divided by the runner's speed). The limit is more than %.0f times and more than %.0fs more. If it is meant to take this long, raise line %d of %s to %.0f in the same change",
				pkg, s, this, f.seconds, even/f.seconds, even-f.seconds, factor, moreSeconds, f.line, refPath, math.Ceil(even))
		}
	}
	if findings > 0 {
		fmt.Fprintf(w, "race times, job %s: %d finding(s) against %s (%s)\n", job, findings, refPath, how)
		fmt.Fprintln(w, "Another run at the same head is expected to end the same: repair the slowing, or change the package's line in the same change, with its reason (dcn-2612281846047411).")
		return 1
	}
	fmt.Fprintf(w, "race times, job %s: compared %d packages with %s (%s); none is too slow\n", job, len(measured), refPath, how)
	return 0
}
