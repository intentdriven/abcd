// Command ci-shard prints the packages one shard of the macOS suite tests,
// one import path per line, heaviest first (iss-2610181757540736), and with
// -part the part of its one package's tests the shard runs, if it has one
// (iss-2612021244212147):
//
//	pkgs=$(go run ./cmd/ci-shard -shard 4 -of 5)
//	ABCD_TEST_PART=$(go run ./cmd/ci-shard -shard 4 -of 5 -part)
//	export ABCD_TEST_PART
//	go test -race -timeout 150m $pkgs
//
// The suite keeps its runner's three test slots full, so its time is its total
// work on that runner, and hosted macOS runners vary about twofold: the same
// pass took 32 minutes on one and more than 77 on another. Only running it on
// several runners shortens what one runner has to do.
//
// The module is read, never listed by hand: the assignment is computed from `go
// list` in every shard, under the build the shard tests with, so a package added
// later is tested without anyone naming it, and a package cannot fall between two
// hand-kept lists. Each package takes the lightest shard so far, heaviest package first, ties broken by import
// path, which makes it deterministic for one tree: every shard computes it on
// its own runner and they all reach the same answer. The exception is
// ownLegPackage, too long for one runner: where the module holds it and there is
// more than one shard, its tests are split across the last shards, one part on
// each (internal/testshard's ABCD_TEST_PART) with nothing beside it, and the
// other shards share the rest. TestShardsPartitionTheModule holds the union to
// the module's packages, the shards to disjoint and the parts to the whole of
// ownLegPackage, and lint's TestMacOSSuiteShardsCoverTheModule holds what the
// workflow's own matrix asks for to the same.
//
// The weights only balance the shards, so a stale one costs minutes, never
// coverage; a package the table does not name takes defaultWeight.
//
// It is developer tooling, never part of a release. It prints the shard on
// standard output and one line on standard error saying what it chose. Anything
// that would leave a shard with nothing to test (a number out of range, more
// shards than packages, a go list that failed or named nothing) prints nothing
// on standard output and exits 2, so the step fails there rather than running go
// test with no packages, which tests the working directory and reports success.
package main

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// modulePath is the import path every package of this module starts with, and
// which the weight table leaves out.
const modulePath = "github.com/intentdriven/abcd/"

// weights are the packages that decide how long a shard runs: go test's own
// seconds for each, under -race on the macOS runner, the median of the six nightly
// runs of 25 Nov to 1 Dec 2026 (45606547959, 45810637715, 45989813513,
// 46136970504, 46254727263 and 46731101893). A median, since hosted runners vary
// about twofold and one slow run would skew a mean. They are every package at 100s
// or more, and together about nine tenths of the pass. internal/core/implement/loop
// is the exception: its time is rising, not scattered (its shard took 79.7 to 124.2
// minutes on success from 18 to 29 Nov and 139.8 on 2 Dec, while it grew from 1805
// tests to 2115 in a week), so its weight is its latest, the 8231 seconds it took
// in the release run of 2 Dec 2026 (job 143455279514, which ran all its tests and
// failed one).
var weights = map[string]int{
	"internal/core/implement/loop":  8231,
	"internal/surface/cli":          1444,
	"internal/core/claim":           1088,
	"internal/adapter/scanner":      828,
	"internal/core/landing":         826,
	"internal/core/lint":            805,
	"internal/core/ahoy":            767,
	"internal/core/reading":         620,
	"internal/core/site":            615,
	"internal/core/guard":           559,
	"internal/core/runner":          530,
	"internal/core/intent":          359,
	"internal/cloudscripts":         302,
	"internal/core/launch":          253,
	"internal/core/embargo":         240,
	"internal/core/memory":          218,
	"internal/core/release":         217,
	"internal/core/matrix":          193,
	"internal/core/sweep":           172,
	"internal/core/landings":        166,
	"internal/core/interview":       165,
	"internal/core/capture":         157,
	"internal/core/autonomy":        150,
	"internal/core/lifeboat":        150,
	"cmd/precheck-audits":           136,
	"internal/testreuse":            133,
	"internal/core/launch/scaffold": 117,
	"internal/core/history":         112,
	"internal/core/decisions":       110,
	"internal/core/spotcheck":       107,
	"internal/gitutil":              102,
}

// defaultWeight is the mean of the packages the table leaves out, on those runs.
const defaultWeight = 12

// ownLegPackage is the package whose tests are split across the last shards. On
// a shard of its own, as its three test processes, it took a median 1h29m (1h37m
// on success, at most 2h04m) over the 15 nightly runs of 17 Nov to 1 Dec 2026, and
// 1h23m in release runs, against 16 to 31 minutes for the shards that shared the
// rest, so every release cut waited on it (iss-2612021244212147). Its three
// processes already keep the runner's three cores busy, so more processes on one
// runner would only share the same cores: only more runners shorten it. Its weight
// above is the package's seconds on a runner alone, which a part takes a share of.
const ownLegPackage = "internal/core/implement/loop"

// ownLegParts is how many shards ownLegPackage's tests are split across, where
// the suite has a shard left for the rest of the module; with fewer, one fewer
// than the shards. Three parts of its 8231 seconds are about 46 minutes of testing
// each, and the two shards that share the rest about 42, each with about 2.6
// minutes of set-up besides (TestNoShardIsExpectedToRunPastItsBudget). Five shards
// are the ceiling, since the account runs five macOS jobs at once, so when the
// package outgrows three parts it cannot take a fourth shard: a further split is
// within the five, its parts and the rest dealt over them afresh, and by these
// weights the five are already within a few minutes of an even share of the
// suite's work. Past that, the package's tests have to get cheaper.
const ownLegParts = 3

// firstShardHead is the load the first shard starts with, in the same unit: it
// alone runs the build, vet and the plain-only guards (macos-suite.yml), a median
// 95 seconds for the build and vet and 135 for the guards on those six runs, which
// at the runner's 2.7 busy slots is worth this many seconds of package time.
const firstShardHead = 630

// shard is what one shard of the suite tests: its packages, heaviest first, and
// for a shard that holds one part of ownLegPackage, that part as i/k, the value
// internal/testshard reads from ABCD_TEST_PART; "" for a shard of whole packages.
type shard struct {
	pkgs []string
	part string
}

func main() {
	os.Exit(run(os.Args[1:], func() ([]string, error) { return goList(".") }, os.Stdout, os.Stderr))
}

// run prints the shard args name, from the packages list reads, and returns the
// exit code.
func run(args []string, list func() ([]string, error), w, errw io.Writer) int {
	refuse := func(format string, a ...any) int {
		fmt.Fprintf(errw, "ci-shard: "+format+"\n", a...)
		return 2
	}
	fs := flag.NewFlagSet("ci-shard", flag.ContinueOnError)
	fs.SetOutput(errw)
	n := fs.Int("shard", 0, "the shard to print, from 1")
	of := fs.Int("of", 0, "how many shards the suite runs")
	partOnly := fs.Bool("part", false, "print the shard's part of "+ownLegPackage+"'s tests, i/k, or nothing for a shard of whole packages")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		return refuse("unexpected argument %q; usage: ci-shard -shard <n> -of <count> [-part]", fs.Arg(0))
	}
	if *of < 1 {
		return refuse("-of is %d; usage: ci-shard -shard <n> -of <count> [-part]", *of)
	}
	if *n < 1 || *n > *of {
		return refuse("-shard is %d, not from 1 to %d", *n, *of)
	}
	pkgs, err := list()
	if err != nil {
		return refuse("reading the module's packages: %v", err)
	}
	if len(pkgs) == 0 {
		return refuse("go list named no packages")
	}
	shards := assign(pkgs, *of)
	for _, s := range shards {
		if len(s.pkgs) == 0 {
			return refuse("%d shards over %d packages leaves one empty", *of, len(pkgs))
		}
	}
	got := shards[*n-1]
	part := ""
	if got.part != "" {
		part = fmt.Sprintf(", part %s of its tests", strings.Replace(got.part, "/", " of ", 1))
	}
	fmt.Fprintf(errw, "ci-shard: shard %d of %d: %d of the module's %d packages%s\n", *n, *of, len(got.pkgs), len(pkgs), part)
	if *partOnly {
		if got.part != "" {
			fmt.Fprintln(w, got.part)
		}
		return 0
	}
	for _, p := range got.pkgs {
		fmt.Fprintln(w, p)
	}
	return 0
}

// assign deals pkgs into of shards, each package once whatever order pkgs names
// them in, but ownLegPackage where pkgs names it and there is more than one shard:
// its tests go to the last shards, a part on each and nothing beside it, as many
// parts as ownLegParts with a shard left for the rest, one fewer than the shards
// otherwise, and a single part being the whole package. The rest go heaviest
// first, each to the lightest of the other shards so far, the first shard holding
// its head start. Each shard lists its packages heaviest first, the order go test
// starts them in.
func assign(pkgs []string, of int) []shard {
	sorted := slices.Clone(pkgs)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)
	slices.SortStableFunc(sorted, func(a, b string) int { return cmp.Compare(weightOf(b), weightOf(a)) })

	shards := make([]shard, of)
	deal := of
	if own := modulePath + ownLegPackage; of > 1 && slices.Contains(sorted, own) {
		sorted = slices.DeleteFunc(sorted, func(p string) bool { return p == own })
		parts := min(ownLegParts, of-1)
		deal = of - parts
		for i := range parts {
			shards[deal+i].pkgs = []string{own}
			if parts > 1 {
				shards[deal+i].part = fmt.Sprintf("%d/%d", i+1, parts)
			}
		}
	}
	loads := make([]int, deal)
	loads[0] = firstShardHead
	for _, p := range sorted {
		lightest := 0
		for i, l := range loads {
			if l < loads[lightest] {
				lightest = i
			}
		}
		shards[lightest].pkgs = append(shards[lightest].pkgs, p)
		loads[lightest] += weightOf(p)
	}
	return shards
}

// weightOf is a package's measured seconds, or the default for one the table
// does not name.
func weightOf(pkg string) int {
	if w, ok := weights[strings.TrimPrefix(pkg, modulePath)]; ok {
		return w
	}
	return defaultWeight
}

// goList names the module's packages from dir as the shard's `go test -race ./...`
// would resolve them. -tags race selects the same files as -race, which go list
// refuses without cgo on Linux, where this package's own tests run plain.
func goList(dir string) ([]string, error) {
	cmd := exec.Command("go", "list", "-tags", "race", "./...")
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.Join(err, errors.New(strings.TrimSpace(stderr.String())))
	}
	return strings.Fields(string(out)), nil
}
