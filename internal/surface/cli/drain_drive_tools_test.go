package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	tools.take(p)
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
