package cli

// `abcd guard probe`: shell lines run in a sandbox to see what they do
// (iss-2612170710530084). core/probe judges and runs; this file reads the
// input, gives it the guard's verdict and prints what came back.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/guard"
	shellprobe "github.com/intentdriven/abcd/internal/core/probe"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/writewall"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// probeWall is this system's wall and probeHomes the homes no line reaches; a
// test stands in its own of each.
var (
	probeWall  = writewall.Here
	probeHomes = writewall.Homes
)

func newGuardProbeCommand(asJSON *bool) *cobra.Command {
	var shell string
	cmd := &cobra.Command{
		Use: "probe <file>|-",
		Long: "Runs shell lines to see what they do, and is the one way an agent tries a\n" +
			"line in a real shell. The lines are read from the file named, or from stdin\n" +
			"when the argument is -, one command to a line; blank lines and comment lines\n" +
			"are passed over. Every line is judged before any starts. A line that holds a\n" +
			"delete's name anywhere, quoted or echoed, or that the shell guard blocks or\n" +
			"cannot read, refuses the whole run, and nothing runs. A line the repository's\n" +
			"guard would block under either facilitator.mode is refused: a merge command\n" +
			"is judged as the person's to approve and a change to a GitHub setting as\n" +
			"under auto, so judging reads no remote.\n" +
			"\n" +
			"Whatever the repository's guard file says, its off switch included, these\n" +
			"are refused: a line that holds a delete's name, a line the bundled entries\n" +
			"block by themselves and a line the guard cannot read. The file can add\n" +
			"refusals of its own. A refusal that rests on the repository's own entry, one\n" +
			"the guard makes only with that repository behind it, goes where the file\n" +
			"takes it away. The probe still starts no program outside its own list.\n" +
			"\n" +
			"Each line runs in its own shell, in the work folder of one new folder, under\n" +
			"rules macOS holds. Read are the system's own programs, libraries and settings,\n" +
			"that folder, the null, zero and random devices and the line's own open files;\n" +
			"whether another file exists, its name and its size can be looked up, its\n" +
			"contents not. Written are that folder and the null device. No terminal is\n" +
			"opened, the network is closed, and only the system's shells and its named\n" +
			"tools for files and text start: no interpreter such as perl or ruby, no\n" +
			"process list, nothing a person installed, no developer tool and no program a\n" +
			"line made or copied (run a script with sh). The environment holds HOME, TMPDIR\n" +
			"and TMPPREFIX inside the folder, PATH with the system's own folders, LC_ALL=C,\n" +
			"SHELL and what the shell sets itself, and nothing inherited.\n" +
			"\n" +
			"A line has 10 seconds and a run 60; an input holds at most 64 lines of 4 KiB\n" +
			"and 64 KiB in all, and 32 KiB of each output is kept. No file a line writes\n" +
			"grows past 64 MiB; the number of files and of processes is not limited. What\n" +
			"stays in a line's process group ends with the line, and with abcd where abcd\n" +
			"is stopped or killed. A process a line moves to a group of its own, with the\n" +
			"shell's job control, is not reached: it stays confined and runs on. The\n" +
			"folder stays after the run.\n" +
			"\n" +
			"The rules are tried first: where they cannot be proven to hold, as on Linux\n" +
			"or inside another sandbox, nothing runs. It stops mistakes and is no\n" +
			"boundary against someone writing lines to get past it.\n" +
			"\n" +
			"Exit status: 0 when the lines ran, whatever each exited with; 1 when a line\n" +
			"was refused or could not be started, or the run was stopped; 2 when they\n" +
			"could not be run. A line the run's 60 seconds leave no time for is reported\n" +
			"as not run and does not change the status.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "guard probe"
			notRead := func(err error) error {
				return refused(2, refusal.GuardProbeNotRead, verb+": "+termsafe.Sanitize(scrubPaths(err))+"; nothing was run")
			}
			input, err := readProbeInput(cmd, args[0])
			if err != nil {
				return notRead(err)
			}
			lines, err := shellprobe.Lines(input)
			if err != nil {
				return notRead(err)
			}
			check, err := probeCheck(cmd.ErrOrStderr())
			if err != nil {
				return notRead(err)
			}
			homes, err := probeHomes()
			if err != nil {
				return refused(2, refusal.GuardProbeUnproven, verb+": the account's home folder could not be read ("+
					termsafe.Sanitize(scrubPaths(err))+"), so nothing was run")
			}
			ctx, stop := probeContext(cmd.Context())
			defer stop()
			res, err := shellprobe.Run(ctx, shellprobe.Options{Shell: shell, Check: check, Wall: probeWall(), Homes: homes}, lines)
			switch {
			case errors.Is(err, shellprobe.ErrUnproven):
				return refused(2, refusal.GuardProbeUnproven, verb+": "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			case err != nil:
				return notRead(err)
			}
			if err := render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { writeProbeResult(w, res, len(lines)) }); err != nil {
				return err
			}
			unstarted := slices.ContainsFunc(res.Lines, func(l shellprobe.Ran) bool { return l.Why != "" })
			if len(res.Refused) > 0 || unstarted || ctx.Err() != nil {
				return exitWith(1, refusal.None, "")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&shell, "shell", shellprobe.DefaultShell, "the shell each line is handed to: bash | sh | zsh")
	return cmd
}

// probeContext ends on a signal that stops abcd, so the running line's group
// ends with it: that group is not the terminal's, and hears none of them.
func probeContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

// readProbeInput reads the named file, or stdin for -, one byte past the limit
// so that shellprobe.Lines refuses a longer one. Only a regular file is read.
func readProbeInput(cmd *cobra.Command, src string) ([]byte, error) {
	if src != "-" {
		return fsutil.ReadGuarded(src, shellprobe.MaxInputBytes)
	}
	return io.ReadAll(io.LimitReader(cmd.InOrStdin(), shellprobe.MaxInputBytes+1))
}

// probeCheck is the verdict a probe asks of each line: the stricter of the
// bundled entries' and the repository's. So what the bundled entries block by
// themselves stands whatever the repository's guard file says, its off switch
// included, and the file can add refusals. A refusal only the repository's
// registry makes goes where the file takes it away. Judging asks nothing
// outside: no facilitator.mode is read, and no delete prover is attached, so a
// delete the registry reads is refused. A rule may refuse under either mode, so
// the repository's registry judges each line under both: as one the person's
// answer is needed for, which is how a merge command is judged, and as under
// auto.
func probeCheck(warnings io.Writer) (func(string) (guard.Decision, error), error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	ld := loadRepoGuardAs(rulesRoot(cwd, warnings), func() (bool, string) {
		return true, "a probe judges a merge command as the person's to approve"
	})
	switch ld.Posture {
	case guard.LoadUnavailable:
		return nil, errors.New("no hazard registry could be loaded")
	case guard.LoadRepoDropped:
		return nil, ld.Err
	}
	repo := ld.Registry
	auto := repo.WithMergeMode(func() (bool, string) { return false, "a probe also judges as under auto" })
	bundled := guard.Defaults()
	return func(line string) (guard.Decision, error) {
		ours, err := bundled.Check(line)
		if err != nil {
			return guard.Decision{}, err
		}
		theirs, err := repo.Check(line)
		if err != nil {
			return guard.Decision{}, err
		}
		underAuto, err := auto.Check(line)
		if err != nil {
			return guard.Decision{}, err
		}
		d := guard.Strictest(ours, theirs)
		// A refusal made under auto alone speaks of a mode nobody read, so
		// it says why it stands here.
		if underAuto.Verdict == guard.VerdictBlock && d.Verdict != guard.VerdictBlock {
			underAuto.Message = "a probe refuses what either facilitator.mode refuses, and auto refuses this: " + underAuto.Message
			return underAuto, nil
		}
		return d, nil
	}, nil
}

// writeProbeResult is the report. A line and what it printed are written
// quoted, so what a shell did with blanks and unprintable runes is seen exactly
// and none of it reaches the terminal as written.
func writeProbeResult(w io.Writer, res shellprobe.Result, asked int) {
	wf := summaryFrame(w, false)
	if len(res.Refused) > 0 {
		fmt.Fprintf(w, "abcd guard probe: nothing was run; %d of %d lines refused\n", len(res.Refused), asked)
		for _, r := range res.Refused {
			fmt.Fprintf(w, "  line %d: %s\n", r.Line, wholeField(wf, r.Why))
		}
		return
	}
	// A run stopped before its first line has no folder.
	if res.Folder == "" {
		fmt.Fprintln(w, "abcd guard probe: the run was stopped before any line started; nothing was run")
		return
	}
	fmt.Fprintf(w, "abcd guard probe: %d lines run with %s, sandboxed to %s\n", len(res.Lines), res.Shell, wholeField(wf, res.Folder))
	for _, l := range res.Lines {
		fmt.Fprintf(w, "line %d: %s\n", l.Line, strconv.Quote(l.Command))
		switch {
		case l.NotRun && l.Why != "":
			fmt.Fprintf(w, "  not run: %s\n", wholeField(wf, fsutil.RedactHome(l.Why)))
			continue
		case l.NotRun:
			fmt.Fprintln(w, "  not run: the run was stopped, or its time was spent")
			continue
		case l.Stopped:
			fmt.Fprintln(w, "  stopped with the run")
		case l.TimedOut:
			fmt.Fprintln(w, "  stopped at its time limit")
		default:
			fmt.Fprintf(w, "  exit %d\n", l.Exit)
		}
		for _, stream := range []struct{ mark, text string }{{"out", l.Stdout}, {"err", l.Stderr}} {
			if stream.text == "" {
				continue
			}
			for _, line := range strings.Split(strings.TrimSuffix(stream.text, "\n"), "\n") {
				fmt.Fprintf(w, "  %s| %s\n", stream.mark, strconv.Quote(line))
			}
		}
		if l.Truncated {
			fmt.Fprintln(w, "  output cut at its limit")
		}
	}
}
