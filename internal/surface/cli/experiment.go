package cli

// experiment.go is the front door of a model comparison (itd-2612141509467149):
// `abcd experiment` refuses whoever could not start one, and `abcd experiment
// report` reads back what one found. Starting is the person's own act. An agent
// is turned away by its session's markers, a filter for a cooperating agent's
// mistakes and no more: one that clears the variables is not told apart by any
// check a process can make (adr-42).

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/intentdriven/abcd/internal/core/experiment"
	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// experimentNothing ends each refusal to start.
const experimentNothing = "; nothing was read or started"

// newExperimentCommand builds `abcd experiment` and its report.
func newExperimentCommand(asJSON *bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "experiment",
		Long: "A comparison of models on this repository's own work. Starting one is the\n" +
			"person's own act, at their own terminal: it spends their money and their\n" +
			"machine's time, and it runs code the models wrote. `abcd experiment report`\n" +
			"reads back what a comparison found, and anyone may run it.\n\n" +
			"A start is refused, exit 2, where an agent host's session marker or a run's\n" +
			"ABCD_STAGE_ variable is set, whatever name abcd was started under; where\n" +
			"standard input or output is not a terminal; outside a git checkout; and where\n" +
			"nothing could say whether a try passed: no " + matrix.ExperimentCheckKey + " committed in\n" +
			".abcd/config.json and no earlier run that had hidden tests, or a setting there\n" +
			"that cannot run. The first refusal catches a cooperating agent's mistake and is\n" +
			"no more than that: it proves nothing about who typed.\n\n" +
			"Past those it asks, one screen at a time, what to build, which model reviews\n" +
			"every try, which models build, what to record of the machine while local ones\n" +
			"run, how many times and for how long at most. Where no model can review, it\n" +
			"says so and runs without reviews.\n\n" +
			"The last screen shows how many tries that is, the most time they take (not\n" +
			"counting each try's check, a local model's server starting, or any wait at the\n" +
			"load gate or while a provider is out), what they cost (an estimate: the run\n" +
			"stops at the spending cap) and the command that checks each one, and nothing\n" +
			"is recorded or started until you type y there. ESC goes back to the question\n" +
			"before, with every answer kept, and at the first one leaves, exit 0. Ctrl-C\n" +
			"leaves at any, exit 130. The lab made for the last screen is cleared away on\n" +
			"every way out of it.\n\n" +
			"After the y, where the repository's own check scores the tries, it is run once\n" +
			"on the frozen commit, in a fresh copy with no installed packages and no .git,\n" +
			"before anything is paid; it can take up to 30 minutes. Where it fails, its\n" +
			"last lines are shown and it asks whether to go on; Enter means no, and nothing\n" +
			"is spent.\n\n" +
			"The tries then run with nothing more to type, until the last one ends and its\n" +
			"review is in. Ctrl-C stops them, exit 130, and keeps the tries that had\n" +
			"finished; Ctrl-Z does nothing while they run. A run that ended is exit 0,\n" +
			"whatever its tries came to.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd experiment"
			if err := refuseExperimentToAgent(verb, "starting an experiment"); err != nil {
				return err
			}
			if !connectIsTerminal(cmd.InOrStdin()) || !connectIsTerminal(cmd.OutOrStdout()) {
				return refused(2, refusal.ExperimentOutsideATerminal, verb+": starting an experiment is the person's own act, typed at a terminal, "+
					"and standard input and standard output are not both one; run it yourself in your own terminal, with neither piped"+experimentNothing)
			}
			root, err := experimentRoot(verb)
			if err != nil {
				return err
			}
			has, err := experiment.HasCheck(root)
			if errors.Is(err, matrix.ErrCheckSetting) {
				return refused(2, refusal.ExperimentNotStarted, verb+": "+termsafe.Sanitize(fsutil.RedactHome(scrubPaths(err)))+"; nothing was started")
			}
			if err != nil {
				return experimentFault(verb, err)
			}
			if !has {
				return refused(2, refusal.ExperimentNoCheck, verb+": there is no check to score a try by: "+matrix.ExperimentCheckKey+
					" is not set in the .abcd/config.json committed at HEAD, and no earlier run had hidden tests; commit "+matrix.ExperimentCheckKey+
					", the command that says whether a try passed, and run it again; nothing was started")
			}
			return startExperiment(cmd, root)
		},
	}
	cmd.AddCommand(newExperimentReportCommand(asJSON))
	cmd.AddCommand(newExperimentResumeCommand())
	return cmd
}

// refuseExperimentToAgent refuses act, a start of an experiment or a return to
// one, where the environment says an agent runs it. It reads the environment
// alone, so it answers alike under any program name.
func refuseExperimentToAgent(verb, act string) error {
	name, stage := agentOrStageMarker()
	if name == "" {
		return nil
	}
	why := "an agent host's session marker is set (" + name + "), so an agent's session runs it"
	if stage {
		why = "this process runs in a stage of a run, as an agent abcd launched (" + name + " is set)"
	}
	return refused(2, refusal.ExperimentAgentSession, verb+": "+act+" is the person's own act, and "+why+
		"; run it yourself in your own terminal, outside any session"+experimentNothing)
}

// experimentRoot is the checkout whose experiments verb reads.
func experimentRoot(verb string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", experimentFault(verb, err)
	}
	root, err := gitutil.CheckoutRoot(cwd, labStore)
	if err != nil {
		return "", refused(2, refusal.ExperimentOutsideCheckout, verb+": "+termsafe.Sanitize(scrubPaths(err))+"; nothing was read")
	}
	return root, nil
}

// experimentFault is a read that failed: exit 1, no refusal of the request.
func experimentFault(verb string, err error) error {
	return exitWith(1, refusal.None, verb+": "+termsafe.Sanitize(fsutil.RedactHome(scrubPaths(err))))
}

// newExperimentReportCommand builds `experiment report`.
func newExperimentReportCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "report [<run-id>]",
		Long: "Print what a recorded run found, the latest one when no run is named, from\n" +
			"whichever of this repository's labs holds it. Before the lab's own report, the\n" +
			"one `abcd lab matrix report` prints, stands the kind of check that decided\n" +
			"whether each task's tries passed, or that none is recorded. The latest is the\n" +
			"run started last, whatever started it. It writes nothing.\n\n" +
			"Refused, exit 2: a run this repository's labs do not hold, no run at all, and a\n" +
			"call outside a checkout. A run in a lab a gate holds halted exits 1, and no\n" +
			"earlier run is shown in its place.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "abcd experiment report"
			root, err := experimentRoot(verb)
			if err != nil {
				return err
			}
			run := ""
			if len(args) == 1 {
				if run = args[0]; run == "" {
					return refused(2, refusal.ExperimentUnknownRun, verb+": the run id given is empty; leave it out for the latest run")
				}
			}
			rep, err := experiment.ReadReport(root, run)
			if errors.Is(err, experiment.ErrNoRun) {
				return refused(2, refusal.ExperimentUnknownRun, verb+": "+termsafe.Sanitize(fsutil.RedactHome(err.Error())))
			}
			if err != nil {
				return experimentFault(verb, err)
			}
			return render(cmd.OutOrStdout(), *asJSON, rep, func(w io.Writer) { renderExperimentReport(w, rep) })
		},
	}
}

// renderExperimentReport draws the run's checks, then the lab's own report.
func renderExperimentReport(w io.Writer, r experiment.Report) {
	f := summaryFrame(w, false)
	which := ""
	if r.Latest {
		which = ", the latest run"
	}
	fmt.Fprintf(w, "abcd experiment report — %s%s\n", wholeField(f, r.Run.Run), which)
	if r.Latest && r.UnreadLabs > 0 {
		fmt.Fprintf(w, "  %d of this repository's labs could not be read, so a later run may stand there\n", r.UnreadLabs)
	}
	for _, c := range r.Checks {
		fmt.Fprintf(w, "  check for %s: %s\n", wholeField(f, c.Task), wholeField(f, c.Check))
	}
	fmt.Fprintln(w)
	renderMatrixReport(w, r.Run)
}
