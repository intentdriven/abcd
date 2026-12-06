//go:build unix

package ahoy

import "syscall"

// pinTestUmask sets the process umask to 022 for the whole package, so a
// folder made with mode 0777 — every t.TempDir folder — comes out writable by
// its owner alone whatever umask the caller runs the tests under. The
// status-line trust check judges the mode of every directory a binary is
// reached through, and a fixture the check should admit needs folders no other
// account can write. A test that needs another umask sets it and restores it.
// It is a variable, declared once per platform, because the plain-only guard
// scan (internal/core/lint) refuses a function a package declares twice.
var pinTestUmask = func() { syscall.Umask(0o022) }
