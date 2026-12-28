package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// secs is each package's seconds, by its path below the module.
type secs map[string]float64

// Two runs of the Linux suite's race step, seconds as go test printed them, a
// selection of the 157 packages each ran: the one before internal/core/checklist
// became slow and the one that made it slow. Both passed.
var (
	before = secs{
		"internal/abcdhome":        124.753,
		"internal/adapter/scanner": 517.356,
		"internal/core/ahoy":       395.728,
		"internal/core/capture":    258.143,
		"internal/core/checklist":  103.398,
		"internal/core/claim":      518.571,
		"internal/core/experiment": 558.836,
		"internal/core/extent":     1.099,
		"internal/core/guard":      1669.592,
		"internal/core/jsonstrict": 1.030,
		"internal/core/landing":    288.010,
		"internal/core/launch":     315.124,
		"internal/core/lint":       529.253,
		"internal/core/matrix":     672.790,
		"internal/core/reading":    444.025,
		"internal/core/runner":     958.562,
		"internal/core/site":       594.572,
		"internal/surface/cli":     1995.410,
	}
	slowing = secs{
		"internal/abcdhome":        76.640,
		"internal/adapter/scanner": 463.176,
		"internal/core/ahoy":       304.692,
		"internal/core/capture":    209.636,
		"internal/core/checklist":  3014.651,
		"internal/core/claim":      450.511,
		"internal/core/experiment": 554.479,
		"internal/core/extent":     1.075,
		"internal/core/guard":      2091.125,
		"internal/core/jsonstrict": 1.037,
		"internal/core/landing":    249.873,
		"internal/core/launch":     333.530,
		"internal/core/lint":       485.456,
		"internal/core/matrix":     750.154,
		"internal/core/reading":    415.687,
		"internal/core/runner":     1005.783,
		"internal/core/site":       538.721,
		"internal/surface/cli":     1893.762,
	}
)

// scaled is s with every figure times by.
func scaled(s secs, by float64) secs {
	out := secs{}
	for p, v := range s {
		out[p] = v * by
	}
	return out
}

// with is s with one package's figure set, and without is s less one package.
func with(s secs, pkg string, v float64) secs {
	out := scaled(s, 1)
	out[pkg] = v
	return out
}

func without(s secs, pkg string) secs {
	out := scaled(s, 1)
	delete(out, pkg)
	return out
}

func names(s secs) []string {
	var out []string
	for p := range s {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// reference writes a reference file holding s for job, after one comment line,
// so package i of the sorted names is on line i+2.
func reference(t *testing.T, job string, s secs) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("# seconds\n")
	for _, p := range names(s) {
		b.WriteString(job + " " + p + " " + strconv.FormatFloat(s[p], 'f', 3, 64) + "\n")
	}
	return file(t, b.String())
}

// goTestLog is what go test prints for a passing run of s.
func goTestLog(s secs) string {
	var b strings.Builder
	for _, p := range names(s) {
		fmt.Fprintf(&b, "ok  \t%s%s\t%.3fs\n", modulePrefix, p, s[p])
	}
	return b.String()
}

func file(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// check runs the command over a log and a reference file for the suite job, the
// race step having passed.
func check(t *testing.T, ref, log string) (string, int) {
	t.Helper()
	return runArgs(t, "-job", suiteJob, "-reference", ref, "-log", log, "-ran", "success", "-run-id", "521")
}

func runArgs(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var out strings.Builder
	code := run(args, &out, &out)
	return out.String(), code
}

// against compares measured with ref, both for the suite job.
func against(t *testing.T, ref, measured secs) (string, int) {
	t.Helper()
	return check(t, reference(t, suiteJob, ref), file(t, goTestLog(measured)))
}

// flagged are the packages an output reports as too slow.
func flagged(out string) []string {
	var pkgs []string
	for _, l := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(l, "::error title=race times::"); ok && strings.Contains(rest, "in the reference (") {
			pkg, _, _ := strings.Cut(rest, ":")
			pkgs = append(pkgs, pkg)
		}
	}
	return pkgs
}

func wantPass(t *testing.T, out string, code int) {
	t.Helper()
	if code != 0 || strings.Contains(out, "::error") || !strings.Contains(out, "compared") {
		t.Errorf("exit %d; want 0, no error and a line saying what was compared:\n%s", code, out)
	}
}

func wantSays(t *testing.T, out string, code, wantCode int, says ...string) {
	t.Helper()
	if code != wantCode {
		t.Errorf("exit %d; want %d:\n%s", code, wantCode, out)
	}
	for _, s := range says {
		if !strings.Contains(out, s) {
			t.Errorf("the output does not say %q:\n%s", s, out)
		}
	}
}

func TestTheSlowedPackageIsFlaggedAndNothingElse(t *testing.T) {
	out, code := against(t, before, slowing)
	wantSays(t, out, code, 1,
		"internal/core/checklist: 3015s in run 521, 103s in the reference (",
		// Which file and which line to raise: checklist is the fifth name.
		"line 6 of ")
	if got := flagged(out); !slices.Equal(got, []string{"internal/core/checklist"}) {
		t.Errorf("flagged %q; want internal/core/checklist alone:\n%s", got, out)
	}
}

func TestARunnerHalfAsSlowAgainFlagsNothing(t *testing.T) {
	out, code := against(t, before, scaled(before, 1.5))
	wantPass(t, out, code)
}

// A slow runner's ratio is divided out, so no package is flagged for it; on a
// fast one the same division still finds the package that grew.
func TestTheRunnersSpeedIsDividedOut(t *testing.T) {
	out, code := against(t, before, scaled(before, 4))
	wantPass(t, out, code)
	out, code = against(t, before, with(scaled(before, 0.5), "internal/core/lint", 2*before["internal/core/lint"]))
	wantSays(t, out, code, 1, "runner speed 0.50")
	if got := flagged(out); !slices.Equal(got, []string{"internal/core/lint"}) {
		t.Errorf("flagged %q; want internal/core/lint alone:\n%s", got, out)
	}
}

// Both a factor and an amount: a small package many times slower and a long one
// many seconds slower, but not many times, each pass.
func TestSlowerTakesBothTheFactorAndTheSeconds(t *testing.T) {
	out, code := against(t, before, with(before, "internal/core/extent", 200))
	wantPass(t, out, code)
	out, code = against(t, before, with(before, "internal/core/guard", before["internal/core/guard"]+1000))
	wantPass(t, out, code)
}

// The reference is committed and does not follow the last run, so runs that each
// add less than the limit fail once the total passes it.
func TestSmallSlowingsFailAgainstTheCommittedFigure(t *testing.T) {
	ref := reference(t, suiteJob, before)
	for i, step := range []struct {
		seconds float64
		fails   bool
	}{{250, false}, {390, false}, {530, true}} {
		out, code := check(t, ref, file(t, goTestLog(with(before, "internal/core/checklist", step.seconds))))
		if (code != 0) != step.fails {
			t.Errorf("run %d, %.0fs: exit %d; want fail=%v:\n%s", i+1, step.seconds, code, step.fails, out)
		}
	}
}

func TestAPackageMissingOnEitherSideIsNamed(t *testing.T) {
	out, code := against(t, before, without(before, "internal/core/lint"))
	// internal/core/lint is the thirteenth name, on line 14.
	wantSays(t, out, code, 1, "internal/core/lint", "measured no time", "line 14 of ")
	out, code = against(t, without(before, "internal/core/lint"), before)
	// The job's last line is 18.
	wantSays(t, out, code, 1, "internal/core/lint", "holds no figure", `"`+suiteJob+` internal/core/lint 529.253"`, "after line 18")
}

// A finding is about the tree, so it says what to do about the tree and that
// another run is expected to end the same (dcn-2612281846047411). It claims
// nothing about the build loop, which still arms such an entry again
// (itd-2611141610201875). A passing run has no such line to print.
func TestAFindingSaysWhatToDoAndThatARerunEndsTheSame(t *testing.T) {
	const says = "Another run at the same head is expected to end the same"
	for name, measured := range map[string]secs{
		"too slow": slowing,
		"missing":  without(before, "internal/core/lint"),
	} {
		out, code := against(t, before, measured)
		wantSays(t, out, code, 1, says, "repair the slowing", "with its reason", "dcn-2612281846047411")
		if strings.Contains(out, "re-arm") {
			t.Errorf("a finding claims something about re-arming:\n%s", out)
		}
		if t.Failed() {
			t.Fatalf("on the %s case", name)
		}
	}
	if out, _ := against(t, before, before); strings.Contains(out, says) {
		t.Errorf("a passing run says %q:\n%s", says, out)
	}
}

// A package too slow is still reported when another is missing.
func TestEveryFindingIsReported(t *testing.T) {
	out, code := against(t, before, without(slowing, "internal/core/lint"))
	wantSays(t, out, code, 1, "internal/core/checklist: 3015s", "internal/core/lint")
}

func TestAPackageReportedOnSeveralLinesIsSummed(t *testing.T) {
	log := goTestLog(without(before, "internal/core/checklist"))
	for range 4 {
		log += "ok  \t" + modulePrefix + "internal/core/checklist\t150.000s\n"
	}
	out, code := check(t, reference(t, suiteJob, before), file(t, log))
	wantSays(t, out, code, 1, "internal/core/checklist: 600s")
}

// The other lines a passing go test can print are no package's time.
func TestOtherLinesOfAPassingRunAreRead(t *testing.T) {
	log := goTestLog(without(before, "internal/core/extent")) +
		"?   \t" + modulePrefix + "internal/surface/cli/identitygen\t[no test files]\n" +
		"ok  \t" + modulePrefix + "internal/core/extent\t1.099s [no tests to run]\n" +
		"go: downloading example.com/x v1.0.0\n"
	out, code := check(t, reference(t, suiteJob, before), file(t, log))
	wantPass(t, out, code)
}

// A job with one long package has no bulk to measure the runner by, so its time
// is compared as it is.
func TestAOnePackageJobIsComparedAsMeasured(t *testing.T) {
	ref := secs{"internal/core/implement/loop": 500}
	args := func(measured float64) (string, int) {
		return runArgs(t, "-job", loopJob, "-reference", reference(t, loopJob, ref),
			"-log", file(t, goTestLog(secs{"internal/core/implement/loop": measured})), "-ran", "success")
	}
	out, code := args(1000)
	wantPass(t, out, code)
	out, code = args(1600)
	wantSays(t, out, code, 1, "internal/core/implement/loop: 1600s in this run", "3.2 times", "1100s more")
}

// Each job is held to its own lines of the one file.
func TestAJobReadsItsOwnLines(t *testing.T) {
	ref := file(t, loopJob+" internal/core/implement/loop 500\n"+suiteJob+" internal/core/lint 100\n")
	out, code := check(t, ref, file(t, goTestLog(secs{"internal/core/lint": 100})))
	wantPass(t, out, code)
}

func TestAReferenceThatCannotBeReadFails(t *testing.T) {
	log := file(t, goTestLog(secs{"internal/core/lint": 100}))
	line := func(s string) string { return "# c\n" + suiteJob + " internal/core/lint " + s + "\n" }
	for name, c := range map[string]struct{ content, says string }{
		"empty":               {"", "no figure for job"},
		"comments only":       {"# c\n", "no figure for job"},
		"no line for the job": {loopJob + " internal/core/lint 100\n", "no figure for job"},
		"zero":                {line("0"), "line 2"},
		"negative":            {line("-5"), "line 2"},
		"not a number":        {line("fast"), "line 2"},
		"NaN":                 {line("NaN"), "line 2"},
		"infinite":            {line("+Inf"), "line 2"},
		"two fields":          {suiteJob + " internal/core/lint\n", "line 1"},
		"four fields":         {line("100 seconds"), "line 2"},
		"an unknown job":      {line("100") + "ubuntu-siute internal/core/lint 100\n", "line 3"},
		"a package twice":     {line("100") + suiteJob + " internal/core/lint 200\n", "line 3"},
		"no package path":     {suiteJob + " ::warning:: 100\n", "line 1"},
	} {
		t.Run(name, func(t *testing.T) {
			out, code := check(t, file(t, c.content), log)
			wantSays(t, out, code, 2, "::error", c.says)
		})
	}
	t.Run("missing", func(t *testing.T) {
		out, code := check(t, filepath.Join(t.TempDir(), "none"), log)
		wantSays(t, out, code, 2, "::error", "the reference")
	})
}

func TestALogThatCannotBeReadFails(t *testing.T) {
	ref := reference(t, suiteJob, secs{"internal/core/lint": 100})
	ok := "ok  \t" + modulePrefix + "internal/core/lint\t"
	for name, c := range map[string]struct{ content, says string }{
		"empty":           {"", "no package time"},
		"no times":        {"FAIL\n", "no package time"},
		"cached":          {ok + "(cached)\n", "internal/core/lint"},
		"no unit":         {ok + "100\n", "internal/core/lint"},
		"cut short":       {ok + "1", "internal/core/lint"},
		"a failure":       {ok + "100s\nFAIL\t" + modulePrefix + "internal/core/site\t2.000s\n", "failed"},
		"a build failure": {"FAIL\t" + modulePrefix + "internal/core/site [build failed]\n", "failed"},
		"timestamped":     {"2026-01-01T00:00:00Z " + ok + "100s\n", "no package time"},
	} {
		t.Run(name, func(t *testing.T) {
			out, code := check(t, ref, file(t, c.content))
			wantSays(t, out, code, 2, "::error", c.says)
		})
	}
	t.Run("missing", func(t *testing.T) {
		out, code := check(t, ref, filepath.Join(t.TempDir(), "none"))
		wantSays(t, out, code, 2, "::error", "the race log")
	})
}

// Only a race step that passed is compared. One that did not leaves its own
// result to stand, and any other word is refused.
func TestOnlyAPassedRaceStepIsCompared(t *testing.T) {
	none := filepath.Join(t.TempDir(), "none")
	for _, ran := range []string{"skipped", "failure", "cancelled"} {
		out, code := runArgs(t, "-job", suiteJob, "-reference", none, "-log", none, "-ran", ran)
		wantSays(t, out, code, 0, "nothing was compared", ran)
		if strings.Contains(out, "::error") {
			t.Errorf("-ran %s reports an error of its own:\n%s", ran, out)
		}
	}
	for _, ran := range []string{"", "succes", "neutral"} {
		out, code := runArgs(t, "-job", suiteJob, "-reference", none, "-log", none, "-ran", ran)
		wantSays(t, out, code, 2, "::error", "-ran")
	}
}

func TestAWrongCallFails(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"-job", "check", "-log", "x", "-ran", "success"},
		{"-job", suiteJob, "-ran", "success"},
		{"-job", suiteJob, "-log", "x", "-ran", "success", "extra"},
		{"-nonsense"},
	} {
		if out, code := runArgs(t, args...); code != 2 {
			t.Errorf("%q: exit %d; want 2:\n%s", args, code, out)
		}
	}
}

// The committed reference names, for each job, exactly the packages that job's
// race step tests: a package added or removed without its line would otherwise
// be found first in the merge queue.
func TestTheCommittedReferenceNamesEveryRacedPackage(t *testing.T) {
	root := filepath.Join("..", "..")
	list := exec.Command("go", "list", "-tags", "race", "-f", "{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}", "./internal/...")
	list.Dir = root
	list.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64")
	var errs strings.Builder
	list.Stderr = &errs
	out, err := list.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, errs.String())
	}
	want := map[string][]string{}
	for _, p := range strings.Fields(string(out)) {
		p = strings.TrimPrefix(p, modulePrefix)
		job := suiteJob
		if p == "internal/core/implement/loop" {
			job = loopJob
		}
		want[job] = append(want[job], p)
	}
	for _, job := range []string{suiteJob, loopJob} {
		ref, _, err := readReference(filepath.Join(root, filepath.FromSlash(referencePath)), job)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for p := range ref {
			got = append(got, p)
		}
		slices.Sort(got)
		slices.Sort(want[job])
		for _, p := range want[job] {
			if !slices.Contains(got, p) {
				t.Errorf("%s holds no figure for %s in job %s: add the line \"%s %s <seconds>\", the package's time under -race. "+
					"A time from your own machine will do: a run fails a package only past %.0f times and %.0f seconds above its figure, "+
					"and names the figure to write. Correct it from the first merge-queue run if it is far off",
					referencePath, p, job, job, p, factor, moreSeconds)
			}
		}
		for _, p := range got {
			if !slices.Contains(want[job], p) {
				t.Errorf("%s holds a figure for %s in job %s, which tests no such package: remove line %d",
					referencePath, p, job, ref[p].line)
			}
		}
	}
}
