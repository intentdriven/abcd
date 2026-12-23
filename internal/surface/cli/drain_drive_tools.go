package cli

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/update"
)

// driveToolsEnv carries, from a drive to the process it re-executes into, the
// digest of the reading it took as it began (runner.ToolSnapshot.Digest). It
// lives in the drive's own environment, which no stage can write, and the new
// process takes it out as it reads it, so nothing it starts is handed it.
const driveToolsEnv = "ABCD_DRIVE_TOOLS_READING"

// driveReadTools takes the reading (runner.PreflightTools); a variable so a
// test can see when a drive takes it.
var driveReadTools = runner.PreflightTools

// driveTools is the reading of what a drive's preflight runs: the programs it
// starts by name, every directory on its PATH and the whole Go root its go
// selects in the drive's checkout (runner.PreflightTools), taken once, as the drive begins in this process and
// before any stage, and held only in memory. Each preflight is held to it: a
// difference one finds refuses it, and one still there at the next check before
// a stage ends the drive, since every later preflight would meet it too. So is
// each re-execution held, which would otherwise begin a process that takes
// its reading afresh, after stages have run: a difference found there keeps
// the drive where it is and ends it at its next check before a stage. It is
// taken once the start's wall checks have written the stage's files and named
// the person's Go caches, and before its proof, so nothing the proof's agent
// does is taken into it and no Go ask searches the stage's own home. The new
// process is handed the reading's digest and holds its own first reading to
// it; a move back to the kept copy hands on the reading the drive began with
// (backEnv). Nothing is written to keep it.
type driveTools struct {
	mu    sync.Mutex
	taken bool
	p     runner.Profile
	began runner.ToolSnapshot
	// handed is the digest handed to this start in driveToolsEnv, "" when
	// none was.
	handed string
	// note is what the reading has to say and has not yet said (noteOnce).
	note string
	// suspected says a check found a difference (check) that the next check
	// before a stage looks at again (beforeStage).
	suspected bool
	// stop is a difference that ends the drive: one found before or across a
	// re-execution, or one a check found that was still there at the next check
	// before a stage.
	stop error
}

// driveToolsStayed is a difference from the drive's first reading at the check
// before a stage that follows one a preflight's check found, the same or another.
// It says so in its own words, since the preflight may have passed and the check
// after it found the change.
type driveToolsStayed struct{ changed *runner.ToolChangedError }

func (e *driveToolsStayed) Error() string {
	return "the drive ends, since what its preflights run changed and was still different when looked at again: " + e.changed.Reason()
}

func (e *driveToolsStayed) Unwrap() error { return e.changed }

// driveOwnFiles are the drive's own binary at target and the two names a move
// writes beside it, its staging name and its kept copy, which the reading
// leaves out: the move holds those bytes to the release's digest itself.
func driveOwnFiles(target string) []string {
	if target == "" {
		return nil
	}
	return []string{target, update.StagedPath(target), update.KeptPath(target)}
}

// driveHandedOver is a re-executed start whose first reading is not the one
// the drive it came from handed it.
type driveHandedOver struct{}

func (driveHandedOver) Error() string {
	return "a program the preflight runs, a directory on its PATH or the Go toolchain it selects changed while the drive moved onto this release; " +
		"check that change, and if it is one you meant, start the drive again, which takes a new reading"
}

// take reads what the preflight runs for p, once, under ctx, the drive's, with
// the Go toolchain repoRoot's go selects read whole and own left out: a
// reading already taken is
// kept, so a start tried again in this process holds to the first. A reading
// handed over in driveToolsEnv is compared with it and taken out of the
// environment; one that differs ends the drive before its first stage. It
// returns what to say: why no Go toolchain was read, or why the handed reading
// could not be compared.
func (d *driveTools) take(ctx context.Context, p runner.Profile, repoRoot string, own []string) string {
	if d == nil {
		return ""
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.taken {
		return ""
	}
	var note string
	d.taken, d.p = true, p
	d.began, note = driveReadTools(ctx, p, repoRoot, own)
	handed, ok := os.LookupEnv(driveToolsEnv)
	_ = os.Unsetenv(driveToolsEnv)
	if !ok {
		d.note = note
		return note
	}
	d.handed = handed
	comparable, same := d.began.Matches(handed)
	switch {
	case !comparable:
		note = strings.TrimPrefix(note+"; ", "; ") + "the reading of what the preflight runs that the previous release handed over is laid out otherwise, so this move onto a new release was not checked against it"
	case !same:
		d.stop = driveHandedOver{}
	}
	d.note = note
	return note
}

// noteOnce is what the reading had to say, once: a start tried again in this
// process, which keeps the first reading, says nothing again.
func (d *driveTools) noteOnce() string {
	if d == nil {
		return ""
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	note := d.note
	d.note = ""
	return note
}

// reading is the reading, and whether one was taken. It is not changed once
// taken, so a comparison with it runs outside d.mu, and the lanes' preflights
// do not wait on one another's.
func (d *driveTools) reading() (runner.ToolSnapshot, runner.Profile, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.began, d.p, d.taken
}

// stopped is a difference that ends the drive (stop), nil when none has.
func (d *driveTools) stopped() error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.stop
}

// check holds the PATH env carries to the reading; nothing is held before one
// is taken. A difference is returned, and noted as suspected for the next check
// before a stage to look at again: a file there only for a moment refuses this
// preflight and no more.
func (d *driveTools) check(env []string) error {
	if d == nil {
		return nil
	}
	began, _, taken := d.reading()
	if !taken {
		return nil
	}
	err := began.Check(env)
	var changed *runner.ToolChangedError
	if errors.As(err, &changed) {
		d.mu.Lock()
		d.suspected = true
		d.mu.Unlock()
	}
	return err
}

// lookAgain compares what the preflight would be given now with the reading,
// where a check found a difference, the comparison outside d.mu (reading). One
// still there is kept as stop and returned. One gone again is forgotten. Any
// other error is returned and nothing is kept, as holdForMove treats one.
func (d *driveTools) lookAgain() error {
	d.mu.Lock()
	suspected := d.suspected
	d.mu.Unlock()
	if !suspected {
		return nil
	}
	began, p, _ := d.reading()
	err := began.Check(runner.PreflightEnv(p, ""))
	var changed *runner.ToolChangedError
	if err != nil && !errors.As(err, &changed) {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if changed == nil {
		d.suspected = false
		return nil
	}
	if d.stop == nil {
		d.stop = &driveToolsStayed{changed}
	}
	return d.stop
}

// driveMoveRefused is a re-execution onto tag not made, since something the
// preflight runs changed since the drive began: cause is a
// *runner.ToolChangedError, or the driveToolsStayed that holds one, or
// driveHandedOver for a start whose first reading was not the one it was
// handed.
type driveMoveRefused struct {
	tag   string
	cause error
}

func (e *driveMoveRefused) Error() string {
	reason := e.cause.Error()
	var changed *runner.ToolChangedError
	if errors.As(e.cause, &changed) {
		reason = changed.Reason()
	}
	return "the drive did not move onto " + e.tag + ": " + reason
}

func (e *driveMoveRefused) Unwrap() error { return e.cause }

// holdForMove holds what the preflight would be given now to the reading,
// before the drive re-executes itself onto tag, the comparison outside d.mu
// (reading). A difference already found,
// one this start's first reading found against the reading it was handed
// among them, refuses the move as it stands; a new one is returned as a
// driveMoveRefused and kept, so the drive's next check before a stage ends it.
func (d *driveTools) holdForMove(tag string) error {
	if d == nil {
		return nil
	}
	if stop := d.stopped(); stop != nil {
		var refused *driveMoveRefused
		if errors.As(stop, &refused) {
			return stop
		}
		return &driveMoveRefused{tag: tag, cause: stop}
	}
	began, p, taken := d.reading()
	if !taken {
		return nil
	}
	var changed *runner.ToolChangedError
	if err := began.Check(runner.PreflightEnv(p, "")); !errors.As(err, &changed) {
		return err
	}
	refused := &driveMoveRefused{tag: tag, cause: changed}
	d.mu.Lock()
	if d.stop == nil {
		d.stop = refused
	}
	d.mu.Unlock()
	return refused
}

// withToolsReading is env with digest in driveToolsEnv in place of any it carries.
func withToolsReading(env []string, digest string) []string {
	out := slices.DeleteFunc(slices.Clone(env), func(kv string) bool { return strings.HasPrefix(kv, driveToolsEnv+"=") })
	return append(out, driveToolsEnv+"="+digest)
}

// reexecEnv is env, for a move onto a new release, with this reading's digest
// in driveToolsEnv in place of any it carries. With no reading taken, env goes
// as it stands, still carrying any reading handed to this start.
func (d *driveTools) reexecEnv(env []string) []string {
	if d == nil {
		return slices.Clone(env)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.taken {
		return slices.Clone(env)
	}
	return withToolsReading(env, d.began.Digest())
}

// backEnv is env, for the move back to the kept copy, carrying the reading
// the drive began with, which the kept copy holds its own first reading to:
// the one handed to this start, whether this start took a reading of its own
// or not, since one that agreed with it is the same and one that differed
// stops the move first (holdForMove), and one laid out otherwise is this
// release's and not the kept copy's; or, when none was handed, this start's
// own. With no reading taken, env goes as it stands, still carrying the one
// handed.
func (d *driveTools) backEnv(env []string) []string {
	if d == nil {
		return slices.Clone(env)
	}
	d.mu.Lock()
	handed, taken := d.handed, d.taken
	d.mu.Unlock()
	if taken && handed != "" {
		return withToolsReading(env, handed)
	}
	return d.reexecEnv(env)
}

// beforeStage is next with a difference that ends the drive put first, so the
// drive ends on it before any stage runs: one already kept (stop), or one a
// check found that is still there now (lookAgain). Nothing is compared while
// no check has found one, since a reading of a whole Go root is not cheap.
func (d *driveTools) beforeStage(next func() error) func() error {
	return func() error {
		if d != nil {
			if stop := d.stopped(); stop != nil {
				return stop
			}
			if err := d.lookAgain(); err != nil {
				return err
			}
		}
		return next()
	}
}
