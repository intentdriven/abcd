package cli

// sweep.go — `abcd sweep [--apply]`, the front door of internal/core/sweep
// (itd-2610222214476887, spc-2610230730269295 step 5). Bare, it is the dry
// run: one row per worktree, local branch, branch on origin, reservation and
// waiting inbox report, each with what --apply would do or why it would leave
// the item, and nothing changed but the fetch. --apply acts on what is
// provably spent. The core fetches, judges and acts; this file finds the
// checkout, hands the core its readers and renders the rows.

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/record/match"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/core/sweep"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// sweepOptions is the options the verb hands the core beside the forge,
// the build loop's reader and the working directory: nil in a release, and
// set by a test to fix the probe's clock or process listing. The automatic
// sweep takes them too.
var sweepOptions func(*sweep.Options)

// installAutoSweep installs the automatic sweep (iss-2611150649557869,
// dcn-2611161331159806) in the loop, which runs it after a landing sees its
// pull request merged and at the end of a drain. Each verb that can land a
// lane, close a merged one or end a drain (`abcd build`, `abcd build next`,
// `abcd implement step`, `abcd drain` with or without its drive) installs it
// as its run starts and uninstalls it with restore as the run ends, so no
// later run in the same process (a test's) sweeps through it; it is not
// installed at init, so no hook, whose git calls must run under the hook's
// deadline, ever reaches the sweep.
func installAutoSweep() (restore func()) {
	restore = loop.SetAutoSweeper(sweepOnOwn)
	if autoSweepInstalled != nil {
		autoSweepInstalled()
	}
	return restore
}

// autoSweepInstalled, when a test sets it, is told each time a run installs
// the automatic sweep, while it is installed.
var autoSweepInstalled func()

// sweepOnOwn is the automatic sweep of the checkout at repoRoot, with the
// readers `abcd sweep --apply` is handed, from the process's own working
// directory, so the worktree the process is in is kept; it answers the line
// the act it followed reports. It reads sweep.automatic itself: off, or
// outside a repository abcd manages, it removes nothing.
//
// At a drive's end (loop.AtDriveEnd) it answers one line of counts and the
// command that lists the rows, and where the setting would run it on a
// machine too busy for its reads to prove anything it does not run, and says
// so in one line (iss-2612111459412366).
func sweepOnOwn(ctx context.Context, repoRoot string) string {
	end := loop.AtDriveEnd(ctx)
	cwd, err := os.Getwd()
	if err != nil {
		cwd = repoRoot
	}
	o := sweep.Options{Forge: worktreeForge, Held: loop.HeldWorktrees, Cwd: cwd}
	if sweepOptions != nil {
		sweepOptions(&o)
	}
	ao := sweep.AutoOptions{Options: o}
	if end {
		// The load is judged only for a sweep the setting would run, so a
		// repository that sweeps nothing on its own hears nothing of the load.
		ao.Hold = sweepTooBusy
	}
	a := sweep.Automatic(ctx, repoRoot, ao)
	if end {
		if a.Held != "" {
			return "abcd did not sweep at the drive's end: " + a.Held + "; `abcd sweep` judges every row once it is quieter"
		}
		return a.Summary()
	}
	return a.Text()
}

// sweepTooBusy says why the machine is too busy for a sweep's process and
// worktree reads to prove anything, "" when it is not or no load was read: a
// one-minute load average at or over the one the load gate's waiter opens
// below (implement.WaitLoadLimit). A seam the tests stand a reading in.
var sweepTooBusy = func(ctx context.Context) string {
	// A load that was read stands whatever the rest of the reading did: a
	// process table that could not be read is likelier on the busy machine
	// this skip is for.
	snap, _ := sweepLoadRead(ctx)
	if !snap.HasLoad || snap.Cores <= 0 {
		return ""
	}
	return tooBusyToSweep(snap, implement.WaitLoadLimit(snap.Cores))
}

// sweepLoadRead reads the machine's load for sweepTooBusy, a seam.
var sweepLoadRead = machineload.ReadContext

// tooBusyToSweep is sweepTooBusy's judgement of one reading against limit.
func tooBusyToSweep(snap machineload.Snapshot, limit float64) string {
	if !snap.HasLoad || snap.Load1 < limit {
		return ""
	}
	return fmt.Sprintf("the machine is too busy to prove anything (load %.1f on %d cores, at or over the %.0f the load gate waits below)", snap.Load1, snap.Cores, limit)
}

// newSweepCommand builds `abcd sweep [--apply | --show <group>]`.
func newSweepCommand(asJSON *bool) *cobra.Command {
	var apply bool
	var show string
	cmd := &cobra.Command{
		Use: "sweep [--apply | --show <group>]",
		Long: "List everything this repository has left lying around, and with --apply clear\n" +
			"what is provably spent. It fetches origin first, its branches and the\n" +
			"reservations, then judges each worktree of the repository (in the worktree\n" +
			"store and outside it, the store's strays and the embargo store among them),\n" +
			"each local branch, each branch on origin, each reservation and each report\n" +
			"waiting in abcd's inbox: what --apply would do (remove, save-patch, delete,\n" +
			"dispatch or promote) or why it would keep the item. A reservation branch on\n" +
			"origin is one item, the reservation.\n\n" +
			"It prints how many items can be cleared and how many are kept, the kept ones\n" +
			"in one row per thing that clears them, largest first (branches not merged,\n" +
			"reservations whose record is open or that were touched lately, branches on\n" +
			"origin, a merged branch the local default branch is behind, worktrees, other\n" +
			"branches, other reservations, inbox reports), a short warning for each check\n" +
			"that could not be made, and the command to run next. The default branch, a\n" +
			"release or status branch and origin's HEAD are never cleared, and not counted.\n" +
			"--show <group> lists one group's items, one short row each: clear (what --apply\n" +
			"acts on), unmerged (local branches not merged), worktrees, branches, origin,\n" +
			"reservations or inbox. --json carries every item with its state, reason and\n" +
			"evidence.\n\n" +
			"--apply removes a merged, clean worktree through the store's prune, which\n" +
			"archives its notes first, saves a dirty one's uncommitted work as a patch in\n" +
			"the notes archive and keeps it, deletes a merged local branch with git branch\n" +
			"-d and a merged branch on origin under a lease once nothing still needs it,\n" +
			"dispatches the reservation sweep's workflow when a reservation is spent (it\n" +
			"never deletes one itself), and files each waiting inbox report into the\n" +
			"ledger. Nothing is forced and no process is stopped. Anything dirty,\n" +
			"unmerged, locked, held by a live session, recently written, or that the sweep\n" +
			"cannot classify stays, named with the reason; a check that could not be made\n" +
			"holds every item it could have cleared, and is said once at the top.\n\n" +
			"The bare sweep is the dry run --apply needs: --apply refuses with\n" +
			"dry-run/required unless a bare sweep with the same flags ran in this checkout\n" +
			"within the last " + receipt.BoundText + " and judged the same items the same way after\n" +
			"--apply's own fetch (the same worktrees, branches and tips, reservations and\n" +
			"reports); one bare sweep admits one --apply.\n\n" +
			"Exit 0 when the run acted on something (a dry run: when --apply would), 1 when\n" +
			"it completed and acted on nothing, and 2 on a refusal or a fault, outside a\n" +
			"git checkout or when the fetch fails among them.",
		Example: "  abcd sweep\n  abcd sweep --show unmerged\n  abcd sweep --apply\n  abcd sweep --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed(sweepShowFlag) {
				switch {
				case apply:
					return refused(2, refusal.UsageFlagConflict, "abcd sweep: --show lists one group of the dry run and --apply acts; give one of them (nothing swept)")
				case *asJSON:
					return refused(2, refusal.UsageFlagConflict, "abcd sweep: --show narrows the text to one group, and --json already carries every item; leave one out (nothing swept)")
				case !slices.Contains(sweepShowKeys(), show):
					return refused(2, refusal.UsageInvalidFlagValue, "abcd sweep: --show takes "+strings.Join(sweepShowKeys(), ", ")+" (the value given is not repeated here; nothing swept)")
				}
			}
			return runSweepVerb(cmd, *asJSON, apply, show)
		},
	}
	cmd.Flags().StringVar(&show, sweepShowFlag, "", "list one group's items, one short row each: "+strings.Join(sweepShowKeys(), ", ")+"; changes nothing but the fetch and writes no receipt")
	cmd.Flags().BoolVar(&apply, "apply", false, "act on what is provably spent, after the bare sweep (its dry run) from within the last "+receipt.BoundText+"; without it the sweep changes nothing but the fetch and its receipt")
	return cmd
}

// runSweepVerb runs one sweep from the working directory's checkout and
// renders it, exiting with the result's code; show, when set, lists that
// group of a dry run and records no receipt, so it admits no --apply.
func runSweepVerb(cmd *cobra.Command, asJSON, apply bool, show string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd sweep: " + termsafe.Sanitize(err.Error()) + "; nothing was swept"}
	}
	root, err := gitutil.Toplevel(cwd)
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd sweep: not inside a git checkout; nothing was swept"}
	}
	o := sweep.Options{Forge: worktreeForge, Held: loop.HeldWorktrees, Cwd: cwd}
	if apply {
		o.Match = sweepMatch(cmd.ErrOrStderr(), cwd)
	}
	if sweepOptions != nil {
		sweepOptions(&o)
	}
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}
	// The bare sweep is the dry run --apply stands on (iss-2611281623098395):
	// it leaves a receipt keyed on what it would act on, and --apply judges
	// the same way after its own fetch, refusing before it acts unless that
	// judgement is the one the dry run showed.
	var (
		res    sweep.Result
		runErr error
		doc    any
	)
	text := func(w io.Writer) { writeSummary(w, sweepSummary(res, ""), false) }
	switch {
	case show != "":
		res, runErr = sweep.Run(ctx, root, o, false)
		doc = res
		text = func(w io.Writer) { renderSweepShow(w, res, show) }
	case apply:
		var refusal error
		res, runErr = sweep.RunAdmitted(ctx, root, o, func(dry sweep.Result) error {
			gate, err := newItemsPreviewGate(cmd, nil, root, sweepItems(dry))
			if err == nil {
				err = gate.admit()
			}
			refusal = err
			return err
		})
		if refusal != nil {
			return refusal
		}
		doc = res
	default:
		res, runErr = sweep.Run(ctx, root, o, false)
		doc = res
		if runErr == nil {
			gate, err := newItemsPreviewGate(cmd, nil, root, sweepItems(res))
			if err != nil {
				return &exitError{Code: 2, Msg: "abcd sweep: " + termsafe.Sanitize(err.Error())}
			}
			r, err := gate.record()
			if err != nil {
				return err
			}
			doc = withMember{v: res, key: "real_run", val: gate.realRun(r)}
			text = func(w io.Writer) { writeSummary(w, sweepSummary(res, gate.again), false) }
		}
	}
	if err := render(cmd.OutOrStdout(), asJSON, doc, text); err != nil {
		return err
	}
	switch code := res.ExitCode(); {
	case code == sweep.ExitRefused || runErr != nil:
		msg := res.Refusal
		if msg == "" && runErr != nil {
			msg = runErr.Error()
		}
		return &exitError{Code: sweep.ExitRefused, Msg: "abcd sweep: " + termsafe.Sanitize(msg)}
	case code == sweep.ExitNothing:
		return &exitError{Code: sweep.ExitNothing}
	}
	return nil
}

// sweepItems is what a sweep's dry run keys its receipt on: each item it
// would act on, by its kind and name, with the action, the state it read
// (a branch's tip among it), its path and what a removal takes unarchived
// (sweep.Items). So an item that joins or leaves the acted-on set, or a
// branch whose tip moved on origin after the dry run's fetch, refuses the
// --apply as mismatched; the kept rows are not keyed, since --apply leaves
// them, and the applied run keeps any row its admitted dry run did not show.
func sweepItems(res sweep.Result) map[string]string { return sweep.Items(res) }

// sweepMatch is the filing-time match each promoted inbox report runs,
// configured as `inbox promote` configures it; nil when the checkout has no
// ledger, which files each report unmatched.
func sweepMatch(stderr io.Writer, cwd string) *match.Config {
	ledger, err := capture.LedgerRoot(cwd)
	if err != nil {
		return nil
	}
	mc, _ := resolveMatch(stderr, "sweep", ledger)
	return mc
}
