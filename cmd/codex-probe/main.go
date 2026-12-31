// Command codex-probe runs the probe of the installed Codex version and writes
// its log into this source checkout (itd-2612090324132384, Step 0). The person
// runs it, through scripts/probe-codex.sh. It loads the settings but takes
// neither name from runner.codex: --profile names the profile (reviewer when absent) and --model the model,
// which it asks for at the terminal when absent.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gitutil"
)

func main() {
	ctx, stop := probeContext()
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr))
}

// probeContext ends when the person stops the probe or its terminal closes, so
// that the launch it is on is ended and its fixtures removed.
func probeContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGHUP, syscall.SIGTERM)
}

// askModel asks at the terminal which model the probe's launches name, naming
// first the models codex knows where it has listed any. The wait for the answer
// ends with ctx.
func askModel(ctx context.Context, in io.Reader, out io.Writer) func([]string) (string, error) {
	return func(known []string) (string, error) {
		if len(known) > 0 {
			_, _ = fmt.Fprintf(out, "Codex lists these models for you: %s\n", strings.Join(known, ", "))
		}
		_, _ = fmt.Fprint(out, "Which model shall the probe ask for? Type it as openai/<model>: ")
		answer := make(chan string, 1)
		// A read of a terminal cannot be ended, so it is left to end with the
		// program.
		go func() {
			line, _ := bufio.NewReader(in).ReadString('\n')
			answer <- strings.TrimSpace(line)
		}()
		var line string
		select {
		case line = <-answer:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			return "", errors.New("the probe was stopped")
		}
		if line == "" {
			return "", errors.New("no model was given; type one, or pass --model openai/<model>")
		}
		return line, nil
	}
}

// run is the command: 0 when the log admits the version, 1 when a log was
// written that does not, 2 when no log was made.
func run(ctx context.Context, args []string, getenv func(string) string, in io.Reader, out, errOut io.Writer) int {
	refuse := func(err error) int {
		_, _ = fmt.Fprintln(errOut, "codex-probe:", err)
		return 2
	}
	for _, mark := range occupancy.AgentSessionMarkers {
		if getenv(mark) != "" {
			return refuse(fmt.Errorf("an agent's session runs this (%s is set): the probe starts Codex on your sign-in, "+
				"so it is yours to run, in your own terminal", mark))
		}
	}
	var profile, model string
	for i := 0; i < len(args); i += 2 {
		into := map[string]*string{"--profile": &profile, "--model": &model}[args[i]]
		if into == nil {
			return refuse(fmt.Errorf("it takes --profile <name> and --model openai/<model>, and %q is neither", args[i]))
		}
		if i+1 == len(args) || args[i+1] == "" {
			return refuse(fmt.Errorf("%s needs a value", args[i]))
		}
		*into = args[i+1]
	}
	if profile != "" && !runner.PlainProfileName(profile) {
		return refuse(errors.New("--profile is not a plain folder name"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return refuse(errors.New("no home folder is known"))
	}
	root, err := gitutil.Toplevel(".")
	if err != nil {
		return refuse(errors.New("run it from a source checkout of abcd"))
	}
	log, err := runner.ProbeCodex(ctx, runner.CodexProbe{Home: home, Repo: root, Profile: profile, Model: model,
		Ask: askModel(ctx, in, out), Say: func(s string) { _, _ = fmt.Fprintln(out, s) }})
	// The raw events are kept whether the probe ended or broke off, so that one
	// run is enough to see why.
	kept, keptErr := runner.WriteCodexProbeEvents(root, log)
	switch {
	case keptErr != nil:
		_, _ = fmt.Fprintln(errOut, "codex-probe:", keptErr)
	case kept != "":
		_, _ = fmt.Fprintf(out, "raw events: %s (yours alone to read; never commit it)\n", kept)
	}
	if err != nil {
		return refuse(err)
	}
	written, err := runner.WriteCodexProbeLog(root, log)
	if err != nil {
		return refuse(err)
	}
	for _, item := range log.Items {
		line := fmt.Sprintf("item %d: %s", item.Item, item.Outcome)
		if item.Detail != "" {
			line += ", " + item.Detail
		}
		_, _ = fmt.Fprintln(out, line)
	}
	_, _ = fmt.Fprintln(out, "written:", written)
	if err := runner.CodexProbeLogAdmits(log); err != nil {
		_, _ = fmt.Fprintf(out, "codex %s %v, so abcd starts no review on it; do not commit this log\n", log.Version, err)
		return 1
	}
	_, _ = fmt.Fprintf(out, "codex %s passed every item; commit the log so that abcd admits this version\n", log.Version)
	return 0
}
