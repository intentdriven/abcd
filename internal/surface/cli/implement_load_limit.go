package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// newImplementLoadLimitCommand builds `abcd implement load limit`, the front
// door onto a machine limit's run-time effective value (iss-2612111730242945,
// dcn-2612111730178396): bare, it lists every movable limit with the person's
// value and the one the gate reads; with a key and a value it moves that
// limit the safer way, and with --reset it returns it to the person's value.
func newImplementLoadLimitCommand(asJSON *bool) *cobra.Command {
	var reset bool
	cmd := &cobra.Command{
		Use: "limit [<key> <value> | <key> --reset]",
		Long: "List the load gate's limits, or move one at run time, only the safer way.\n\n" +
			"A limit is your own machine setting in " + abcdhome.Display("config.json") + ", which no agent\n" +
			"writes. Its effective value lives in abcd's run state, " + abcdhome.Display(implement.RunLimitsFileRel) + ",\n" +
			"owner-only and written whole, and the gate reads the safer of the two: a ceiling\n" +
			"(" + implement.PreflightSlotsKey + ", " + implement.RaceRunsKey + ", " + implement.NarrowRunsKey + ") the lower, a floor\n" +
			"(" + implement.MemoryFloorMacOSKey + ", " + implement.MemoryFloorLinuxKey + ") the one that shuts sooner.\n" +
			"So an agent may lower a ceiling or tighten a floor, and move it back up to your\n" +
			"value, never past it: a value past yours, or not one the limit takes, is refused\n" +
			"with exit 2 (implement/limit-past-person), writing nothing. A choice is never\n" +
			"moved (providers, keys, oracle routes, facilitator.mode, dogfood and trusted\n" +
			"roots), nor is the spending cap yet: exit 2 (implement/limit-not-movable).\n" +
			"--reset takes the key out of the run state, so your value applies. A run state\n" +
			"that does not parse is replaced whole by --reset, which says so: every run value\n" +
			"in it is gone, and your own values apply. The listing and a move refuse one,\n" +
			"naming that reset. A run state that is not a regular file you own, that another\n" +
			"account can write, that is past its size cap or that cannot be read is never\n" +
			"replaced.\n\n" +
			"A run value lapses a day after it was set, and the gate then reads yours again,\n" +
			"so one a session left behind does not hold the gate low for good; the waiting\n" +
			"line names a value lowered for the run. The verb is open in every\n" +
			"facilitator.mode: it moves only the safer way, so the worst it does is slow\n" +
			"the gate until the value lapses or is reset.",
		Args: func(cmd *cobra.Command, args []string) error {
			switch {
			case reset && len(args) == 0:
				return refused(2, refusal.UsageMissingArgument, "abcd implement load limit: --reset takes one key and no value")
			case reset && len(args) > 1:
				return refused(2, refusal.UsageExtraArgument, "abcd implement load limit: --reset takes one key and no value")
			case !reset && len(args) == 1:
				return refused(2, refusal.UsageMissingArgument, "abcd implement load limit: name the value after the key, or pass --reset")
			case len(args) > 2:
				return refused(2, refusal.UsageExtraArgument, "abcd implement load limit: takes a key and a value at most")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			home, err := abcdhome.MachineHome()
			if err != nil || home == "" {
				return fmt.Errorf("abcd implement load limit: no home directory to keep the run state in")
			}
			out := cmd.OutOrStdout()
			if len(args) == 0 {
				views, err := implement.RunLimits(os.Getenv, home)
				if err != nil {
					return fmt.Errorf("abcd implement load limit: %s", scrubPaths(err))
				}
				return render(out, *asJSON, views, func(w io.Writer) { renderRunLimits(w, views) })
			}
			req := implement.RunLimitRequest{Home: home, Getenv: os.Getenv, Key: args[0], Reset: reset}
			if !reset {
				req.Value = args[1]
			}
			res, err := implement.SetRunLimit(req)
			if err != nil {
				var bad *implement.RunLimitError
				if errors.As(err, &bad) {
					// Every run-limit refusal carries one of the two codes:
					// a key no agent moves, or a value past the person's.
					msg := "abcd implement load limit: " + termsafe.Sanitize(err.Error())
					if refusal.CodeOf(err) == refusal.ImplementLimitNotMovable {
						return refused(2, refusal.ImplementLimitNotMovable, msg)
					}
					return refused(2, refusal.ImplementLimitPastPerson, msg)
				}
				return fmt.Errorf("abcd implement load limit: %s", scrubPaths(err))
			}
			return render(out, *asJSON, res, func(w io.Writer) {
				verb := "moved"
				if res.Reset {
					verb = "reset"
				}
				fmt.Fprintf(w, "abcd implement load limit — %s %s: the gate reads %s (yours: %s), kept in %s\n",
					verb, res.Key, res.Applies, res.Person, res.File)
				if res.ReplacedUnparsed {
					fmt.Fprintf(w, "  %s did not parse, so the whole file was replaced: every run value in it is gone, and your own values apply\n", res.File)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&reset, "reset", false, "take the key out of the run state, so your own value applies")
	return cmd
}

// renderRunLimits is the bare listing, one limit a line.
func renderRunLimits(w io.Writer, views []implement.RunLimitView) {
	wf := summaryFrame(w, false)
	fmt.Fprintln(w, "abcd implement load limit — each limit, yours and the one the gate reads")
	for _, v := range views {
		run := "not moved"
		if v.Effective != "" {
			run = "run " + v.Effective
		}
		what := v.What
		if v.Until != nil {
			what += "; the run's value lapses " + v.Until.Local().Format("2 Jan 15:04")
		}
		fmt.Fprintf(w, "  %s\n", wholeField(wf, fmt.Sprintf("%s: yours %s, %s, the gate reads %s (%s)", v.Key, v.Person, run, v.Applies, what)))
	}
}
