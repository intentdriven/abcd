package cli

import (
	"sync"

	"github.com/intentdriven/abcd/internal/core/runner"
)

// driveTools is the reading of the programs a drive's preflight starts by name
// and of every directory on its PATH (runner.PreflightTools), taken once, as
// the drive begins in this process and before any stage, and held only in
// memory. Each preflight is held to it, and so is each re-execution, which
// would otherwise begin a process that takes its reading afresh, after stages
// have run: a difference found there keeps the drive where it is and ends it
// at its next check before a stage. Nothing is written to keep it.
type driveTools struct {
	mu    sync.Mutex
	taken bool
	p     runner.Profile
	began runner.ToolSnapshot
	// stop is the difference found before a re-execution, which ends the drive.
	stop error
}

// takenDriveTools is a driveTools that has taken its reading for p.
func takenDriveTools(p runner.Profile) *driveTools {
	d := &driveTools{}
	d.take(p)
	return d
}

// take reads the programs for p's preflight, once: a reading already taken is
// kept, so a start tried again in this process holds to the first.
func (d *driveTools) take(p runner.Profile) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.taken {
		return
	}
	d.taken, d.p, d.began = true, p, runner.PreflightTools(p)
}

// check holds the PATH env carries to the reading; nothing is held before one
// is taken.
func (d *driveTools) check(env []string) error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.taken {
		return nil
	}
	return d.began.Check(env)
}

// driveMoveRefused is a re-execution onto tag not made, since a program the
// preflight starts by name, or a directory on its PATH, changed since the
// drive began.
type driveMoveRefused struct {
	tag     string
	changed *runner.ToolChangedError
}

func (e *driveMoveRefused) Error() string {
	return "the drive did not move onto " + e.tag + ": " + e.changed.Reason()
}

func (e *driveMoveRefused) Unwrap() error { return e.changed }

// holdForMove holds what the preflight would be given now to the reading,
// before the drive re-executes itself onto tag. A difference is returned as a
// driveMoveRefused and kept, so the drive's next check before a stage ends it.
func (d *driveTools) holdForMove(tag string) error {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.taken {
		return nil
	}
	err := d.began.Check(runner.PreflightEnv(d.p, ""))
	changed, ok := err.(*runner.ToolChangedError)
	if !ok {
		return err
	}
	refused := &driveMoveRefused{tag: tag, changed: changed}
	if d.stop == nil {
		d.stop = refused
	}
	return refused
}

// beforeStage is next with a difference found before a re-execution put first,
// so the drive ends on it before any stage runs.
func (d *driveTools) beforeStage(next func() error) func() error {
	return func() error {
		if d != nil {
			d.mu.Lock()
			stop := d.stop
			d.mu.Unlock()
			if stop != nil {
				return stop
			}
		}
		return next()
	}
}
