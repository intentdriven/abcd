// Command codex-probe runs the probe of the installed Codex version and writes
// its log into this source checkout (itd-2612090324132384, Step 0). The person
// runs it, through scripts/probe-codex.sh: it takes no argument and reads
// runner.codex from their settings.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

// run is the command: 0 when every item passed, 1 when the log was written
// and an item did not, 2 when no log was made.
func run(ctx context.Context, args []string, getenv func(string) string, out, errOut io.Writer) int {
	refuse := func(err error) int {
		_, _ = fmt.Fprintln(errOut, "codex-probe:", err)
		return 2
	}
	if len(args) != 0 {
		return refuse(errors.New("it takes no argument; it reads runner.codex from your settings"))
	}
	for _, mark := range occupancy.AgentSessionMarkers {
		if getenv(mark) != "" {
			return refuse(fmt.Errorf("an agent's session runs this (%s is set): the probe starts Codex on your sign-in, "+
				"so it is yours to run, in your own terminal", mark))
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return refuse(errors.New("no home folder is known"))
	}
	root, err := gitutil.Run(".", "rev-parse", "--show-toplevel")
	if err != nil {
		return refuse(errors.New("run it from a source checkout of abcd"))
	}
	log, err := runner.ProbeCodex(ctx, runner.CodexProbe{Home: home, Repo: root, Say: func(s string) { _, _ = fmt.Fprintln(out, s) }})
	if err != nil {
		return refuse(err)
	}
	written, err := runner.WriteCodexProbeLog(root, log)
	if err != nil {
		return refuse(err)
	}
	code := 0
	for _, item := range log.Items {
		line := fmt.Sprintf("item %d: %s", item.Item, item.Outcome)
		if item.Detail != "" {
			line += ", " + item.Detail
		}
		if item.Outcome != runner.OutcomePassed {
			code = 1
		}
		_, _ = fmt.Fprintln(out, line)
	}
	_, _ = fmt.Fprintln(out, "written:", written)
	if code == 0 {
		_, _ = fmt.Fprintf(out, "codex %s passed every item; commit the log so that abcd admits this version\n", log.Version)
	} else {
		_, _ = fmt.Fprintf(out, "codex %s did not pass, so abcd starts no review on it\n", log.Version)
	}
	return code
}
