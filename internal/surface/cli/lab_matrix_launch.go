package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/intentdriven/abcd/internal/core/matrix"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newLabMatrixLaunchCommand builds `lab matrix launch`: a consented run's
// runner cells' copies launched in the foreground, each by its cell's runner
// in its own clone (spc-2610161949559050 step 11).
func newLabMatrixLaunchCommand(asJSON *bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "launch <lab-id> <run-id> [<task>/<cell>/<repeat>]",
		Long: "abcd lab matrix launch <lab-id> <run-id> [<task>/<cell>/<repeat>]\n\n" +
			"Launch, in the foreground, the copies of a consented run that wait for their\n" +
			"cell's runner; with a key, that one copy alone. The copies of the local models\n" +
			"are made one at a time, and beside them those of each remote provider, one at a\n" +
			"time for each, the remote ones together at most as many at once as the run's\n" +
			"declared concurrency. Each copy's runner is started in its own clone, in the\n" +
			"runners' cell mode, on the blind brief a host cell's copy is made from, with the\n" +
			"cell's route for this launch alone. Nothing stands in for the runner: one that\n" +
			"fails, refuses or answers unparsably is the cell's failure, never handed to the\n" +
			"host; a provider down before the copy began is tried again on the same pin. A\n" +
			"copy something apart from its model refused or ended (its program missing, its\n" +
			"login or key refused, a spending cap, its provider down, or its harness refusing\n" +
			"the read of its brief or the write of its receipt) is recorded as not\n" +
			"started, with its reason, and never scored. A provider-bound clone passes the\n" +
			"secret scan again first. The brief and the receipt sit in the hand-off store, outside\n" +
			"the clone, the clone store and the lab's state. A made copy is checked for\n" +
			"compliance and written as its trial through the secret screen, as a host copy's\n" +
			"hand-back is; a made code copy waits for its hidden tests' result, handed back\n" +
			"with `abcd lab matrix copy --receipt`. A metered copy whose declared cost the\n" +
			"spending cap's remainder does not cover is left waiting and named. Once what the\n" +
			"copies spend reaches the cap while they run, every metered copy at work is\n" +
			"ended and recorded as not started, no other is started, and the local models'\n" +
			"copies go on; the launch says the cap was reached. Every launch\n" +
			"then sizes the repeats of each code task whose pilot is done, as `abcd lab matrix\n" +
			"copy` does, with nothing to launch too: it resumes a sizing a hand-back failed or\n" +
			"left held, and the copies it hands off past the pilot wait for the next launch.\n" +
			"A launch of the whole run then asks each runner judge cell the run waits for,\n" +
			"one at a time, in cell mode, each in a folder of its own in the hand-off store\n" +
			"with only its request to read and its answer to write: a runner reviewer on each\n" +
			"blinded request a drawn review holds, a runner matcher on a check's matcher\n" +
			"request, and a runner proposer on a check's packet once the verdicts are locked.\n" +
			"Its answer is validated as a host judge's is before anything is recorded, and\n" +
			"moves the check's judging on as a host answer does; one that fails, refuses or\n" +
			"does not validate is recorded failed with why, and is never asked again or\n" +
			"handed to the host. Last, every scored copy's clone nothing reads again is\n" +
			"bundled beside the run's clones and deleted, as `abcd lab matrix copy` and `abcd\n" +
			"lab matrix review` do: a writing copy's once it is scored, a code copy's once\n" +
			"its task's review is drawn (or once scored where no reviewer cell is pinned);\n" +
			"one not yet scored keeps its clone. A stop while it packs exits 130, with what was\n" +
			"packed kept and the rest whole.\n\n" +
			"An interrupt, a termination or a hangup stops the launch: every runner at work\n" +
			"is killed with its process group, and each copy it was making is left\n" +
			"interrupted, which is the run's error and never the copy's score; such a copy is\n" +
			"not launched again. A launch killed outright leaves its copies interrupted too,\n" +
			"once its run's launch lock is free, and none of their runners at work: each runs\n" +
			"in a process group that ends once abcd is gone.\n\n" +
			"Refused, exit 2, with nothing launched: a key that is not one, a copy the run\n" +
			"did not hand off, a host cell's copy, a refused cell's, one already launched,\n" +
			"and a cell whose route, source or pin on this machine is not the one the run\n" +
			"recorded. A launch stopped part-way exits 2 and says what it wrote. One launch\n" +
			"per run runs at a time: a second, while one holds the run's launch lock, is\n" +
			"refused at exit 3, naming who holds it. A halted lab exits 1.",
		Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "abcd lab matrix launch"
			root, err := labRoot(verb)
			if err != nil {
				return err
			}
			home, err := matrixHome(verb)
			if err != nil {
				return err
			}
			var only *matrix.TrialKey
			if len(args) == 3 {
				key, err := matrix.ParseTrialKey(args[2])
				if err != nil {
					return verbFailure(verb, err)
				}
				only = &key
			}
			parent := cmd.Context()
			if parent == nil {
				parent = context.Background()
			}
			// A hangup (the terminal closed, the session dropped) stops the
			// launch as an interrupt does: the runners lead process groups of
			// their own, outside the terminal's, so nothing else would end them.
			ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
			defer stop()
			if matrix.StartsRunners(root, args[0], args[1]) {
				if fenced, ok := fenceNotice(cmd, verb, root, false); ok {
					ctx = matrix.Told(ctx, fenced)
				}
			}
			res, err := matrix.LaunchCopies(ctx, root, home, args[0], args[1], only)
			for i := range res.Copies {
				res.Copies[i].Reason = fsutil.RedactHome(res.Copies[i].Reason)
			}
			for i := range res.Judges {
				res.Judges[i].Reason = fsutil.RedactHome(res.Judges[i].Reason)
			}
			if errors.Is(err, matrix.ErrLaunchHeld) {
				return matrixHeld(verb, err)
			}
			if err != nil {
				if len(res.Copies) > 0 || len(res.Judges) > 0 {
					renderLaunch(cmd.ErrOrStderr(), verb, res)
				}
				return verbFailure(verb, err)
			}
			// Every launch sizes the run, whether it launched a copy or not:
			// the sizing is idempotent, so this is the one door that asks
			// again a sizing a hand-back failed, or left held.
			sized, err := matrix.SizeRepeats(root, home, args[0], args[1])
			for _, s := range sized {
				res.Sized = append(res.Sized, redactSizing(s))
			}
			if err != nil {
				renderLaunch(cmd.ErrOrStderr(), verb, res)
				return sizingFailure(verb, "the launch's copies are written", err)
			}
			if res.Bundled, err = bundleScored(ctx, root, home, args[0], args[1]); err != nil {
				renderLaunch(cmd.ErrOrStderr(), verb, res)
				return bundleFailure(verb, "the launch's copies are written", err)
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderLaunch(w, verb, res) })
		},
	}
	return cmd
}

// renderLaunch prints each copy's launch, every field read back from the
// lab's state escaped.
func renderLaunch(w io.Writer, verb string, res matrix.LaunchResult) {
	if len(res.Copies) == 0 {
		fmt.Fprintf(w, "%s %s: no copy waits for its cell's runner\n", verb, termsafe.Sanitize(res.Run))
		renderJudgeAnswers(w, res.Judges)
		renderSizing(w, res.Sized)
		renderBundled(w, res.Bundled)
		return
	}
	fmt.Fprintf(w, "%s %s: %d copies\n", verb, termsafe.Sanitize(res.Run), len(res.Copies))
	if res.CapReached {
		fmt.Fprintln(w, "  the spending cap was reached: it ended a copy, or kept one from starting")
	}
	for _, c := range res.Copies {
		status := string(c.Status)
		if status == "" {
			status = "-"
		}
		fmt.Fprintf(w, "  %-28s %-12s %-11s %s\n", termsafe.Sanitize(c.Key.String()), termsafe.Sanitize(string(c.State)),
			termsafe.Sanitize(status), termsafe.Sanitize(c.Reason))
	}
	renderJudgeAnswers(w, res.Judges)
	renderSizing(w, res.Sized)
	renderBundled(w, res.Bundled)
}

// renderJudgeAnswers prints each runner judge's answer a launch asked for, every
// field read back from the lab's state escaped.
func renderJudgeAnswers(w io.Writer, judges []matrix.JudgeAnswer) {
	for _, j := range judges {
		on := j.Task
		if j.Label != "" {
			on += " " + j.Label
		}
		fmt.Fprintf(w, "  %-9s %-14s %-24s %-11s %s\n", j.Role, termsafe.Sanitize(j.Cell), termsafe.Sanitize(on), j.State, termsafe.SanitizeLine(j.Reason))
	}
}
