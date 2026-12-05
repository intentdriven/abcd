package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// aheadOnPath puts a new empty directory first on PATH and returns it.
func aheadOnPath(t *testing.T) string {
	t.Helper()
	ahead := t.TempDir()
	t.Setenv("PATH", ahead+string(os.PathListSeparator)+os.Getenv("PATH"))
	return ahead
}

// placeMake writes a program named make into dir.
func placeMake(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "make"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestADriveDoesNotMoveToANewReleaseWhenAProgramItsPreflightRunsChanged: a drive
// about to re-execute itself on a new release compares the programs its
// preflight runs with the reading it took as it began; on a difference it does
// not move, puts the binary it runs back, and its next check before a stage
// ends it, naming the directory.
func TestADriveDoesNotMoveToANewReleaseWhenAProgramItsPreflightRunsChanged(t *testing.T) {
	w := newUpdateWorld(t)
	ahead := aheadOnPath(t)
	w.passWalls(t)
	p := runner.Profile{Dir: w.profile}
	tools := &driveTools{}
	tools.take(context.Background(), p, "", nil)
	u := w.stepOn(p, driveFlags{self: driveSelfUpdateSteps.target(), maxLanes: 3, tools: tools})
	placeMake(t, ahead)
	u.atBoundary(context.Background())
	if len(w.reexecs) != 0 {
		t.Fatalf("the drive moved after a program its preflight runs changed: %v", w.reexecs)
	}
	if got := w.body(t, w.target); got != "old-bytes" {
		t.Fatalf("the installed file holds %q", got)
	}
	err := tools.beforeStage(func() error { return nil })()
	var changed *runner.ToolChangedError
	if !errors.As(err, &changed) || changed.Dir != ahead {
		t.Fatalf("the next check before a stage does not end the drive naming %s: %v", ahead, err)
	}
	if !strings.Contains(strings.Join(w.lines, "\n"), "start the drive again") {
		t.Fatalf("the drive's lines do not say how to go on: %q", w.lines)
	}
}

// TestADriveGoingBackToItsKeptCopyDoesNotStartItWhenAProgramChanged: a start on
// a new release that fails before its first move goes back to the kept copy,
// and does not start it where a program the preflight runs changed since the
// reading that start took.
func TestADriveGoingBackToItsKeptCopyDoesNotStartItWhenAProgramChanged(t *testing.T) {
	w := goBackWorld(t)
	ahead := aheadOnPath(t)
	failingStarts(0)
	terminalScript(t, func(loop.TerminalOptions) (loop.TerminalResult, error) {
		placeMake(t, ahead)
		panic("this release reads a nil map")
	})
	text := refusedDrive(t, resumeArgs()...)
	if len(w.reexecs) != 0 {
		t.Fatalf("the kept copy was started after a program changed: %v", w.reexecs)
	}
	if !strings.Contains(text, filepath.Base(ahead)) || !strings.Contains(text, "start the drive again") {
		t.Fatalf("the exit does not name the directory and the way on: %s", text)
	}
}

// ownBinaryOnPath puts the directory of w's installed binary first on PATH.
func ownBinaryOnPath(t *testing.T, w *updateWorld) {
	t.Helper()
	t.Setenv("PATH", filepath.Dir(w.target)+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestADriveMovesOntoANewReleaseWhenItsOwnBinaryStandsOnPATH: the swap a move
// makes beside the installed binary, in a directory on PATH, is the drive's own
// and refuses nothing.
func TestADriveMovesOntoANewReleaseWhenItsOwnBinaryStandsOnPATH(t *testing.T) {
	w := newUpdateWorld(t)
	ownBinaryOnPath(t, w)
	w.passWalls(t)
	p := runner.Profile{Dir: w.profile}
	tools := &driveTools{}
	tools.take(context.Background(), p, "", driveOwnFiles(w.target))
	u := w.stepOn(p, driveFlags{self: driveSelfUpdateSteps.target(), maxLanes: 3, tools: tools})
	u.atBoundary(context.Background())
	if len(w.reexecs) != 1 {
		t.Fatalf("the drive did not move: %v %q", w.reexecs, w.lines)
	}
	if err := tools.beforeStage(func() error { return nil })(); err != nil {
		t.Fatalf("the drive's own move ends it: %v", err)
	}
}

// TestADriveGoesBackToItsKeptCopyWhenItsOwnBinaryStandsOnPATH: a start on a new
// release that fails before its first move goes back to the kept copy, whose
// restore beside the installed binary, on PATH, is the drive's own.
func TestADriveGoesBackToItsKeptCopyWhenItsOwnBinaryStandsOnPATH(t *testing.T) {
	w := goBackWorld(t)
	ownBinaryOnPath(t, w)
	if err := os.WriteFile(w.keptName(), []byte("old-bytes"), 0o755); err != nil {
		t.Fatal(err)
	}
	failingStarts(0)
	terminalScript(t, func(loop.TerminalOptions) (loop.TerminalResult, error) { panic("this release reads a nil map") })
	var out, errb strings.Builder
	if code := Run(resumeArgs(), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if len(w.reexecs) != 1 || w.body(t, w.target) != "old-bytes" {
		t.Fatalf("the kept copy was not started: %v", w.reexecs)
	}
}

// reexecEnvs records the environment each re-execution w makes is given.
func reexecEnvs(w *updateWorld) *[][]string {
	var envs [][]string
	driveReexec = func(path string, args, e []string) error {
		envs = append(envs, slices.Clone(e))
		w.reexecs = append(w.reexecs, updateReexec{path, slices.Clone(args)})
		return nil
	}
	return &envs
}

// TestAGoBackWithNoReadingTakenHandsOnTheReadingTheDriveBeganWith: a start
// that fails before it reads the programs (here on a drain state it cannot
// read) goes back to its kept copy handing on the reading the drive it came
// from took before its stages ran, so a program changed meanwhile ends the
// kept copy before its first stage.
func TestAGoBackWithNoReadingTakenHandsOnTheReadingTheDriveBeganWith(t *testing.T) {
	w := goBackWorld(t)
	ahead := aheadOnPath(t)
	if err := os.WriteFile(w.keptName(), []byte("old-bytes"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := runner.Profile{Dir: w.profile}
	began := takenDriveTools(p).began.Digest()
	t.Setenv(driveToolsEnv, began)
	envs := reexecEnvs(w)
	if err := os.WriteFile(filepath.Join(w.repo, filepath.FromSlash(loop.DrainStateRel)), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	placeMake(t, ahead)
	var out, errb strings.Builder
	if code := Run(resumeArgs(), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if len(*envs) != 1 || !slices.Contains((*envs)[0], driveToolsEnv+"="+began) {
		t.Fatalf("the kept copy is not handed the reading the drive began with: %d re-executions", len(*envs))
	}
	// The kept copy, started with what it was handed, reads the make placed meanwhile.
	t.Setenv(driveToolsEnv, began)
	kept := &driveTools{}
	kept.take(context.Background(), p, "", nil)
	if err := kept.beforeStage(func() error { return nil })(); err == nil || !strings.Contains(err.Error(), "start the drive again") {
		t.Fatalf("the kept copy goes on after a program the preflight runs changed: %v", err)
	}
}

// TestAGoBackAfterAReadingThatDifferedFromTheHandedOneDoesNotStartTheKeptCopy:
// a start whose first reading differs from the one it was handed, and which
// then fails before its first stage, does not start its kept copy, so the
// difference it found is not lost across the move back.
func TestAGoBackAfterAReadingThatDifferedFromTheHandedOneDoesNotStartTheKeptCopy(t *testing.T) {
	w := goBackWorld(t)
	ahead := aheadOnPath(t)
	t.Setenv(driveToolsEnv, takenDriveTools(runner.Profile{Dir: w.profile}).began.Digest())
	placeMake(t, ahead)
	failingStarts(0)
	terminalScript(t, func(loop.TerminalOptions) (loop.TerminalResult, error) { panic("this release reads a nil map") })
	text := refusedDrive(t, resumeArgs()...)
	if len(w.reexecs) != 0 {
		t.Fatalf("the kept copy was started after its start found a difference: %v", w.reexecs)
	}
	if !strings.Contains(text, "start the drive again") {
		t.Fatalf("the exit does not say how to go on: %s", text)
	}
}

// TestAGoBackHandsOnAReadingItCouldNotCompare: a start handed a reading laid
// out otherwise, as a release with another list of programs hands one, goes
// back to its kept copy handing on the reading it was handed, which the kept
// copy, of that release, can compare, and not its own.
func TestAGoBackHandsOnAReadingItCouldNotCompare(t *testing.T) {
	w := goBackWorld(t)
	handed := "preflight-tools-1-0000000000000000:00"
	t.Setenv(driveToolsEnv, handed)
	envs := reexecEnvs(w)
	failingStarts(0)
	terminalScript(t, func(loop.TerminalOptions) (loop.TerminalResult, error) { panic("this release reads a nil map") })
	var out, errb strings.Builder
	if code := Run(resumeArgs(), &out, &errb); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out.String(), errb.String())
	}
	if len(*envs) != 1 || !slices.Contains((*envs)[0], driveToolsEnv+"="+handed) {
		t.Fatalf("the kept copy is not handed the reading this start was handed: %d re-executions", len(*envs))
	}
}

// TestAMoveHandsItsReadingToTheNewRelease: the re-execution's environment
// carries the digest of the reading the drive took as it began.
func TestAMoveHandsItsReadingToTheNewRelease(t *testing.T) {
	w := newUpdateWorld(t)
	w.passWalls(t)
	var env []string
	driveReexec = func(path string, args, e []string) error {
		env = e
		w.reexecs = append(w.reexecs, updateReexec{path, args})
		return nil
	}
	p := runner.Profile{Dir: w.profile}
	tools := &driveTools{}
	tools.take(context.Background(), p, "", driveOwnFiles(w.target))
	w.stepOn(p, driveFlags{self: driveSelfUpdateSteps.target(), maxLanes: 3, tools: tools}).atBoundary(context.Background())
	if want := driveToolsEnv + "=" + tools.began.Digest(); !slices.Contains(env, want) {
		t.Fatalf("the new release is not handed the reading: %d reexecs, want %q in its environment", len(w.reexecs), want)
	}
}

// TestAStartOnANewReleaseStopsWhenItsReadingIsNotTheOneHandedToIt: a
// re-executed start whose first reading differs from the one it was handed
// ends before its first stage, and the handed value goes no further.
func TestAStartOnANewReleaseStopsWhenItsReadingIsNotTheOneHandedToIt(t *testing.T) {
	w := newDriveWorld(t)
	ahead := aheadOnPath(t)
	p := runner.Profile{Dir: w.profile}
	handed := takenDriveTools(p).began.Digest()
	placeMake(t, ahead)
	t.Setenv(driveToolsEnv, handed)
	tools := &driveTools{}
	tools.take(context.Background(), p, "", nil)
	if err := tools.beforeStage(func() error { return nil })(); err == nil || !strings.Contains(err.Error(), "start the drive again") {
		t.Fatalf("a start whose reading differs from the one it was handed goes on: %v", err)
	}
	if v, set := os.LookupEnv(driveToolsEnv); set {
		t.Fatalf("the handed reading is still in the environment: %q", v)
	}
}

// goOnPathThatRuns puts a go whose body is script first on PATH, and a go.mod
// declaring a version in dir. It returns the directory that go is in.
func goOnPathThatRuns(t *testing.T, dir, script string) string {
	t.Helper()
	ahead := aheadOnPath(t)
	if err := os.WriteFile(filepath.Join(ahead, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.invalid/m\n\ngo 1.31.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return ahead
}

// TestADriveSaysOnItsOwnOutputWhenItCannotReadTheGoToolchain: a Go root that
// cannot be resolved is said where the drive's lines go, not in its log alone,
// and the drive goes on.
//
// A drive puts the directories of the programs it pins (drivePrograms) ahead of
// the rest of PATH before it reads, so a go standing beside git, make or gh, as
// one does on a CI runner, would answer in place of the stand-in and resolve a
// root. A stand-in harness beside the stand-in go makes its directory the first
// one pinned, so the go the drive asks is the one that cannot answer.
func TestADriveSaysOnItsOwnOutputWhenItCannotReadTheGoToolchain(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	ahead := goOnPathThatRuns(t, w.repo, "#!/bin/sh\nexit 1\n")
	if err := os.WriteFile(filepath.Join(ahead, "claude"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s%s", code, out.String(), errb.String())
	}
	if text := out.String() + errb.String(); !strings.Contains(text, "Go toolchain") {
		t.Fatalf("the drive did not say it read no Go toolchain:\n%s", text)
	}
}

// TestTheDrivesReadingEndsWithItsContext: resolving the Go root runs under the
// drive's context, so an interrupt ends it rather than a fetch outlasting it.
func TestTheDrivesReadingEndsWithItsContext(t *testing.T) {
	w := newDriveWorld(t)
	dir := t.TempDir()
	goOnPathThatRuns(t, dir, "#!/bin/sh\nexec sleep 30\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		(&driveTools{}).take(ctx, runner.Profile{Dir: w.profile}, dir, nil)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the reading went on past the drive's context")
	}
}

// changeAtTheInstalledCheck has the installed binary's digest check, as w's
// move or its way back makes it, place a make ahead on PATH as it runs, and
// counts those checks. A comparison of the reading made after that check sees
// the make; one made before it does not.
func changeAtTheInstalledCheck(t *testing.T, w *updateWorld, ahead string) *int {
	t.Helper()
	check := driveCheckBeforeExec
	t.Cleanup(func() { driveCheckBeforeExec = check })
	checks := 0
	driveCheckBeforeExec = func(path, sum string) error {
		if path == w.target {
			checks++
			placeMake(t, ahead)
		}
		return check(path, sum)
	}
	return &checks
}

// TestAMoveChecksTheInstalledBinaryDirectlyBeforeItStartsIt: on a move onto a
// new release the reading is compared first and the installed binary held to
// its digest last, with nothing between that check and the start; a change
// made at that check is left to the new release's first reading, which is
// handed the reading the drive began with.
func TestAMoveChecksTheInstalledBinaryDirectlyBeforeItStartsIt(t *testing.T) {
	w := newUpdateWorld(t)
	ahead := aheadOnPath(t)
	w.passWalls(t)
	p := runner.Profile{Dir: w.profile}
	tools := &driveTools{}
	tools.take(context.Background(), p, "", driveOwnFiles(w.target))
	envs := reexecEnvs(w)
	checks := changeAtTheInstalledCheck(t, w, ahead)
	w.stepOn(p, driveFlags{self: driveSelfUpdateSteps.target(), maxLanes: 3, tools: tools}).atBoundary(context.Background())
	if *checks != 1 || len(*envs) != 1 {
		t.Fatalf("the move did not start the new release straight after its digest check: %d checks, %d starts %q", *checks, len(*envs), w.lines)
	}
	if !slices.Contains((*envs)[0], driveToolsEnv+"="+tools.began.Digest()) {
		t.Fatal("the new release is not handed the reading the drive began with")
	}
}

// TestAGoBackChecksTheKeptCopyDirectlyBeforeItStartsIt: on the way back to the
// kept copy, from a start that took its reading, the reading is compared first
// and the restored binary held to its digest last, with nothing between that
// check and the start.
func TestAGoBackChecksTheKeptCopyDirectlyBeforeItStartsIt(t *testing.T) {
	w := goBackWorld(t)
	ahead := aheadOnPath(t)
	failingStarts(0)
	terminalScript(t, func(loop.TerminalOptions) (loop.TerminalResult, error) { panic("this release reads a nil map") })
	envs := reexecEnvs(w)
	checks := changeAtTheInstalledCheck(t, w, ahead)
	var out, errb strings.Builder
	if code := Run(resumeArgs(), &out, &errb); code != 0 || *checks != 1 || len(*envs) != 1 {
		t.Fatalf("the kept copy was not started straight after its digest check: exit %d, %d checks, %d starts:\n%s%s", code, *checks, len(*envs), out.String(), errb.String())
	}
}

// TestADriveReadsWhatItsPreflightRunsAfterItsWallChecksAndBeforeItsProof: a
// start the person typed reads the programs its preflight runs once its wall
// checks have written the stage's files and named the person's Go caches, and
// before the proof's launch, so nothing the proof's agent does, or leaves, is
// taken into the reading, and no Go ask looks in the stage's own home.
func TestADriveReadsWhatItsPreflightRunsAfterItsWallChecksAndBeforeItsProof(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	var order []string
	read := driveReadTools
	t.Cleanup(func() { driveReadTools = read })
	driveReadTools = func(ctx context.Context, p runner.Profile, dir string, own []string) (runner.ToolSnapshot, string) {
		order = append(order, "reading")
		return read(ctx, p, dir, own)
	}
	driveWalls.static = func(context.Context, runner.Profile) ([]string, error) {
		order = append(order, "walls")
		return nil, nil
	}
	driveWalls.live = func(context.Context, runner.Profile) error {
		order = append(order, "proof")
		return nil
	}
	var out, errb strings.Builder
	if code := Run([]string{"drain", "--drive", "--yes"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s%s", code, out.String(), errb.String())
	}
	if want := []string{"walls", "reading", "proof"}; !slices.Equal(order, want) {
		t.Fatalf("the start ran %q, want %q", order, want)
	}
}

// TestAStartWhoseReadingDiffersFromTheHandedOneEndsBeforeItsProof: a start
// whose first reading is not the one it was handed ends before its proof's
// launch, naming the way on, rather than at its first check before a stage.
func TestAStartWhoseReadingDiffersFromTheHandedOneEndsBeforeItsProof(t *testing.T) {
	w := newDriveWorld(t)
	w.passWalls(t)
	ahead := aheadOnPath(t)
	t.Setenv(driveToolsEnv, takenDriveTools(runner.Profile{Dir: w.profile}).began.Digest())
	placeMake(t, ahead)
	proved := false
	driveWalls.live = func(context.Context, runner.Profile) error {
		proved = true
		return nil
	}
	text := refusedDrive(t, "drain", "--drive", "--yes")
	if proved {
		t.Fatal("the proof's launch ran after the start found its reading differed from the one handed to it")
	}
	if !strings.Contains(text, "start the drive again") {
		t.Fatalf("the exit does not say how to go on: %s", text)
	}
}
