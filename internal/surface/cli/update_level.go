package cli

// update_level.go levels the plugin copies of abcd as part of abcd update
// (dcn-2612041806159538): one host command per plugin copy that stands at
// another release than the one the update took or found, run with the
// person's terminal attached, then a second read of the host's record. The
// plan and the check are core's (internal/core/copies); running the host is
// this front door's.

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/copies"
)

// hostStepTimeout bounds one host command. The host may ask the person
// something, so it is generous.
const hostStepTimeout = 15 * time.Minute

// runHostStep runs one leveling step: the host found on PATH by its fixed
// name, in the step's folder (the project's for a project copy, the home
// folder otherwise), its words on stderr so stdout stays the receipt's, and
// the person's terminal on stdin so the host asks what it asks. abcd passes
// it no yes of its own. A variable so a test stands a fake host in.
var runHostStep = func(s copies.Step, stdin io.Reader, stderr io.Writer) error {
	if len(s.Argv) == 0 || s.Argv[0] != copies.HostCommand {
		return errors.New("the step names no host command")
	}
	bin, err := exec.LookPath(copies.HostCommand)
	if err != nil {
		return errors.New("the host is not on the command path")
	}
	if !filepath.IsAbs(bin) {
		return errors.New("the host resolves to a relative path, so it is not run")
	}
	dir := s.Dir
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = home
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), hostStepTimeout)
	defer cancel()
	c := exec.CommandContext(ctx, bin, s.Argv[1:]...)
	c.Dir = dir
	c.Stdin, c.Stdout, c.Stderr = stdin, stderr, stderr
	return c.Run()
}

// planLevel is the leveling owed for cwd once the update took or found
// target: the inventory, the host's help (read only when a plugin copy
// stands elsewhere), and one step per plugin copy at another release.
func planLevel(cwd, target string) (copies.Inventory, []copies.Step) {
	inv := ahoy.Copies(cwd)
	if len(copies.Level(inv, target, copies.HostHelp{})) == 0 {
		return inv, nil
	}
	return inv, copies.Level(inv, target, ahoy.HostHelp(cwd))
}

// applyLevel runs the steps and reads the copies again.
func applyLevel(cwd string, steps []copies.Step, stdin io.Reader, stderr io.Writer) copies.Applied {
	return copies.Apply(steps, func(s copies.Step) error { return runHostStep(s, stdin, stderr) },
		func() copies.Inventory { return ahoy.Copies(cwd) })
}
