// Package writewall starts a command under a write refusal for the person's own
// settings files and folders, held by the operating system, so it binds every
// process the command starts (iss-2612240110361325). It also proves, from
// inside a process tree, that the refusal holds there (iss-2612241040255608).
//
// The list of what is protected is abcd's own and fixed (list.go). The
// mechanism is behind one seam, Wall, so another can replace it without the
// list or the gate changing. On a person's computer macOS has one and Linux
// none, so nothing is protected there; a forge's runner has one on both
// (runner.go).
package writewall

import (
	"context"
	"runtime"
)

// ProtectEnv is the variable a repository's own scripts set to 1 to have the
// load gate start its commands under the wall. A repository that sets nothing
// is run as before.
const ProtectEnv = "ABCD_PROTECT_RUNS"

// SkippedEnv is the mark the gate puts on a run --unprotected started. It turns
// no protection off: the gate never reads it. The proof reads it, to say the run
// was not proven, and no preflight receipt is minted for such a run.
const SkippedEnv = "ABCD_PROTECT_SKIPPED"

// Wall is one mechanism that puts a command under a Protection.
type Wall interface {
	// Wrap is the argument list that starts argv under p. A *CannotError says
	// that no wall can be started around this process now; any other error is
	// a fault in the wall itself.
	Wrap(ctx context.Context, p Protection, argv []string) ([]string, error)
}

// CannotError is why this process cannot put a command under a wall.
type CannotError struct{ Reason string }

func (e *CannotError) Error() string { return e.Reason }

// Here is this system's wall, nil where abcd has none.
func Here() Wall {
	if runtime.GOOS == "darwin" {
		return seatbelt{program: sandboxExec}
	}
	return nil
}
