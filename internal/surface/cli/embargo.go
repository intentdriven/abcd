package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/autonomy"
	"github.com/intentdriven/abcd/internal/core/dryrun/receipt"
	"github.com/intentdriven/abcd/internal/core/embargo"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// embargoStore is the noun the checkout resolution names in its refusal.
const embargoStore = "the embargo store"

// newEmbargoCommand builds the `embargo` verb — the front door onto
// internal/core/embargo (itd-2610112239022766, spc-2610120557432880): a
// private security advisory's record kept in the embargo store, never in the
// public ledger, from intake to closing or publication
// (adr-2610120558328615).
func newEmbargoCommand(asJSON *bool) *cobra.Command {
	var list bool
	cmd := &cobra.Command{
		Use: "embargo",
		Long: "Keep this repository's private security advisories private until their fix\n" +
			"ships. Each advisory GitHub holds in triage or draft becomes a private record\n" +
			"in the embargo store, a detached worktree in abcd's machine-scoped worktree\n" +
			"store that is never committed; the link from advisory to record lives in the\n" +
			"store's state, never in the record. Every sub-verb verifies the store before\n" +
			"it reads or writes it, and refuses, writing nothing, when it is on a branch,\n" +
			"tracks a private record, or sits inside this checkout.\n\n" +
			"Every remote call is the person's own `gh` against github.com; abcd holds no\n" +
			"token. close and publish each act on GitHub only with --approve naming the\n" +
			"digest of exactly the text or plan they showed. While facilitator.mode is not\n" +
			"auto a host passes it only after the person, in that session, has seen it and\n" +
			"said yes. Under auto the session passes it itself to publish, and to close an\n" +
			"advisory judged not-a-vulnerability, each only after every step\n" +
			"commands/embargo.md gives for that act, under Publish or Close; a close on\n" +
			"any other verdict still takes that yes. The session passes none by itself\n" +
			"where a step would mean opening a report from outside the project, one whose\n" +
			"writer you cannot name included, and the person's yes is then what it takes.\n\n" +
			"Bare, it counts each advisory judged a vulnerability and not yet closed or\n" +
			"published by its state, and --list lists each by its record and advisory id:\n" +
			"ready to publish when a published release holds every fix commit recorded for\n" +
			"it (`abcd embargo fixed`, or the fix commit its private record, resolved in\n" +
			"the store, names), with the publish command that shows its plan, naming that\n" +
			"release; waiting, with why, when its fix is recorded and not yet in one; or\n" +
			"with no fix recorded. A plan prints what reporters wrote, so that command is\n" +
			"not a next step for whoever reads it: commands/embargo.md, Publish, says who\n" +
			"may run it and when. Which release holds a fix is read from the\n" +
			"commits as stored; origin's tags and GitHub's release are read only for a\n" +
			"release tag that holds one. Bare writes nothing and publishes nothing; `abcd\n" +
			"embargo queue` is the act that queues a step for the person's return.\n\n" +
			"Exit 2 on a refusal (nothing written) and on a check finding.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd embargo"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			res, err := embargo.Status(embargo.StatusRequest{Home: home, RepoRoot: root})
			if err != nil {
				return embargoFailure(verb, err)
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				if list {
					writeSummary(w, embargoRowsSummary(res), false)
					return
				}
				writeSummary(w, embargoSummary(res), false)
			})
		},
	}
	cmd.Flags().BoolVar(&list, "list", false, "list each advisory held, by state, with its record and advisory id; writes nothing")
	cmd.AddCommand(newEmbargoIntakeCommand(asJSON), newEmbargoTriageCommand(asJSON), newEmbargoFixedCommand(asJSON),
		newEmbargoQueueCommand(asJSON), newEmbargoCloseCommand(asJSON), newEmbargoCheckCommand(asJSON), newEmbargoPublishCommand(asJSON))
	return cmd
}

// embargoQueueOutput is `abcd embargo queue`'s output: the record id of each
// advisory ready to publish (Ready), each whose publish step this call queued
// for the person's return (Queued), and each whose step was queued already
// (AlreadyQueued).
type embargoQueueOutput struct {
	NoStore       bool     `json:"no_store,omitempty"`
	Ready         []string `json:"ready"`
	Queued        []string `json:"queued"`
	AlreadyQueued []string `json:"already_queued"`
}

// newEmbargoQueueCommand builds `abcd embargo queue`: while the person is
// away, the act that queues one step for their return for each advisory
// ready to publish, at most once each. Bare `abcd embargo` only lists them.
func newEmbargoQueueCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "queue",
		Long: "While the person is away (`abcd mode autonomous`), queue one step for their\n" +
			"return for each advisory bare `abcd embargo` lists as ready to publish, naming\n" +
			"its private record, the release that holds its fix and the publish command that\n" +
			"shows its plan, never the advisory's id or title. A step already queued is not\n" +
			"queued again: the check and the append are one write under the away store's\n" +
			"lock, so two runs at once queue it once. It writes nothing in the embargo store\n" +
			"and publishes nothing; `abcd mode back` prints the steps.\n\n" +
			"Exit 2 when the person is not away or the away record cannot be read, and on a\n" +
			"refusal; nothing is queued. Exit 1 when a step cannot be queued, naming each\n" +
			"queued before it.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd embargo queue"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			switch _, away, err := autonomy.AwayAt(root, autonomy.Options{}); {
			case err != nil:
				return refused(2, refusal.EmbargoNotAway, verb+": the away record cannot be read ("+termsafe.Sanitize(fsutil.RedactHome(err.Error()))+"); nothing queued")
			case !away:
				return refused(2, refusal.EmbargoNotAway, verb+": the person is not away (`abcd mode autonomous` says they are), so there is no return to queue a step for; nothing queued: tell them instead")
			}
			res, err := embargo.Status(embargo.StatusRequest{Home: home, RepoRoot: root})
			if err != nil {
				return embargoFailure(verb, err)
			}
			out := embargoQueueOutput{NoStore: res.NoStore, Ready: []string{}, Queued: []string{}, AlreadyQueued: []string{}}
			for _, r := range res.Ready {
				out.Ready = append(out.Ready, r.IssueID)
				queued, _, err := autonomy.QueueStepOnceAct(root, embargoPublishStep(r), "publish", autonomy.Options{})
				switch {
				case errors.Is(err, autonomy.ErrNotAway):
					return refused(2, refusal.EmbargoNotAway, verb+": the person came back before the publish step for "+r.IssueID+" was queued"+queuedSoFar(out.Queued))
				case err != nil:
					return exitWith(1, refusal.None, verb+": the publish step for "+r.IssueID+" could not be queued ("+termsafe.Sanitize(fsutil.RedactHome(err.Error()))+")"+queuedSoFar(out.Queued))
				case queued:
					out.Queued = append(out.Queued, r.IssueID)
				default:
					out.AlreadyQueued = append(out.AlreadyQueued, r.IssueID)
				}
			}
			return render(cmd.OutOrStdout(), *asJSON, out, func(w io.Writer) {
				switch {
				case out.NoStore:
					fmt.Fprintln(w, "abcd embargo queue — this repository has no embargo store on this machine; nothing queued")
					return
				case len(out.Ready) == 0:
					fmt.Fprintln(w, "abcd embargo queue — no advisory is ready to publish; nothing queued")
					return
				}
				if len(out.Queued) > 0 {
					fmt.Fprintf(w, "abcd embargo queue — the person is away: queued the publish step for %s for their return (`abcd mode back` lists it); nothing was published\n",
						strings.Join(out.Queued, ", "))
				}
				if len(out.AlreadyQueued) > 0 {
					fmt.Fprintf(w, "abcd embargo queue — already queued for their return: %s; nothing queued again\n", strings.Join(out.AlreadyQueued, ", "))
				}
			})
		},
	}
}

// queuedSoFar is the clause naming the steps a queue run queued before it
// stopped, or that it queued none.
func queuedSoFar(ids []string) string {
	if len(ids) == 0 {
		return "; nothing queued"
	}
	return "; queued before it: " + strings.Join(ids, ", ")
}

// embargoPublishStep is the step queued for the person's return for one
// advisory ready to publish. It names the private record and the release,
// never the advisory's id or title, and leaves the publication to the person.
func embargoPublishStep(r embargo.ReadyAdvisory) string {
	return "Publish the advisory held under embargo as " + r.IssueID + ": its fix is in the published release " + r.Release +
		". For the person, not an agent: run `" + r.PublishWith + "`, read the plan, and approve it if it is right."
}

func newEmbargoFixedCommand(asJSON *bool) *cobra.Command {
	var replace bool
	cmd := &cobra.Command{
		Use: "fixed <iss-N|GHSA-id> <commit>...",
		Long: "Record the commits that fix one advisory judged a vulnerability and not yet\n" +
			"closed or published, in the embargo store's state and nowhere else: the public\n" +
			"ledger and this checkout are never written. Each commit is named by its id,\n" +
			"abbreviated or full (7 to 64 lower-case hex digits; a ref name is refused), and\n" +
			"must be a commit of this repository; it is kept by its full id. A commit already\n" +
			"recorded is not recorded twice; --replace swaps the recorded list for the\n" +
			"commits named.\n\n" +
			"Bare `abcd embargo` then lists the advisory as ready to publish once a published\n" +
			"release holds every recorded commit, and the publication plan takes them as the\n" +
			"advisory's fix when no record of it is resolved in the release. Finding those\n" +
			"commits can mean reading the report, so for one from outside the project, or\n" +
			"whose writer you cannot name, the person records them and no agent does.\n\n" +
			"This verb sends\n" +
			"nothing to GitHub, and while the technical facilitator is not on auto,\n" +
			"publishing stays yours.",
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "abcd embargo fixed"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			res, err := embargo.RecordFix(embargo.FixRequest{Home: home, RepoRoot: root, Target: args[0], Commits: args[1:], Replace: replace})
			if err != nil {
				return embargoFailure(verb, err)
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				fmt.Fprintf(w, "abcd embargo fixed — %s (%s) records %s in the store (%d added)\n",
					res.GHSAID, res.IssueID, countOf(len(res.FixCommits), "fix commit"), len(res.Added))
				for _, c := range res.FixCommits {
					fmt.Fprintf(w, "  %s\n", c)
				}
				fmt.Fprintln(w, "next: abcd embargo (lists it as ready to publish once a published release holds every fix commit)")
			})
		},
	}
	cmd.Flags().BoolVar(&replace, "replace", false, "replace the recorded fix commits with those named, instead of adding to them")
	return cmd
}

// embargoPlace is the checkout root and abcd's home a sub-verb acts on.
func embargoPlace(verb string) (root, home string, err error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	root, err = gitutil.CheckoutRoot(cwd, embargoStore)
	if err != nil {
		return "", "", refused(2, refusal.EmbargoOutsideCheckout, verb+": "+err.Error()+" (nothing written)")
	}
	home, err = os.UserHomeDir()
	if err != nil || home == "" {
		return "", "", refused(2, refusal.EmbargoUnknownHome, verb+": the home directory cannot be named, so there is no abcd home to keep the embargo store in (nothing written)")
	}
	return root, home, nil
}

// embargoFailure maps a core error to its exit: a refusal is 2; a close or a
// publication GitHub did not confirm is 1, naming where it stopped; anything
// else is a fault at 1. Every message is home-redacted.
func embargoFailure(verb string, err error) error {
	msg := fsutil.RedactHome(strings.TrimPrefix(err.Error(), "embargo: "))
	var r *embargo.RefusalError
	if errors.As(err, &r) {
		// The code the core put on the refusal where its cure is a step of
		// its own (no store yet, nothing to check), and otherwise
		// embargo/invalid-request, whose message names the remedy.
		ref := refusal.CodeOf(err)
		if ref == refusal.None {
			ref = refusal.EmbargoInvalidRequest
		}
		if ref == refusal.EmbargoNotOnAuto {
			// It waits on the person, as every exit 3 does.
			return exitWith(3, ref, verb+": "+msg)
		}
		return exitWith(2, ref, verb+": "+msg)
	}
	var cf *embargo.CloseFailedError
	var pf *embargo.PublishFailedError
	if errors.As(err, &cf) || errors.As(err, &pf) {
		return exitWith(1, refusal.None, verb+": "+msg)
	}
	return fmt.Errorf("%s: %s", verb, msg)
}

func newEmbargoIntakeCommand(asJSON *bool) *cobra.Command {
	return &cobra.Command{
		Use: "intake",
		Long: "List the repository's security advisories in the triage and draft states\n" +
			"(GitHub's REST API, through your own `gh`) and mint one private record per\n" +
			"advisory not seen before, in the embargo store's own ledger. The store is\n" +
			"made on first use, detached at the default branch's tip. Severity maps\n" +
			"critical to critical, high to major, medium and low to minor; an advisory\n" +
			"with no severity is listed, not recorded, for the person to set one on GitHub:\n" +
			"choosing it takes reading the report, and for one from outside the project,\n" +
			"or whose writer you cannot name, no agent opens it. A\n" +
			"re-run records nothing twice. Nothing is written to this checkout's ledger\n" +
			"or committed anywhere.\n\n" +
			"Each advisory the store holds that GitHub lists in neither state is read\n" +
			"from GitHub on its own. One GitHub reports published is recorded published, at\n" +
			"GitHub's own published_at, which releases it from the check; one it reports\n" +
			"closed is recorded closed, at its closed_at, only when its verdict is\n" +
			"not-abcds, not-a-vulnerability or public-track. Each recorded is listed as\n" +
			"ended. One GitHub cannot tell (a failed read, a 404 or 403 on its read, an\n" +
			"unknown state, a missing or malformed time), or reports closed while the\n" +
			"store holds it otherwise, is listed as unread, with the reason, and left\n" +
			"under embargo to be read again. A missing gh, a gh signed in to no account or\n" +
			"holding a token GitHub rejects, or a refusal naming the advisory scope,\n" +
			"refuses the intake with nothing recorded. Each published advisory whose\n" +
			"private record is resolved in the store and not yet in this checkout's\n" +
			"ledger is listed with the command that restores it.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd embargo intake"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			res, err := embargo.Intake(embargo.IntakeRequest{Home: home, RepoRoot: root})
			if err != nil {
				return embargoFailure(verb, err)
			}
			res.Store = fsutil.DisplayPath(res.Store)
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderEmbargoIntake(w, res) })
		},
	}
}

func renderEmbargoIntake(w io.Writer, res embargo.IntakeResult) {
	fmt.Fprintf(w, "abcd embargo intake — %s: %s, %d already held, %d needing a severity\n",
		termsafe.Sanitize(res.Repo), countOf(len(res.Minted), "new private record"), len(res.Held), len(res.NeedsSeverity))
	for _, m := range res.Minted {
		fmt.Fprintf(w, "  minted %s for %s (%s)\n", m.IssueID, m.GHSAID, m.Severity)
	}
	for _, id := range res.NeedsSeverity {
		fmt.Fprintf(w, "  no record yet: %s has no severity this abcd maps, and the check holds it under embargo; the person sets one on GitHub, then intake runs again\n", id)
	}
	renderForgeEnds(w, res.Ended, res.Unread)
	renderRestores(w, res.Restores)
	created := ""
	if res.StoreCreated {
		created = " (made now)"
	}
	fmt.Fprintf(w, "store: %s%s\n", termsafe.Sanitize(res.Store), created)
	if len(res.Minted) > 0 {
		fmt.Fprintln(w, "next: for a report you know the project's own people wrote, abcd embargo triage <iss-N|GHSA-id> <verdict> --by \"<who decided>\" --dry-run, then the same call without --dry-run")
		fmt.Fprintln(w, "any other, one whose writer you cannot name included, is from outside the project: the person reads it and gives the verdict, and no agent opens it (nothing here names a writer)")
	}
}

func newEmbargoTriageCommand(asJSON *bool) *cobra.Command {
	var by, reason, existsWithout, cannotHelp string
	var dryRun bool
	cmd := &cobra.Command{
		Use: "triage <iss-N|GHSA-id> <verdict> [--dry-run]",
		Long: "Record your verdict on one private advisory, with who decided it (--by) and\n" +
			"when (the clock, never typed). The verdicts:\n\n" +
			"  vulnerability        the record stays open in the store, to be fixed\n" +
			"  not-abcds            needs --exists-without and --cannot-help, the two\n" +
			"                       halves of abcd-fixes-what-it-adds\n" +
			"  not-a-vulnerability  needs --reason\n" +
			"  public-track         needs --reason; prints the `abcd capture` command to\n" +
			"                       run in the public checkout\n\n" +
			"Every verdict but vulnerability moves the record to the store's wontfix/ and\n" +
			"drafts the closing explanation, printed here, for `abcd embargo close`. A\n" +
			"second triage of the same advisory keeps the earlier verdict in its history. An\n" +
			"unknown verdict, or one missing its reason, is refused with nothing written.\n\n" +
			"A verdict is recorded only after `abcd embargo triage <iss-N|GHSA-id> <verdict> ... --dry-run` of the\n" +
			"same call: the dry run makes every check the triage makes and names the record's move, the draft\n" +
			"and the saved state, changing nothing, and the triage refuses (dry-run/required) unless it ran\n" +
			"within the last " + receipt.BoundText + " over the same files. The verdict stays yours, unless\n" +
			"facilitator.mode is auto, as origin's default branch holds it when fetched: then an agent records\n" +
			"it with --by " + embargo.TechnicalFacilitator + ", a name refused (exit 3) while the mode is not auto.\n" +
			"That refusal is a mistake filter, not a boundary: --by is free text, and only the name's obvious\n" +
			"spellings (any case, spaces or underscores for the hyphen) are caught.\n\n" +
			"A report from outside the project is yours to judge on auto too, and no agent is to open one. So is\n" +
			"one whose writer you cannot name: nothing intake prints tells who sent a report. abcd does not\n" +
			"refuse an agent's verdict on such a report yet.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "abcd embargo triage"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			req := embargo.TriageRequest{Home: home, RepoRoot: root, Target: args[0], Verdict: args[1],
				By: by, Reason: reason, ExistsWithout: existsWithout, CannotHelp: cannotHelp}
			// The mode is read only for the technical facilitator's name, the one
			// --by it decides (dcn-2612111730178396), and as the merge gate
			// reads it: origin's default branch just fetched, never a ref this
			// checkout holds, a failed read counting as human. The dry run and
			// the real run both come through here, so they read it alike.
			if embargo.IsFacilitatorName(by) {
				req.FacilitatorAuto = fetchedAuto(root)
			}
			// The real run plans first, so it refuses exactly as its dry run
			// did, then stands on the dry run's receipt, kept in abcd's home
			// since the store is no checkout (iss-2611281623098395). The
			// verdict stays whoever's it is: the dry run only shows what
			// recording it would move and write.
			planned, plan, err := embargo.PlanTriage(req)
			if err != nil {
				return embargoFailure(verb, err)
			}
			gate, err := newPreviewGate(cmd, args, "", plan)
			if err != nil {
				return err
			}
			if dryRun {
				r, err := gate.record()
				if err != nil {
					return err
				}
				planned.DraftPath = fsutil.DisplayPath(planned.DraftPath)
				return renderPreview(cmd.OutOrStdout(), *asJSON, "", gate, planned, plan, r, func(w io.Writer) {
					fmt.Fprintf(w, "  %s (%s): %s, by %s; the record would be %s in the store\n",
						planned.GHSAID, planned.IssueID, planned.Verdict, termsafe.Sanitize(planned.DecidedBy), planned.RecordStatus)
				})
			}
			if err := gate.admit(); err != nil {
				return err
			}
			res, err := embargo.Triage(req)
			if err != nil {
				return embargoFailure(verb, err)
			}
			res.DraftPath = fsutil.DisplayPath(res.DraftPath)
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderEmbargoTriage(w, res) })
		},
	}
	cmd.Flags().StringVar(&by, "by", "", "who decided the verdict (required); "+embargo.TechnicalFacilitator+" for an agent's under facilitator.mode auto, never on a report from outside the project or from a writer you cannot name")
	cmd.Flags().StringVar(&reason, "reason", "", "why: required for not-a-vulnerability and public-track")
	cmd.Flags().StringVar(&existsWithout, "exists-without", "", "not-abcds: why the problem would exist without abcd")
	cmd.Flags().StringVar(&cannotHelp, "cannot-help", "", "not-abcds: why abcd cannot help without changing how the repository works")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, previewFlagUsage)
	return cmd
}

func renderEmbargoTriage(w io.Writer, res embargo.TriageResult) {
	fmt.Fprintf(w, "abcd embargo triage — %s (%s): %s, decided by %s at %s; the record is %s in the store\n",
		res.GHSAID, res.IssueID, res.Verdict, termsafe.Sanitize(res.DecidedBy), res.DecidedAt.Format("2006-01-02T15:04:05Z"), res.RecordStatus)
	if res.Draft != "" {
		fmt.Fprintf(w, "closing draft (%s):\n", termsafe.Sanitize(res.DraftPath))
		for _, line := range strings.Split(strings.TrimRight(res.Draft, "\n"), "\n") {
			fmt.Fprintf(w, "  | %s\n", termsafe.Sanitize(line))
		}
		fmt.Fprintf(w, "next: abcd embargo close %s (shows the text and its digest; nothing is sent)\n", res.GHSAID)
	}
	if res.CaptureCommand != "" {
		fmt.Fprintf(w, "run in the public checkout:\n  %s\n", termsafe.Sanitize(res.CaptureCommand))
		fmt.Fprintln(w, "its words are the person's to write where the report is from outside the project or you cannot name its writer")
	}
}

func newEmbargoCloseCommand(asJSON *bool) *cobra.Command {
	var approve string
	cmd := &cobra.Command{
		Use: "close <iss-N|GHSA-id>",
		Long: "Close one advisory whose verdict is not-abcds, not-a-vulnerability or\n" +
			"public-track on GitHub, with the closing explanation its triage drafted; a\n" +
			"public-track verdict recorded before triage drafted one has it drafted now\n" +
			"from the reason the store keeps. GitHub offers no comment on a repository\n" +
			"advisory, so the explanation is posted at the head of the advisory's\n" +
			"description, with the reporter's own text kept whole below a separator line.\n\n" +
			"Without --approve it reads the advisory and shows exactly the text that would\n" +
			"be posted and the digest that approves it; nothing but that read is sent. With\n" +
			"--approve <digest> it re-reads both and closes only when the digest is the\n" +
			"one over exactly that text and the description as read, then reads the\n" +
			"advisory back to confirm it is closed with the text. A digest for any other\n" +
			"text sends nothing. While facilitator.mode is not auto a host passes --approve\n" +
			"only after the person, in that session, has seen the text and said yes to it.\n" +
			"Under auto the session passes it itself for an advisory judged\n" +
			"not-a-vulnerability, only after every step in the Close section of\n" +
			"commands/embargo.md; on any other verdict it still takes that yes. It passes\n" +
			"none by itself where a step would mean opening a report from outside the\n" +
			"project, one whose writer you cannot name included; that close takes the\n" +
			"person's yes too.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const verb = "abcd embargo close"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			res, err := embargo.Close(embargo.CloseRequest{Home: home, RepoRoot: root, Target: args[0], Approve: approve})
			if err != nil {
				return embargoFailure(verb, err)
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderEmbargoClose(w, res) })
		},
	}
	cmd.Flags().StringVar(&approve, "approve", "", "the digest shown for the text; only on the person's yes to exactly that text, save where facilitator.mode auto lets the session pass it after the Close steps of commands/embargo.md")
	return cmd
}

func renderEmbargoClose(w io.Writer, res embargo.CloseResult) {
	if res.Closed && res.Reconciled {
		at := ""
		if res.ClosedAt != nil {
			at = " at " + res.ClosedAt.Format("2006-01-02T15:04:05Z")
		}
		fmt.Fprintf(w, "abcd embargo close — GitHub already reports %s (%s) closed; closed_at is recorded from that%s, and nothing was sent\n",
			res.GHSAID, res.IssueID, at)
		if res.TextHeld != nil && !*res.TextHeld {
			fmt.Fprintln(w, "its description does not begin with the drafted text: the person looks at the advisory on GitHub")
		}
		return
	}
	if res.Closed {
		at := ""
		if res.ClosedAt != nil {
			at = " at " + res.ClosedAt.Format("2006-01-02T15:04:05Z")
		}
		fmt.Fprintf(w, "abcd embargo close — %s (%s) is closed on GitHub with the approved text%s, confirmed by reading it back\n",
			res.GHSAID, res.IssueID, at)
		return
	}
	fmt.Fprintf(w, "abcd embargo close — %s (%s), verdict %s, %s on GitHub; nothing was sent\n",
		res.GHSAID, res.IssueID, res.Verdict, res.ForgeState)
	fmt.Fprintln(w, "the text that would be posted at the head of the advisory's description:")
	for _, line := range strings.Split(strings.TrimRight(res.Text, "\n"), "\n") {
		fmt.Fprintf(w, "  | %s\n", termsafe.Sanitize(line))
	}
	fmt.Fprintf(w, "digest: %s\n", res.Digest)
	fmt.Fprintf(w, "approve with: %s\nwho may pass it, and when: abcd explain embargo close\n", res.ApproveWith)
}

func newEmbargoCheckCommand(asJSON *bool) *cobra.Command {
	var rng string
	var files, allow []string
	cmd := &cobra.Command{
		Use: "check",
		Long: "The outbound embargo check: before anything is made public, read a commit\n" +
			"range (--range <a>..<b>: each commit's message and the lines it adds, a\n" +
			"merge's being those it adds against every parent) and any texts (--file\n" +
			"<path>, repeatable; - reads stdin), and refuse every unpublished advisory's\n" +
			"id, a CVE id reserved for one, its title, the store's location on this\n" +
			"machine, and any other advisory id --allow does not name and GitHub does\n" +
			"not list among this repository's published advisories (asked only when\n" +
			"such an id is found). A finding names where the match is and never repeats\n" +
			"it.\n\n" +
			"Limits: a title shorter than 12 characters is not matched on its own (its\n" +
			"id still is); a paraphrase or a count (\"fixes several private reports\") is\n" +
			"not recognised, and stays the author's to avoid; an advisory id of the\n" +
			"placeholder form, each four-character group one character repeated\n" +
			"(GHSA-xxxx-xxxx-xxxx), is not refused as unlisted, though one the store\n" +
			"holds is still refused by its id. The check warns when the last intake is\n" +
			"more than a day old.\n\n" +
			"Exit 0 clean, or when no embargo store exists on this machine; exit 2 on any\n" +
			"finding.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd embargo check"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			res, err := embargo.CheckContext(cmd.Context(), embargo.CheckRequest{Home: home, RepoRoot: root, Range: rng, Files: files,
				Stdin: cmd.InOrStdin(), Allow: allow})
			if err != nil {
				return embargoFailure(verb, err)
			}
			for i := range res.Findings {
				res.Findings[i].Source = fsutil.RedactHome(res.Findings[i].Source)
			}
			// A finding's document is the refusal's, so it carries no next
			// steps (spc-2610301431108175 step 6).
			emit := render
			if !res.Clean() {
				emit = renderRefused
			}
			if rerr := emit(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderEmbargoCheck(w, res) }); rerr != nil {
				return rerr
			}
			if !res.Clean() {
				// A finding refuses the text, and the findings are already
				// rendered: the refusal carries its code and no message, so
				// Run adds the code's line alone and repeats nothing found.
				return refused(2, refusal.EmbargoEmbargoedText, "")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&rng, "range", "", "a commit range <a>..<b> whose messages and added lines are read")
	cmd.Flags().StringArrayVar(&files, "file", nil, "a text to read (repeatable; - reads stdin)")
	cmd.Flags().StringArrayVar(&allow, "allow", nil, "an advisory id of another project, already public, that may appear (repeatable)")
	return cmd
}

func renderEmbargoCheck(w io.Writer, res embargo.CheckResult) {
	read := fmt.Sprintf("read %s and %s", countOf(res.Commits, "commit"), countOf(res.Files, "text"))
	if res.NoStore {
		fmt.Fprintf(w, "abcd embargo check — clean: %s; %s\n", res.Note, read)
		return
	}
	verdict := "clean"
	if !res.Clean() {
		verdict = "REFUSED, " + countOf(len(res.Findings), "finding")
	}
	fmt.Fprintf(w, "abcd embargo check — %s: %s under embargo; %s\n", verdict, advisoryCount(res.UnderEmbargo), read)
	if res.Note != "" {
		fmt.Fprintln(w, termsafe.Sanitize("note: "+res.Note))
	}
	if len(res.Allowed) > 0 {
		fmt.Fprintf(w, "  allowed: %s\n", strings.Join(res.Allowed, ", "))
	}
	for _, f := range res.Findings {
		where := f.Source
		if f.Where != "" {
			where += ", " + f.Where
		}
		if f.Line > 0 {
			where += fmt.Sprintf(", line %d", f.Line)
		}
		line := fmt.Sprintf("  %s  %s", f.Kind, where)
		if f.Snippet != "" {
			line += ": " + f.Snippet
		}
		fmt.Fprintln(w, termsafe.Sanitize(line))
	}
	switch {
	case res.IntakeAt == nil:
		fmt.Fprintln(w, "warning: intake has never run here, so an advisory reported on GitHub may be missing from the check; run `abcd embargo intake`")
	case res.IntakeStale:
		fmt.Fprintf(w, "warning: the last intake was at %s, more than a day ago; run `abcd embargo intake` so a newer advisory is in the check\n",
			res.IntakeAt.Format("2006-01-02T15:04:05Z"))
	}
}

func newEmbargoPublishCommand(asJSON *bool) *cobra.Command {
	var release, approve string
	cmd := &cobra.Command{
		Use: "publish",
		Long: "A plan prints what reporters wrote about the affected packages. While any\n" +
			"advisory still open is from outside the project, or may be (one whose writer\n" +
			"you cannot name counts as outside), make a plan only when `abcd mode` shows no\n" +
			"away record and the person has just asked for this publication in their own\n" +
			"words, here in this session.\n\n" +
			"Show the publication plan for the release tag (--release, default the highest\n" +
			"published release): for each advisory judged a vulnerability and not yet\n" +
			"published, its record resolved in that release, its fix commit, the first\n" +
			"published release holding the fix, the patched version that gives, and the\n" +
			"affected range in GitHub's form. A vMAJOR.MINOR.PATCH tag is a published\n" +
			"release when origin holds the tag at the object this checkout holds and GitHub\n" +
			"reports its release neither a draft nor a prerelease; any other tag gives no\n" +
			"patched version, and --release naming one is refused. When origin's tags, or\n" +
			"GitHub's answer for a release, cannot be read, the plan refuses with nothing\n" +
			"recorded, and so does an origin naming another repository than the store's. The\n" +
			"security rule keeps a security record out of every committed tree until its\n" +
			"advisory is published, so when the release carries no public record the\n" +
			"evidence is the advisory's private record, resolved in the embargo store's own\n" +
			"ledger with the full id of its fix commit; nothing else the store holds is\n" +
			"taken. An advisory resolved in neither, whose fix is in no published release up\n" +
			"to the release, whose package is not set on GitHub, or whose text carries a\n" +
			"secret, a private name or another advisory still under embargo is left out,\n" +
			"saying why. Without --approve nothing but reads is sent.\n\n" +
			"Every plan first reads from GitHub each advisory the store holds that is\n" +
			"neither published nor closed, as intake does: it records each published one,\n" +
			"and each closed one whose verdict ends its private track, at GitHub's own\n" +
			"time, lists each it recorded as ended, and lists each it could not tell, or\n" +
			"found closed while the store holds it otherwise, as unread, left under\n" +
			"embargo; a 404 or 403 on an advisory's read leaves it unread. When every read\n" +
			"meets one, the plan asks once for the repository's advisory listing: if it\n" +
			"answers, the scope is proven and the plan goes on; if GitHub refuses it, or\n" +
			"it fails otherwise, the plan refuses. A missing gh, a gh signed in to no\n" +
			"account or holding a token GitHub rejects, or a refusal naming the advisory\n" +
			"scope, refuses the plan with nothing recorded.\n\n" +
			"With --approve <digest> of exactly the plan shown it publishes one advisory as\n" +
			"a canary and reads it back, then the rest the same way, stopping at the first\n" +
			"mismatch, and confirms none is left in draft. Every plan and publication\n" +
			"lists each published advisory whose private record is resolved in the store\n" +
			"and not yet in this checkout's ledger, with the command that copies it into\n" +
			"the public ledger, until the checkout holds it. While facilitator.mode is not\n" +
			"auto a host passes --approve only after the person, in that session, has seen\n" +
			"the plan and said yes to it. Under auto the session passes it itself once\n" +
			"intake leaves nothing unread, the recorded commits are checked in the released\n" +
			"code to fix the whole report, and the text describes or points at no other\n" +
			"advisory still open; then it reads each published advisory back. It passes none\n" +
			"by itself where a check would mean opening a report from outside the project\n" +
			"or from a writer you cannot name.\n" +
			"There it takes the person's yes, given as while the mode is not auto.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const verb = "abcd embargo publish"
			root, home, err := embargoPlace(verb)
			if err != nil {
				return err
			}
			res, err := embargo.Publish(embargo.PublishRequest{Home: home, RepoRoot: root, Release: release, Approve: approve})
			if err != nil {
				return embargoFailure(verb, err)
			}
			return render(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderEmbargoPublish(w, res) })
		},
	}
	cmd.Flags().StringVar(&release, "release", "", "the release tag vMAJOR.MINOR.PATCH to publish from (default the highest published release)")
	cmd.Flags().StringVar(&approve, "approve", "", "the plan's digest; only on the person's yes to exactly that plan, save where facilitator.mode auto lets the session pass it after the Publish steps of commands/embargo.md")
	return cmd
}

func renderEmbargoPublish(w io.Writer, res embargo.PublishResult) {
	p := res.Plan
	if res.Approved {
		fmt.Fprintf(w, "abcd embargo publish — %s from %s published, the first as the canary", advisoryCount(len(res.Published)), p.Release)
		if res.NoDraftLeft {
			fmt.Fprint(w, "; GitHub lists none of them in draft or triage")
		}
		fmt.Fprintln(w)
		for _, a := range res.Published {
			fmt.Fprintf(w, "  published %s (%s) at %s\n", a.GHSAID, a.IssueID, a.PublishedAt.Format("2006-01-02T15:04:05Z"))
		}
		renderRestores(w, res.Restores)
		return
	}
	fmt.Fprintf(w, "abcd embargo publish — plan for %s in %s: %s, %s left out; nothing was sent\n",
		termsafe.Sanitize(p.Repo), p.Release, advisoryCount(len(p.Entries)), advisoryCount(len(p.LeftOut)))
	for _, e := range p.Entries {
		from := ""
		if e.StoreEvidence {
			from = " (fix recorded in the store; no public record yet)"
		}
		fmt.Fprintf(w, "  %s (%s): fix %s%s, first released in %s, patched %s\n", e.GHSAID, e.IssueID, e.FixCommit[:12], from, e.FirstTag, e.PatchedVersion)
		for _, v := range e.Vulnerabilities {
			fmt.Fprintf(w, "    %s %s: affected %q, patched %q\n", termsafe.Sanitize(v.Package.Ecosystem), termsafe.Sanitize(v.Package.Name),
				v.VulnerableVersionRange, v.PatchedVersions)
		}
	}
	// A candidate GitHub could not be read for is shown once, on its
	// left-out line, which carries the unread reason when that is not
	// already its reason.
	unreadWhy := map[string]string{}
	for _, u := range p.Unread {
		unreadWhy[u.GHSAID] = u.Reason
	}
	var unread []embargo.UnreadAdvisory
	for _, u := range p.Unread {
		if !slices.ContainsFunc(p.LeftOut, func(l embargo.LeftOut) bool { return l.GHSAID == u.GHSAID }) {
			unread = append(unread, u)
		}
	}
	renderForgeEnds(w, p.Ended, unread)
	for _, l := range p.LeftOut {
		why := l.Reason
		if u, ok := unreadWhy[l.GHSAID]; ok && u != why {
			why += "; also, " + u
		}
		fmt.Fprintf(w, "  left out %s (%s): %s\n", l.GHSAID, l.IssueID, termsafe.Sanitize(why))
	}
	renderRestores(w, p.Restores)
	if p.ApproveWith != "" {
		fmt.Fprintf(w, "digest: %s\napprove with: %s\nwho may pass it, and when: abcd explain embargo publish\n", p.Digest, p.ApproveWith)
	}
}

// renderForgeEnds names each held advisory GitHub reports published or
// closed, as now recorded, and each whose end was not recorded, with why.
func renderForgeEnds(w io.Writer, ended []embargo.ForgeEnd, unread []embargo.UnreadAdvisory) {
	for _, e := range ended {
		fmt.Fprintf(w, "  %s (%s) is %s on GitHub; %s_at is recorded from that, at %s\n", e.GHSAID, e.IssueID, e.State, e.State, e.At.Format("2006-01-02T15:04:05Z"))
	}
	for _, u := range unread {
		fmt.Fprintf(w, "  %s (%s): %s\n", u.GHSAID, u.IssueID, termsafe.Sanitize(u.Reason))
	}
}

// renderRestores names each restore the store's state owes: the command
// that copies a published advisory's record into the public ledger, or why
// none is named.
func renderRestores(w io.Writer, restores []embargo.Restore) {
	for _, r := range restores {
		if r.RestoreWith != "" {
			fmt.Fprintf(w, "  %s (%s) is published; restore its record as resolved, from the checkout's root:\n    %s\n", r.GHSAID, r.IssueID, termsafe.Sanitize(r.RestoreWith))
			continue
		}
		fmt.Fprintf(w, "  %s (%s) is published, and its record is not restored: %s\n", r.GHSAID, r.IssueID, termsafe.Sanitize(r.Reason))
	}
}

// advisoryCount is n advisories, spelled as English spells it.
func advisoryCount(n int) string {
	if n == 1 {
		return "1 advisory"
	}
	return fmt.Sprintf("%d advisories", n)
}
