package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/implement"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// build.go is the front door onto internal/core/implement/loop
// (itd-2609201916151817, spc-2609202134338445): `abcd build <itd-N>`, the verb a
// person types, and the step interface a driving host calls under `implement`
// (decision 8: `build` for people, `implement` for the machinery) — `implement
// status`, `implement step`, `implement receipt` and `implement record`.

// loopStore is the noun the checkout resolution names in its refusal.
const loopStore = "the run state file"

// loopRoot resolves the checkout the caller stands in.
func loopRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return gitutil.CheckoutRoot(cwd, loopStore)
}

// loopRefusalDoc is the --json document a refusal renders before the error
// envelope: the stage, the reason and the remedy as fields (criterion 13), and
// every pre-start check's row when the refusal is a check's.
type loopRefusalDoc struct {
	Refusal loop.Refusal `json:"refusal"`
}

// loopFail maps an error from the loop to the process outcome. A refusal exits
// 2, and contention (a peer holds the record, the run is paused or locked) exits
// 3: back off and take other work, as `abcd implement` does. Under --json the
// refusal is rendered as its own document first, so a machine reads the stage,
// the reason and the remedy as fields; the envelope follows it, last on the
// stream as every refusal is.
func loopFail(w io.Writer, asJSON bool, prefix string, err error) error {
	if r, ok := loop.AsRefusal(err); ok {
		red := *r
		red.Reason = fsutil.RedactHome(red.Reason)
		red.Remedy = fsutil.RedactHome(red.Remedy)
		if len(red.Excluded) > 0 {
			ex := make([]loop.Excluded, len(red.Excluded))
			for i, e := range red.Excluded {
				e.Reason = fsutil.RedactHome(e.Reason)
				ex[i] = e
			}
			red.Excluded = ex
		}
		code := 2
		if red.Contention {
			code = 3
		}
		if asJSON {
			// The refusal's document is no success, so it carries no next
			// steps; the error object follows it.
			if encErr := renderRefused(w, true, loopRefusalDoc{Refusal: red}, nil); encErr != nil {
				return encErr
			}
		}
		written := " (nothing written)"
		switch {
		case red.Wrote != "":
			written = " (" + termsafe.Sanitize(red.Wrote) + ")"
		case red.Stage == loop.StageStop || red.Stage == loop.StageResume:
			// A stop's refusal records the stop and what it settled, and a
			// take-over's what it did before it refused.
			written = ""
		}
		return &exitError{Code: code, Msg: prefix + ": " + termsafe.Sanitize(red.Error()) + written}
	}
	if errorsIsNoCheckout(err) {
		return &exitError{Code: 2, Msg: prefix + ": " + err.Error() + " (nothing written)"}
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

// errorsIsNoCheckout reports the checkout-root refusal.
func errorsIsNoCheckout(err error) bool { return errors.Is(err, gitutil.ErrNoCheckoutRoot) }

// newBuildCommand builds `abcd build <itd-N>`.
func newBuildCommand(asJSON *bool) *cobra.Command {
	var session, pace, subAgents, fixRounds string
	var release, takeOver, autoPlan bool
	cmd := &cobra.Command{
		Use: "build <itd-N|iss-N> [--auto-plan] [--session <id>] [--pace <work-minutes>/<pause-minutes>] [--sub-agents <n>] [--fix-rounds <n>] [--take-over] [--release]",
		Long: "Start the implement loop for one intent, or resume the run already in progress for it.\n" +
			"An issue id starts the loop's issue-keyed lane instead (below).\n" +
			"A new run's checks run first, and every one must pass:\n" +
			"the intent is READY (planned, criteria written, its spec linked and written, and the spec\n" +
			"says nothing against being built), asks no open question, has no unanswered claim section,\n" +
			"is not held, names no unsettled blocker in its own or its spec's `blocked_by`, its spec\n" +
			"leaves a step to build, and no peer holds it (no sibling\n" +
			"worktree or local branch holds it in another bucket having changed it since its\n" +
			"merge-base with this checkout, so a branch holding this checkout's older copy\n" +
			"untouched does not count, nor does a branch no worktree has checked out, which the\n" +
			"passing row names; no session holds a live claim on it; and no other copy holds\n" +
			"a reservation on it on origin, as this checkout last fetched the reservations; a peer,\n" +
			"claim or view that cannot be read, or a copy that cannot be compared, counts as holding\n" +
			"it). The check reads the reservations from disk alone, and names another copy's with\n" +
			"its holder, its expiry and the view's age; this copy's own is never a holder. A refusal\n" +
			"names the check, the reason and the remedy, and writes nothing. `abcd build next` picks\n" +
			"the intent instead of taking one named.\n\n" +
			"In a checkout with a remote named origin, the run reserves its key there, as\n" +
			"`abcd reserve` does, once the checks pass and before the run is created. An intent's run\n" +
			"reserves only the step it opens next: a new run with the files the `- packages:` line of\n" +
			"the first step still to build names (one with no `- landed:` line), and a resumed one with\n" +
			"those of the steps its lanes are open on, or of the next step when none is, or its\n" +
			"`## Footprint` packages line when the steps cannot say: the spec lists no steps, its\n" +
			"steps section cannot be read, a step still to build names no packages, or an entry on\n" +
			"such a step's line names no path (an issue's found_at path for an issue id), so every\n" +
			"other participant sees it is taken. As each later step's lane opens, the run widens the\n" +
			"reservation to that step's packages, judged for overlap like any reservation; a peer's\n" +
			"hold on one of them holds back that step's lane alone, and the run's other lanes go on.\n" +
			"As each step lands, the run narrows the reservation to what the steps still in flight\n" +
			"need, the files their lanes' branches changed included, so a run waiting on a peer never\n" +
			"holds a landed step's packages, and a resume never takes back a path the narrowing gave\n" +
			"up. Narrowing waits only while a lane has been handed an implementer or a fix round and\n" +
			"has not reached its landing with nothing pending, its edits not yet committed; a resume\n" +
			"then keeps what the reservation still names. A spec whose\n" +
			"steps cannot say and whose footprint names no packages, or an issue with no found_at\n" +
			"path, is refused at the reservation and nothing is started. Another person's reservation, or your own from another copy, refuses\n" +
			"the start as contention; --take-over moves your own live reservation from another copy\n" +
			"to this one, never another person's. `abcd implement step` renews the reservation, fences\n" +
			"the landing's push and its arming with it and releases it once the run lands; a run\n" +
			"whose issue lane is handed\n" +
			"back releases it then. --release pushes the tombstone over this copy's reservation on the\n" +
			"key and changes nothing in the run's state: a later step meets it at the land fence, and\n" +
			"`abcd build` again reserves it anew. --release takes no other flag. The reservation needs\n" +
			"your GitHub username, read from a no-reply user.email or from\n" +
			"reservation.github_username in " + abcdhome.Display("config.json") + ".\n\n" +
			"When the checks pass, the run is created in this checkout's local tier,\n" +
			"`.abcd/.work.local/run/<run-id>/state.json`: one lane for the spec's first unlanded step,\n" +
			"the other unlanded steps pending, and the run record's first line. The tier itself is\n" +
			"never created: only a repository abcd manages has one. Starting again while the run is\n" +
			"in progress creates nothing and names the run without judging the checks again (the\n" +
			"run's own lanes change what they read), so a killed process resumes where it stopped.\n" +
			"A resumed run of an intent reads its spec again. A step's landed line counts only when every\n" +
			"commit id it names is on origin's default branch as last fetched (nothing is fetched); any\n" +
			"other line keeps the step as the run holds it, and a line says why. A lane on a step since\n" +
			"verified landed that holds no work (no commit past its base, no receipt the run took, no\n" +
			"review or pull request, no uncommitted, untracked or ignored file in its worktree) is\n" +
			"dropped, the worktree and branch the run made for it removed when clean and left, with the\n" +
			"reason, otherwise; a pending step verified landed is skipped; and the next unlanded step\n" +
			"whose needs are met opens. A drop does not stop an implementer still running for the lane.\n" +
			"The result names each in `dropped` and `skipped`, and a run left with no step to build is\n" +
			"finished, releasing the reservation only while this copy holds it. A lane holding any of\n" +
			"that work is kept, with a line naming it.\n\n" +
			"--session names the host session's id in the shared run state (`abcd implement join`):\n" +
			"a new run then claims the intent there for that session, the run id as its lane, so a\n" +
			"build of the same intent from any other checkout of the repository is refused as held\n" +
			"before this run's lane has moved or claimed anything, and the session's own claim on the\n" +
			"intent is not counted as a peer's. A session that has not joined is refused. Without it\n" +
			"the run holds no claim, and the result says so.\n\n" +
			"A new run is paced: a working window, a pause after it, a ceiling on the run's lanes and\n" +
			"validators alive at once, and the fix rounds a lane may take before its cap is judged. The\n" +
			"four numbers are read once, when the run starts: --pace <work-minutes>/<pause-minutes>,\n" +
			"--sub-agents <n> and --fix-rounds <n> for this run, else pace.work_minutes, pace.pause_minutes,\n" +
			"pace.sub_agents and pace.fix_rounds in the repository's .abcd/config.json, else in\n" +
			abcdhome.Display("config.json") + ", else the bundled 120/0 (no pause) with 2 sub-agents and 5 fix rounds. The result and the run\n" +
			"record name each number's layer. A malformed pace or ceiling, typed or configured, is\n" +
			"refused naming the value and the accepted form, and writes nothing. Starting again keeps\n" +
			"the run's pace; a flag naming another is refused. The window, the pause and the ceiling\n" +
			"bind through `abcd implement step`, which hands out work only while a slot under the\n" +
			"ceiling is free. A lane whose validators still do not pass after its fix rounds is\n" +
			"handed back while a security finding, or a major or critical one, stands: it stops as\n" +
			"unachievable with the last round's findings, the run starts nothing further for it, and\n" +
			"`abcd implement step` refuses naming the hand-back. Otherwise every finding left is minor\n" +
			"or nitpick, and the lane lands with each filed as an open issue in its records commit.\n\n" +
			"A new run reads its review set once, too: review.reviewers (one or two model classes per\n" +
			"code-review role, for both roles or per role; bundled: research alone), review.judge\n" +
			"(a class; bundled: top, which waits until a judge agent clears itd-81's calibration gate,\n" +
			"fixed at the run's start, and a judge a file names is refused until then) and, from\n" +
			abcdhome.Display("config.json") + " alone, review.max_reviewers (1 or 2, bundled 2) and the class map\n" +
			"models.classes (research, top, default, small, strongest first, each a <provider>/<model>\n" +
			"route over the bundled map) and each class's effort, models.effort (one of low, medium, high,\n" +
			"xhigh and max for every class, or an object naming one per class; bundled: high). A repository\n" +
			"list above the machine's ceiling is clamped with one line on stderr naming both files; a\n" +
			"repository's ceiling, class map or effort is skipped with a warning. An unknown class or\n" +
			"level, or a malformed set, is refused at the review stage and writes nothing.\n" +
			"The classes were renamed: top is now research, middle is top, below is default and smallest\n" +
			"is small. A file naming middle, below or smallest is refused with that mapping, and so is a\n" +
			"machine class map that sets top without research; a review list naming top, while\n" +
			"no file names research, default or small, runs and says on stderr what top now stands for.\n" +
			"The result's review and the run record name each class with its model and each layer.\n\n" +
			"The run then moves one step per `abcd implement step`, driven by the host session.\n\n" +
			"While the away mode holds (`abcd mode autonomous`), or its record cannot be read, starting or resuming a\n" +
			"run from a session whose setting reads as off a profile prints one line on stderr opening WARNING:,\n" +
			"after the move, naming what abcd cannot check and addressed to the person; it never refuses and the exit\n" +
			"code does not change. In the managed mode nothing prints. " + offProfileHelp + "\n\n" +
			"The runner configuration is read before the run is created: roles.<role>.runner (host,\n" +
			"the default, or a runner) and the runners this machine enables under runner.<name> in\n" +
			abcdhome.Display("config.json") + ", each model route admitted against its provider's allowlist. A fault,\n" +
			"a model route the allowlist does not admit included, is refused at the runner stage and\n" +
			"nothing is created or launched. Only a route in " + abcdhome.Display("config.json") + " hands a role to a\n" +
			"runner, which spends the person's own key: one the repository's .abcd/config.json sets to\n" +
			"a runner is skipped with a warning on stderr, and the role runs on the host as if unrouted.\n" +
			"One it sets to host keeps the role on the host over a runner route in " + abcdhome.Display("config.json") + ",\n" +
			"since that spends nothing of the person's, with a warning naming both routes.\n\n" +
			"The budget check runs last, once every other check passes: each runner a role of the\n" +
			"run is routed to is asked for its remaining quota, in agent runs, and compared with the\n" +
			"run's estimate on it (per step to build, one implementer and one round of the two\n" +
			"reviewers, and the fidelity audit once for an intent). An estimate over a runner's\n" +
			"quota is refused at the check budget, naming both numbers, and nothing is written. A\n" +
			"runner that reports no quota, the host included, is named and the check is skipped out\n" +
			"loud; neither shipped runner reports one. The result's budget line and the run record\n" +
			"say which.\n\n" +
			"An issue id (iss-N, validated by shape) is built as one lane. Its checks are the\n" +
			"repository's own drain rule, read as `abcd drain` reads it (the issue is open, nothing\n" +
			"open blocks it, its category and severity are ones the rule takes, it carries a remedy a\n" +
			"person wrote), and no peer holding it. The brief is the issue's record with its remedy\n" +
			"as the work and the repository's definition of done (a detector watched to fail before\n" +
			"the fix and pass after); the validators run without the fidelity audit (an issue has no\n" +
			"criteria); the implementer's receipt must name the issue in `resolves` unless an earlier\n" +
			"verified receipt of the lane did, and the landing resolves it with the commit named there.\n" +
			"A receipt carrying `handback` in its place ends the lane: its worktree and branch are\n" +
			"discarded and the issue is handed back by kind. `abcd drain` starts these runs one at a\n" +
			"time.\n\n" +
			"--auto-plan plans a draft intent with no person present, on the substitute for the\n" +
			"product thinker's sign-off adr-2610310235000654 records. The draft must carry its criteria,\n" +
			"ask no open question, answer its claim sections (a scope condition not yet stamped passes),\n" +
			"be one plan takes (kebab-case slug, no spec_id set), carry `pursued:` as its last ground no\n" +
			"run's pick wrote, carry an origin and production_mode from the vocabulary, not be held and\n" +
			"name no unsettled blocker, and no peer may hold it; a draft short of any is refused naming\n" +
			"the row, and nothing is written. Those rows check that the record is complete, not who wrote\n" +
			"it: for a draft an agent wrote end to end, the two reviews are the only gate. The run's one\n" +
			"lane hands the draft to two fresh ruthless-reviewer agents in turn, one for design and\n" +
			"feasibility and one for record discipline, always on the host, and the loop records each\n" +
			"verdict from its return. A review that does not pass, a draft whose bytes changed, or a\n" +
			"checkout that changed since the start, hands the lane back with the draft unplanned.\n" +
			"Once both pass, the plan stage checks the substitute again and runs `intent plan` in this\n" +
			"checkout, as a person's plan does, and the run is complete: the spec's steps, the commit and\n" +
			"the build of the planned intent are separate acts. The run reserves the draft's two paths and\n" +
			"releases them when its lane ends. On an intent already planned the flag has nothing to plan\n" +
			"and the run builds it; on an issue it is refused. `abcd intent plan` stays the human's act.\n\n" +
			"Exit 2 on a refusal, exit 3 when a peer holds the intent or the run state is locked\n" +
			"(back off and take other work).",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const prefix = "abcd build"
			defer installAutoSweep()()
			if release {
				var with []string
				for _, f := range []string{"session", "pace", "sub-agents", "fix-rounds", "take-over", "auto-plan"} {
					if cmd.Flags().Changed(f) {
						with = append(with, "--"+f)
					}
				}
				if len(with) > 0 {
					return &exitError{Code: 2, Msg: prefix + ": --release takes no " + strings.Join(with, ", ") + "; nothing was pushed"}
				}
			}
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			if release {
				return buildRelease(cmd.OutOrStdout(), *asJSON, root, args[0])
			}
			// Before any reservation, run folder or lane: records git ignores
			// would be lost (iss-2612232149566399).
			if err := refuseIgnoredBuild(root, args[0], autoPlan); err != nil {
				return err
			}
			roots, notes := layered.RootsFor(root)
			for _, n := range notes {
				fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
			}
			cfg, err := loadRunners(cmd, roots)
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			if cfg, err = fenceBuild(cmd, cfg, prefix, root, func() (bool, error) {
				return loop.StartPlansOnly(root, args[0], loop.Options{AutoPlan: autoPlan})
			}); err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			o := loop.Options{Session: session, Roots: &roots, Runners: cfg, TakeOver: takeOver, AutoPlan: autoPlan}
			if cmd.Flags().Changed("pace") {
				o.Pace = &pace
			}
			if cmd.Flags().Changed("sub-agents") {
				o.SubAgents = &subAgents
			}
			if cmd.Flags().Changed("fix-rounds") {
				o.FixRounds = &fixRounds
			}
			res, err := loop.Start(root, args[0], o)
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			printReviewDiagnostics(cmd.ErrOrStderr(), res.Diagnostics)
			if !res.Resumed {
				noticeUnattended(cmd, prefix)
			}
			warnOffProfileWhileAway(cmd, prefix, root)
			if err := renderFinal(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				renderStartText(w, args[0], res)
			}); err != nil {
				return err
			}
			// A footprint path naming a directory is reserved all the same,
			// and warned of on stderr; --json carries it as
			// reservation_warnings (iss-2610230016544142).
			if !*asJSON {
				for _, line := range res.ReservationWarnings {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s: warning: %s\n", prefix, termsafe.Sanitize(line))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&session, "session", "", "the host session's id in the shared run state; a new run claims the intent for it")
	cmd.Flags().StringVar(&pace, "pace", "", "this run's working window and pause, <work-minutes>/<pause-minutes> (e.g. 90/240); wins over every configured layer")
	cmd.Flags().StringVar(&subAgents, "sub-agents", "", "this run's ceiling on lanes and validators alive at once, a whole number; wins over every configured layer")
	cmd.Flags().StringVar(&fixRounds, "fix-rounds", "", "the fix rounds a lane of this run may take before its cap is judged, a whole number from 0 (bundled: 5); wins over every configured layer")
	cmd.Flags().BoolVar(&takeOver, "take-over", false, "move your own live reservation on the key from another copy to this one; never another person's")
	cmd.Flags().BoolVar(&release, "release", false, "push the tombstone over this copy's reservation on the key, changing nothing in the run's state")
	cmd.Flags().BoolVar(&autoPlan, "auto-plan", false, "plan a draft intent with no person present, after two plan reviews, on adr-2610310235000654's substitute for the sign-off")
	cmd.AddCommand(newBuildNextCommand(asJSON))
	return cmd
}

// buildRelease is `abcd build <id> --release`: the tombstone over this copy's
// reservation on the key, and nothing in any run's state. A refusal of the
// key is the loop's; the reservation's own refusals keep their exit codes,
// 3 for the back-off and 2 for every other.
func buildRelease(w io.Writer, asJSON bool, root, key string) error {
	const prefix = "abcd build"
	res, err := loop.ReleaseReservation(root, key, loop.Options{})
	if err != nil {
		if _, ok := loop.AsRefusal(err); ok {
			return loopFail(w, asJSON, prefix, err)
		}
		msg := prefix + ": " + termsafe.Sanitize(fsutil.RedactHome(err.Error()))
		if errors.Is(err, claim.ErrBackOff) {
			return &exitError{Code: 3, Msg: msg}
		}
		return &exitError{Code: 2, Msg: msg}
	}
	out := reserveView(res)
	return renderFinal(w, asJSON, out, func(w io.Writer) {
		if out.Act == claim.ActAlreadyReleased {
			fmt.Fprintf(w, "build %s: the reservation on %s was already released; nothing was pushed, and the run's state is unchanged\n", out.Record, out.Record)
			return
		}
		fmt.Fprintf(w, "build %s: released the reservation on %s with a tombstone (%s); the run's state is unchanged\n",
			out.Record, out.Record, shortCommit(out.Commit))
		fmt.Fprintf(w, "next: a step of the run meets the release at the land fence; `abcd build %s` reserves it again\n", out.Record)
	})
}

// newBuildNextCommand builds `abcd build next` (itd-2609211116005482).
func newBuildNextCommand(asJSON *bool) *cobra.Command {
	var session, pace, subAgents, fixRounds string
	var maxPicks int
	var untilEmpty bool
	cmd := &cobra.Command{
		Use: "next [--session <id>] [--pace <work-minutes>/<pause-minutes>] [--sub-agents <n>] [--fix-rounds <n>] [--max <n>] [--until-empty]",
		Long: "Pick the readiest planned intent, write down why, and start its run.\n\n" +
			"The candidates are the planned intents that pass every check `abcd build <itd-N>` runs\n" +
			"(READY, its spec saying nothing against being built, no open question, no unanswered claim\n" +
			"section, not held, no unsettled blocker in its own or its spec's `blocked_by`, a step left\n" +
			"to build, no peer holding it), less one this checkout already has\n" +
			"a run in progress for. In a checkout with a remote named origin, an intent whose spec's\n" +
			"`## Footprint` names no packages is excluded too, at the check footprint, since its start\n" +
			"would be refused at the reservation. Each is scored from its record, three parts at equal\n" +
			"weight, each 0 to 100: criteria clarity (the share of its acceptance criteria in\n" +
			"Given-When-Then form), a test path (its spec's `## Footprint` names tests) and the expected\n" +
			"footprint (100 divided by the packages that section names). In a checkout without origin,\n" +
			"a part whose section is absent reads zero, and the reason says the spec carries no\n" +
			"footprint. The readiest is taken; the oldest among equals,\n" +
			"and the reason then says the tie was broken by age.\n\n" +
			"The pick starts the run `abcd build <itd-N>` would start for that intent, with the pick in\n" +
			"the run's state. The reason is one `pursued:` grounds entry opening `picked by run <run-id>\n" +
			"on <date>`: every candidate with its score, the rule, the runner-up and why it lost, and the\n" +
			"falsifier. The lane's worktree stage appends it to the intent in the lane's own worktree and\n" +
			"commits it there as the lane branch's first commit, record-only, before the brief; the\n" +
			"receipt verifier does not count that commit as the implementer's. That commit is made as\n" +
			"your own git makes one: the repository's hooks run, and a hook that refuses it refuses the\n" +
			"stage; it is signed where your git configuration signs every commit; and staging the entry\n" +
			"passes it through the repository's clean filter, as Git LFS needs. A commit still waiting\n" +
			"after ten minutes on a signing prompt or a hook is stopped and refuses the stage, naming\n" +
			"the deadline. The checkout you run this\n" +
			"in is never written but for the run state. `abcd intent ready` keeps reporting the person's\n" +
			"entry as the most recent conjecture.\n\n" +
			"One pick by default, and nothing picks again once it is delivered. --max <n> (above 1) or\n" +
			"--until-empty begins a series instead, kept in .abcd/.work.local/run/next.json: one move\n" +
			"per invocation, and while a series is in progress every `abcd build next` continues it. A\n" +
			"move reads what the series' last pick has come to. While its run is in progress it picks\n" +
			"nothing and names the run to drive with `abcd implement step`. Once the run is delivered\n" +
			"(complete) or its lane stops (handed back, or its run directory removed), it picks again\n" +
			"among the rest, less every intent the series has picked (excluded at the check `series`),\n" +
			"writing that pick's reason the same way, until --max picks are made or no candidate is\n" +
			"left; either ends the series, exit 0, naming why and each exclusion. The series picks only\n" +
			"inside the pace rule's window: once the window has elapsed it writes next_eligible_at (now\n" +
			"plus the pause) and picks nothing before then; with no pause the next window opens at once.\n" +
			"Every run the series starts runs on the pace flags it began with. --session, --pace,\n" +
			"--sub-agents and --fix-rounds are `abcd build`'s own. A lane handed back after its fix\n" +
			"rounds falsifies the pick: the run record (`abcd implement record`) carries the pick's\n" +
			"score table and says so, and the intent's entry is not edited.\n\n" +
			"No candidate for a first pick is refused, naming each excluded intent and the check that\n" +
			"excluded it, and nothing is written. Refused too, writing nothing: --max 0 or a negative\n" +
			"--max, --max with --until-empty, and, while a series is in progress, a count or pace other than\n" +
			"the one it began with, and, until it is restored or removed, a series state that cannot be\n" +
			"read, does not parse, or names a count, a pick, an outcome, pace flags or a pace the series\n" +
			"never writes; and a pick whose reason the grounds writer's gate refuses, a defect to report.\n" +
			"Exit 2 on a refusal, exit 3 when the chosen intent's run is already in progress or the run\n" +
			"state or the series is locked.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd build next"
			defer installAutoSweep()()
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			// Before the pick, and before a series makes its run folder.
			if err := refuseIgnoredStart(prefix, root, intentRun); err != nil {
				return err
			}
			roots, notes := layered.RootsFor(root)
			for _, n := range notes {
				fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
			}
			cfg, err := loadRunners(cmd, roots)
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			o := loop.Options{Session: session, Roots: &roots, Runners: cfg}
			if cmd.Flags().Changed("pace") {
				o.Pace = &pace
			}
			if cmd.Flags().Changed("sub-agents") {
				o.SubAgents = &subAgents
			}
			if cmd.Flags().Changed("fix-rounds") {
				o.FixRounds = &fixRounds
			}
			if cmd.Flags().Changed("max") && maxPicks < 1 {
				// NextOptions.Max reads 0 as no --max at all; an explicit
				// --max 0 is no run count either, so it is refused here.
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, loop.RunCountRefusal(maxPicks))
			}
			// Before the pick starts its run.
			if o.Runners, err = fenceLoop(cmd, cfg, prefix, root, loopRoles); err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			res, err := loop.Next(root, o, loop.NextOptions{Max: maxPicks, UntilEmpty: untilEmpty})
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			if res.Start != nil {
				printReviewDiagnostics(cmd.ErrOrStderr(), res.Start.Diagnostics)
			}
			// Once per series: its later picks start runs of the series it
			// already told the person about.
			if res.Start != nil && !res.Start.Resumed && (res.Series == nil || res.Series.Started) {
				noticeUnattended(cmd, prefix)
			}
			if res.Start != nil {
				warnOffProfileWhileAway(cmd, prefix, root)
			}
			for i := range res.Excluded {
				res.Excluded[i].Reason = fsutil.RedactHome(res.Excluded[i].Reason)
			}
			if err := renderFinal(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderNext(w, res) }); err != nil {
				return err
			}
			// The start it made warns on stderr of a directory its
			// reservation names, as `build <itd-N>` does; --json carries it
			// under start (iss-2610230016544142).
			if !*asJSON && res.Start != nil {
				for _, line := range res.Start.ReservationWarnings {
					fmt.Fprintf(cmd.ErrOrStderr(), "%s: warning: %s\n", prefix, termsafe.Sanitize(line))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&session, "session", "", "the host session's id in the shared run state; the new run claims the picked intent for it")
	cmd.Flags().StringVar(&pace, "pace", "", "the new run's working window and pause, <work-minutes>/<pause-minutes>; wins over every configured layer")
	cmd.Flags().StringVar(&subAgents, "sub-agents", "", "the new run's ceiling on lanes and validators alive at once; wins over every configured layer")
	cmd.Flags().StringVar(&fixRounds, "fix-rounds", "", "the fix rounds a lane of the new run may take before its cap is judged; wins over every configured layer")
	cmd.Flags().IntVar(&maxPicks, "max", 0, "how many picks to make, one at a time under the pace rule; above 1 begins a series (default one pick)")
	cmd.Flags().BoolVar(&untilEmpty, "until-empty", false, "pick one at a time under the pace rule until no candidate is left; begins a series")
	return cmd
}

// renderNext is the text form of a pick, or of a series' move that picked
// nothing.
func renderNext(w io.Writer, res loop.NextResult) {
	if res.Pick == nil || res.Start == nil {
		fmt.Fprintln(w, "build next: no pick")
		renderSeries(w, res.Series)
		renderExcluded(w, res.Excluded)
		fmt.Fprintf(w, "next: %s\n", termsafe.Sanitize(fsutil.RedactHome(res.Next)))
		return
	}
	p := res.Pick
	fmt.Fprintf(w, "build next: picked %s (score %d) from %d candidate(s); run %s started\n",
		p.Chosen.ID, p.Chosen.Score.Total, len(res.Candidates), res.Start.RunID)
	renderSeries(w, res.Series)
	fmt.Fprintln(w, "  candidates, in the pick order:")
	for _, c := range res.Candidates {
		s := c.Score
		line := fmt.Sprintf("    %s  %d  criteria %d (%s), test path %d, footprint %d", c.ID, s.Total,
			s.Criteria.Points, s.Criteria.Detail, s.TestPath.Points, s.Footprint.Points)
		if s.NoFootprint {
			line += "; its spec carries no footprint"
		}
		fmt.Fprintln(w, termsafe.Sanitize(line))
	}
	renderExcluded(w, res.Excluded)
	fmt.Fprintf(w, "  rule:    %s\n", p.Rule)
	switch {
	case p.RunnerUp == nil:
		fmt.Fprintln(w, "  runner-up: none (the only candidate)")
	case p.TieBrokenByAge:
		fmt.Fprintf(w, "  runner-up: %s, tied at %d; the tie was broken by age\n", p.RunnerUp.ID, p.RunnerUp.Score.Total)
	default:
		fmt.Fprintf(w, "  runner-up: %s at %d, lost on score\n", p.RunnerUp.ID, p.RunnerUp.Score.Total)
	}
	fmt.Fprintf(w, "  entry:   pursued: %s\n", termsafe.Sanitize(res.Entry))
	fmt.Fprintf(w, "           (the lane's worktree stage commits it as %s's first commit)\n", res.Start.Lane.ID)
	fmt.Fprintf(w, "  state:   %s\n", res.Start.State)
	renderPace(w, res.Start.Pace)
	renderReview(w, res.Start.Review)
	renderBudget(w, res.Start.Checks)
	renderLaneLine(w, res.Start.Lane)
	renderPending(w, res.Start.Pending)
	fmt.Fprintf(w, "next: %s\n", termsafe.Sanitize(fsutil.RedactHome(res.Next)))
}

// renderExcluded renders the planned intents a pick's checks excluded.
func renderExcluded(w io.Writer, ex []loop.Excluded) {
	if len(ex) == 0 {
		return
	}
	fmt.Fprintln(w, "  excluded:")
	for _, e := range ex {
		fmt.Fprintf(w, "    %s  %s: %s\n", e.ID, e.Check, termsafe.Sanitize(e.Reason))
	}
}

// renderSeries renders a series of picks: its count, its state, whether it is
// paused or has ended, and each pick with what its run has come to.
func renderSeries(w io.Writer, s *loop.SeriesResult) {
	if s == nil {
		return
	}
	count := fmt.Sprintf("--max %d", s.Max)
	if s.UntilEmpty {
		count = "--until-empty"
	}
	head := "in progress"
	switch {
	case s.Complete:
		head = "ended (" + s.Stopped + ")"
	case s.Started:
		head = "begun"
	}
	fmt.Fprintln(w, termsafe.Sanitize(fmt.Sprintf("  series:  %s, %d pick(s), %s; state %s", count, len(s.Picks), head, s.State)))
	if s.NextEligibleAt != nil {
		fmt.Fprintf(w, "    paused until %s\n", s.NextEligibleAt.UTC().Format(time.RFC3339))
	}
	for _, p := range s.Picks {
		line := fmt.Sprintf("    %s %s %s", p.Intent, p.RunID, p.Outcome)
		if p.Falsified {
			line += "; the pick is falsified"
		}
		fmt.Fprintln(w, termsafe.Sanitize(line))
	}
}

// renderPace renders a run's pace and the layer each number came from; a run
// started before the loop paced a run says so.
func renderPace(w io.Writer, p *loop.Pace) {
	wf := summaryFrame(w, false)
	if p == nil {
		fmt.Fprintln(w, "  pace:    none (the run started before the loop paced a run)")
		return
	}
	fmt.Fprintf(w, "  pace:    %s\n", wholeField(wf, p.String()))
}

// renderReview renders a run's review set: each role's reviewers at their
// classes, each class with the model it holds, and the layer of each value; a
// run started before review sets says so.
func renderReview(w io.Writer, rs *loop.ReviewSet) {
	wf := summaryFrame(w, false)
	if rs == nil {
		fmt.Fprintln(w, "  review:  none (the run started before review sets; each role runs one reviewer)")
		return
	}
	fmt.Fprintf(w, "  review:  %s\n", wholeField(wf, rs.String()))
	if m := rs.ClassMapPhrase(); m != "" {
		fmt.Fprintf(w, "  classes: %s\n", wholeField(wf, m))
	}
}

// renderStartText renders a build start's text: the run's head, its pace,
// review set and budget, the lane, its pending steps, the claim, the
// reservation and the next move.
func renderStartText(w io.Writer, key string, res loop.StartResult) {
	renderStartHead(w, key, res)
	renderEligibleLedger(w, res.Checks)
	renderPace(w, res.Pace)
	renderReview(w, res.Review)
	renderBudget(w, res.Checks)
	renderLaneLine(w, res.Lane)
	renderPending(w, res.Pending)
	switch {
	case res.Claim != nil:
		fmt.Fprintf(w, "  claim:   %s for session %s until %s\n", res.Claim.Claim.Record,
			termsafe.Sanitize(res.Claim.Claim.Session), res.Claim.Claim.ExpiresAt.Format(time.RFC3339))
	case !res.Resumed:
		fmt.Fprintln(w, "  claim:   none (no --session): a build in another checkout cannot see this run until its lane shows")
	}
	if res.Reservation != "" {
		fmt.Fprintf(w, "  reservation: %s\n", termsafe.Sanitize(res.Reservation))
	}
	fmt.Fprintf(w, "next: %s\n", termsafe.Sanitize(fsutil.RedactHome(res.Next)))
}

// renderStartHead renders a build's first lines: what it did with the run
// (started, resumed, or finished, when closing its merged lanes left nothing
// to build), the run's state, and each lane it closed.
func renderStartHead(w io.Writer, key string, res loop.StartResult) {
	verb := "started"
	if res.Resumed {
		verb = "resumed"
	}
	if res.Finished {
		verb = "finished"
	}
	fmt.Fprintf(w, "build %s: %s run %s\n", termsafe.Sanitize(key), verb, res.RunID)
	fmt.Fprintf(w, "  state:   %s\n", res.State)
	renderClosed(w, res.Closed)
	renderDropped(w, res.Dropped, res.Skipped)
}

// renderDropped renders each lane a resumed build dropped because the spec
// now marks its step landed and the lane held no work, and each pending step
// it took off the run's list for the same reason (iss-2612111527169883).
func renderDropped(w io.Writer, dropped []loop.DroppedLane, skipped []loop.SkippedStep) {
	wf := summaryFrame(w, false)
	for _, d := range dropped {
		fmt.Fprintf(w, "  dropped: %s, spec step %d is marked landed (landed: %s) and the lane held no work",
			wholeField(wf, d.Lane), d.Step, wholeField(wf, d.Landed))
		switch {
		case d.Removed:
			fmt.Fprint(w, "; its worktree and branch were removed")
		case d.Kept != "":
			fmt.Fprintf(w, "; %s: %s", loop.LeftClause(d.Left), wholeField(wf, fsutil.RedactHome(d.Kept)))
		}
		fmt.Fprintln(w)
	}
	for _, s := range skipped {
		fmt.Fprintf(w, "  skipped: spec step %d, marked landed (landed: %s)\n", s.Step, wholeField(wf, s.Landed))
	}
}

// renderClosed renders each lane a resumed build closed because its pull
// request had merged, one line each.
func renderClosed(w io.Writer, closed []loop.ClosedLane) {
	for _, c := range closed {
		fmt.Fprintf(w, "  closed:  %s, its pull request #%d merged at %s; its worktree and branch were removed\n",
			termsafe.Sanitize(c.Lane), c.PR, shortSHA(c.Merged))
	}
}

// printReviewDiagnostics says the review set's non-fatal reports (a list
// clamped to the machine's ceiling, a repository's class map or ceiling
// skipped) on stderr, one line each.
func printReviewDiagnostics(w io.Writer, diagnostics []string) {
	for _, d := range diagnostics {
		fmt.Fprintln(w, termsafe.Sanitize(fsutil.RedactHome(d)))
	}
}

// renderLaneLine renders one lane as a line, and its footprint once its stages
// have made one.
func renderLaneLine(w io.Writer, l loop.Lane) {
	wf := summaryFrame(w, false)
	fmt.Fprintf(w, "  %s:  spec step %d, %q — next stage: %s\n", wholeField(wf, l.ID), l.SpecStep, wholeField(wf, l.StepTitle), wholeField(wf, string(l.Stage)))
	if l.Branch != "" {
		fmt.Fprintf(w, "    branch %s (%s..%s), worktree %s\n", wholeField(wf, l.Branch), wholeField(wf, shortSHA(l.BaseSHA)), wholeField(wf, shortSHA(l.HeadSHA)),
			wholeField(wf, fsutil.RedactHome(l.Worktree)))
	}
	if n := len(l.Validation); n > 0 {
		r := l.Validation[n-1]
		parts := make([]string, 0, len(r.Validators))
		for _, v := range r.Validators {
			verdict := v.Verdict
			if verdict == "" {
				verdict = "pending"
			}
			parts = append(parts, v.Role+" "+verdict)
		}
		fmt.Fprintf(w, "    validation round %d at %s: %s\n", r.Round, wholeField(wf, shortSHA(r.HeadSHA)), wholeField(wf, strings.Join(parts, ", ")))
	}
	if ap := l.AutoPlan; ap != nil {
		parts := make([]string, 0, len(ap.Reviews))
		for _, r := range ap.Reviews {
			verdict := r.Verdict
			if verdict == "" {
				verdict = "pending"
			}
			parts = append(parts, r.Lens+" "+verdict)
		}
		fmt.Fprintf(w, "    auto-plan of %s: plan reviews %s\n", wholeField(wf, ap.Draft), wholeField(wf, strings.Join(parts, ", ")))
		if ap.Spec != "" {
			fmt.Fprintf(w, "    planned at %s with %s\n", wholeField(wf, ap.Planned), wholeField(wf, ap.Spec))
		}
	}
	renderLanding(w, l.PR, l.Landing)
	if cw := l.CheckWait(); cw != "" {
		fmt.Fprintf(w, "    %s: run the repository's preflight in the lane's worktree, which mints its receipt\n", wholeField(wf, cw))
	}
	for _, a := range l.Awaits {
		fmt.Fprintf(w, "    awaiting the %s's receipt at %s (brief %s)\n", wholeField(wf, a.Role),
			wholeField(wf, fsutil.RedactHome(a.Receipt)), wholeField(wf, fsutil.RedactHome(a.Brief)))
	}
	for _, s := range l.Syncs {
		state := "clean"
		if s.Conflicted {
			state = "conflicted in " + strings.Join(s.Paths, ", ")
		}
		fmt.Fprintf(w, "    synced with %s after %s landed: %s", wholeField(wf, shortSHA(s.Merged)), wholeField(wf, strings.Join(s.Siblings, ", ")), wholeField(wf, state))
		if s.Head != "" {
			fmt.Fprintf(w, ", head %s", wholeField(wf, shortSHA(s.Head)))
		}
		fmt.Fprintln(w)
	}
	if h := l.Hold; h != nil && l.Stage == loop.StageHeld {
		fmt.Fprintf(w, "    held after %s's hand-back at %s, before its %s: land it as it is with `abcd implement step --release %s`, or discard it with `abcd implement step --discard %s`\n",
			wholeField(wf, h.Cause), wholeField(wf, shortSHA(h.Head)), wholeField(wf, h.Before), wholeField(wf, l.ID), wholeField(wf, l.ID))
	}
}

// renderPending renders the spec steps waiting for a lane.
func renderPending(w io.Writer, pending []loop.PendingStep) {
	wf := summaryFrame(w, false)
	if len(pending) == 0 {
		return
	}
	parts := make([]string, 0, len(pending))
	for _, p := range pending {
		parts = append(parts, fmt.Sprintf("%d %q", p.Number, termsafe.Sanitize(p.Title)))
	}
	fmt.Fprintf(w, "  pending: spec step %s\n", wholeField(wf, strings.Join(parts, ", ")))
}

// redactAwaits home-redacts the paths every await carries.
func redactAwaits(as []loop.Await) []loop.Await {
	out := make([]loop.Await, 0, len(as))
	for i := range as {
		out = append(out, *redactAwait(&as[i]))
	}
	return out
}

// redactStep home-redacts the paths a step result carries.
func redactStep(res loop.StepResult) loop.StepResult {
	res.Awaiting = redactAwait(res.Awaiting)
	res.Paused = redactAwait(res.Paused)
	if res.Connected != nil {
		c := *res.Connected
		c.Why = fsutil.RedactHome(c.Why)
		res.Connected = &c
	}
	if res.Fallback != nil {
		fb := *res.Fallback
		fb.Detail = fsutil.RedactHome(fb.Detail)
		res.Fallback = &fb
	}
	alive := make([]loop.AliveLane, 0, len(res.Alive))
	for _, a := range res.Alive {
		a.Awaits = redactAwaits(a.Awaits)
		alive = append(alive, a)
	}
	if res.Alive != nil {
		res.Alive = alive
	}
	return res
}

// redactAwait home-redacts the paths an await carries, for a stream. They keep
// RedactHome rather than fsutil.DisplayPath: the brief is the file the agent is
// handed and the receipt the path it writes and passes to `implement receipt`,
// so a base name would leave it unable to act on either.
func redactAwait(a *loop.Await) *loop.Await {
	if a == nil {
		return nil
	}
	c := *a
	c.Brief = fsutil.RedactHome(c.Brief)
	c.Receipt = fsutil.RedactHome(c.Receipt)
	return &c
}

// implementStatusRuns is `implement status`'s --json shape.
type implementStatusRuns struct {
	Runs []loop.State `json:"runs"`
	// Outage is the shared run's lost connection in force, null when there is
	// none (iss-2610080620372731).
	Outage *implement.Outage `json:"outage"`
	// OutageError names why the outage record could not be read, when it
	// could not: the read-only status renders the runs regardless.
	OutageError string `json:"outage_error,omitempty"`
	// Drive is the drive's state in this checkout as stored and judged, with the
	// line the drive's log, its plain lines and the board's facilitator view show (spc-2611141617199772 step 5);
	// omitted where there is no line to show, which is said on stderr.
	Drive *driveShown `json:"drive,omitempty"`
	// Yours is what the last drive left the person, from its yours file
	// (spc-2611251805244246 step 11), every string masked; omitted where there
	// is none or it cannot be read, which is said on stderr.
	Yours *driveYours `json:"yours,omitempty"`
}

// renderStatusOutage renders the outage in force above the runs, as
// renderOutage writes it; nothing when there is none.
func renderStatusOutage(w io.Writer, o *implement.Outage) {
	if o != nil {
		renderOutage(w, o)
	}
}

// renderStepOutage is a step's line for the outage open: the services down,
// since when, the probes and the next one due.
func renderStepOutage(w io.Writer, in *loop.OutageInfo) {
	if in == nil {
		return
	}
	fmt.Fprintf(w, "outage: %s down since %s; %d probe(s)", strings.Join(in.Down, " and "), in.Since.UTC().Format(time.RFC3339), in.Probes)
	if in.NextProbeAt != nil {
		fmt.Fprintf(w, "; next probe %s", in.NextProbeAt.UTC().Format("15:04"))
	}
	fmt.Fprintln(w, "; the lanes that need it wait on the shared probe")
}

// renderRecordOutages renders the outages over a run's lifetime.
func renderRecordOutages(w io.Writer, spans []implement.OutageSpan) {
	if len(spans) == 0 {
		return
	}
	fmt.Fprintf(w, "  outages: %d\n", len(spans))
	for _, s := range spans {
		how := s.Outcome
		if s.Outcome != "open" {
			how += " after"
		} else {
			how += " for"
		}
		fmt.Fprintf(w, "    %s  %s %g minute(s): %s down, %d probe(s); retried %s\n", s.Start.UTC().Format(time.RFC3339), how,
			s.Minutes, strings.Join(s.Services, " and "), s.Probes, termsafe.Sanitize(fsutil.RedactHome(strings.Join(s.Retried, "; "))))
	}
}

// statusRenewRuns renews the due reservations of the runs implement status
// shows; a test replaces it to read what it is asked to renew.
var statusRenewRuns = func(root, runID string) []loop.RunRenewal { return loop.RenewRunsIn(root, runID, time.Now()) }

func newImplementStatusCommand(asJSON *bool) *cobra.Command {
	var runID string
	cmd := &cobra.Command{
		Use: "status [--run <run-id>]",
		Long: "Render the runs `abcd build` started in this checkout, or the one --run names: the\n" +
			"intent and spec, each lane with its spec step and next stage, what an awaiting lane\n" +
			"waits on, the pending spec steps, the fallbacks from a routed runner to the host counted\n" +
			"per runner and per role, and the run record. Before it renders, it renews the\n" +
			"reservation of each run it shows that is due, as implement step does (half\n" +
			"through its lease, or lapsed and still this copy's), fetching the reservations\n" +
			"from origin and pushing the renewal there, and logs the renewal, its failure,\n" +
			"or a reservation another person or copy now holds (reservation_lost), in the\n" +
			"run record. It renews no issue run whose lane is parked at land, which the\n" +
			"drain renews, nor one whose lane was handed back, whose hand-back released\n" +
			"its reservation, nor a run every hold of which a drive left to lapse, one no live\n" +
			"driver works (a lane it set aside, or the kept hold of a run its stop could not be\n" +
			"applied to), even when it is due; where only some of a run's holds were left, a\n" +
			"renewal of the run keeps every one. It writes nothing else and creates nothing.\n" +
			"Above the runs, --run included, it prints the drive's state as one line\n" +
			"(drive: <line>), the line the drive's log, its plain lines and the board's facilitator view\n" +
			"show (the default board shows only its state and until), read from\n" +
			"the state a drive stores in this checkout: a drive whose process is gone reads\n" +
			"stopped. With no state file it says nothing; a file that cannot be read, is\n" +
			"newer, holds a control code or is tracked by git shows no line, and it says why\n" +
			"on stderr.\n" +
			"Under that line it prints what the last drive left you, from the list a drive keeps\n" +
			"in .abcd/.work.local/logs/drive-yours.json: the drive's log, and each issue handed\n" +
			"back or held with its whole id, its title, what is asked led by handed back or\n" +
			"held, wrapped at word breaks, and the command, which the list never holds: it is\n" +
			"composed from the issue's, the intent draft's or the run's whole id; --json\n" +
			"carries them under yours. Every word read from the list is masked and cut; an\n" +
			"entry whose id or route is not whole, or whose ask is not one the drive words,\n" +
			"and a log not named as the drive names its logs, or tracked by git, are not\n" +
			"shown, and stderr names each; only the list's first 100 entries are read. With\n" +
			"no list it says nothing; a list that cannot be read, is newer or is tracked by\n" +
			"git shows nothing, and it says why on stderr.\n" +
			"Exit 2 when --run names no run.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd implement status"
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			// A run whose implementer holds its stage for hours is renewed by
			// no step meanwhile, so the status renews the reservation of each
			// run it shows that is due before it reads them, and renders the
			// renewal in the run record (iss-2610261837062463). --run naming
			// no run renews nothing and is refused below.
			statusRenewRuns(root, runID)
			var runs []loop.State
			if runID != "" {
				st, err := loop.ReadState(root, runID)
				if err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
				}
				runs = []loop.State{st}
			} else if runs, err = loop.Runs(root); err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			// An unreadable outage record does not hide the runs: the status
			// writes no outage, so it names the bad record in the outage's
			// place.
			var outageErr string
			cur, err := loop.CurrentOutage(root)
			if err != nil {
				cur, outageErr = nil, fsutil.RedactHome(err.Error())
			}
			// The drive's state is read after the runs, so a refusal above prints
			// nothing about it; a file there that shows no line is said on stderr.
			drive := driveShownIn(root, cmd.ErrOrStderr())
			yours := driveYoursIn(root, cmd.ErrOrStderr())
			// How long a launch may last, for the line of a review out with
			// codex; none read leaves the bundled times.
			statusRoots, notes := layered.RootsFor(root)
			for _, n := range notes {
				fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
			}
			statusRunners, _ := loop.LoadRunners(statusRoots)
			for i := range runs {
				for j := range runs[i].Lanes {
					if runs[i].Lanes[j].Awaits != nil {
						runs[i].Lanes[j].Awaits = redactAwaits(runs[i].Lanes[j].Awaits)
					}
					runs[i].Lanes[j].Worktree = fsutil.DisplayPath(runs[i].Lanes[j].Worktree)
				}
			}
			return renderFinal(cmd.OutOrStdout(), *asJSON, implementStatusRuns{Runs: runs, Outage: cur, OutageError: outageErr, Drive: drive, Yours: yours}, func(w io.Writer) {
				f := summaryFrame(w, false)
				renderDriveShown(w, drive)
				renderDriveYours(w, yours)
				if outageErr != "" {
					fmt.Fprintf(w, "outage: unreadable: %s\n", wholeField(f, outageErr))
				}
				renderStatusOutage(w, cur)
				if len(runs) == 0 {
					fmt.Fprintln(w, "no run in this checkout — start one with `abcd build <itd-N>`")
					return
				}
				for _, st := range runs {
					state := "in progress"
					if st.Complete() {
						state = "complete"
					}
					for _, l := range st.Lanes {
						if l.HandBack != nil {
							state = "handed back (" + l.ID + ", " + handBackAs(l.HandBack) + ")"
						}
					}
					fmt.Fprintf(w, "run %s  %s (%s)  %s, driven by the %s\n",
						wholeField(f, st.RunID), wholeField(f, st.Key), wholeField(f, st.Spec), wholeField(f, state), wholeField(f, string(st.Driver)))
					fmt.Fprintf(w, "  state:   %s\n", wholeField(f, loop.StateRelPath(st.RunID)))
					renderPace(w, st.Pace)
					renderReview(w, st.Review)
					renderSlots(w, st)
					if st.NextEligibleAt != nil {
						fmt.Fprintf(w, "  paused until %s\n", st.NextEligibleAt.UTC().Format("2006-01-02T15:04:05Z07:00"))
					}
					for _, l := range st.Lanes {
						renderLaneLine(w, l)
						if line := loop.ConnectedLine(st, l, statusRunners); line != "" {
							fmt.Fprintf(w, "    %s\n", wholeField(f, line))
						}
					}
					renderPending(w, st.Pending)
					renderFallbacks(w, runner.Tally(st.Fallbacks))
					fmt.Fprintf(w, "  record:  %d line(s)\n", len(st.Record))
					for _, e := range st.Record {
						fmt.Fprintf(w, "    %s  %-9s %s  %s\n", e.At.Format("2006-01-02T15:04:05Z"), wholeField(f, e.Stage),
							wholeField(f, e.Lane), wholeField(f, fsutil.RedactHome(e.Note)))
					}
				}
			})
		},
	}
	cmd.Flags().StringVar(&runID, "run", "", "the run to render (run-<16 digits>); every run in this checkout when omitted")
	return cmd
}

// renderSlots renders the slots a run has in use out of its ceiling, and the
// work the ceiling holds back (ruling DR6). A held lane holds no slot.
func renderSlots(w io.Writer, st loop.State) {
	wf := summaryFrame(w, false)
	if st.Complete() {
		return
	}
	fmt.Fprintf(w, "  slots:   %d of %d in use\n", st.SlotsInUse(), st.Ceiling())
	for _, q := range st.Waiting {
		fmt.Fprintf(w, "  waiting: %s's %s, held by the ceiling since %s\n", wholeField(wf, q.Lane), wholeField(wf, q.Role), wholeField(wf, q.Since.UTC().Format(time.RFC3339)))
	}
}

// renderBudget renders a new run's budget check (itd-2609201925079472
// criterion 7): each runner's quota against the run's estimate, or the skip
// with the runners that report none. A resumed start runs no check and
// renders none.
func renderBudget(w io.Writer, checks []loop.CheckRow) {
	for _, c := range checks {
		if c.Name == loop.CheckBudget {
			fmt.Fprintf(w, "  budget:  %s\n", termsafe.Sanitize(c.Detail))
		}
	}
}

// renderEligibleLedger renders an issue start's eligible row as one line, so
// a start that succeeds says what the row adds about the ledger it was judged
// from: the commit it read, how far this checkout is behind origin, or that
// origin could not be read (iss-2611211905250368). The row carries that
// clause as text alone, so the whole Detail is printed rather than matched
// on. Only an issue key has the row, so an intent's start prints nothing.
func renderEligibleLedger(w io.Writer, checks []loop.CheckRow) {
	for _, c := range checks {
		if c.Name == loop.CheckEligible {
			fmt.Fprintf(w, "  ledger:  %s\n", termsafe.Sanitize(c.Detail))
		}
	}
}

// shortOrNone is a commit's short form, or "an unnamed head".
func shortOrNone(sha string) string {
	if len(sha) < 12 {
		return "an unnamed head"
	}
	return sha[:12]
}

// handBackAs names what stopped a handed-back lane: its verdict when the loop
// recorded one (unachievable at the fix-round cap, not-planned for an
// auto-plan lane, cell-failed for a trial copy), otherwise the kind the lane's
// receipt or the loop recorded (a design finding, stuck, closed), and never an
// empty field.
func handBackAs(hb *loop.HandBack) string {
	switch {
	case hb.Verdict != "":
		return termsafe.Sanitize(hb.Verdict)
	case hb.Kind != "":
		return termsafe.Sanitize(hb.Kind)
	}
	return "an unrecorded kind"
}

// handBackStoppedAs is handBackAs with the cap the lane ran to, which only an
// unachievable hand-back has: a not-planned or cell-failed lane and a kind
// hand-back never ran fix rounds to the cap. The verdict decides it, not the
// number, since a cap of 0 is a legal cap.
func handBackStoppedAs(hb *loop.HandBack) string {
	if hb.Verdict != loop.VerdictUnachievable {
		return handBackAs(hb)
	}
	return fmt.Sprintf("%s after %d fix round(s)", handBackAs(hb), hb.FixRounds)
}

// renderStepResult is the text form of an `implement step` or `implement receipt` result.
func renderStepResult(w io.Writer, verb string, res loop.StepResult) {
	switch {
	case res.HandBack != nil:
		fmt.Fprintf(w, "%s: HANDED BACK: %s's %s stopped as %s; the run starts nothing further for it\n",
			verb, res.RunID, res.Lane, handBackStoppedAs(res.HandBack))
	case res.RateLimit != nil:
		rl := res.RateLimit
		fmt.Fprintf(w, "%s: the %s runner's rate limit on %s's %s ended %s's window early; paused until %s\n", verb,
			termsafe.Sanitize(rl.Runner), rl.Lane, termsafe.Sanitize(rl.Role), res.RunID, res.NextEligibleAt.UTC().Format(time.RFC3339))
		fmt.Fprintf(w, "  response: %s\n", termsafe.Sanitize(rl.Response))
		for _, cp := range rl.Checkpoints {
			line := fmt.Sprintf("  checkpoint: %s at %s on %s", cp.Lane, shortOrNone(cp.Head), termsafe.Sanitize(cp.Branch))
			if cp.Aside != "" {
				line += "; the limited agent's work saved aside at " + termsafe.Sanitize(cp.Aside)
			}
			if cp.Kept != "" {
				line += "; its await kept: " + termsafe.Sanitize(fsutil.RedactHome(cp.Kept))
			}
			if len(cp.Out) > 0 {
				line += "; still out: " + termsafe.Sanitize(strings.Join(cp.Out, ", "))
			}
			fmt.Fprintln(w, line)
		}
	case res.NextEligibleAt != nil:
		fmt.Fprintf(w, "%s: %s's window has elapsed; paused until %s\n", verb, res.RunID, res.NextEligibleAt.UTC().Format(time.RFC3339))
	case res.CeilingReached:
		fmt.Fprintf(w, "%s: %s's ceiling is reached, %d of %d agents out; nothing new was handed out\n", verb, res.RunID, res.Slots, res.Ceiling)
		for _, a := range res.Alive {
			for _, aw := range a.Awaits {
				fmt.Fprintf(w, "  %s awaits the %s at %s\n", a.Lane, termsafe.Sanitize(aw.Role), termsafe.Sanitize(aw.Receipt))
			}
		}
	case res.PerformedStage != "":
		fmt.Fprintf(w, "%s: %s completed %s's %s stage\n", verb, res.RunID, res.Lane, res.PerformedStage)
	case res.Paused != nil && res.Paused.Paused != nil:
		p := res.Paused.Paused
		cause := "which did not bring it back"
		switch p.Reason {
		case runner.ReasonInvalid:
			cause = "whose answer was refused"
		case runner.ReasonAbsent:
			cause = "which did not start it"
		}
		fmt.Fprintf(w, "%s: PAUSED: %s's %s waits for the %s runner, %s; it is not handed to the host\n",
			verb, res.Lane, termsafe.Sanitize(res.Paused.Role), termsafe.Sanitize(p.Runner), cause)
		fmt.Fprintf(w, "  why:     %s\n", termsafe.Sanitize(fsutil.RedactHome(p.Why())))
	case res.Awaiting != nil:
		fmt.Fprintf(w, "%s: %s's %s stage awaits the %s's receipt\n", verb, res.Lane, res.Stage, termsafe.Sanitize(res.Awaiting.Role))
		fmt.Fprintf(w, "  brief:   %s\n  receipt: %s\n", termsafe.Sanitize(res.Awaiting.Brief), termsafe.Sanitize(res.Awaiting.Receipt))
	case res.Complete:
		fmt.Fprintf(w, "%s: %s is complete\n", verb, res.RunID)
	}
	if res.Kept != "" {
		fmt.Fprintf(w, "  kept:    the lane's worktree and branch: %s\n", wholeField(summaryFrame(w, false), res.Kept))
	}
	if res.Bundle != "" {
		saved := "saved before its branch was deleted"
		if res.Kept != "" {
			saved = "saved, and still there"
		}
		fmt.Fprintf(w, "  bundle:  %s (the lane's own commits, %s)\n", termsafe.Sanitize(res.Bundle), saved)
	}
	if res.Released != "" {
		fmt.Fprintf(w, "  released: %s\n", termsafe.Sanitize(fsutil.RedactHome(res.Released)))
	}
	if r := res.Retried; r != nil {
		fmt.Fprintf(w, "  retried: %s's %s on the %s runner (%s)\n", r.Lane, termsafe.Sanitize(r.Role), termsafe.Sanitize(r.Runner),
			termsafe.Sanitize(fsutil.RedactHome(r.Why)))
	}
	if r := res.Route; r != nil {
		if r.Ran == "" {
			fmt.Fprintf(w, "  routed to the %s runner, and no runner's report reached the loop (%s)\n", termsafe.Sanitize(r.Asked), routeDetail(r))
		} else {
			fmt.Fprintf(w, "  ran on:  the %s runner (%s)\n", termsafe.Sanitize(r.Ran), routeDetail(r))
		}
	}
	if fb := res.Fallback; fb != nil {
		fmt.Fprintf(w, "  fallback: %s was routed to %s, which was %s (%s); %s runs it\n", termsafe.Sanitize(fb.Role), termsafe.Sanitize(fb.Asked),
			fb.Reason, termsafe.Sanitize(fsutil.RedactHome(fb.Detail)), termsafe.Sanitize(fb.Ran))
	}
	for _, r := range res.Blocked {
		fmt.Fprintf(w, "blocked: %s (%s): %s\n", r.Lane, termsafe.Sanitize(r.Stage), termsafe.Sanitize(fsutil.RedactHome(r.Reason)))
	}
	if c := res.Connected; c != nil {
		lead := "connected"
		if c.Codex {
			lead = "codex"
		}
		fmt.Fprintf(w, "  %s: %s\n", lead, wholeField(summaryFrame(w, false),
			fmt.Sprintf("%s by %s (%s): %s", c.Role, c.Provider, c.Model, connectedSaid(c))))
	}
	if res.WaitingUntil != nil {
		fmt.Fprintf(w, "  waiting: a review waits; look again at or after %s\n", res.WaitingUntil.UTC().Format(time.RFC3339))
	}
	renderStepOutage(w, res.Outage)
	fmt.Fprintf(w, "next: %s\n", termsafe.Sanitize(fsutil.RedactHome(res.Next)))
}

func newImplementStepCommand(asJSON *bool) *cobra.Command {
	var runID, release, discard, restart, yielded, preflightFailed, failedLane, askAgain string
	var acceptConfig, full bool
	var stepRoute *routeFlag
	cmd := &cobra.Command{
		Use: "step [--run <run-id>] [--release <lane-id> | --discard <lane-id> | --restart <lane-id> [--yielded <line>] | --preflight-failed <log> [--lane <lane-id>]] [--accept-config-change] [--full] [--route <role>=runner:<name>[@<provider>/<model>]]...",
		Long: "Perform the run's next move, write the state, and exit. At a stage that hands work to\n" +
			"an agent, the result names the agent to start, the brief it is handed and the path its\n" +
			"receipt goes to; that work advances on `abcd implement receipt`. One thing is taken\n" +
			"without it: a routed implementer the run started a runner for, whose receipt stands at\n" +
			"the path it awaits and verifies, is collected by the step, so a refusal before its\n" +
			"hand-in loses nothing. A lane lands one step of the spec; its stages are how it gets\n" +
			"there. A complete run says so.\n\n" +
			"A run works in parallel up to its ceiling (--sub-agents, pace.sub_agents): each agent\n" +
			"handed work and not yet verified is a slot, implementers and validators alike. Each call\n" +
			"first performs a stage the binary owns on any lane (the worktree, the brief, a round's\n" +
			"close, the landing's steps), which takes no slot and is never held by the ceiling; then,\n" +
			"while a slot is free, it hands out the first waiting work: a lane already open before a\n" +
			"new one, the lower spec step first, a round's validators in order, then a new lane's\n" +
			"implementer. A call that finds the ceiling reached hands out nothing, exits 0 naming\n" +
			"every lane alive with the role and receipt it awaits, and records the held work with the\n" +
			"time it was first held. A lane opens for a spec step once every step it needs has\n" +
			"landed (its `- needs:` line, or by default every earlier step), and only when a helper is\n" +
			"free to take it: a slot is left for its implementer, and fewer step worktrees than the\n" +
			"ceiling are on disk; its worktree is made just before its implementer takes the slot, and\n" +
			"a step waiting for a helper has none. A landing waiting on the forge's merge, or on the\n" +
			"preflight receipt its push needs (shown as waiting for its full check, since the time\n" +
			"the wait began), holds only its own lane: the call moves another and names the wait\n" +
			"under blocked:; any other refused stage is the call's answer. Landing is one lane at a\n" +
			"time; a lane whose sibling landed\n" +
			"since its base is synced first (the default branch merged in with a merge commit, never a\n" +
			"rebase) and judged by a fresh round, and a conflicting sync goes to a fresh implementer;\n" +
			"a sync counts no fix round. The sync's merge is made as your own `git merge` makes one, in\n" +
			"the lane's worktree: the repository's hooks run, its merge commit is signed where your git\n" +
			"configuration signs every commit, the signature of the commit it merges in is verified where\n" +
			"merge.verifySignatures says so, the merge driver the repository configures or merge.default\n" +
			"names merges each path it covers, and each file it writes passes through the repository's\n" +
			"smudge filter, as Git LFS needs. A merge the repository refuses before it begins refuses\n" +
			"the step, naming what git reported. A merge still waiting after ten minutes on a signing\n" +
			"prompt or a hook (a passphrase dialog nobody answers) is stopped and refuses the step,\n" +
			"so an unattended run is never held by it; the merged result git had staged is reset away,\n" +
			"leaving the lane's worktree clean at its judged head, and the refusal says so. A sync\n" +
			"starts only from a clean worktree, so that reset never touches a change the loop did not\n" +
			"make.\n\n" +
			"The lane's stages, in order: worktree makes the lane's worktree in the machine-scoped\n" +
			"store, " + abcdhome.Display("worktrees/<root-sha>/<run-id>-<lane-id>") + ", on a branch build/<run-id>-<lane-id>\n" +
			"cut from the default branch, as your own `git worktree add` makes one (the repository's\n" +
			"post-checkout hook runs, as Git LFS needs); its checkout's time scales with the tree, so it\n" +
			"is bounded at sixty minutes rather than the ten of a commit or a merge, and one stopped\n" +
			"there refuses the stage naming the checkout and the bound; brief renders the lane's brief from that base (the intent,\n" +
			"the spec, the conventions of AGENTS.md, the decisions the intent cites, and the spec\n" +
			"steps before the lane's with what landed each) into the lane's directory of the run;\n" +
			"implement hands the lane to a fresh implementer and awaits\n" +
			"its receipt; validate hands the lane's head to validators that did not implement it, each\n" +
			"a fresh agent, side by side up to the ceiling — a ruthless-reviewer, a security-reviewer\n" +
			"and, on the lane whose landing closes the spec and ships the intent, an intent-auditor over\n" +
			"the whole delivery, each of the run's lanes' own diff (a lane that does not close the\n" +
			"spec takes no audit) — and records each verdict itself, parsed from the validator's own\n" +
			"return. A round one of them did not pass goes to a fresh implementer, who applies each\n" +
			"finding or rejects it in writing in its report, and the next round judges the new head\n" +
			"afresh; a round that passes completes the stage, unless a lane report states a verdict,\n" +
			"which is refused naming the report. The audit passes only when every criterion is met: a\n" +
			"criterion it could not decide (INCONCLUSIVE) fails the round as a not-met one does, and\n" +
			"goes to the fresh implementer with the finding. Each role a round hands out is asked for\n" +
			"the model tier its routing row names, which the result names as tier and the brief's\n" +
			"routing section carries, and a round that does not pass asks each role of the next one\n" +
			"tier up (local, economy, frontier; frontier and host-decides stay), recorded under the\n" +
			"round's routes with the failing gate output; a role on a runner, a review the reviewer\n" +
			"route takes, one pointed at a provider, a host-decides row and the implementer name no\n" +
			"tier and do not move. A round\n" +
			"that does not pass once the lane\n" +
			"has taken the run's fix rounds (--fix-rounds, bundled 5) goes to its landing when every\n" +
			"finding it leaves is minor or nitpick (a security reviewer's failing verdict, an\n" +
			"intent-auditor's, and an untagged finding count as more), and the records commit files\n" +
			"each finding as an open issue; otherwise it hands the lane back instead: it\n" +
			"stops as unachievable, the result and the run record name the last round's findings, and\n" +
			"the run starts nothing further for it. Its sibling lanes finish: no new lane opens, no\n" +
			"lane closes the spec, and a sibling whose round passes is held before its push, or before\n" +
			"arming once its pull request is open (an armed one is disarmed, and where the forge\n" +
			"refuses the withdrawal the step is refused naming the pull request; one the forge reports\n" +
			"merged is recorded as landed); once nothing is left to move, a step is refused naming\n" +
			"the hand-back and each held lane. --release <lane-id> lands a held lane as it is;\n" +
			"--discard <lane-id> removes its worktree and branch, then closes its pull request, and\n" +
			"leaves its step unlanded. Either is refused, changing nothing,\n" +
			"for a lane that is not held or while any lane still has work. --discard also takes\n" +
			"a lane handed back as stuck or closed, which ends an issue's run while an intent's run\n" +
			"stays, and any lane of a run a drive stopped on because its state changed or could not\n" +
			"be read. It also takes a lane handed back for any other reason (unachievable included)\n" +
			"once no lane of the run is at work, and a lane at work (worktree, brief, implement,\n" +
			"validate or land) whose run nothing drives: no other live process is its driver and no\n" +
			"agent of the run is running or may still be in its call (a host's agent counts as gone a\n" +
			"reservation lease after it was handed out). A live run is refused at exit 3, and a lane\n" +
			"whose pull request is open (armed or not) or merged at exit 2, naming why; one the forge\n" +
			"reports closed is not closed again. Every discard first saves the lane's commits not on\n" +
			"the default branch to <lane>-<tip>.bundle in the run's directory (the result's bundle;\n" +
			"`git fetch <bundle> <branch>` restores them), and one that leaves no lane of the run at\n" +
			"work or held releases the run's reservation (the result's released).\n" +
			"--restart <lane-id> restarts a lane whose implementer died, or yielded on a network\n" +
			"failure (--yielded passes its `NETWORK: <cmd>` line), as a fresh agent from the lane's\n" +
			"last commit: everything left uncommitted is saved aside under the lane's directory\n" +
			"(aside/<UTC stamp>/: changes.patch, aside.json, any partial receipt) once the patch is\n" +
			"proved to apply to that commit, a file git ignores only if it was staged by hand; the\n" +
			"lane's worktree is reset as your own git resets it (the repository's hooks run) and the\n" +
			"new files the patch holds are removed, so what git ignores and a submodule's own\n" +
			"uncommitted work are not saved and stay on the disk, the run record names the aside for\n" +
			"review, and the implementer await is re-told; the brief never names the aside, and every\n" +
			"implementer's brief tells its agent to read what git status shows in its worktree before it\n" +
			"commits any of it. When a route is in force for the re-told role (roles.<role>.runner, or a\n" +
			"--route given with --restart), the fresh agent is started on that runner at once instead,\n" +
			"and one it fails to start pauses the lane as a step's does; a --route for a role the\n" +
			"restart does not re-tell is refused before anything is changed. An await a rate limit\n" +
			"kept, because what its agent left could not be saved\n" +
			"aside, is marked in the run state, and --restart re-tells it the same way once that is\n" +
			"settled, a validator's included: only a validator's partial return is saved aside, its\n" +
			"worktree is not touched, and a validator of the round that is still out unmarked is left\n" +
			"alone. It is refused, changing nothing, while the run has an outage (open or given up),\n" +
			"for a blank --yielded, for a lane with neither an implementer out nor an await a rate\n" +
			"limit kept, or for a worktree that is not the one the loop derives. It is refused too,\n" +
			"with nothing reset, when the patch would pass 64 MiB, when git leaves a changed tracked\n" +
			"file out of what it stages, when in a sparse checkout only the lane's own index holds a\n" +
			"change, when a folder in the place of a tracked file holds a git repository or files git\n" +
			"ignores, when a file git ignores stands in the place of a tracked folder, when a file was\n" +
			"staged where the last commit has a folder that is not on the disk, when files were\n" +
			"staged in a folder that the staging holds as one entry (a submodule, a git repository of\n" +
			"its own now, or a tracked file's place), when the lane's index holds a name that is no path\n" +
			"inside its worktree, or when the worktree or the partial receipt differs from what was\n" +
			"saved.\n" +
			"land follows a passing round, one step per call: it checks the lane's worktree is clean\n" +
			"at the judged head, an uncommitted edit to the lane's own spec record aside, which its commit carries;\n" +
			"on an intent lane it marks the lane's step landed on the open spec with a `- landed:`\n" +
			"line naming the judged head (unless the spec lists no steps or already marks it); on\n" +
			"the lane that closes the spec it runs `spec close` in the lane's\n" +
			"worktree and ingests the audit that lane took, and for every capture the lane's receipts\n" +
			"declared fixed it runs `capture resolve` with the lane's commit, committing them on the\n" +
			"lane's branch with Delivers: and Resolves: trailers and an Assisted-by: naming the model\n" +
			"the lane's receipts reported (refused when one reported none), the repository's hooks\n" +
			"running and the commit signed as your git configuration says; it pushes the branch only once the\n" +
			"repository's preflight receipt names its head (the pre-push hook runs; nothing is\n" +
			"skipped or forced); it opens the pull request through gh, with a body built from the\n" +
			"records and passed through the outbound scrub, then re-reads the body the forge holds and\n" +
			"strips a session URL or tool footer; it arms auto-merge with the merge-queue method the\n" +
			"ruleset mirror (.abcd/work/rulesets/) names at the lane's base, or leaves the pull request\n" +
			"open while the merge gate does not arm it (with no merge queue it arms with a merge\n" +
			"commit), and pushes nothing while it is armed; and\n" +
			"once the pushed head is an ancestor of the default branch on origin it removes the lane's\n" +
			"worktree and branch and the lane is done. Until then the call exits 3 and waits. A pull\n" +
			"request the forge reports CONFLICTING (gh pr view <n> --json mergeable,mergeStateStatus)\n" +
			"is refused at exit 2 instead, before arming or at the merged check, naming the files a\n" +
			"local merge with every merge driver off conflicts in and the hand merge that settles it;\n" +
			"an issue lane whose conflict lies in declared generated files alone, or in no file when\n" +
			"this checkout merges, enters its sync again instead, an armed merge withdrawn first,\n" +
			"and one whose head already holds the default branch keeps the exit-3 wait.\n\n" +
			"A stage whose body this abcd does not carry is refused naming the spec piece that\n" +
			"delivers it, and the run is unchanged. A stage that fails leaves the state as it was,\n" +
			"so the next invocation performs it again; a completed stage is never repeated.\n\n" +
			"A role routed to a command-line runner (roles.<role>.runner in " + abcdhome.Display("config.json") + ":\n" +
			"claude or opencode, enabled under runner.<name> there) is started by the step itself when the stage\n" +
			"hands the lane out: the runner gets the brief and the receipt path the host would get,\n" +
			"runs in the lane's worktree (claude with the role's tools granted and nothing else asked,\n" +
			"opencode under its own permission configuration, with access to the folders its brief and\n" +
			"receipt sit in unless that configuration denies them), its\n" +
			"transcript is stored in abcd's history store, and its receipt is verified by the stage's\n" +
			"own verifier, so a verified one completes the stage in the same call and the result and\n" +
			"the run record name the route that ran it. The claude runner runs in print mode with\n" +
			"--bare, so the repository's hooks, plugins and configured servers do not run; opencode\n" +
			"runs in run mode with --pure and with its project configuration, its CLAUDE.md reading and\n" +
			"its external skills switched off, so the repository's instruction files, settings, agents,\n" +
			"skills and plugins do not reach it. A route the repository's .abcd/config.json sets to a\n" +
			"runner is skipped with a warning on stderr, and the role is the host's as if unrouted;\n" +
			"one it sets to host keeps the role on the host over the machine's runner route, with a\n" +
			"warning naming both routes.\n" +
			"--route <role>=runner:<name>[@<provider>/<model>] routes one role this step hands out\n" +
			"(implementer, ruthless-reviewer, security-reviewer or intent-auditor) to a runner for this\n" +
			"step alone, over every configured route, asking for the model named after @ in place of\n" +
			"the runner's own runner.<name>.model, which every other role keeps; one per role. It\n" +
			"chooses only among what " + abcdhome.Display("config.json") + " assigns: the runner must be\n" +
			"the one its roles.<role>.runner assigns that role, enabled there, and the model one its\n" +
			"provider lists, or the step is refused before anything is written, naming the fix (for\n" +
			"a runner the file does not assign the role, setting roles.<role>.runner there); a tier\n" +
			"route, and a --route with\n" +
			"--release, --discard or --accept-config-change (which, on a plain step, writes its acceptance before the\n" +
			"step is judged), are refused too. The model is held to the pins the machine\n" +
			"sets for it, as the runner's own model is: opencode holds them, and a --route naming\n" +
			"claude, which holds none, for a pinned model is refused before anything is written,\n" +
			"naming runner.opencode.model. A step hands at most one role out, so\n" +
			"a --route for a role it will not hand out (it performs a stage abcd runs itself, hands out\n" +
			"another role, or re-tells an agent already out) is refused before anything is written,\n" +
			"naming the role it hands out or that it hands none. When a lane's landing comes first and\n" +
			"may wait on the forge, whether the role is handed out is known only after the landing\n" +
			"moves: a --route it then did not use is warned of on stderr, named in route_unused, and\n" +
			"recorded in the run record. A setup warning about a role's configured route is not said\n" +
			"for a role the --route replaces. The role's receipt in the run's state, and the run\n" +
			"record, carry the --route verbatim.\n" +
			"A runner that is absent, refuses, fails, runs past its time,\n" +
			"or writes a receipt the verifier refuses pauses the lane: the role is handed to no one,\n" +
			"the host included, the result names it as paused with why (the runner's reason and the\n" +
			"first line it wrote to stderr, redacted), and the call records one fallback naming the\n" +
			"role, the runner asked for, the reason and none as the route that ran it. Each later\n" +
			"step that hands no agent out retries one held role once on its runner, the one waiting\n" +
			"longest: a paused role, or one already with the host (from an earlier fallback, or a\n" +
			"step before its route existed) whose receipt nothing has written; the run record names\n" +
			"each retry. A --route for a held role retries it at once on that route, and is the\n" +
			"step's one move; with --restart, and with any route in force, the restarted role starts\n" +
			"on its runner at once. A role a runner is running is claimed in the run's state, so no\n" +
			"second step starts another for it. A paused role whose route has since moved to the\n" +
			"host is handed to the host by the next step that hands no agent out, its pause cleared\n" +
			"and the person's route, not a fallback, named in the run record. A role left unset is\n" +
			"the host's, and the call is\n" +
			"exactly the host-driven step. An interrupt kills the runner's process group.\n\n" +
			"With oracle.review set to rp (in .abcd/config.json or " + abcdhome.Display("config.json") + ", the\n" +
			"MCP oracle's address, oracle.rp.url, in the latter alone), a ruthless or security review\n" +
			"the step hands to the host is sent instead to that MCP oracle, with a request rendered\n" +
			"beside the reviewer's brief (its agent definition, the lane's brief, the reports and the\n" +
			"diff): the answer is written to the review's return path and its verdict recorded through\n" +
			"the same receipt, and the result's route names rp; a return the host's agent wrote first\n" +
			"stands, and the answer is kept aside beside it. A review the route does not return (no\n" +
			"server named on this machine, a refused connection, a bound run out, the server's error,\n" +
			"a return with no verdict or too large, a request too large to compose, or an interrupt)\n" +
			"falls back: the host is handed the same brief and return path, and the call records one\n" +
			"fallback naming the role, rp, the reason and the host, which status and record count. The\n" +
			"intent-auditor, and a reviewer routed to a runner, are unchanged; with oracle.review unset\n" +
			"or host nothing changes, and abcd never starts, installs or configures the oracle.\n\n" +
			"oracle.connected_review (in " + abcdhome.Display("config.json") + " alone: role, place, provider, model,\n" +
			"wait) gives one reviewer's place to a connected model, which the step sends the review to\n" +
			"itself. A repository's value is skipped with a notice, and a value of the person's that\n" +
			"cannot be read refuses the step, naming the file and the key. abcd sends to a vertex\n" +
			"block that names a key, has a weekly spending figure and is listed in\n" +
			"oracle.bundled_context_providers; for a block of another kind the step says the setting is\n" +
			"not yet in use and the host's reviewer takes the place. One call lasts up to thirty\n" +
			"minutes, so run each step where no shorter time limit of yours ends it: a step ended while\n" +
			"its request is out may still be billed, and its review is held.\n" +
			"Where the setting is in use, a run's start is refused, saying why and what\n" +
			"to change, when the setting cannot be read or names no one place the role runs, the model\n" +
			"cannot be compared or matches the implementer's runner, no reviewer could open files, the\n" +
			"provider is not configured, takes no key, takes one abcd holds no limit for, holds one\n" +
			"that is not to hand or is elsewhere and unlisted, the model is not on the block's list, is\n" +
			"on oracle.denylist or has no current price, a newer price table has priced on this\n" +
			"computer, oracle.bundles cannot be read or names another project of this history and not\n" +
			"this one, or no weekly figure holds one request. A figure with less left than one request\n" +
			"costs refuses nothing: the start warns with the day there is room again, a drain's lane\n" +
			"too. The drive, a planning run and a repository keeping its reviews with the host start as\n" +
			"before, save that such a repository too is refused a setting that cannot be read. Before\n" +
			"each request each rule is asked again, where the review waits.\n" +
			"A provider elsewhere takes only the parts on your own oracle.bundles list for the\n" +
			"project, within its cap: a changed file they would leave out holds the review, anything\n" +
			"else left out is named to the model, and the run record names both. The setting, the\n" +
			"provider block, that list, cap and the host rule are read once more just before the request\n" +
			"is sent, and one changed since the step read it sends nothing. What a provider wrote stands last in a review's why, marked\n" +
			"as the provider's words, and in no next line. A place marked as the connected model's takes its verdict from\n" +
			"that call and nothing else, and the result's connected says what came of it: filed;\n" +
			"waiting, with nothing sent or charged, so that a later step sends once the cause is\n" +
			"gone; sent, with no answer recorded; held, after a request or a charged try that brought\n" +
			"back no usable review, or for a cause in the change; or\n" +
			"host, where a rule keeps the change from being sent or the setting does not name the\n" +
			"place, and the next step hands it to the host's reviewer. Before a request leaves, the\n" +
			"most it can cost is set aside on the spending ledger, against the block's spending\n" +
			"figures, and settled as the call ends.\n\n" +
			"A held review moves only by a deliberate act. --ask-again <lane-id> asks the model once\n" +
			"more, a new paid call, where every rule is met; where one is not, nothing is sent and it\n" +
			"stays held. Settings that take the place away or name another model are followed at the\n" +
			"next step, as is the removed cause of a hold nothing was sent for, and --discard ends the\n" +
			"lane. The drive gives no --ask-again and sends no connected review: it passes a session's\n" +
			"lane whose connected review waits, is held or first falls due to a session.\n\n" +
			"The run's window clock: once the run's working window has elapsed, the call starts\n" +
			"nothing, writes next_eligible_at (now plus the run's pause) and exits 0 naming it; an\n" +
			"agent already started may still hand back its receipt. Before next_eligible_at the call\n" +
			"is refused as a pause and nothing changes; at or after it, a new window opens.\n\n" +
			"A runner that answers with a rate-limit response is not fallen back on, since every\n" +
			"lane spends the same budget: the run's window ends early, next_eligible_at is written\n" +
			"(now plus the run's pause; a pause already running is kept), and the call exits 0\n" +
			"naming the response and the lane it came from. That lane is checkpointed to its branch:\n" +
			"its agent's uncommitted work and partial receipt are saved aside for review, never built\n" +
			"on, its worktree is reset to its last commit, and the first call after the pause hands\n" +
			"the same work to a fresh agent. Every other lane with work in flight is checkpointed at\n" +
			"its branch's head and left running; its agents may hand back their receipts inside the\n" +
			"pause. The run record names each checkpoint.\n\n" +
			"The run's lost connection (`abcd implement outage`) is read before every move. While\n" +
			"the network is down, a lane whose move reaches the remote or the forge (a landing's\n" +
			"push, pull request, arming or merged check; a hold's disarm) waits on the shared probe,\n" +
			"named under blocked: with the next probe's time, and the other lanes move; while the\n" +
			"model service is down no agent is handed work, and while the network is down no runner\n" +
			"is started. A git or gh failure that reads as the network becomes the same wait and is\n" +
			"recorded for the session whose claim names the run. A call that finds the network\n" +
			"probe due runs it; the model side waits for the lead's canary. Once the run has given\n" +
			"up on the outage, every call is refused at the stage outage, naming since when, the\n" +
			"probes, what was done, what is left and whether the product thinker's notification is\n" +
			"pending (notify).\n\n" +
			"The run tripwire: the repository's git settings that can name a program (filter.*,\n" +
			"core.hooksPath, core.sshCommand, core.fsmonitor, core.pager, core.editor, core.askPass,\n" +
			"core.gitProxy, core.worktree, extensions.worktreeConfig, credential.*, a remote's url,\n" +
			"pushurl, proxy, vcs, uploadpack and receivepack, url rewrites, protocol allow rules, diff\n" +
			"and merge drivers, gpg programs and gpg.ssh.defaultKeyCommand, include and includeIf\n" +
			"paths), every such setting each lane worktree reads and the hooks directory git runs\n" +
			"there, the hooks directory and info/attributes are fingerprinted at the run's first\n" +
			"check, and checked again at the start of every step, discard and restart, before the\n" +
			"shared network probe and before a rate-limit checkpoint saves a lane aside. They run on\n" +
			"the loop's git as on your own, so abcd never changes them; a change during the run is\n" +
			"refused at the stage config, before the call reaches its git, naming each changed key or\n" +
			"file (never a value; a key whose name can hold a URL is named url.<hidden-id>.insteadof),\n" +
			"and a checkpoint keeps the lane as it is. The check is made when the call starts, not\n" +
			"together with git: a change made while the call runs is seen by the next one. A run\n" +
			"started before the tripwire records its fingerprint at its next check and moves.\n" +
			"--accept-config-change, once you have looked at what changed, records the configuration\n" +
			"as it stands, names what it accepted on stderr, in the result (accepted_config_change) and\n" +
			"in the run record, and takes the step. With --release, --discard or --restart the\n" +
			"acceptance is written in the move's own write, so a move that is refused writes nothing,\n" +
			"the acceptance included.\n\n" +
			"--preflight-failed <log> says the repository's preflight failed at the head a\n" +
			"lane's landing lands, its records commit made and not yet pushed, with the file\n" +
			"holding the preflight's output. It is noted on the one lane at such a head, which\n" +
			"need not be the run's first open lane; --lane <lane-id> names the lane instead, and\n" +
			"a lane that is not at such a head is refused by name. The step keeps the output's\n" +
			"last 256 KiB in the lane's directory and opens a fix round on the lane: a fresh\n" +
			"implementer is handed a brief naming the output and the landing head, commits the\n" +
			"fix on top of the records commit, a round of its own judges it, and the landing then\n" +
			"asks for a preflight receipt at the new head. An empty output, a branch moved off\n" +
			"the landing head and a records commit still owed its own round are refused, with\n" +
			"nothing written; a records commit whose own round did not pass, or that went to a\n" +
			"person, is refused for good, the lane being that person's. The cap counts per lane:\n" +
			"a lane's landing opens at most two fix rounds; a third failure is\n" +
			"refused for a person. The drive notes its own preflight's failures the same way, but\n" +
			"only a preflight that ran and failed.\n\n" +
			"--run names the run; without it, the one run in progress in this checkout. The text is a\n" +
			"summary: what the step did, the lanes it found blocked, the paths an agent's brief,\n" +
			"receipt and a discard's bundle are at, and the command to run next; --full prints the\n" +
			"whole result instead (the routes, fallbacks, retries, checkpoints and next steps), and\n" +
			"--json the result itself. Exit 2 on a refusal, exit 3 on a pause or a locked run state.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd implement step"
			defer installAutoSweep()()
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			id, err := loop.Resolve(root, runID)
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			var res loop.StepResult
			var accepted []string
			// A --yielded given at all is judged trimmed: a blank one names
			// no line, and is never read as an agent that died.
			yieldedSet := cmd.Flags().Changed("yielded")
			yielded = strings.TrimSpace(yielded)
			laneSet := cmd.Flags().Changed("lane")
			failedLane = strings.TrimSpace(failedLane)
			// A --route is applied to the runner configuration before anything
			// is decided or written, so its refusal leaves the run as it was.
			// stepCfg is the configuration the step drives on, once loaded.
			var stepCfg *runner.Config
			if len(stepRoute.texts) > 0 {
				// A --restart takes it: the restarted role starts on its
				// route at once (iss-2611012047534449).
				for _, d := range []struct{ flag, v string }{{"--release", release}, {"--discard", discard}} {
					if d.v != "" {
						return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: routeFlagName,
							Reason: "--route routes a role this step hands to an agent, and " + d.flag + " hands none",
							Remedy: "run `abcd implement step " + d.flag + " <lane-id>` without --route; nothing was changed"})
					}
				}
				// The acceptance is written before the step is judged, so a
				// --route the step then refused would leave it written.
				if acceptConfig {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: routeFlagName,
						Reason: "--route is judged against the step before anything is written, and --accept-config-change writes its acceptance first",
						Remedy: "run `abcd implement step --accept-config-change` without --route, then step again with it; nothing was changed"})
				}
				roots, _ := layered.RootsFor(root)
				cfg, lerr := loop.LoadRunners(roots)
				if lerr == nil {
					lerr = stepRoute.applyRunners(cfg)
				}
				if lerr != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, lerr)
				}
				// Said once the --route is in place, so no line reports a
				// route it replaced as the one that runs.
				printRunnerDiagnostics(cmd, cfg)
				stepCfg = cfg
			}
			// The fence is judged before anything is written, the driver's
			// claim included, on the one configuration the step then drives on:
			// a file that does not load is refused here, so no step runs on one
			// nothing judged. --release and --discard hand no agent.
			if release == "" && discard == "" {
				roots, notes := layered.RootsFor(root)
				for _, n := range notes {
					fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
				}
				if stepCfg == nil {
					var lerr error
					if stepCfg, lerr = loadRunners(cmd, roots); lerr != nil {
						return loopFail(cmd.OutOrStdout(), *asJSON, prefix, lerr)
					}
				}
				if stepCfg, err = fenceBuild(cmd, stepCfg, prefix, root, func() (bool, error) {
					st, err := loop.ReadState(root, id)
					return st.PlansOnly(), err
				}); err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
				}
			}
			if askAgain != "" {
				if release != "" || discard != "" || restart != "" || preflightFailed != "" {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: string(loop.StageValidate),
						Reason: "--ask-again asks one held review again, and --release, --discard, --restart and --preflight-failed name another decision",
						Remedy: "run `abcd implement step --ask-again <lane-id>` alone; nothing was changed"})
				}
				if err := loop.CheckAskAgain(root, id, askAgain); err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
				}
			}
			// What the flags alone refuse comes before the claim, which may take
			// the run over from a driver that has gone and records that.
			switch {
			case yieldedSet && restart == "":
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: "restart",
					Reason: "--yielded names why a restarted agent stopped, so it goes with --restart", Remedy: "run `abcd implement step --restart <lane-id> --yielded '<the agent's NETWORK: line>'`"})
			case restart != "" && (release != "" || discard != ""):
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: "restart",
					Reason: "--restart, --release and --discard name one decision each; give one", Remedy: "run `abcd implement step` with one of them, one lane per invocation"})
			case yieldedSet && yielded == "":
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: "restart",
					Reason: "--yielded is blank, so it names no line the agent yielded with", Remedy: "pass the agent's own `NETWORK: <cmd>` line, or leave --yielded out for an agent that died; nothing was changed"})
			case laneSet && failedLane == "":
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: string(loop.StageLand),
					Reason: "--lane is blank, so it names no lane", Remedy: "name the lane whose landing's preflight failed, or leave --lane out; nothing was changed"})
			case laneSet && preflightFailed == "":
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: string(loop.StageLand),
					Reason: "--lane names the lane a failed preflight is noted on, so it goes with --preflight-failed", Remedy: "run `abcd implement step --preflight-failed <log> --lane <lane-id>`; nothing was changed"})
			case preflightFailed != "" && (release != "" || discard != "" || restart != ""):
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: string(loop.StageLand),
					Reason: "--preflight-failed opens a fix round on the landing, and --release, --discard and --restart name another decision", Remedy: "run `abcd implement step --preflight-failed <log>` alone; nothing was changed"})
			case release != "" && discard != "":
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, &loop.Refusal{Stage: string(loop.StageHeld),
					Reason: "--release and --discard name one decision each; give one", Remedy: "run `abcd implement step --release <lane-id>` or `--discard <lane-id>`, one lane per invocation"})
			}
			// One driver steps a run: this session records itself as the live
			// driver, and backs off at exit 3 while another's process is alive.
			if err := loop.ClaimDriver(root, id, loop.Options{}); err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			switch {
			// With --release, --discard or --restart the acceptance is written in the
			// move's own write, so a move refused writes none of it either.
			case acceptConfig && release == "" && discard == "" && restart == "" && !acceptConfigChange(cmd, root, id, &accepted, &err):
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			case restart != "":
				// A restart consults the routes in force, as a step does: a
				// role routed to a runner starts there at once.
				ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
				defer stop()
				return runRestart(ctx, cmd, *asJSON, root, id, restart, yielded, acceptConfig,
					loop.Runners{Config: stepCfg, Transcripts: &lazyHistoryStore{cmd: cmd}})
			case release != "":
				res, err = loop.Release(root, id, release, loop.Options{AcceptConfig: acceptConfig})
				accepted = acceptedBy(cmd, res, err)
			case discard != "":
				res, err = loop.Discard(root, id, discard, loop.Options{AcceptConfig: acceptConfig})
				accepted = acceptedBy(cmd, res, err)
			default:
				// The failed preflight's output is read and judged first, and
				// noted only once the step's own configuration has loaded, so a
				// step refused before it drives leaves no note behind.
				var failedLog []byte
				if preflightFailed != "" {
					var lerr error
					if failedLog, lerr = readPreflightLog(preflightFailed); lerr != nil {
						return loopFail(cmd.OutOrStdout(), *asJSON, prefix, lerr)
					}
				}
				roots, _ := layered.RootsFor(root)
				cfg := stepCfg
				review, lerr := loop.LoadReviewRoute(roots, agentPrompt)
				if lerr != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, lerr)
				}
				// The routing tables decide the tier each round asks for, one
				// step up after a round that did not pass (spc-2609251028149555).
				tiers, diags, lerr := loop.LoadTiering(roots, review)
				if lerr != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, lerr)
				}
				for _, d := range diags {
					fmt.Fprintln(cmd.ErrOrStderr(), termsafe.Sanitize(fsutil.RedactHome(d)))
				}
				// The person's connected review, where one is set and in use
				// (dcn-2612280908058985): the step then marks its place and
				// sends that review itself.
				connected, said, lerr := oracle.LoadConnected(roots)
				if lerr != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, lerr)
				}
				for _, n := range said {
					fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
				}
				if connected != nil && !connected.Admitted {
					connected = nil
				}
				if preflightFailed != "" {
					// The failure is noted just before the step, which opens the
					// fix round over it (preflightfix.go).
					rel, nerr := loop.NotePreflightFailed(root, id, failedLane, failedLog, loop.Options{})
					if nerr != nil {
						return loopFail(cmd.OutOrStdout(), *asJSON, prefix, nerr)
					}
					fmt.Fprintln(cmd.ErrOrStderr(), "abcd implement step: the failed preflight's output is kept at "+wholeField(summaryFrame(cmd.ErrOrStderr(), false), rel)+"; the landing's next step opens a fix round over it")
				}
				// An interrupt or a termination ends the context, and the runner
				// kills the process group it started through its own handle: a
				// harness never outlives the step that started it.
				ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
				defer stop()
				// An auto-plan lane's plan writes the intent and spec records
				// here, as `abcd intent plan` does, so it keeps the record
				// writers' rule: a main checkout two or more live sessions
				// started in is refused, exit 3 (iss-2610240859590333). The
				// loop calls it under the run's lock, just before the plan.
				guard := func() error { return refuseSharedMainCheckout(cmd, prefix, root) }
				res, err = loop.Drive(ctx, root, id, loop.DefaultStages(), loop.Options{Tiers: tiers, PlanGuard: guard, Connected: connected},
					loop.Runners{Config: cfg, Transcripts: &lazyHistoryStore{cmd: cmd}})
				if err == nil {
					// A review the step handed to the host goes to the reviewer
					// route instead when oracle.review selects one (itd-6).
					res, err = loop.DriveReview(ctx, root, id, res, loop.DefaultStages(), loop.Options{}, review)
				}
				// The connected review follows the step's move, and runs beside
				// a wait or a hand-back's refusal too.
				res, err = loop.ConnectedAfterStep(ctx, root, id, res, err, loop.DefaultStages(), loop.Options{Connected: connected},
					loop.ConnectedRoute{Roots: roots, AgentPrompt: agentPrompt, Runners: cfg, Again: askAgain, Codex: codexReviewer})
				if err == nil {
					// Only now is a role with the host known to stay there.
					loop.ListHostRole(ctx, root, id, res, cfg)
				}
			}
			var backOff *exitError
			if errors.As(err, &backOff) {
				return backOff
			}
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			res = redactStep(res)
			res.AcceptedConfigChange = accepted
			for _, text := range res.RouteUnused {
				fmt.Fprintf(cmd.ErrOrStderr(), "%s: warning: --route %s was not used: a landing ahead of its role moved first; the run record says so\n",
					prefix, termsafe.Sanitize(text))
			}
			return renderFinal(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) {
				if full {
					renderStepResult(w, "step", res)
					return
				}
				writeSummary(w, stepSummary(stepMode(release, discard), res, time.Now()), false)
			})
		},
	}
	cmd.Flags().StringVar(&runID, "run", "", "the run to step (run-<16 digits>); the one run in progress when omitted")
	cmd.Flags().BoolVar(&full, stepFullFlag, false, "print the whole result instead of the summary")
	cmd.Flags().StringVar(&release, "release", "", "land a held lane as it is (lane-<n>), once no lane has work left")
	cmd.Flags().StringVar(&discard, "discard", "", "discard a held lane (lane-<n>), one handed back, or one at work in a run nothing drives: save its own commits to a bundle in the run's directory, remove its worktree and branch, then close its pull request")
	cmd.Flags().StringVar(&restart, "restart", "", "restart a lane whose implementer died (lane-<n>) as a fresh agent from its last commit, its uncommitted work saved aside")
	cmd.Flags().StringVar(&yielded, "yielded", "", "with --restart: the line the agent yielded with, NETWORK: <cmd>, when a network failure stopped it rather than it dying")
	cmd.Flags().StringVar(&askAgain, "ask-again", "", "ask the connected model once more for the held review on a lane (lane-<n>), a new paid call, sent only where every rule is met")
	cmd.Flags().StringVar(&preflightFailed, "preflight-failed", "", "the file holding the output of a preflight that failed at the landing head: open a fix round on the lane before the step")
	cmd.Flags().StringVar(&failedLane, "lane", "", "with --preflight-failed: the lane whose landing's preflight failed (lane-<n>); without it, the one lane at its unpushed landing head")
	cmd.Flags().BoolVar(&acceptConfig, "accept-config-change", false, "accept, once you have looked, a change to the repository's git settings that the run tripwire stopped, then take the step")
	stepRoute = addRunnerRouteFlag(cmd, loop.RoleImplementer, loop.RoleRuthless, loop.RoleSecurity, loop.RoleAuditor)
	return cmd
}

// readPreflightLog reads, for `implement step --preflight-failed <log>`, the
// last loop.MaxPreflightLog bytes of the regular file at path, the output of a
// preflight that failed at the run's landing head. A path that is no regular
// file, or whose output is empty, is refused, and nothing is written.
func readPreflightLog(path string) ([]byte, error) {
	refused := func(why string) error {
		return &loop.Refusal{Stage: string(loop.StageLand), Reason: "--preflight-failed names " + termsafe.Sanitize(fsutil.RedactHome(path)) + ", which " + why,
			Remedy: "name the regular file the failed preflight's output was written to; nothing was changed"}
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, refused("cannot be opened: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, refused("is not a regular file")
	}
	if over := info.Size() - loop.MaxPreflightLog; over > 0 {
		if _, err := f.Seek(over, io.SeekStart); err != nil {
			return nil, refused("cannot be read: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())))
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, loop.MaxPreflightLog))
	if err != nil {
		return nil, refused("cannot be read: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, refused("is empty, so it names no failure for a fix round to diagnose")
	}
	return data, nil
}

// acceptedBy is what a --release or --discard given --accept-config-change
// accepted in its own write, named on stderr as acceptConfigChange names it;
// nothing for a move that was refused, which wrote no acceptance.
func acceptedBy(cmd *cobra.Command, res loop.StepResult, err error) []string {
	if err != nil {
		return nil
	}
	if len(res.AcceptedConfigChange) > 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), termsafe.Sanitize("accepted a change to the repository's git configuration: "+strings.Join(res.AcceptedConfigChange, ", ")))
	}
	return res.AcceptedConfigChange
}

// acceptConfigChange accepts the run's changed git configuration for
// `implement step --accept-config-change`, naming what it accepted on stderr
// and in *acceptedp, which the step's result carries. It reports false, with
// *errp set, when the accept is refused.
func acceptConfigChange(cmd *cobra.Command, root, runID string, acceptedp *[]string, errp *error) bool {
	accepted, err := loop.AcceptConfigChange(root, runID, loop.Options{})
	if err != nil {
		*errp = err
		return false
	}
	*acceptedp = accepted
	if len(accepted) > 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), termsafe.Sanitize("accepted a change to the repository's git configuration: "+strings.Join(accepted, ", ")))
	}
	return true
}

func newImplementReceiptCommand(asJSON *bool) *cobra.Command {
	var runID string
	cmd := &cobra.Command{
		Use: "receipt <path> [--run <run-id>]",
		Long: "Hand back the receipt a lane of the run named when its stage handed work to an agent.\n" +
			"The path is looked up among every outstanding await of the run, and the lane it belongs\n" +
			"to advances; a path no await names is refused, naming the awaits there are, and frees\n" +
			"nothing. A path a step already collected is answered while the file is what the step\n" +
			"took, and refused once it has changed. The stage's verifier checks it; a verified receipt frees its slot, and a\n" +
			"receipt that verifies completes the stage and the lane moves to its next stage, and one\n" +
			"that does not is refused naming what is missing, with the lane left where it was. A\n" +
			"stage whose verifier this abcd does not carry is refused naming the spec piece that\n" +
			"delivers it.\n\n" +
			"An implementer's receipt is read strictly (one JSON object, no field the brief does not\n" +
			"name, within its size cap, never through a symlink) and verifies only when every commit\n" +
			"it names is on the lane's branch past its base, the definition of done's output exists\n" +
			"in the lane's directory with a zero exit code, and the report exists there. A receipt\n" +
			"that verifies moves the lane's head to its branch's tip. Its resolves list names each\n" +
			"capture the lane fixed, with the commit that fixed it (one the receipt names), the note,\n" +
			"the impact and the grounds; the landing resolves each. On an intent run the list is\n" +
			"optional. On an issue run (`abcd build <iss-N>`, or a lane of `abcd drain`) without\n" +
			"members, the receipt is refused unless resolves names the lane's issue, or an earlier\n" +
			"verified receipt of the lane did; a run with members names each issue it still holds once,\n" +
			"in resolves or in handbacks, a sync round's receipt leaving out one an earlier receipt\n" +
			"resolved. In a run without members, a receipt carrying handback (its\n" +
			"kind, its reason and, for design-finding and second-package, its home) in place of\n" +
			"resolves ends the lane: it needs the report and no definition of done, and the lane's\n" +
			"worktree and branch are discarded; in a run with members a top-level handback is refused,\n" +
			"and the lane ends when every issue it still holds is in handbacks.\n\n" +
			"At the validate stage the receipt is the validator's return: a reviewer's is refused\n" +
			"unless it has one Verdict section stating one verdict of its role (SHIP or FIX FIRST;\n" +
			"APPROVE, BLOCK or NEEDS-INPUT) and naming the head it judges by its full object name, and\n" +
			"the intent-auditor's unless it is the fidelity verdict the request asked for, echoing its\n" +
			"receipt and both provenance hashes. Either is refused, whatever it says, when its launch\n" +
			"reports a stop for length, a provider's filter or refusal, or an error. The loop records\n" +
			"the verdict and the lane stays at validate for the next validator. A fresh implementer's\n" +
			"receipt after a round is verified as an implementer's is.\n\n" +
			"--run names the run; without it, the one run in progress in this checkout. Exit 2 on a\n" +
			"refusal, exit 3 on a locked run state.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			const prefix = "abcd implement receipt"
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			id, err := loop.Resolve(root, runID)
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			path := args[0]
			if cwd, err := os.Getwd(); err == nil && !filepath.IsAbs(path) {
				path = filepath.Join(cwd, path)
			}
			res, err := loop.Receipt(root, id, path, loop.DefaultStages(), loop.Options{})
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			res = redactStep(res)
			return renderFinal(cmd.OutOrStdout(), *asJSON, res, func(w io.Writer) { renderStepResult(w, "receipt", res) })
		},
	}
	cmd.Flags().StringVar(&runID, "run", "", "the run the receipt belongs to (run-<16 digits>); the one run in progress when omitted")
	return cmd
}

// newImplementRecordCommand builds `implement record`: the run record read back
// at the end (spc-2609202134338445 piece 10), and the run's transcripts
// captured into the history store, one capture per path.
func newImplementRecordCommand(asJSON *bool) *cobra.Command {
	var runID string
	var transcripts []string
	cmd := &cobra.Command{
		Use: "record [--run <run-id>] [--transcript <path>]...",
		Long: "Render a run's record: every lane with its spec step, branch and head, the implementers'\n" +
			"receipts the loop verified with the model each runner reported, every verdict the loop\n" +
			"recorded from a validator's return, the captures each lane fixed, its pull request and\n" +
			"what its landing did, the route that ran each receipt's or return's agent when a runner\n" +
			"ran it, every fallback from a routed runner to the host with its count per runner and\n" +
			"per role, the transcripts captured into the history store, the pick a run `abcd build\n" +
			"next` started from (its score table, and whether a lane handed back after its fix rounds\n" +
			"met its falsifier), and the record's lines. Read-only unless --transcript is given.\n\n" +
			"--transcript <path>, repeatable, captures each transcript into the history store as\n" +
			"`abcd history capture <path>` does, one capture per path, and records it in the run's\n" +
			"state; it is refused on a run that is not complete, since the record's transcripts are\n" +
			"the run's, captured at its end. A capture that fails stops the call: the transcripts\n" +
			"before it are recorded, and the refusal names the failure.\n\n" +
			"--run names the run; without it, the one run in progress, or else the most recently\n" +
			"started run. Exit 2 on a refusal, exit 3 on a locked run state.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			const prefix = "abcd implement record"
			root, err := loopRoot()
			if err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			id := runID
			if id == "" {
				if id, err = loop.LatestRun(root); err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
				}
			}
			var rec loop.RunRecord
			if len(transcripts) > 0 {
				repoRoot, rootSHA, err := historyStore(cmd)
				if err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
				}
				capture := func(path string) (loop.Transcript, error) {
					res, err := captureTranscriptSource(cmd, repoRoot, rootSHA, path, "", "", "")
					if err != nil {
						return loop.Transcript{}, errors.New(fsutil.RedactHome(err.Error()))
					}
					return loop.Transcript{Path: fsutil.RedactHome(path), Session: res.Record.SessionID, Stored: res.Record.Path, Wrote: res.Wrote,
						ScanGap: fsutil.RedactHome(res.ScanGap)}, nil
				}
				rec, err = loop.CaptureTranscripts(root, id, transcripts, capture, loop.Options{})
				if err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
				}
			} else if rec, err = loop.ReadRecord(root, id); err != nil {
				return loopFail(cmd.OutOrStdout(), *asJSON, prefix, err)
			}
			return renderFinal(cmd.OutOrStdout(), *asJSON, rec, func(w io.Writer) { renderRunRecord(w, rec) })
		},
	}
	cmd.Flags().StringVar(&runID, "run", "", "the run to render (run-<16 digits>); the one in progress, else the latest, when omitted")
	cmd.Flags().StringArrayVar(&transcripts, "transcript", nil, "a transcript to capture into the history store for a complete run (repeatable; one capture per path)")
	return cmd
}

// renderRunRecord is the text form of a run's record.
func renderRunRecord(w io.Writer, rec loop.RunRecord) {
	state := "in progress"
	if rec.Complete {
		state = "complete"
	}
	fmt.Fprintf(w, "run %s  %s (%s)  %s, driven by the %s\n", rec.RunID, termsafe.Sanitize(rec.Key), termsafe.Sanitize(rec.Spec), state, rec.Driver)
	renderPace(w, rec.Pace)
	renderReview(w, rec.Review)
	renderRecordPick(w, rec.Pick)
	for _, l := range rec.Lanes {
		fmt.Fprintf(w, "  %s:  spec step %d, %q — %s\n", l.ID, l.SpecStep, termsafe.Sanitize(l.StepTitle), l.Stage)
		if l.Branch != "" {
			fmt.Fprintf(w, "    branch %s (%s..%s)\n", termsafe.Sanitize(l.Branch), shortSHA(l.BaseSHA), shortSHA(l.HeadSHA))
		}
		for _, r := range l.Receipts {
			fmt.Fprintf(w, "    receipt %s (%s; model %s)%s\n", termsafe.Sanitize(r.Receipt), termsafe.Sanitize(r.Role), modelSaid(r.Model), routeSuffix(r.Route))
		}
		for _, v := range l.Verdicts {
			located := ""
			if v.Located != nil {
				located = fmt.Sprintf(", %d located finding(s)", *v.Located)
			}
			role := v.Role
			if p := v.ReviewerPhrase(); p != "" {
				role += " (" + p + ")"
			}
			models := ""
			if m := v.ModelsPhrase(); m != "" {
				models = "; " + termsafe.Sanitize(m)
			}
			fmt.Fprintf(w, "    round %d at %s: %s %s%s%s%s\n", v.Round, shortSHA(v.HeadSHA), termsafe.Sanitize(role), termsafe.Sanitize(v.Verdict), located, models, routeSuffix(v.Route))
			renderFindings(w, v.Findings)
		}
		renderJudges(w, l.Judges)
		if len(l.Resolves) > 0 {
			fmt.Fprintf(w, "    resolves %s\n", termsafe.Sanitize(strings.Join(l.Resolves, ", ")))
		}
		renderLanding(w, l.PR, l.Landing)
		if l.HandBack != nil {
			fmt.Fprintf(w, "    handed back as %s\n", handBackStoppedAs(l.HandBack))
		}
	}
	renderPending(w, rec.Pending)
	renderRecordOutages(w, rec.Outages)
	renderFallbacks(w, rec.FallbackCounts)
	for _, fb := range rec.Fallbacks {
		fmt.Fprintf(w, "    %s  %s asked %s: %s (%s); %s ran it\n", fb.At.Format("2006-01-02T15:04:05Z"), termsafe.Sanitize(fb.Role),
			termsafe.Sanitize(fb.Asked), fb.Reason, termsafe.Sanitize(fsutil.RedactHome(fb.Detail)), termsafe.Sanitize(fb.Ran))
	}
	fmt.Fprintf(w, "  transcripts: %d captured into the history store\n", len(rec.Transcripts))
	for _, t := range rec.Transcripts {
		how := "stored"
		if !t.Wrote {
			how = "already stored"
		}
		fmt.Fprintf(w, "    %s -> session %s (%s)\n", termsafe.Sanitize(fsutil.RedactHome(t.Path)), termsafe.Sanitize(t.Session), how)
		for _, l := range scanGapLines(t.ScanGap) {
			fmt.Fprintf(w, "      %s\n", l)
		}
	}
	fmt.Fprintf(w, "  record:  %d line(s)\n", len(rec.Record))
	for _, e := range rec.Record {
		fmt.Fprintf(w, "    %s  %-10s %s  %s\n", e.At.Format("2006-01-02T15:04:05Z"), termsafe.Sanitize(e.Stage),
			termsafe.Sanitize(e.Lane), termsafe.Sanitize(fsutil.RedactHome(e.Note)))
	}
}

// renderFindings renders a reviewer's located findings, one a line: its
// location, what the fix report said of it once one answered it, and every
// reviewer of the round citing it where more than one does.
func renderFindings(w io.Writer, fs []loop.Finding) {
	for _, f := range fs {
		line := fmt.Sprintf("      %s:%d", f.File, f.Line)
		if f.Status != "" {
			line += "  " + f.Status
		}
		if len(f.CitedBy) > 1 {
			by := make([]string, 0, len(f.CitedBy))
			for _, c := range f.CitedBy {
				by = append(by, fmt.Sprintf("%s %d", c.Role, c.Reviewer))
			}
			line += "  cited by " + strings.Join(by, ", ")
		}
		fmt.Fprintln(w, termsafe.Sanitize(line))
	}
}

// renderJudges renders each round's judge on a line of its own: its class,
// the roles it was handed and what it did, and beneath it each location it
// struck with its reason, which the judge keeps once the round's findings are
// dropped (iss-2611182238519860), quoted as the judge's words.
func renderJudges(w io.Writer, js []loop.RecordJudge) {
	for _, j := range js {
		did := "out, its return awaited"
		switch {
		case j.Unlaunched != "":
			did = "not launched: " + j.Unlaunched
		case j.Ruled && j.Struck == 0:
			did = "ruled, struck no finding"
		case j.Ruled:
			did = fmt.Sprintf("ruled, struck %d located finding(s)", j.Struck)
		}
		fmt.Fprintln(w, termsafe.Sanitize(fmt.Sprintf("    round %d judge, %s, on %s: %s", j.Round, j.ClassPhrase(), strings.Join(j.Roles, " and "), did)))
		for _, s := range j.Strikes {
			fmt.Fprintln(w, termsafe.Sanitize(fmt.Sprintf("      %s:%d  struck, in the judge's words: %q", s.File, s.Line, s.Reason)))
		}
		if j.Ruled && j.Struck > 0 && len(j.Strikes) == 0 {
			fmt.Fprintln(w, "      the locations and reasons of its strikes were not kept: an abcd before state version 29 recorded the judge, "+
				"or the state was trimmed to its bound; the run record's judge line names the locations")
		}
	}
}

// renderRecordPick renders the pick a run was started from: the chosen
// intent, whether its falsifier was met, and the score table.
func renderRecordPick(w io.Writer, p *loop.RecordPick) {
	if p == nil {
		return
	}
	met := "falsifier not met"
	if p.Falsified {
		met = "falsified: " + p.FalsifiedBy
	}
	fmt.Fprintf(w, "  pick:    %s from %d candidate(s); %s\n", termsafe.Sanitize(p.Chosen.ID), len(p.Candidates), termsafe.Sanitize(met))
	for _, c := range p.Candidates {
		s := c.Score
		line := fmt.Sprintf("    %s  %d  criteria %d, test path %d, footprint %d", c.ID, s.Total, s.Criteria.Points, s.TestPath.Points, s.Footprint.Points)
		if s.NoFootprint {
			line += "; its spec carries no footprint"
		}
		fmt.Fprintln(w, termsafe.Sanitize(line))
	}
}

// renderFallbacks renders a run's fallback counts per runner and per role
// (itd-2609201916056194 criterion 4); a run with none renders nothing.
func renderFallbacks(w io.Writer, c runner.Counts) {
	wf := summaryFrame(w, false)
	if c.Total == 0 {
		return
	}
	fmt.Fprintf(w, "  fallbacks: %d (by runner: %s; by role: %s)\n", c.Total, wholeField(wf, countList(c.ByRunner)), wholeField(wf, countList(c.ByRole)))
}

// countList renders a count map as "name n, name n", in name order.
func countList(m map[string]int) string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, n := range names {
		parts = append(parts, fmt.Sprintf("%s %d", termsafe.Sanitize(n), m[n]))
	}
	return strings.Join(parts, ", ")
}

// routeSuffix names the runner that ran a receipt's or a return's agent; the
// host's carry none.
func routeSuffix(r *runner.RouteRecord) string {
	if r == nil {
		return ""
	}
	if r.Ran == "" {
		return fmt.Sprintf(" — routed to the %s runner, and no runner's report reached the loop (%s)", termsafe.Sanitize(r.Asked), routeDetail(r))
	}
	return fmt.Sprintf(" — ran on the %s runner (%s)", termsafe.Sanitize(r.Ran), routeDetail(r))
}

// modelSaid is a model's name as a line says it: quoted, since it is any one
// line an agent or a runner reported, or that none was.
func modelSaid(model string) string {
	if model == "" {
		return modelOrNone(model)
	}
	return fmt.Sprintf("%q", termsafe.Sanitize(model))
}

// routeDetail is a runner route's parenthesis: the route asked for and the
// model that served, then the model the runner asked for and the cost when
// the record carries them (itd-166), and the --route the person's flag routed
// the role under when one did (iss-2610161801358637). The token counts and the
// fields the run could not pin stay in the record, for a reader tracing a run
// back.
func routeDetail(r *runner.RouteRecord) string {
	d := fmt.Sprintf("asked %s; model %s", termsafe.Sanitize(r.Asked), modelSaid(r.Model))
	if r.ModelAsked != "" {
		d += "; model asked " + modelSaid(r.ModelAsked)
	}
	if r.Cost != nil {
		d += "; cost " + costText(*r.Cost)
	}
	if r.Override != "" {
		d += "; under --route " + termsafe.Sanitize(r.Override)
	}
	return d
}

// costText is a recorded cost as a route line names it: the amount as
// recorded, and its unit.
func costText(c oracle.Cost) string {
	return strconv.FormatFloat(c.Amount, 'f', -1, 64) + " " + termsafe.Sanitize(c.Unit)
}

func modelOrNone(m string) string {
	if m == "" {
		return "none reported"
	}
	return m
}

// loadRunners reads the runner configuration a lane starts from and prints its
// diagnostics on stderr; a fault is the loop's refusal, before anything is
// created or launched.
func loadRunners(cmd *cobra.Command, roots layered.Roots) (*runner.Config, error) {
	cfg, err := loop.LoadRunners(roots)
	if err != nil {
		return nil, err
	}
	printRunnerDiagnostics(cmd, cfg)
	return cfg, nil
}

// printRunnerDiagnostics says the runner configuration's non-fatal reports on
// stderr, one line each.
func printRunnerDiagnostics(cmd *cobra.Command, cfg *runner.Config) {
	for _, d := range cfg.Diagnostics {
		fmt.Fprintln(cmd.ErrOrStderr(), termsafe.Sanitize(fsutil.RedactHome(d)))
	}
}

// lazyHistoryStore is the runner's transcript store: the repository's lane of
// abcd's own history store, keyed on its root commit, resolved on the first
// transcript so a step that starts no runner resolves nothing.
type lazyHistoryStore struct {
	cmd   *cobra.Command
	store runner.TranscriptStore
}

func (l *lazyHistoryStore) Store(name string, req runner.Request, ans runner.Answer, raw []byte) error {
	if l.store == nil {
		repoRoot, rootSHA, err := historyStore(l.cmd)
		if err != nil {
			return err
		}
		l.store = runner.HistoryStore{RepoRoot: repoRoot, RootSHA: rootSHA}
	}
	return l.store.Store(name, req, ans, raw)
}

// renderLanding renders what a lane's landing has done so far.
func renderLanding(w io.Writer, pr int, ld *loop.Landing) {
	wf := summaryFrame(w, false)
	if ld == nil {
		return
	}
	var parts []string
	if ld.Closes {
		parts = append(parts, "closes the spec")
	}
	if ld.Records != "" {
		parts = append(parts, "records "+shortSHA(ld.Records))
	}
	if ld.Pushed != "" {
		parts = append(parts, "pushed "+shortSHA(ld.Pushed))
	}
	if pr > 0 {
		parts = append(parts, fmt.Sprintf("pull request #%d", pr))
	}
	if ld.Merge != "" {
		parts = append(parts, ld.Merge)
	}
	if ld.Merged != "" {
		parts = append(parts, "landed at "+shortSHA(ld.Merged))
	}
	if len(parts) == 0 {
		parts = append(parts, "prepared")
	}
	fmt.Fprintf(w, "    landing: %s\n", wholeField(wf, strings.Join(parts, "; ")))
}
