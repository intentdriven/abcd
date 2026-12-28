package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// landSeams are the core's seams the surface tests replace; nil is the real
// forge client, networked git and `make preflight`.
var landSeams landing.Options

// newLandCommand builds the `land` verb — the front door onto
// internal/core/landing (iss-2610150524235929, iss-2610150524246898): one
// landing path for any branch whose work is committed. It gates the branch's
// head on a preflight receipt, pushes the branch to origin, and arms its open
// pull request's merge where the merge gate allows, each step resumable by
// running the verb again.
func newLandCommand(asJSON *bool) *cobra.Command {
	var noPush, noEnqueue, ignoreChecks, approve, state bool
	var reviews, rounds, reviewers, dispositions []string
	var restsOn, reviewBrief, cause, builder string
	var newSheet bool
	cmd := &cobra.Command{
		Use: "land [<branch>]",
		Long: "abcd land [<branch>] [--no-push] [--no-enqueue] [--ignore-checks]\n" +
			"abcd land [<branch>] --record-review <return> --record-review <return> [...] [--rests-on <base>] [<recording flags>]\n" +
			"abcd land [<branch>] --record-round <return> [--record-round <return> ...] [--rests-on <base>] [<recording flags>]\n" +
			"abcd land [<branch>] --approve\n" +
			"abcd land [<branch>] --review-brief[=<commit>] [--rests-on <base>]\n" +
			"abcd land --state [<branch>|<pr>...]\n\n" +
			"Land a branch whose work is committed: the checkout's current branch, or the one\n" +
			"named, from the worktree that has it checked out. Each step can be resumed by\n" +
			"running abcd land again.\n\n" +
			"A branch named review is the subcommand's name, so:\n" +
			"  land --state review and land --approve review reach abcd land review, not the branch;\n" +
			"  check the branch out and run land with no branch given.\n\n" +
			"land runs the branch's own `make preflight` with your environment and\n" +
			"credentials, so run it only on a branch whose content you trust.\n\n" +
			"  1. Origin: every fetch and push URL of origin must be the repository the forge\n" +
			"     client resolves, and the forge's default branch must be the one origin\n" +
			"     itself names (git ls-remote --symref origin HEAD) and not the branch;\n" +
			"     checked before anything runs. A stale or missing local origin/HEAD is\n" +
			"     reported and passed over, never written.\n" +
			"  2. Landed: origin's default branch is fetched; a head already on it has landed,\n" +
			"     and so has one the forge lists a merged pull request of this repository's\n" +
			"     branch at (a squash or rebase merge): land says so and stops, pushing,\n" +
			"     gating and queueing nothing. A forge that cannot be asked gets no push.\n" +
			"  3. Gate: when a preflight receipt already names the branch's head (in any\n" +
			"     worktree, as the pre-push hook looks), the gate is skipped; otherwise\n" +
			"     `make preflight` runs in the branch's checkout, its output on stderr, and the\n" +
			"     head must be unchanged, a receipt present and origin's URLs as checked after\n" +
			"     it. A repository whose make file declares no preflight target gets no push.\n" +
			"  4. Announce (with land.push on): before the push, \"merging <item>\" is posted on\n" +
			"     your status branch, as abcd announce posts it, for each issue, intent or pull\n" +
			"     request the branch's own commits name in a Refs:, Resolves: or Delivers:\n" +
			"     trailer, and the push waits until each is on origin. One you already\n" +
			"     announced, standing a minute more, is not sent again; a record not yet on\n" +
			"     the default branch is not announced, and the step says so. One that cannot\n" +
			"     be published refuses the landing, nothing pushed. A push typed by hand with\n" +
			"     git push posts no announcement.\n" +
			"  5. Push (land.push): a plain push of the gated commit to the branch's name on\n" +
			"     origin, with the repository's hooks running, never forced, never the default\n" +
			"     branch.\n" +
			"  6. Enqueue (land.enqueue): the branch's open pull request, armed where the merge\n" +
			"     gate allows it, pinned to the head: into the merge queue by its method where\n" +
			"     one gates the default branch (then confirmed in the queue), otherwise as the\n" +
			"     forge's auto-merge (a merge commit; a forge that refuses it is said). A pull\n" +
			"     request that is ready to merge is merged by the forge client on the spot, so\n" +
			"     the step reports merged, armed or neither from a read made afterwards. Arming\n" +
			"     waits on the checks, except where a required check already keeps the pull\n" +
			"     request back on the forge. The step is stopped, names what it found and arms\n" +
			"     nothing if a check is running, not started or failed, if the push or the pull\n" +
			"     request's last change is under 3 minutes old (forge times against this\n" +
			"     computer's clock), or if the checks are unreadable. A failed or cancelled run\n" +
			"     is ignored once the latest run of that check, under an unchanged workflow\n" +
			"     and event, has succeeded in a newer check suite. With --ignore-checks the\n" +
			"     person, and nobody else, arms regardless for one run: each check passed over\n" +
			"     is named, and the shell guard keeps agents from the flag. An\n" +
			"     arming someone else made at a head the gate arms is left as it is. Before it\n" +
			"     arms, a pull request whose body has a line Depends-On: #N (or #N, #N) is read\n" +
			"     with the pull requests it names, and theirs while open, at most 25 in all: one\n" +
			"     not yet merged stops the step, no new arming made, naming it and when the\n" +
			"     wait is refused (24 hours after the pull request was opened); one closed\n" +
			"     unmerged, one that is no pull request or merges into another branch, a\n" +
			"     cycle, a wait at or past its 24 hours, a line that looks like one in another\n" +
			"     shape, and a forge answer land cannot read whole refuse, exit 2, no new\n" +
			"     arming made, saying what to reword or settle; a line in other wording\n" +
			"     declares no dependency. This account's arming already in place is\n" +
			"     withdrawn on such a stop or refusal. Rebuilding it on the default branch\n" +
			"     once they merge is not done yet: run abcd land again.\n" +
			"     Where a merge queue gates the\n" +
			"     default branch, a branch that shares a commit not on it with another pull\n" +
			"     request queued or armed into it (a branch cut from that one's) is not armed:\n" +
			"     the step stops naming it, since the queue would remove this one; run abcd land\n" +
			"     again after that one merges, or rebase onto the default branch without its\n" +
			"     commits. One whose head is not in the checkout is fetched from origin by\n" +
			"     refs/pull/<n>/head to compare, and a listing or head land cannot read arms\n" +
			"     nothing. With no pull request it composes\n" +
			"     the body from the branch's commits (each subject, their Refs:, Resolves: and\n" +
			"     Delivers: lines, abcd's own Assisted-by label and the models their\n" +
			"     Assisted-by: lines name) into the checkout's .abcd/.work.local/ where it has\n" +
			"     one, judges it as the shell guard judges a posted body, prints the `gh pr\n" +
			"     create` command naming it with --body-file, and stops; it never opens one.\n\n" +
			"The merge gate reads facilitator.mode from the default branch's committed\n" +
			".abcd/config.json, which decides, and only where it commits none from\n" +
			abcdhome.Display("config.json") + " (human with neither), never from the branch\n" +
			"being landed. A pull request that changes the committed line is armed in no\n" +
			"mode; you merge it on the forge's page. Under your own auto (none committed),\n" +
			"only a pull request your forge account opened is armed without an approval.\n" +
			"A pull request whose\n" +
			"author has Read or Triage permission, or none, is armed only once an approval of\n" +
			"its head counts, in either mode. An approval counts when it is the latest review\n" +
			"by someone with Write, Maintain or Admin permission, approves the head commit\n" +
			"and is not the author's, or when the technical facilitator recorded it with\n" +
			"--approve. Then, and for an author with one of those: human arms only once an\n" +
			"approval of the head counts, and otherwise says it waits for the technical\n" +
			"facilitator's; auto arms only a head a review receipt names (--record-review),\n" +
			"and otherwise names the commit. An author whose permission cannot be read is\n" +
			"unverified, and nothing is armed. human stops an agent merging by mistake, not\n" +
			"one set on getting round it: the recorded approval is a file anything running\n" +
			"under your account can write, so it is a rule your agents keep, not a proof\n" +
			"that you approved.\n\n" +
			"land.push and land.enqueue are read from .abcd/config.json (in the working\n" +
			"directory's checkout and the branch's own) and " + abcdhome.Display("config.json") + ",\n" +
			"default true, and off wins from any layer: any file can turn an act off and none\n" +
			"can turn it back on. --no-push and --no-enqueue turn one off for this run. An act\n" +
			"that is off says which layer turned it off; with both off nothing runs. With\n" +
			"land.push off and land.enqueue on the gate still runs: arming says the head is\n" +
			"ready, and readiness is the gate.\n\n" +
			"Refused on the default branch, a detached HEAD, a tree with uncommitted changes, an\n" +
			"origin that is not the repository the forge client resolves (an SSH host alias\n" +
			"included), and a pull request only another repository opened.\n\n" +
			"Before the push, the reservations and origin's release tags are fetched, and the\n" +
			"release hold is judged for the checkout land runs in: while another session cuts\n" +
			"a release (a live rel-vX.Y.Z reservation, or an unreadable one within its hold),\n" +
			"nothing is pushed, armed or queued. The copy cutting the release lands through\n" +
			"its own hold. A release reserved with a date more than five minutes ahead of\n" +
			"this clock holds from when this checkout first saw it; one this checkout cannot\n" +
			"keep that sighting for (no .abcd/.work.local/) is not counted, and a notice\n" +
			"line on stderr names it.\n\n" +
			"A person's stop (abcd implement stop) holds a landing: it is read before anything\n" +
			"runs, again after the gate and again at the arming, and while one holds, or a read\n" +
			"cannot tell whether one does, nothing more is pushed, armed or queued. --approve and\n" +
			"--record-review land nothing and are not held, and a landing with both acts off does\n" +
			"nothing for a stop to hold.\n\n" +
			"Before a push that will move the head of the branch's armed or queued pull request,\n" +
			"land withdraws the arming, reads it back and says so. Where the merge gate refuses\n" +
			"the local head, land withdraws this account's arming at it and refuses over another\n" +
			"account's. Where it cannot make a withdrawal, it refuses, nothing pushed.\n\n" +
			"Exit 0 when every step did its act or said why it stopped. Exit 2 on a refusal,\n" +
			"which names what was done before it; reservations that cannot be fetched are\n" +
			"one, and so is an announcement that cannot be published, each made before\n" +
			"anything is pushed. Exit 3 when a release being cut holds the\n" +
			"landing: it names the release, its holder and until when; and when a stop holds it,\n" +
			"naming who set it and when, or a read cannot tell whether one does, saying why.\n\n" +
			"--record-review records the review pair's verdicts for the branch's head and\n" +
			"lands nothing: given once per reviewer's return (at least two, no two the\n" +
			"same, and none a kept unusable answer, a .unusable.md file or one whose first\n" +
			"lines open with Unusable answer:), each with a first line reading Reviewed head: <name>, naming the head by at\n" +
			"least its first nine characters, and one ### Verdict heading and no other line opening a verdict, qualified or not, fenced or not,\n" +
			"where the first line under the heading opens with the verdict (SHIP, APPROVE, FIX\n" +
			"FIRST, BLOCK or NEEDS-INPUT) and names the head by\n" +
			"its full object name (**SHIP** <full name>, or a Head: <full name> line directly\n" +
			"under the heading), it writes the head's review receipt in\n" +
			".abcd/.work.local/review-receipts/ when every verdict passes the stop rule\n" +
			"(SHIP or APPROVE: no critical or major finding). A return that does not pass is\n" +
			"refused naming it, exit 2, and nothing is written. It takes no --no-push,\n" +
			"--no-enqueue or --ignore-checks. A receipt recorded before a verdict named its\n" +
			"head does not count at the merge gate or as a delta's base: its returns are not\n" +
			"kept, so it cannot be read again, and the head records its pair again.\n\n" +
			"--record-review also writes the round to the review fact sheet, kept under your\n" +
			"abcd home and never committed; a sheet that cannot be written does not stop the\n" +
			"receipt. --record-round writes a round of any verdict to that sheet alone: no\n" +
			"receipt is written and the merge gate reads none of it. It exits 0 on a write, 1\n" +
			"when the sheet cannot be written, and 2 for a return that names no head the\n" +
			"branch holds or states no verdict it can read.\n\n" +
			"--rests-on <base> makes that a delta review, of a wording fix after a full pair: the\n" +
			"head's receipt rests on the full pair recorded for <base>, a\n" +
			"full object name, and each return's first line reads exactly Reviewed delta:\n" +
			"<base>..<head> in place of the head's, with no Reviewed head: line, its verdict still\n" +
			"naming the head in full. It is refused, and the head needs a full pair, unless the base\n" +
			"has a full pair (a delta's receipt is not one), the head descends from it, and the\n" +
			"branch's own commits since it change only plain text markdown files of mode 100644\n" +
			"under docs/explanation/, docs/how-to/, docs/tutorials/, .abcd/development/plans/,\n" +
			".abcd/development/roadmap/, .abcd/work/issues/resolved/ or .abcd/work/issues/wontfix/,\n" +
			"at most " + strconv.Itoa(landing.MaxDeltaLines) + "\n" +
			"lines, " + strconv.Itoa(landing.MaxDeltaFiles) + " files and 64 KiB of patch. Every changed line is wording alone: letters,\n" +
			"digits and a sentence's punctuation, naming no record and no file, holding no code\n" +
			"or tool's marker and no invisible character, outside any code fence and any ledger\n" +
			"record's grounds. No part of such a path may start with a dot or begin as an instruction file's\n" +
			"name does, every file keeps its frontmatter byte for byte, and no file is added,\n" +
			"removed or moved. Any other path needs a full pair, as code, open issues, decisions,\n" +
			"intents, specs, the brief and the ADRs always do, and so does a corrected id. A merge\n" +
			"of a commit on origin's default branch, as last fetched, counts for nothing when it\n" +
			"is exactly the merge git makes of its parents with no conflict (an empty\n" +
			"remerge-diff), its parents have one merge base, and what its second parent changes\n" +
			"since that base touches no file the branch's own commits change since the base;\n" +
			"any other merge is refused, an octopus or one from a local default branch\n" +
			"included. The merge gate asks all of this again at landing. Without --rests-on, a\n" +
			"return carrying a Reviewed delta line is refused.\n\n" +
			"--review-brief prints the return a reviewer writes for the branch's head, or for\n" +
			"the commit given as --review-brief=<commit>, ready to paste into the reviewer's\n" +
			"brief: the Reviewed head line naming it in full, a place for the findings, the\n" +
			"### Verdict heading and the verdict line naming it in full, its word left to the\n" +
			"reviewer. With --rests-on <base> the first line is the delta's, Reviewed delta:\n" +
			"<base>..<head>. It is built from the rule --record-review reads a return by, so a\n" +
			"brief filled in with a passing verdict reads as passing. Recording can still\n" +
			"refuse for another reason, as it turns down a delta where a full pair is already\n" +
			"on record for the head. A delta's brief is refused, in the recording's words,\n" +
			"where the delta does not stand as recording it would judge\n" +
			"it: the base's full pair, the paths and what the change does to each file. It\n" +
			"writes and lands nothing, and takes no --no-push, --no-enqueue,\n" +
			"--ignore-checks, --approve, --record-review, --record-round or recording flag;\n" +
			"--json carries the commit, rests_on and the brief.\n\n" +
			"--approve records the technical facilitator's approval of the branch's head and\n" +
			"lands nothing: it writes .abcd/.work.local/approvals/<head>, which the merge\n" +
			"gate counts as an approval of that commit, and of no other. It is the\n" +
			"facilitator's own act, for a pull request they authored (the forge refuses an\n" +
			"author's approval of their own): the shell guard refuses it to an agent.\n\n" +
			"--state reports each pull request's state and lands nothing: the checkout's\n" +
			"current branch's newest pull request from this repository, or each branch or\n" +
			"pull request number (N or #N) named. One line each says it is merged (and\n" +
			"when), queued in the merge queue (with the entry's state and position), armed\n" +
			"for auto-merge but not yet queued, open and not armed, removed from the merge\n" +
			"queue (with the removal's time and the forge's reason, read from its timeline),\n" +
			"closed, or that the branch has none. The forge clears a pull request's arming\n" +
			"as the queue takes it, so this reads the queue entry itself, not the arming.\n" +
			"It reads the forge and writes nothing; it takes no other flag. Exit 1 when a\n" +
			"pull request could not be read, which its line names; exit 2 on an operand that\n" +
			"is neither a branch name nor a number, or a detached HEAD with none named.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 1 && !state {
				return &exitError{Code: 2, Msg: "abcd land: takes at most one branch, not " + fmt.Sprint(len(args)) + "; nothing was pushed"}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			if state {
				var with []string
				for _, f := range append([]string{"no-push", "no-enqueue", "ignore-checks", "approve", "record-review", "record-round", "rests-on", "review-brief"}, recordingFlags...) {
					if cmd.Flags().Changed(f) {
						with = append(with, "--"+f)
					}
				}
				if len(with) > 0 {
					return &exitError{Code: 2, Msg: "abcd land: --state lands nothing, so it takes no " + strings.Join(with, ", ") + "; nothing was done"}
				}
				return landState(cmd, *asJSON, cwd, args)
			}
			if cmd.Flags().Changed("review-brief") {
				if noPush || noEnqueue || ignoreChecks || approve || len(reviews) > 0 || len(rounds) > 0 || changedAny(cmd, recordingFlags) {
					return &exitError{Code: 2, Msg: "abcd land: --review-brief writes and lands nothing, so it takes no --no-push, --no-enqueue, --ignore-checks, --approve, --record-review, --record-round or recording flag; nothing was written"}
				}
				return printReviewBrief(cmd, *asJSON, cwd, args, reviewBrief, restsOn)
			}
			if cmd.Flags().Changed("rests-on") && len(reviews) == 0 && len(rounds) == 0 {
				return &exitError{Code: 2, Msg: "abcd land: --rests-on names the full pair a delta review rests on, so it takes --record-review, --record-round or --review-brief; nothing was written"}
			}
			if approve {
				if noPush || noEnqueue || ignoreChecks || len(reviews) > 0 || len(rounds) > 0 || changedAny(cmd, recordingFlags) {
					return &exitError{Code: 2, Msg: "abcd land: --approve lands nothing, so it takes no --no-push, --no-enqueue, --ignore-checks, --record-review, --record-round or recording flag; nothing was written"}
				}
				return approveHead(cmd, *asJSON, cwd, args)
			}
			if len(reviews) == 0 && len(rounds) == 0 && changedAny(cmd, recordingFlags) {
				return &exitError{Code: 2, Msg: "abcd land: --reviewer, --cause, --builder, --disposition and --new-sheet declare what a recording holds, so they take --record-review or --record-round; nothing was written"}
			}
			if len(reviews) > 0 && len(rounds) > 0 {
				return &exitError{Code: 2, Msg: "abcd land: --record-round writes the sheet alone and --record-review writes the merge gate's receipt, so a call takes one of them; nothing was written"}
			}
			if len(rounds) > 0 {
				if noPush || noEnqueue || ignoreChecks {
					return &exitError{Code: 2, Msg: "abcd land: --record-round lands nothing, so it takes no --no-push, --no-enqueue or --ignore-checks; nothing was written"}
				}
			}
			if len(reviews) > 0 || len(rounds) > 0 {
				if cmd.Flags().Changed("rests-on") && cmd.Flags().Changed("cause") {
					return &exitError{Code: 2, Msg: "abcd land: --rests-on declares a delta review, so it takes no --cause; nothing was written"}
				}
				decl, err := sheetDecl(reviewers, cause, builder, dispositions, newSheet, cmd.Flags().Changed("cause"), cmd.Flags().Changed("builder"))
				if err != nil {
					return err
				}
				if len(rounds) > 0 {
					return recordRound(cmd, *asJSON, cwd, args, rounds, restsOn, decl)
				}
				if noPush || noEnqueue || ignoreChecks {
					return &exitError{Code: 2, Msg: "abcd land: --record-review lands nothing, so it takes no --no-push, --no-enqueue or --ignore-checks; nothing was written"}
				}
				return recordReview(cmd, *asJSON, cwd, args, reviews, restsOn, decl)
			}
			roots, notes := layered.RootsFor(cwd)
			for _, n := range notes {
				fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
			}
			o := landSeams
			o.Roots, o.NoPush, o.NoEnqueue, o.IgnoreChecks = roots, noPush, noEnqueue, ignoreChecks
			o.GateOutput = cmd.ErrOrStderr()
			if len(args) == 1 {
				o.Branch = args[0]
			}
			res, err := landing.Land(cwd, o)
			for _, n := range res.Notices {
				fmt.Fprintf(cmd.ErrOrStderr(), "abcd land: %s\n", termsafe.Sanitize(fsutil.RedactHome(n)))
			}
			if err != nil {
				return landRefusal(res, err)
			}
			return render(cmd.OutOrStdout(), *asJSON, landView(res), func(w io.Writer) { renderLand(w, landView(res)) })
		},
	}
	cmd.Flags().BoolVar(&noPush, "no-push", false, "do not push the branch this run; print the push command instead")
	cmd.Flags().BoolVar(&noEnqueue, "no-enqueue", false, "do not arm or queue the pull request this run")
	cmd.Flags().BoolVar(&ignoreChecks, "ignore-checks", false, "arm the pull request though a check runs, has not begun, failed or cannot be read, naming each, for this run; a person's act the shell guard refuses to an agent")
	cmd.Flags().BoolVar(&approve, "approve", false, "record the technical facilitator's approval of the branch's head, a person's act the shell guard refuses to an agent; lands nothing")
	cmd.Flags().StringArrayVar(&reviews, "record-review", nil, "record the review pair's verdicts for the branch's head from this reviewer's return (give it once per return, at least two); lands nothing")
	cmd.Flags().StringArrayVar(&rounds, "record-round", nil, "write the round this reviewer's return judges (give it once per return) to the review fact sheet alone, whatever its verdict: no receipt is written and the merge gate reads none of it; lands nothing")
	cmd.Flags().StringArrayVar(&reviewers, "reviewer", nil, "declare a recorded return's reviewer as <role>:<model>, role being ruthless, security, auditor or other (give it once per return, paired with the returns by position); takes --record-review or --record-round")
	cmd.Flags().StringVar(&cause, "cause", "", "declare why the round was run: first, fix, sync, full-check-fix, ci-fix or records; takes --record-review or --record-round, and not --rests-on")
	cmd.Flags().StringVar(&builder, "builder", "", "declare the lane's builder model, read only where no commit of the lane carries an Assisted-by trailer naming one; takes --record-review or --record-round")
	cmd.Flags().StringArrayVar(&dispositions, "disposition", nil, "declare what became of the finding at <file:line> as <location>=fixed|left|filed (give it once per finding); takes --record-review or --record-round")
	cmd.Flags().BoolVar(&newSheet, "new-sheet", false, "open a new review sheet before the round is written, for a change begun again under the branch's name; takes --record-review or --record-round")
	cmd.Flags().StringVar(&reviewBrief, "review-brief", "", "print the return a reviewer writes for the branch's head, or for the commit given as --review-brief=<commit>, a delta's with --rests-on; writes nothing")
	cmd.Flags().Lookup("review-brief").NoOptDefVal = reviewBriefOfBranch
	cmd.Flags().BoolVar(&state, "state", false, "report each pull request's state (merged, queued with its position, armed, open, or removed from the queue with the reason); lands nothing")
	cmd.AddCommand(newLandReviewCommand(asJSON))
	cmd.Flags().StringVar(&restsOn, "rests-on", "", "make --record-review or --record-round a delta review resting on the full pair recorded for this commit, given by its full object name; each return also states Reviewed delta: <base>..<head>")
	return cmd
}

// landState is `abcd land --state` (iss-2611220942419392): each pull
// request's state, read from the forge, for the current branch or each branch
// or number named. It writes nothing; exit 1 when a pull request could not be
// read.
func landState(cmd *cobra.Command, asJSON bool, cwd string, args []string) error {
	root, err := gitutil.CheckoutRoot(cwd, "the pull requests")
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(err.Error()) + "; nothing was read"}
	}
	var asks []landing.PRAsk
	for _, a := range args {
		ask, err := landing.ParsePRAsk(a)
		if err != nil {
			return &exitError{Code: 2, Msg: "abcd land: " + err.Error() + "; nothing was read"}
		}
		asks = append(asks, ask)
	}
	if len(asks) == 0 {
		branch, err := gitutil.Run(root, "symbolic-ref", "--quiet", "--short", "HEAD")
		if err != nil || branch == "" {
			return &exitError{Code: 2, Msg: "abcd land: --state with no operand reports the current branch's pull request, and HEAD is detached; name a branch or a pull request; nothing was read"}
		}
		asks = append(asks, landing.PRAsk{Branch: branch})
	}
	states := landing.PRStates(root, landSeams.Forge, asks)
	view := struct {
		PullRequests []landing.PRState `json:"pull_requests"`
	}{states}
	if err := render(cmd.OutOrStdout(), asJSON, view, func(w io.Writer) {
		for _, s := range states {
			fmt.Fprintf(w, "abcd land: %s\n", s.Line())
		}
	}); err != nil {
		return err
	}
	for _, s := range states {
		if s.State == landing.PRUnread {
			return &exitError{Code: 1, Msg: "abcd land: a pull request could not be read; its line says why"}
		}
	}
	return nil
}

// recordingFlags are the flags that declare what a recorded round holds; they
// take --record-review or --record-round and nothing else.
var recordingFlags = []string{"reviewer", "cause", "builder", "disposition", "new-sheet"}

// changedAny reports whether any of the flags was given.
func changedAny(cmd *cobra.Command, names []string) bool {
	for _, f := range names {
		if cmd.Flags().Changed(f) {
			return true
		}
	}
	return false
}

// sheetDecl reads the recording flags into the declaration a round is
// recorded with, refusing (exit 2, nothing written) a value outside its set.
func sheetDecl(reviewers []string, cause, builder string, dispositions []string, newSheet, causeGiven, builderGiven bool) (landing.SheetDecl, error) {
	d := landing.SheetDecl{Cause: cause, Builder: builder, NewSheet: newSheet}
	refuse := func(format string, a ...any) error {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(fmt.Sprintf(format, a...)) + "; nothing was written"}
	}
	if causeGiven && cause == "" {
		return d, refuse("--cause is none of %s", strings.Join(landing.SheetCauses, ", "))
	}
	if builderGiven && builder == "" {
		return d, refuse("--builder names no model")
	}
	for _, r := range reviewers {
		role, model, ok := strings.Cut(r, ":")
		if !ok {
			return d, refuse("--reviewer %q is not <role>:<model>", r)
		}
		d.Reviewers = append(d.Reviewers, landing.SheetReviewer{Role: role, Model: model})
	}
	for _, x := range dispositions {
		i := strings.LastIndex(x, "=")
		if i < 0 {
			return d, refuse("--disposition %q is not <location>=fixed|left|filed", x)
		}
		d.Dispositions = append(d.Dispositions, landing.SheetDisposition{Location: x[:i], Value: x[i+1:]})
	}
	return d, nil
}

// sheetRefusal turns what the sheet refused into the verb's exit: a call it
// cannot take is exit 2, and a store that cannot be written exit 1, both with
// nothing written.
func sheetRefusal(err error) error {
	var use *landing.SheetUsageError
	if errors.As(err, &use) {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; nothing was written"}
	}
	var store *landing.SheetStoreError
	if errors.As(err, &store) {
		return &exitError{Code: 1, Msg: "abcd land: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; nothing was written"}
	}
	return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; nothing was written"}
}

// recordedBranch is the branch a recording is for: the one named, else the
// checkout's current branch, "" for a detached head.
func recordedBranch(root string, args []string) string {
	if len(args) == 1 {
		return args[0]
	}
	b, err := gitutil.Run(root, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return b
}

// readReturns reads each return file, bounded, as a recording's returns.
func readReturns(paths []string) ([]landing.ReviewReturn, error) {
	var returns []landing.ReviewReturn
	for _, p := range paths {
		data, err := fsutil.ReadGuarded(p, landing.MaxReviewReturnBytes)
		if err != nil {
			return nil, &exitError{Code: 2, Msg: "abcd land: the return " + termsafe.Sanitize(fsutil.RedactHome(p)) + " cannot be read: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; nothing was written"}
		}
		returns = append(returns, landing.ReviewReturn{Name: filepath.Base(p), Text: string(data)})
	}
	return returns, nil
}

// sheetView is what one call wrote to the sheet, and nothing the store held
// before: the sheet, the round's label, head and cause, and the returns this
// call recorded with their verdicts.
type sheetView struct {
	Sheet   string            `json:"sheet"`
	Opened  bool              `json:"opened,omitempty"`
	Round   string            `json:"round"`
	Head    string            `json:"head"`
	Cause   string            `json:"cause"`
	Returns []sheetReturnView `json:"returns"`
}

type sheetReturnView struct {
	Reviewer string `json:"reviewer"`
	Role     string `json:"role"`
	Verdict  string `json:"verdict"`
	Digest   string `json:"digest,omitempty"`
}

func viewOfSheet(o landing.SheetOutcome) *sheetView {
	w := o.Written
	if w == nil {
		return nil
	}
	v := &sheetView{Sheet: w.Sheet, Opened: w.Opened, Round: w.Round, Head: w.Head, Cause: string(w.Cause), Returns: []sheetReturnView{}}
	for _, r := range w.Returns {
		v.Returns = append(v.Returns, sheetReturnView{Reviewer: r.Reviewer, Role: string(r.Role), Verdict: string(r.Verdict), Digest: r.Digest})
	}
	return v
}

// sayNotes says what the sheet noted, one line each, on stderr.
func sayNotes(cmd *cobra.Command, o landing.SheetOutcome) {
	f := summaryFrame(cmd.ErrOrStderr(), false)
	for _, n := range o.Notes {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd land: %s\n", wholeField(f, fsutil.RedactHome(n)))
	}
}

// recordReview is `abcd land --record-review`: it reads each return, bounded,
// and records the review receipt for the head of the branch named (or the
// checkout's current branch), refusing with exit 2 when the pair does not pass.
// With restsOn, a base head, the receipt is a delta's. The same act writes the
// round to the review fact sheet; a sheet that cannot be written is said in one
// line and the receipt stands.
func recordReview(cmd *cobra.Command, asJSON bool, cwd string, args, paths []string, restsOn string, decl landing.SheetDecl) error {
	rev := "HEAD"
	if len(args) == 1 {
		rev = "refs/heads/" + args[0]
	}
	root, err := gitutil.CheckoutRoot(cwd, "the review receipts")
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(err.Error()) + "; nothing was written"}
	}
	sha, err := gitutil.Run(root, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil || sha == "" {
		return &exitError{Code: 2, Msg: "abcd land: the branch's head cannot be resolved; nothing was written"}
	}
	returns, err := readReturns(paths)
	if err != nil {
		return err
	}
	var receipt string
	var sheet landing.SheetOutcome
	branch := recordedBranch(root, args)
	if cmd.Flags().Changed("rests-on") {
		receipt, sheet, err = landing.RecordDeltaReviewDeclared(root, sha, restsOn, branch, returns, decl)
	} else {
		receipt, sheet, err = landing.RecordReviewDeclared(root, sha, branch, returns, decl)
	}
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; nothing was written"}
	}
	sayNotes(cmd, sheet)
	view := struct {
		Commit  string     `json:"commit"`
		Receipt string     `json:"receipt"`
		RestsOn string     `json:"rests_on,omitempty"`
		Sheet   *sheetView `json:"sheet,omitempty"`
	}{sha, receipt, restsOn, viewOfSheet(sheet)}
	return render(cmd.OutOrStdout(), asJSON, view, func(w io.Writer) {
		if restsOn != "" {
			fmt.Fprintf(w, "abcd land: recorded the delta review receipt for %s, resting on the full pair at %s (%s)\n", sha, restsOn, termsafe.Sanitize(fsutil.RedactHome(receipt)))
			return
		}
		fmt.Fprintf(w, "abcd land: recorded the review receipt for %s (%s)\n", sha, termsafe.Sanitize(fsutil.RedactHome(receipt)))
	})
}

// recordRound is `abcd land --record-round`: it writes the round the returns
// make to the review fact sheet alone, whatever their verdicts, at the head
// they name in full, which the branch must hold. It writes no receipt, so the
// merge gate reads none of it, and exits 0 on a write; exit 1 writing nothing
// when the store cannot be written; exit 2 writing nothing for a return that
// names no head the branch holds or has no verdict it can read.
func recordRound(cmd *cobra.Command, asJSON bool, cwd string, args, paths []string, restsOn string, decl landing.SheetDecl) error {
	rev := "HEAD"
	if len(args) == 1 {
		rev = "refs/heads/" + args[0]
	}
	root, err := gitutil.CheckoutRoot(cwd, "the review sheets")
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(err.Error()) + "; nothing was written"}
	}
	tip, err := gitutil.Run(root, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil || tip == "" {
		return &exitError{Code: 2, Msg: "abcd land: the branch's head cannot be resolved; nothing was written"}
	}
	returns, err := readReturns(paths)
	if err != nil {
		return err
	}
	sheet, err := landing.RecordRound(root, recordedBranch(root, args), tip, returns, restsOn, decl)
	if err != nil {
		return sheetRefusal(err)
	}
	sayNotes(cmd, sheet)
	view := viewOfSheet(sheet)
	return render(cmd.OutOrStdout(), asJSON, view, func(w io.Writer) {
		fmt.Fprintf(w, "abcd land: recorded round %s of sheet %s at %s, cause %s, %d return(s); no receipt is written, and the merge gate reads none of it\n",
			view.Round, view.Sheet, view.Head, view.Cause, len(view.Returns))
	})
}

// reviewBriefOfBranch is --review-brief given bare: the brief is for the head of
// the branch named, or the checkout's current branch.
const reviewBriefOfBranch = "HEAD"

// printReviewBrief is `abcd land --review-brief`: it prints the return a
// reviewer writes for the head of the branch named (or the checkout's current
// branch), or for the commit given, a delta's resting on restsOn when given
// (landing.ReviewBrief), and writes nothing.
func printReviewBrief(cmd *cobra.Command, asJSON bool, cwd string, args []string, commit, restsOn string) error {
	const none = "; no brief was printed"
	rev := "HEAD"
	if len(args) == 1 {
		rev = "refs/heads/" + args[0]
	}
	if commit != reviewBriefOfBranch {
		if len(args) == 1 {
			return &exitError{Code: 2, Msg: "abcd land: --review-brief=<commit> names the commit, so it takes no branch" + none}
		}
		if commit == "" || strings.HasPrefix(commit, "-") {
			return &exitError{Code: 2, Msg: "abcd land: --review-brief=<commit> names no commit" + none}
		}
		rev = commit
	}
	root, err := gitutil.CheckoutRoot(cwd, "the review brief")
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(err.Error()) + none}
	}
	sha, err := gitutil.Run(root, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil || sha == "" {
		return &exitError{Code: 2, Msg: "abcd land: the commit to review cannot be resolved" + none}
	}
	brief, err := landing.ReviewBrief(root, sha, restsOn)
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + none}
	}
	view := struct {
		Commit  string `json:"commit"`
		RestsOn string `json:"rests_on,omitempty"`
		Brief   string `json:"brief"`
	}{sha, restsOn, brief}
	return render(cmd.OutOrStdout(), asJSON, view, func(w io.Writer) { fmt.Fprint(w, brief) })
}

// approveHead is `abcd land --approve`: it records the technical
// facilitator's approval of the head of the branch named (or the checkout's
// current branch), which the merge gate counts as an approval of that commit
// (spc-2610161609350616 step 4).
func approveHead(cmd *cobra.Command, asJSON bool, cwd string, args []string) error {
	rev := "HEAD"
	if len(args) == 1 {
		rev = "refs/heads/" + args[0]
	}
	root, err := gitutil.CheckoutRoot(cwd, "the approvals")
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(err.Error()) + "; nothing was written"}
	}
	sha, err := gitutil.Run(root, "rev-parse", "--verify", "--quiet", rev+"^{commit}")
	if err != nil || sha == "" {
		return &exitError{Code: 2, Msg: "abcd land: the branch's head cannot be resolved; nothing was written"}
	}
	rec, err := landing.RecordApproval(root, sha)
	if err != nil {
		return &exitError{Code: 2, Msg: "abcd land: " + termsafe.Sanitize(fsutil.RedactHome(err.Error())) + "; nothing was written"}
	}
	view := struct {
		Commit   string `json:"commit"`
		Approval string `json:"approval"`
	}{sha, rec}
	return render(cmd.OutOrStdout(), asJSON, view, func(w io.Writer) {
		fmt.Fprintf(w, "abcd land: recorded the technical facilitator's approval of %s (%s)\n", sha, termsafe.Sanitize(fsutil.RedactHome(rec)))
	})
}

// landRefusal is a refused landing as exit 2, naming the steps done before it;
// one a release being cut holds is contention, exit 3. Reservations that
// cannot be fetched are a refusal, exit 2: nobody is known to hold anything.
func landRefusal(res landing.Result, err error) error {
	msg := "abcd land: " + termsafe.Sanitize(gitutil.ScrubURLCredentials(fsutil.RedactHome(err.Error())))
	code := 2
	var r *landing.Refusal
	if !errors.As(err, &r) {
		msg += "; nothing more was done"
	} else if r.Held {
		code = 3
	}
	var done []string
	for _, s := range res.Steps {
		done = append(done, s.Name+": "+termsafe.Sanitize(s.Note))
	}
	if len(done) > 0 {
		msg += " (before it, " + strings.Join(done, "; ") + ")"
	}
	return &exitError{Code: code, Msg: msg}
}

// landView is a result as a surface shows it, every value a repository or the
// forge supplied sanitised for the terminal.
func landView(res landing.Result) landing.Result {
	out := res
	out.Branch = termsafe.Sanitize(res.Branch)
	out.Checkout = termsafe.Sanitize(res.Checkout)
	out.Default = termsafe.Sanitize(res.Default)
	out.PRURL = termsafe.Sanitize(res.PRURL)
	out.Steps = make([]landing.Step, len(res.Steps))
	for i, s := range res.Steps {
		out.Steps[i] = landing.Step{Name: s.Name, Status: s.Status, Note: termsafe.Sanitize(s.Note), Command: termsafe.Sanitize(s.Command)}
	}
	return out
}

// renderLand is the text form: the branch and head, then one line per step,
// with the command to run under a step that prints one.
func renderLand(w io.Writer, res landing.Result) {
	fmt.Fprintf(w, "abcd land: %s at %s (into %s)\n", res.Branch, shortCommit(res.Head), res.Default)
	for _, s := range res.Steps {
		fmt.Fprintf(w, "  %-8s %-8s %s\n", s.Name, s.Status, s.Note)
		if s.Command != "" {
			fmt.Fprintf(w, "           run: %s\n", s.Command)
		}
	}
}
