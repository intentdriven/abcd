package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/surface/cli/drivescreen"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/spf13/cobra"
)

// drainOutput is the --json envelope of `drain --dry-run`: the core's plan
// and the view of origin it was read from, marked as a dry run so a reader
// never takes it for a run's summary.
type drainOutput struct {
	DryRun bool `json:"dry_run"`
	loop.DrainPreview
}

// newDrainCommand builds the `drain` verb (itd-82, spc-2609212015054359):
// `--dry-run` classifies every open issue by the eligibility rule and writes
// nothing; the bare verb performs one move of the drain run (loop.Drain).
func newDrainCommand(asJSON *bool) *cobra.Command {
	var dryRun, list, full, takeOver, drive, yes, noSelfUpdate bool
	var profile, show string
	var maxLanes, inWork, opened, drainNumber int
	var driveCounts, driveReviewSet string
	var accessible string
	var pace, subAgents, fixRounds, judgement, skipReason, until, afterUpdate string
	var skip, unskip, updateRefused []string
	cmd := &cobra.Command{
		Use: "drain [--drive [--yes] [--until <date>] [--profile <name>] [--no-self-update]] [--dry-run] [--list | --show <kind>] [--full] [--max <n>] [--in-work <n>] [--pace <work-minutes>/<pause-minutes>] [--sub-agents <n>] [--fix-rounds <n>] [--judgement <file>] [--take-over] [--skip <iss-N|path> --reason <why>] [--unskip <iss-N|path>]",
		Long: "Work the open issue ledger unattended: fix the issues that need no decision, and\n" +
			"hand the rest back by kind. Which issues need no decision is this repository's own\n" +
			"recorded decision: an accepted decision record whose frontmatter carries the four\n" +
			"fields drain_categories, drain_severities, drain_security and drain_remedy. The\n" +
			"rule reads the issue's fields, and beyond them only the release tags and, for a\n" +
			"consistency finding, the intent store: nothing open in blocked_by; no intent in\n" +
			"related_intents; a category the rule takes; a severity it takes; and a remedy:\n" +
			"field. abcd's strict baseline takes tech-debt, documentation, inconsistency, drift,\n" +
			"bug and ux at nitpick or minor, and hands every security issue to a person. A\n" +
			"repository's record may loosen those floors (major, critical, security), and every\n" +
			"floor it loosens is named. Four hand-backs hold whatever the record says. An issue\n" +
			"whose related_intents names an intent is handed back as promoted, naming the\n" +
			"intents: it goes through its intent (`abcd build <itd-N>`, or `abcd intent audit\n" +
			"<itd-N>` for an audit's owed check), and a person's own `abcd build <iss-N>` still\n" +
			"takes it where no other rule would hand it back; a record the consistency pass files\n" +
			"is the exception, since the intents\n" +
			"it names are the two it found contradicting: once a person has written its remedy,\n" +
			"it is judged by its other fields as if it named no intent, and an intent it was\n" +
			"promoted into still owns it. An issue carrying the decision_needed: marker a drain's\n" +
			"trust-rule hand-back wrote, whose remedy opens \"Waits on\", or whose deferral past\n" +
			"the current release tag is live, or names a release tag this checkout lacks, is\n" +
			"handed back too. Every other open issue is handed back, listed as ineligible or\n" +
			"unreadable, or skipped naming its blocker, by the rule that excluded it.\n\n" +
			"In a checkout with a remote named origin, the ledger is read from origin's default\n" +
			"branch, never from the checkout, which may be behind it: each move fetches the\n" +
			"reservations and that branch first, under the drain's lock and before any judgement\n" +
			"or reservation, and plans from what it fetched. A move that cannot read origin (the\n" +
			"fetch fails, the default branch cannot be read, or none can be named: no origin/HEAD\n" +
			"and no origin/main, master, trunk or develop) plans\n" +
			"nothing: it records the failure in the drain's state and waits as for an outage,\n" +
			"looking again after one minute, five, ten, then hourly, and exits 0 saying when.\n" +
			"While it waits a move takes no answer given, saying to give it again, finishes no\n" +
			"merged lane and renews no reservation, and one before the next look fetches nothing.\n" +
			"A probe that fails eight hours into the hourly stage gives up, as the outage gate\n" +
			"does: the drain ends (stopped \"origin\"), and the next abcd drain begins a new\n" +
			"drain, waiting again if origin still cannot be read.\n\n" +
			"--dry-run counts the open issues a drain can fix and those it cannot, with each\n" +
			"one's share, the second broken into one row per command that clears a kind, largest\n" +
			"first (notes and ideas, planned, serious, waiting on a ruling, needing a decision,\n" +
			"not ready yet, deferred, unreadable; under facilitator.mode auto a serious issue is\n" +
			"built as a planned one is, so the two share a row), a short warning for each thing\n" +
			"that makes the count doubtful, and the command to run next. --list is its detail:\n" +
			"every open issue's disposition, the eligible ones first in the\n" +
			"order a drain takes them (by category, then severity, then the issues naming a\n" +
			"file before the rest, then each account's own order on origin, drawn from the\n" +
			"holder git's identity names, when it names one, and the copy's key), and\n" +
			"writes nothing; on a copy with no key yet it takes each group oldest first and\n" +
			"says the copy's own order is drawn at its first move. --show <kind> lists the open\n" +
			"issues of one kind (can-fix or a row's kind). None of the three fetches anything: it plans from origin's default branch as\n" +
			"last fetched, and says how old that view is, how many commits the checkout is\n" +
			"behind it, and which issues open in the checkout it has already finished; when that\n" +
			"branch cannot be read, it plans from the checkout's own ledger and says why. The host\n" +
			"judgement over each eligible remedy does not run; it can only ever hand an issue\n" +
			"back. Under drain.bundle_max above 1 (1 by default; 1 to 10, set in " + abcdhome.Display("config.json") + ",\n" +
			"which a repository's .abcd/config.json may lower and never raise), it shows under each issue that would lead the members of its\n" +
			"category and directory its next lane would take, which the judgements, the\n" +
			"reservations and reservation.max_live may make fewer.\n\n" +
			"--drive makes the moves itself, from a plain terminal with no host session: it refuses\n" +
			"before anything is reserved when the claude runner is not enabled or admitted, when\n" +
			"it has no profile directory under " + abcdhome.Display("profiles") + "/ to run on, logged in, when a\n" +
			"wall does not hold or no git identity resolves, when a credential variable the harness would bill through is set\n" +
			"(a drive runs on a subscription alone, for now), when the judge is routed\n" +
			"to opencode, when a role is pinned to the host, when a reviewer's model in the review set is\n" +
			"one no route on this machine can launch (naming the role, the model and what to set), and when it is started from inside an\n" +
			"agent's own session. Its start is a short tree under the command and the abcd that runs, each row cut to the\n" +
			"window, and whole in one narrower than 50 columns, which wraps them: the lanes (no cap unless --max names one) with an estimate of the agent\n" +
			"runs (a lane's, with no cap), when it ends, what it runs on, the review and that usage\n" +
			"credits may be billed, then the question: a line of keys where keys are read (y starts, ESC or n cancels),\n" +
			"and a typed y elsewhere. ? there shows the full plan, wrapped at word breaks to the\n" +
			"window, with the drain it finds, when that began and last moved, the runner and the\n" +
			"route, and the models and efforts the review runs, and asks again; --yes is the\n" +
			"scripted answer, shows the tree and asks nothing, and with no terminal nothing\n" +
			"else answers. A profile is a separate login and\n" +
			"settings on this one account, not a boundary: a stage's shell reads what this account\n" +
			"can. With one directory there it runs on that one. With several it refuses, naming them,\n" +
			"until --profile <name> names the one to run on: letters and digits, with '.', '_' or '-'\n" +
			"after the first, naming a directory that meets every check the one directory does, and\n" +
			"the question names it. A run keeps the profile it\n" +
			"started on: a drive on another refuses before it takes that run's lane up, since that is\n" +
			"another subscription, and a limit waits for that profile's reset. Nothing moves a drive\n" +
			"from one profile to another. Where usage credits are switched on in the provider's\n" +
			"account (Settings > Usage), work the plan does not cover, such as work past its limit,\n" +
			"is billed to them; switch them off or cap them there, or ask whoever manages the\n" +
			"account, before an unattended drive. The drive then judges each eligible issue,\n" +
			"drives each lane to its landing, every role on that separate login, and runs each\n" +
			"landing's preflight behind the load gate, in a checkout of the lane's head the drive\n" +
			"makes itself and removes after, never in the lane's worktree, printing one line per\n" +
			"step and logging them in one log under .abcd/.work.local/logs/, whose path it says\n" +
			"once after the yes, under a header naming the issues the drain counts eligible and\n" +
			"the time it started. A lane that changes the Makefile, scripts/, the active\n" +
			"hooks, the forge's workflow folder (.github/) or abcd's configuration, receipts or\n" +
			"approvals is handed back at its landing, and an issue that names one is passed over,\n" +
			"whatever the case of the name: that change needs a person's own session. The driver's\n" +
			"commit, merge and reset hooks, and any\n" +
			"filter run inside those commands, get the stage's variables, while its network commands,\n" +
			"its other filters and its forge calls keep the person's environment. --max <n> is the\n" +
			"drive's own cap, the lanes it opens across every drain it works, and a drain the drive\n" +
			"begins has none of its own: when a drain ends at a cap of its own (one begun by a\n" +
			"session or an earlier release), the drive says \"began drain\n" +
			"<n> of this drive\" and begins the next itself, taking the ended drain's skip list as\n" +
			"its state left it and copying that state under .abcd/.work.local/run/drains/ (the\n" +
			"newest twenty are kept); a --max below zero is refused before the question. A drain\n" +
			"that finds nothing eligible does not end a drive with an end time: it says \"nothing\n" +
			"is eligible; looking again at <time>\", waits fifteen minutes and begins a drain that\n" +
			"reads origin afresh, reading waiting rather than stalled however long the ledger stays\n" +
			"empty; where the next look would fall after the end time, it says \"nothing is\n" +
			"eligible; the drive ends at <time>, before it would look again\" instead and waits\n" +
			"only until the end time, where the drive ends. A drive with no end time, and a\n" +
			"drain a session steps, still stop as empty. It ends at its own cap, on a stop, at its\n" +
			"end time, on a move refused in a way it cannot go past, when a check made before a\n" +
			"stage does not hold, or when the only lanes left in progress are ones it passed over,\n" +
			"since it may not save them; where one of those is a lane it set aside, having waited\n" +
			"on it as long as pace.stuck_minutes, it waits instead and tries that lane again once\n" +
			"an hour. A lane a session opened whose connected review waits, is held or first\n" +
			"falls due under the drive is passed over too, for a session to step, with no other\n" +
			"reviewer in its place; the drive renews that lane's reservation meanwhile. One with no end time also ends on a wait that runs, or\n" +
			"would run, past eight hours, and when a run gives up on a lost connection or the\n" +
			"drain gives up waiting on origin. With no --until the end time is seven\n" +
			"days on, or drive.until_days (1 to 31) in the repository's .abcd/config.json read at\n" +
			"origin's default branch, never in " + abcdhome.Display("config.json") + "; --until <date>, a date (the end of that\n" +
			"day here) or an RFC 3339 instant, sets one of the person's own. The start names the end and\n" +
			"its source, and the full plan the one command that carries the drive on to it after a reboot, a logout\n" +
			"or a crash, which nothing restarts: abcd drain --drive --until <instant>, with --max <n>\n" +
			"when the drive has a cap, printed once after the yes, or, where the board is drawn, shown under\n" +
			"its start-up steps and in its ? help; the whole plan heads the drive's log, --yes included, or prints after the yes\n" +
			"where no log can be opened. Until the end the run waits through\n" +
			"limits, outages, stuck queues and a disk below the load gate's floor at a capped\n" +
			"interval, says what it waits on, keeps\n" +
			"renewing what it holds, and at that time ends with the lane on its branch, an agent in a\n" +
			"call finishing that call first. The bound is a time, not a limit on what the run spends.\n" +
			"The first limit a run meets leaves its evidence under the same logs. One drive\n" +
			"holds a checkout at a time, whatever its profile; a second exits 3. A drive that stops short or\n" +
			"holds an issue back exits 3, however it was stopped, and one a failed check stopped exits 2.\n" +
			"A stop now lets the agent in a call finish that call, releases the lane's reservation (or,\n" +
			"where the stop cannot be applied, keeps it, left to lapse unless a live driver renews\n" +
			"it; where only some of the run's holds could be left, a renewal of the run keeps\n" +
			"every one), leaves the lane on its branch, and names the run, the lane and the command\n" +
			"that resumes it. A stop after the lane in hand lets that lane run to its end, opens no\n" +
			"further lane, leaves the drain open and exits 0, naming who set it and when. Where the\n" +
			"drive reads no key (a pipe, an input that is not the output's terminal, TERM dumb or\n" +
			"unset, or the plain look), the first interrupt is a stop after the lane in hand, the second a stop now\n" +
			"(exit 130), and any signal after that kills the running agent's process group and exits\n" +
			"at once (exit 130), naming when the reservation lapses. Where it reads keys, q on the\n" +
			"board or an interrupt asks whether to stop after the lane in hand, now, or not at all,\n" +
			"and sets nothing; a stop chosen there exits 0, a second interrupt within two seconds is a stop now\n" +
			"(exit 130), and once the drive is stopping now an interrupt kills. A termination or a\n" +
			"hang-up is a stop now (exit 143 or 129) and a further signal kills. Before the drive's\n" +
			"loop begins, during the start and its live proof, the first signal of any kind is a\n" +
			"stop now that exits 3. Ctrl-Z pauses the drive with every agent and preflight process\n" +
			"group it started, and fg continues them, saying how long it stood paused; a start while\n" +
			"a drive is paused names its pid and says fg there resumes it, Ctrl-C there stops it.\n" +
			"Without --drive a drain is one move, as below.\n\n" +
			"A drive on a release binary takes each newer stable release of abcd itself, on the yes\n" +
			"that names this: at a lane boundary, at most about once an hour, it asks the release\n" +
			"origin for its latest release, the one request a drive makes on its own\n" +
			"(adr-2611062149324491, proposed), and a newer one goes through what `abcd update`\n" +
			"holds a swap to, into a staging file beside the binary, then a read-only `drain\n" +
			"--dry-run`, then the live launch a drive proves itself with, before the binary is\n" +
			"touched. Then it swaps the binary, keeps the previous one beside it as .abcd.previous,\n" +
			"and starts itself again, asking nothing and going on from the drain's own state with\n" +
			"the skips it holds, the drive's --max, the lanes it has opened and the number of its\n" +
			"drain, and the pace flags it was given for the drains it begins, in one line naming both versions. A release that fails the checks or\n" +
			"the live launch is said once and is not taken again in this run, and the drive goes on\n" +
			"with the one it has; a read-only run that fails is said once per reason and tried again\n" +
			"at later checks; and a network fault, a rate limit or a timeout while fetching it, and a limit or an\n" +
			"outage met during the live launch, are no verdict on it, and the next check tries it\n" +
			"again, with one line each time. A release that starts and cannot go on is tried again for\n" +
			"about three minutes, and if it still cannot, before its first move, it goes back\n" +
			"to the kept copy, which carries on and does not try that release again. --no-self-update\n" +
			"turns all of this off. A source build, a plugin root's binary, a package manager's and\n" +
			"the track-latest shim never self-update, and the full plan says so. A drive still\n" +
			"compares the binary and the settings with what it started on before every stage. Each\n" +
			"drive runs its own copy, named by its digest, so drives from one build share it; a swap\n" +
			"ends any other drive on the same profile, whose settings it writes anew, whatever flags\n" +
			"that drive has, and the full plan of a start that may take a release says so in a line.\n\n" +
			"--take-over moves your own live reservation of an issue from another copy to this one\n" +
			"as the move reaches it, as `abcd build --take-over` does: a hosted session that\n" +
			"restarted lost its local tier, so its new copy reads its own reservations as another\n" +
			"copy's, which a plain move passes over naming the flag. It never moves another\n" +
			"person's reservation, and is given per move: a move without it passes such an issue\n" +
			"over again.\n\n" +
			"Without --dry-run, each invocation performs one move of the drain and exits. Before\n" +
			"the next eligible issue's lane opens, the host judges its remedy: on origin, the\n" +
			"drain first reserves the issue (passing over, with no push, any issue or footprint\n" +
			"another copy holds, and handing back as no-found-at, before any judgement, one whose\n" +
			"found_at names no path, to be given one naming the file the fix changes), then writes\n" +
			"a request (.abcd/.work.local/run/drain-judgement.request.md) asking whether the\n" +
			"remedy changes what a user sees or a trust boundary, and opens nothing. The host\n" +
			"writes its answer where the request says and hands it back with --judgement <file>,\n" +
			"which is validated strictly; a refused answer changes nothing. Each answer it takes is\n" +
			"one line of the answers log (.abcd/.work.local/answers.jsonl in the main checkout):\n" +
			"the issue, the role, the time and the outcome, never the reason. When your machine's\n" +
			"config routes the drain-judge role to the claude runner (roles.drain-judge.runner), the\n" +
			"same move asks that runner instead, on a brief of its own in a private directory\n" +
			"outside every working tree, and takes its answer as\n" +
			"--judgement would, abcd computing the remedy's digest itself; a runner that does not\n" +
			"answer leaves the request to the host, recorded as a fallback. A yes hands the\n" +
			"issue back before any lane opens, routed as a lane's hand-back of the same kind\n" +
			"(below); a no lets the lane open on the reservation. The drain releases that\n" +
			"reservation, and only it, with a fetch and one tombstone push whenever no lane will\n" +
			"open on it: on a yes, on an answer over an issue that has left the eligible set,\n" +
			"when the judgement is superseded (the order asks another issue, nothing eligible is\n" +
			"left, the drain stops, or a no comes once the window has elapsed), when the lane's\n" +
			"start is refused or fails, and when a request lapses unanswered. A yes's tombstone\n" +
			"publishes the hand-back on origin, its kind and the blob id of the issue's record\n" +
			"there, as a lane's hand-back does, when the drain's reservation is still the\n" +
			"issue's tip: every account's drain passes the issue over, pushing and asking\n" +
			"nothing, until a person changes that record, and no drain takes over or renews a\n" +
			"reservation a person made over it, lapsed or not. A yes whose reservation has\n" +
			"moved on (renewed, reserved again or taken over since, or released by a person),\n" +
			"or that took none because you held the issue live, publishes nothing yet: the\n" +
			"drain keeps the hand-back pending (pending_hand_backs in --json) and publishes it\n" +
			"over the issue's next release on origin, or, once the sweep has deleted that\n" +
			"release, as the first commit of a branch no one has made again since. A record\n" +
			"changed or finished on origin's default branch since, one origin holds in no one\n" +
			"file, or a tombstone the hand-back would take past its cap drops it, and the move\n" +
			"says it was dropped and why; a default branch that could not be read keeps it\n" +
			"pending. A handed_back:\n" +
			"line this checkout cannot write, not holding the record as origin does, is not\n" +
			"written here and is left to a checkout that holds the record. The reservation is taken once per request: one unanswered when it lapses is\n" +
			"dropped and the issue asked again only after the drain's other eligible work, and no\n" +
			"sooner than five minutes after it was dropped. The\n" +
			"judgement can never make an issue eligible:\n" +
			"an answer over an issue that has left the eligible set decides nothing, and one over\n" +
			"a remedy rewritten since the request is refused and asked again. Once judged, the\n" +
			"drain hands the next eligible issue, in that order, to the implement loop's issue-keyed\n" +
			"lane (the run `abcd build <iss-N>` starts), one lane at a time, and names the run to\n" +
			"drive with `abcd implement step`. Run it again once that lane is handed back or its\n" +
			"pull request is open, and it routes the lane's outcome and opens the next. A lane is\n" +
			"in work until its pull request is armed or left open, or it is handed back; one that\n" +
			"only owes the withdrawal of its pull request's arming is not counted, and is settled\n" +
			"before another lane opens. The lanes in work are held to drain.in_work_max (1 by\n" +
			"default; 1 to 10), read once, when the drain begins, from the repository's\n" +
			".abcd/config.json at the commit origin names as its default branch's tip, never\n" +
			"from a working tree, or set for one drain with --in-work <n>, which wins; " + abcdhome.Display("config.json") + "\n" +
			"does not hold it and is refused if it does. The drain keeps the limit, with its layer\n" +
			"and origin, for its whole life (in_work_max in its state), and --in-work naming\n" +
			"another while it runs is refused. Below the limit a move asks or opens the next lane\n" +
			"beside those in work and names each; at it, or with nothing more to open, it names\n" +
			"the lanes to drive and neither stops nor waits. Each such sentence, and the wait at\n" +
			"the cap, names both counts: the lanes in work against the limit, and, where the\n" +
			"move's view of the reservations can tell them, your live reservations against your\n" +
			"ceiling and the layer that set it (in_work and held in --json). A lane whose\n" +
			"pull request is queued keeps its reservation until the merge, counted against the\n" +
			"ceiling and not against the limit. Under\n" +
			"drain.bundle_max above 1 (1 by default), a no on an issue that may lead does not\n" +
			"open its lane at once: that move and the ones after it reserve and judge each member in turn,\n" +
			"keeping every hold, a yes routing that member alone, and the lane opens with the lead\n" +
			"and the members a no took once none is left, the cap is reached or the next\n" +
			"reservation would reach reservation.max_live. The summary names each lane's lead and\n" +
			"members (bundle in --json) and the bundle forming (forming). A lane\n" +
			"that cannot finish does not hold the drain: each refused step of its run, until its\n" +
			"pull request is armed or left open, is logged on the lane (refused in the run's state: the stage, the check, the reason, a count\n" +
			"of the same refusal in a row, since when and when last it refused there, and why it\n" +
			"cannot change), and once the step has been refused the same way three times, or has\n" +
			"kept refusing at one stage for sixty minutes, from its first refusal there to its\n" +
			"last, a quiet of more than fifteen minutes starting the time afresh\n" +
			"(pace.stuck_refusals and pace.stuck_minutes in the config layers), the next move\n" +
			"hands the lane back as stuck, releases its reservation with a tombstone marking it\n" +
			"stuck, and takes up the next issue. At a lane's preflight every refusal counts as\n" +
			"the same way, whatever it says: a preflight that failed, one that was not run, and a\n" +
			"check after one that passed. Where a drive's preflight fails on a short disk, the drive\n" +
			"waits for room instead of counting it, until make itself has failed twice running on\n" +
			"that head, or a fourth such ending comes in a row. A refusal that cannot change (the issue\n" +
			"finished at the lane's base or on origin's default branch, the reservation now\n" +
			"another person's, the sync's merge conflicting in a file not declared generated)\n" +
			"hands it back at once; the wait for a preflight receipt, an outage's wait, a drive's\n" +
			"wait for free disk space, a land fence that cannot read origin and a release being cut\n" +
			"that holds merges are never counted, and a\n" +
			"step that succeeds as the move hands the lane back keeps it. `abcd implement step\n" +
			"--run <run-id> --discard <lane-id>` removes a stuck lane's worktree and branch, closes\n" +
			"its pull request and ends its run. Every move\n" +
			"that neither waits on origin nor stops at a given-up outage renews the reservation\n" +
			"of the lane in progress at half its lease, waiting on the pace or a judgement or not\n" +
			"(a lane handed back is renewed by none); once the lane's validators pass and it is\n" +
			"at its landing, the first renewal due at half its lease, a fence's renewal keeping the\n" +
			"footprint, narrows its footprint to the files the lane changed\n" +
			"within it, never widening it, and a lane its sync sends back to a fresh round\n" +
			"reserves its whole found_at again before it goes on, or is refused for you;\n" +
			"and the landing checks it before its push,\n" +
			"so a lane whose reservation became another person's pushes nothing and is handed\n" +
			"back as stuck. A move that neither waits on origin nor stops at a given-up outage\n" +
			"also finishes, before its window clock is read, each lane parked at land whose pushed\n" +
			"head is on the default branch, removing its worktree and branch, and names one whose\n" +
			"pull request a squash or rebase merged, its head not on the default branch, for you\n" +
			"to confirm and clean up. A move that finds a lane parked at land reads it from its pull\n" +
			"request, in one listing of your latest pull requests (gh pr list): a closed one\n" +
			"hands the lane back as closed, releasing its reservation with a tombstone marking\n" +
			"it closed; a conflicting one is not renewed and is named; an open one is\n" +
			"renewed and named as waiting, or, once the merge-queue watch finds it will not merge\n" +
			"on its own (it left the queue disarmed, or its head moved), as dropped, naming why\n" +
			"(parked in --json); the watch queues one it finds armed and CLEAN outside the queue.\n" +
			"A run a stop's mark stands on is named as stop-holds and nothing else is done for it,\n" +
			"its renewal apart, whatever the forge says of its pull request.\n" +
			"Before its records and push a\n" +
			"lane's sync fetches origin's default branch and merges it whenever it has moved, a\n" +
			"fresh round judging the merge: a conflict confined to files origin declares\n" +
			"linguist-generated goes back to an implementer to regenerate, any other hands the\n" +
			"lane back naming the files, nothing pushed, and a pull request that starts to\n" +
			"conflict on generated files alone, or in no file when this checkout merges, enters\n" +
			"the sync again, an armed merge withdrawn first; one whose head already holds the\n" +
			"default branch waits at exit 3. A lane\n" +
			"that finds a decision in its issue hands it back by kind, its work discarded, and\n" +
			"mints nothing, no intent and no issue: a user-visible change is routed home with\n" +
			"what to look at written onto the open issue as its handed_back: line, for a person,\n" +
			"or the technical facilitator under facilitator.mode auto, to decide; a trust or\n" +
			"safety rule is flagged as needing a decision record, with the question written onto\n" +
			"the open issue as its decision_needed: marker; a design finding or a second package\n" +
			"is flagged with the home the lane names. Every issue the rule hands back is flagged\n" +
			"naming the rule, less one this drain marked itself, which is counted once, as its\n" +
			"decision record. Nothing but the handed_back: line and the decision_needed: marker\n" +
			"is written to the ledger, and every hand-back is in the summary;\n" +
			"`abcd capture promote <iss-N>` stays a person's verb, or the technical\n" +
			"facilitator's under facilitator.mode auto. A drive in a checkout with a\n" +
			"remote named origin writes nothing in the checkout: it keeps each user-visible,\n" +
			"trust-rule, stuck and closed hand-back\n" +
			"as a note in " + abcdhome.Display("handbacks") + "/, under the repository's root commit, and\n" +
			"routes the hand-back home. A later `abcd drain` without --drive takes each note in,\n" +
			"where this checkout holds the issue's record as origin's default branch does at the\n" +
			"blob judged, and removes it: a trust rule's question as the marker; a user-visible\n" +
			"change's what to look at as the issue's handed_back: line, no draft minted; a stuck\n" +
			"or closed lane's stage, refusal and run's log command as handed_back:, which no\n" +
			"rule of the drain reads. Every move that plans, a drive's included, removes a note\n" +
			"whose issue is no longer open there, whose record\n" +
			"changed, or which origin shows promoted or marked, in one line. A note that cannot\n" +
			"be trusted is left where it is, and `abcd drain` without --drive names it on stderr.\n\n" +
			"The drain is paced as a run is: its window and pause are --pace, --sub-agents and\n" +
			"--fix-rounds as `abcd build` reads them, resolved when the drain begins. At the window's\n" +
			"end the drain's state (.abcd/.work.local/run/drain.json) takes next_eligible_at and\n" +
			"the call opens nothing; before that time a drain opens nothing, and after it the\n" +
			"next invocation continues. --max <n> caps the lanes the drain opens (the default\n" +
			"is all); at the cap, or when nothing eligible is left, held or not, the drain reports\n" +
			"and ends. When you hold your cap of live reservations (ten unless the repository's\n" +
			"reservation.max_live in .abcd/config.json at origin's default branch sets another,\n" +
			"from 1 to 100, or your machine's config.json lowers it), or every\n" +
			"eligible issue left is held by another, a move neither refuses nor ends: it reserves\n" +
			"and asks nothing, writes waiting_until fifteen minutes on (apart from the pace\n" +
			"window) and waiting, \"cap\" or \"held\", for which of the two it waits on, names the\n" +
			"reservations and pull requests or the holds it waits on, and keeps its judgements;\n" +
			"run it again at or after that time. A drain kept open only by lanes whose connected\n" +
			"review waits or is held writes waiting_until too, waiting \"review\", where a step may\n" +
			"move one with no act first, and no time where only held reviews stand. A move asks\n" +
			"what would refuse a lane's start over your connected review before it reserves or\n" +
			"asks a judgement, and stops there. Once a drain has ended, the\n" +
			"next `abcd drain` begins a new one. A cap named while a drain is in progress that\n" +
			"differs from the one it began with is refused. Every lane the drain opens runs on\n" +
			"the drain's pace; --pace, --sub-agents and --fix-rounds given while it runs are\n" +
			"taken, recorded in its state, and applied from the next lane it opens and the next\n" +
			"stage of the lane in progress. An issue the drain handed back is taken up again,\n" +
			"judged afresh, once its record changes on origin's default branch. Once a run gives up on a\n" +
			"lost connection (`abcd implement outage`), the drain opens nothing and ends with\n" +
			"stopped \"outage\", naming the services down, since when, the probes and the lanes it\n" +
			"opened; the next `abcd drain`, once the outage is cleared, begins a new one.\n\n" +
			"--skip <iss-N|path> --reason <why> holds one issue, or every issue whose found_at\n" +
			"lies in that path, back for now: the move adds it to the drain's skip list (beginning\n" +
			"a drain when none is in progress, except over an ended drain whose list a drive keeps,\n" +
			"which it changes and begins nothing) and every move that takes up the eligible issues\n" +
			"passes it over before anything is pushed or asked, named in passed with check \"skipped\" and the reason. --skip may be\n" +
			"given more than once, all with the one --reason; --unskip takes an entry off. The\n" +
			"list clears when the drain ends, except that a drive carries it into each next drain\n" +
			"it begins and clears it as the drive ends over an ended drain; a drive that ends with\n" +
			"a drain still in progress leaves the list on that drain until that drain ends.\n\n" +
			"A move's text is a short summary: the move it made beside the title, each warning in a few words\n" +
			"with the command that clears it beneath, what the move did, the drain's pull requests and hand-backs\n" +
			"so far, the hand-backs in one row per command that clears them, largest first, and the one command\n" +
			"to run next. --full prints instead the whole of what the move read and did: the rule, the order, the\n" +
			"cap and the pace, every lane with its outcome, every hand-back with its route, the rule's flags, the\n" +
			"pull requests, the counts and the next step in words. --json carries every field either says.\n\n" +
			"While the away mode holds (`abcd mode autonomous`), or its record cannot be read, every move from a\n" +
			"session whose setting reads as off a profile warns, after the move: its summary carries the line\n" +
			"\"! Session off a profile\" with abcd start beneath, and with --full or --json one line on stderr opening\n" +
			"WARNING: names what abcd cannot check and is addressed to the person; it never refuses and the exit\n" +
			"code does not change. In the managed mode and on --dry-run nothing prints. " + offProfileHelp + "\n\n" +
			"Without the repository's record, the dry run and the run both refuse (exit 2),\n" +
			"naming how to add it; `abcd ahoy install` offers it. A run that opens nothing or\n" +
			"merges nothing exits 0 and says why. Exit 2 on a refusal, exit 3 when another\n" +
			"drain or run holds the state lock, except a run's lock met as a lane starts, which\n" +
			"passes that issue over as held.",
		Example: "  abcd drain --drive\n  abcd drain --drive --yes --max 3\n  abcd drain --dry-run\n  abcd drain --list\n  abcd drain --show notes\n  abcd drain --dry-run --json\n  abcd drain --max 3\n  abcd drain --full\n  abcd drain --json\n  abcd drain --judgement .abcd/.work.local/run/drain-judgement.json --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			defer installAutoSweep()()
			repoRoot, err := ledgerRootFor(cmd, "abcd drain")
			if err != nil {
				return err
			}
			switch {
			case yes && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --yes answers --drive's one question, and this is no drive; add --drive or leave it out (nothing written)"}
			case cmd.Flags().Changed("until") && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --until bounds a run that waits, and only --drive waits; add --drive or leave it out (nothing written)"}
			case cmd.Flags().Changed("no-self-update") && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --no-self-update turns off what only --drive does; add --drive or leave it out (nothing written)"}
			case cmd.Flags().Changed("after-update") && afterUpdate == "":
				return &exitError{Code: 2, Msg: "abcd drain: --after-update is a drive's own, and is empty, which names no release (nothing started, nothing reserved)"}
			case cmd.Flags().Changed("after-update") && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --after-update is a drive's own, and this is no drive (nothing written)"}
			case cmd.Flags().Changed("update-refused") && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --update-refused is a drive's own, and this is no drive (nothing written)"}
			case (cmd.Flags().Changed(driveOpenedFlag[2:]) || cmd.Flags().Changed(driveDrainNumberFlag[2:])) && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: " + driveOpenedFlag + " and " + driveDrainNumberFlag + " are a drive's own, and this is no drive (nothing written)"}
			case cmd.Flags().Changed(driveCountsFlag[2:]) && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: " + driveCountsFlag + " is a drive's own, and this is no drive (nothing written)"}
			case cmd.Flags().Changed(driveReviewSetFlag[2:]) && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: " + driveReviewSetFlag + " is a drive's own, and this is no drive (nothing written)"}
			case cmd.Flags().Changed("accessible") && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --accessible chooses how a drive draws, and this is no drive; add --drive or leave it out (nothing written)"}
			case cmd.Flags().Changed("accessible") && !validLook(accessible):
				return driveRefusal("--accessible takes %s (the value given is not repeated here)", driveLookChoices())
			case cmd.Flags().Changed("profile") && !drive:
				return &exitError{Code: 2, Msg: "abcd drain: --profile names what a drive runs on, and this is no drive; add --drive or leave it out (nothing written)"}
			case cmd.Flags().Changed("profile") && profile == "":
				return driveRefusal("--profile is empty, which names no directory; give a name or leave the flag out")
			case cmd.Flags().Changed("until") && until == "":
				return driveRefusal("--until is empty, which is no time to end at; give a date or leave the flag out")
			case drive && (dryRun || list || cmd.Flags().Changed(drainShowFlag) || cmd.Flags().Changed("judgement")):
				return &exitError{Code: 2, Msg: "abcd drain: --drive makes every move and judges through the runner itself, so it takes no --dry-run, --list, --show or --judgement (nothing written)"}
			case full && (drive || dryRun || list || cmd.Flags().Changed(drainShowFlag)):
				return &exitError{Code: 2, Msg: "abcd drain: --full is the whole text of one move, and --drive, --dry-run, --list and --show make no such move; leave one out (nothing written)"}
			case full && *asJSON:
				return &exitError{Code: 2, Msg: "abcd drain: --full is the whole text of one move, and --json already carries every field; leave one out (nothing written)"}
			case list && cmd.Flags().Changed(drainShowFlag):
				return &exitError{Code: 2, Msg: "abcd drain: --list shows every open issue and --show the issues of one kind; give one of them (nothing written)"}
			case cmd.Flags().Changed(drainShowFlag) && !slices.Contains(drainGroupKeys(), show):
				return &exitError{Code: 2, Msg: "abcd drain: --show takes " + strings.Join(drainGroupKeys(), ", ") + " (the value given is not repeated here; nothing written)"}
			case cmd.Flags().Changed(drainShowFlag) && *asJSON:
				return &exitError{Code: 2, Msg: "abcd drain: --show narrows the text to one kind, and --json already carries every disposition; leave one out (nothing written)"}
			case cmd.Flags().Changed("in-work") && (inWork < 1 || inWork > loop.MaxInWorkMax):
				return &exitError{Code: 2, Msg: fmt.Sprintf("abcd drain: --in-work %d is not a number of lanes in work from 1 to %d (nothing written)", inWork, loop.MaxInWorkMax)}
			case drive && maxLanes < 0:
				return driveRefusal("--max %d is no count of lanes; give one above zero, or leave it out for none", maxLanes)
			case cmd.Flags().Changed("in-work") && drive:
				return &exitError{Code: 2, Msg: "abcd drain: --in-work sets how many lanes a drain holds in work, and a drive drives one lane at a time until its pull request is queued, whatever the limit; leave it out (nothing written)"}
			case drive:
				f := driveFlags{yes: yes, maxLanes: maxLanes, takeOver: takeOver, profile: profile, noSelfUpdate: noSelfUpdate, look: driveLook(accessible),
					afterUpdate: afterUpdate, refused: updateRefused, self: driveSelfUpdateSteps.target(),
					skips:  drainSkips{skip: skip, reason: skipReason, unskip: unskip},
					opened: opened, drainNumber: drainNumber,
					seriesGiven: cmd.Flags().Changed(driveOpenedFlag[2:]) || cmd.Flags().Changed(driveDrainNumberFlag[2:]),
					counts:      driveCounts, countsGiven: cmd.Flags().Changed(driveCountsFlag[2:]),
					reviewSet: driveReviewSet, reviewSetGiven: cmd.Flags().Changed(driveReviewSetFlag[2:])}
				if err := driveResumeRefused(repoRoot, f); err != nil {
					return err
				}
				if f.countsGiven {
					// driveResumeRefused has read the value as a drive's counts.
					f.carried, _ = parseDriveCounts(f.counts)
				}
				if f.reviewSetGiven {
					// driveResumeRefused has read the value as a set a drive carries.
					rs, _ := loop.ReadCarriedReviewSet(f.reviewSet)
					f.heldReview = &rs
				}
				if err := driveCapFromDrain(repoRoot, &f); err != nil {
					return err
				}
				// A bound that passed while the run moved onto this binary is the loop's to
				// end the run on, not a refusal of a start the run has already made.
				now := time.Now()
				if f.resuming() {
					now = time.Time{}
				}
				if f.until, err = parseDriveUntil(until, now); err != nil {
					return err
				}
				if cmd.Flags().Changed("pace") {
					f.pace = &pace
				}
				if cmd.Flags().Changed("sub-agents") {
					f.subAgents = &subAgents
				}
				if cmd.Flags().Changed("fix-rounds") {
					f.fixRounds = &fixRounds
				}
				return runDrive(cmd, *asJSON, repoRoot, f)
			}
			if !dryRun && !list && !cmd.Flags().Changed(drainShowFlag) {
				return runDrain(cmd, *asJSON, full, repoRoot, maxLanes, inWork, pace, subAgents, fixRounds, judgement, takeOver,
					drainSkips{skip: skip, reason: skipReason, unskip: unskip})
			}
			for _, f := range []string{"max", "in-work", "pace", "sub-agents", "fix-rounds", "judgement", "take-over", "skip", "reason", "unskip"} {
				if cmd.Flags().Changed(f) {
					return &exitError{Code: 2, Msg: "abcd drain: --dry-run takes no --max, --in-work, --pace, --sub-agents, --fix-rounds, --judgement, --take-over, --skip, --reason or --unskip: it opens no lane, asks no judgement, reserves nothing and keeps no skip list (nothing written)"}
				}
			}
			pv, err := loop.DrainDryRun(repoRoot, time.Now())
			// Every refusal of the rule exits 2, as the bare verb's does: a rule
			// unrecorded, ambiguous, malformed, or unreadable (a link, a record
			// past the size cap).
			if isDrainRuleRefusal(err) {
				return &exitError{Code: 2, Msg: "abcd drain: " + termsafe.Sanitize(err.Error()) + " (nothing written)"}
			}
			if err != nil {
				return fmt.Errorf("abcd drain: %w", err)
			}
			if dryRun {
				if err := drivesRunners(cmd, repoRoot); err != nil {
					return loopFail(cmd.OutOrStdout(), *asJSON, "abcd drain", err)
				}
			}
			warnLoosened(cmd, pv.Record, pv.Loosened)
			pv.OriginUnread = fsutil.RedactHome(pv.OriginUnread)
			out := drainOutput{DryRun: true, DrainPreview: pv}
			return renderLedger(cmd.OutOrStdout(), *asJSON, repoRoot, out, func(w io.Writer) {
				switch {
				case list:
					renderDrainPlanBundled(w, pv.DrainPlan, pv.Bundles)
					renderDrainBundles(w, pv)
					renderDrainOrigin(w, pv.Origin, pv.OriginUnread)
				case cmd.Flags().Changed(drainShowFlag):
					renderDrainShow(w, pv, show, drainFacilitatorAuto(repoRoot))
				default:
					writeSummary(w, drainSummary(pv, drainFacilitatorAuto(repoRoot)), false)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&drive, "drive", false, "make every move from this terminal, starting each agent on a separate login and each next drain itself, until its end time, its own cap, a stop or another ending its help names, looking again every fifteen minutes on an empty ledger (a drive with no end time stops there)")
	cmd.Flags().BoolVar(&yes, "yes", false, "with --drive: the scripted yes to its one question")
	cmd.Flags().StringVar(&profile, "profile", "", "with --drive: the profile directory to run on, by name; needed when there are several")
	cmd.Flags().StringVar(&until, "until", "", "with --drive: end the run at this time, a date or an RFC 3339 instant, and wait through limits, outages, stuck queues and a low disk until then; the default is seven days on, or the repository's drive.until_days")
	cmd.Flags().StringVar(&accessible, "accessible", drivescreen.LookStandard.String(), "with --drive: how it draws: standard, high-contrast (no dim text, bright colours, a word beside every mark) or plain (plain lines, as for a pipe)")
	cmd.Flags().BoolVar(&noSelfUpdate, "no-self-update", false, "with --drive: take no new release of abcd during the run, and ask the release origin nothing")
	cmd.Flags().StringVar(&afterUpdate, "after-update", "", "a drive's own, passed when it re-executes itself onto a release: <from>=<to>")
	cmd.Flags().StringArrayVar(&updateRefused, "update-refused", nil, "a drive's own, passed when it goes back from a release that could not start")
	cmd.Flags().IntVar(&opened, driveOpenedFlag[2:], 0, "a drive's own, passed when it re-executes itself: the lanes it has opened")
	cmd.Flags().IntVar(&drainNumber, driveDrainNumberFlag[2:], 0, "a drive's own, passed when it re-executes itself: the drain of the drive it goes on with")
	cmd.Flags().StringVar(&driveCounts, driveCountsFlag[2:], "", "a drive's own, passed when it re-executes itself: the counts of the drains it went on past")
	cmd.Flags().StringVar(&driveReviewSet, driveReviewSetFlag[2:], "", "a drive's own, passed when it re-executes itself: the review set its question showed")
	for _, hidden := range []string{"after-update", "update-refused", driveOpenedFlag[2:], driveDrainNumberFlag[2:], driveCountsFlag[2:], driveReviewSetFlag[2:]} {
		if err := cmd.Flags().MarkHidden(hidden); err != nil {
			panic(err)
		}
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "count what a drain can fix and what it cannot, by the command that clears each kind; writes nothing")
	cmd.Flags().BoolVar(&list, drainListFlag, false, "the dry run's detail: every open issue's disposition and the order a drain takes them; writes nothing")
	cmd.Flags().StringVar(&show, drainShowFlag, "", "the dry run's open issues of one kind: "+strings.Join(drainGroupKeys(), ", ")+"; writes nothing")
	cmd.Flags().BoolVar(&full, drainFullFlag, false, "a move's whole text instead of its summary: the rule, pace and lanes, every lane and hand-back, the rule's flags and the next step, with the session's warnings in full")
	cmd.Flags().IntVar(&maxLanes, "max", 0, "cap the lanes this drain opens, or with --drive the lanes the drive opens across the drains it works; the default is all")
	cmd.Flags().IntVar(&inWork, "in-work", 0, "the most lanes a drain beginning now holds in work, 1 to 10; wins over the repository's drain.in_work_max (1 when neither sets it)")
	cmd.Flags().StringVar(&pace, "pace", "", "the drain's working window and pause, <work-minutes>/<pause-minutes>; wins over every configured layer")
	cmd.Flags().StringVar(&subAgents, "sub-agents", "", "the ceiling on lanes and validators alive at once; wins over every configured layer")
	cmd.Flags().StringVar(&fixRounds, "fix-rounds", "", "the fix rounds a lane may take before its cap is judged; wins over every configured layer")
	cmd.Flags().StringVar(&judgement, "judgement", "", "the host's answer to the judgement the drain awaits, at the path its request names")
	cmd.Flags().BoolVar(&takeOver, "take-over", false, "move your own live reservation of each issue this move reaches from another copy to this one; never another person's")
	cmd.Flags().StringArrayVar(&skip, "skip", nil, "hold an issue (iss-N), or every issue whose found_at lies in a path, back for now; needs --reason; cleared when the drain ends")
	cmd.Flags().StringVar(&skipReason, "reason", "", "why --skip holds its issues back, shown in each pass-over")
	cmd.Flags().StringArrayVar(&unskip, "unskip", nil, "take an issue or path off the drain's skip list")
	return cmd
}

// warnLoosened names a loosened floor on stderr whatever the output mode
// (ruling H11), so a reader of --json sees it too.
func warnLoosened(cmd *cobra.Command, record string, loosened []string) {
	if len(loosened) > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd drain: warning: this repository's rule (%s) loosens abcd's floors: a drain may take %s\n",
			termsafe.Sanitize(record), termsafe.Sanitize(strings.Join(loosened, ", ")))
	}
}

// drainSkips are the skip-list flags of a bare drain move.
type drainSkips struct {
	skip   []string
	reason string
	unskip []string
}

// drivesRunners loads the runner configuration a drive would start from, and
// says why where it does not load. The dry run reads it because a drive
// rehearses a staged release with that verb: a release that refuses a settings
// file is not taken. The rehearsal runs in a stage's environment, where HOME is
// the stage's, so the machine layer is read under the person's own home.
func drivesRunners(cmd *cobra.Command, repoRoot string) error {
	roots, notes := layered.RootsFor(repoRoot)
	for _, n := range notes {
		fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
	}
	if home, err := abcdhome.MachineHome(); err == nil && home != os.Getenv("HOME") {
		roots.Home, roots.HomeRefused = home, false
	}
	_, err := loop.LoadRunners(roots)
	return err
}

// runDrain is the bare verb: one move of the drain run.
func runDrain(cmd *cobra.Command, asJSON, full bool, repoRoot string, maxLanes, inWork int, pace, subAgents, fixRounds, judgement string, takeOver bool, sk drainSkips) error {
	const prefix = "abcd drain"
	// Where git ignores the ledger, a drain cannot run at all, whoever asks
	// and wherever it stands (iss-2612232149566399).
	if err := refuseIgnoredStart(prefix, repoRoot, issueRun); err != nil {
		return err
	}
	// A move writes records here: a hand-back note it takes in writes an
	// issue's handed_back: line or marks it, so it keeps the record writers'
	// rule before anything is written (iss-2612111035265445).
	if err := refuseSharedMainCheckout(cmd, prefix, repoRoot); err != nil {
		return err
	}
	roots, notes := layered.RootsFor(repoRoot)
	for _, n := range notes {
		fmt.Fprintln(cmd.ErrOrStderr(), noteLine(n))
	}
	cfg, err := loadRunners(cmd, roots)
	if err != nil {
		return loopFail(cmd.OutOrStdout(), asJSON, prefix, err)
	}
	o := loop.Options{Roots: &roots, Runners: cfg, TakeOver: takeOver}
	if cmd.Flags().Changed("pace") {
		o.Pace = &pace
	}
	if cmd.Flags().Changed("sub-agents") {
		o.SubAgents = &subAgents
	}
	if cmd.Flags().Changed("fix-rounds") {
		o.FixRounds = &fixRounds
	}
	if cmd.Flags().Changed("judgement") && strings.TrimSpace(judgement) == "" {
		return &exitError{Code: 2, Msg: "abcd drain: --judgement names no file; give the answer's path the judgement request names (nothing written)"}
	}
	// Before the move opens a lane or asks for a judgement.
	if o.Runners, err = fenceLoop(cmd, cfg, prefix, repoRoot, drainRoles); err != nil {
		return loopFail(cmd.OutOrStdout(), asJSON, prefix, err)
	}
	// An interrupt or a termination ends the context, and the runner kills
	// the process group of a routed judge it started through its own handle:
	// a judge never outlives the move that started it. A second signal stops
	// the process (drainSignalContext).
	ctx, stop := drainSignalContext()
	defer stop()
	res, err := loop.Drain(repoRoot, o, loop.DrainOptions{Max: maxLanes, InWork: inWork, Judgement: judgement,
		Transcripts: &lazyHistoryStore{cmd: cmd}, Context: ctx, Skip: sk.skip, SkipReason: sk.reason, Unskip: sk.unskip})
	if isDrainRuleRefusal(err) {
		return &exitError{Code: 2, Msg: "abcd drain: " + termsafe.Sanitize(err.Error()) + " (nothing written)"}
	}
	// A note the move left unread is named on stderr whatever the output
	// mode, a refused move's too (drain_notes.go).
	for _, l := range res.NotesLeft {
		fmt.Fprintln(cmd.ErrOrStderr(), "abcd drain: "+termsafe.Sanitize(fsutil.RedactHome(l)))
	}
	// A judgement taken and written is logged even when a later step of
	// the move is refused (refuseMoved keeps it on the result).
	logDrainAnswer(cmd, repoRoot, judgement, res.Judged)
	if err != nil {
		return loopFail(cmd.OutOrStdout(), asJSON, prefix, err)
	}
	warnLoosened(cmd, res.Rule, res.Loosened)
	if res.Started {
		noticeUnattended(cmd, prefix)
	}
	// The off-profile warning is the whole line on stderr where the whole
	// text is asked for (--full, --json), and one short line in the summary
	// otherwise: a safety notice is shortened, never dropped.
	offProfile := false
	if full || asJSON {
		warnOffProfileWhileAway(cmd, prefix, repoRoot)
	} else {
		offProfile = offProfileWhileAway(repoRoot)
	}
	for i := range res.Passed {
		res.Passed[i].Reason = fsutil.RedactHome(res.Passed[i].Reason)
	}
	res.Next = fsutil.RedactHome(res.Next)
	if res.Start != nil {
		res.Start.Next = fsutil.RedactHome(res.Start.Next)
		res.Start.ForkUnchecked = fsutil.RedactHome(res.Start.ForkUnchecked)
		// What the lane's start warns of is said here as a build says it, and
		// --json carries it too.
		for i := range res.Start.ConnectedWarnings {
			res.Start.ConnectedWarnings[i] = fsutil.RedactHome(res.Start.ConnectedWarnings[i])
		}
		printReviewDiagnostics(cmd.ErrOrStderr(), res.Start.ConnectedWarnings)
	}
	v := drainMoveView{DrainResult: res}
	// The bundle forming is read from the drain's state the move left; a
	// state that cannot be read again leaves the summary without it, said on
	// stderr, since the move itself is made.
	if f, err := loop.ReadDrainForming(repoRoot); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "abcd drain: the bundle forming could not be read: %s\n", termsafe.Sanitize(fsutil.RedactHome(err.Error())))
	} else {
		v.Forming = formingView(f)
	}
	return render(cmd.OutOrStdout(), asJSON, v, func(w io.Writer) {
		if full {
			renderDrainMove(w, v)
			return
		}
		writeSummary(w, drainMoveSummary(v.DrainResult, offProfile, time.Now()), false)
	})
}

// inWorkLine names a drain's lanes in work against its limit and the layer
// that set it, and the person's holds against their ceiling where the move
// could tell them: "1 of 1 lane in work (default); you hold 3 of 10
// reservations (repository)".
func inWorkLine(iw loop.LanesInWork, held *loop.HeldCount) string {
	lane := "lanes"
	if iw.Limit == 1 {
		lane = "lane"
	}
	line := fmt.Sprintf("%d of %d %s in work (%s)", iw.Count, iw.Limit, lane, inWorkSource(iw.Layer))
	if held != nil {
		line += fmt.Sprintf("; you hold %d of %d reservations (%s)", held.Live, held.Limit, termsafe.Sanitize(held.Layer))
	}
	return line
}

// inWorkSource names the layer a drain's limit on lanes in work came from in
// one word.
func inWorkSource(layer string) string {
	switch layer {
	case "repo":
		return "repository"
	case "flag":
		return "--in-work"
	case "drive":
		return "drive"
	}
	return "default"
}

// formingView is a forming bundle as the summary names it: its lead and the
// members judged so far, never null; nil when none forms.
func formingView(f *loop.DrainForming) *drainFormingView {
	if f == nil {
		return nil
	}
	v := &drainFormingView{Lead: f.Lead, Members: make([]string, 0, len(f.Members))}
	for _, m := range f.Members {
		v.Members = append(v.Members, m.Issue)
	}
	return v
}

// drainMoveView is one drain move as the front door shows it: the core's
// result and, read from the drain's state after the move, the bundle the
// drain is forming (spc-2611201455051897 step 4).
type drainMoveView struct {
	loop.DrainResult
	Forming *drainFormingView `json:"forming,omitempty"`
}

// drainFormingView is a forming bundle's lead and the members judged so far.
type drainFormingView struct {
	Lead    string   `json:"lead"`
	Members []string `json:"members"`
}

// renderDrainRun is renderDrainMove for a move forming no bundle.
func renderDrainRun(w io.Writer, res loop.DrainResult) {
	renderDrainMove(w, drainMoveView{DrainResult: res})
}

// renderDrainMove is the whole text of one drain move, which --full asks for
// in place of its summary (drainMoveSummary): the rule, the order,
// the cap and the pace; every lane the drain opened with its outcome, and a
// bundle's lead and members; the bundle forming; every hand-back with its
// route and the record change it made; the rule's flags; and the next move.
// Every runtime string is sanitised.
func renderDrainMove(w io.Writer, v drainMoveView) {
	res := v.DrainResult
	verb := "continues"
	if res.Started {
		verb = "begins"
	}
	fmt.Fprintf(w, "abcd drain: the drain %s; state %s\n", verb, res.State)
	fmt.Fprintf(w, "  rule:  %s, this repository's own record\n", termsafe.Sanitize(res.Rule))
	for _, f := range res.Loosened {
		fmt.Fprintf(w, "  LOOSENED: %s\n", termsafe.Sanitize(f))
	}
	fmt.Fprintf(w, "  order: %s\n", termsafe.Sanitize(res.Order))
	if res.Max == 0 {
		fmt.Fprintln(w, "  cap:   none (--max not given: all)")
	} else {
		fmt.Fprintf(w, "  cap:   --max %d lane(s); %d opened\n", res.Max, len(res.Lanes))
	}
	renderPace(w, res.Pace)
	if res.Start != nil {
		renderBudget(w, res.Start.Checks)
		// A lane's reservation that could not ask the forge whether origin is
		// a fork, or was let through on the fork the repository allows, says
		// so, as reserve does (spc-2610161044461448, step 10).
		if res.Start.ForkUnchecked != "" {
			fmt.Fprintf(w, "  %s\n", termsafe.Sanitize(claim.ForkUncheckedLine(res.Start.ForkUnchecked)))
		}
		if res.Start.ForkAllowed != "" {
			fmt.Fprintf(w, "  %s\n", termsafe.Sanitize(claim.ForkAllowedLine(res.Start.ForkAllowed)))
		}
	}
	fmt.Fprintf(w, "  lanes: %d opened; %s\n", len(res.Lanes), inWorkLine(res.InWork, res.Held))
	for _, l := range res.Lanes {
		line := fmt.Sprintf("    %s  %s  %s", l.Issue, l.RunID, l.Outcome)
		if l.PR > 0 {
			line += fmt.Sprintf(" (pull request #%d)", l.PR)
		}
		if len(l.Bundle) > 0 {
			line += fmt.Sprintf("; a bundle of %d: lead %s, members %s", len(l.Bundle)+1,
				termsafe.Sanitize(l.Issue), termsafe.Sanitize(strings.Join(l.Bundle, ", ")))
		}
		fmt.Fprintln(w, line)
	}
	if res.Judged != nil {
		fmt.Fprintf(w, "  judged: %s\n", termsafe.Sanitize(loop.JudgementSummary(*res.Judged)))
	}
	if len(res.Judgements) > 0 {
		fmt.Fprintf(w, "  host judgements: %d taken, each over the remedy as it stood\n", len(res.Judgements))
	}
	if j := res.Judging; j != nil && j.FencedEnd {
		fmt.Fprintf(w, "  a fenced run ended the judgement on %s with no answer taken: `abcd drain` asks the judge again\n",
			wholeField(summaryFrame(w, false), j.Issue))
	} else if j != nil {
		fmt.Fprintf(w, "  awaiting the host judgement on %s: request %s, answer %s\n",
			termsafe.Sanitize(res.Judging.Issue), termsafe.Sanitize(res.Judging.Request), termsafe.Sanitize(res.Judging.Answer))
	}
	if f := v.Forming; f != nil {
		if len(f.Members) == 0 {
			fmt.Fprintf(w, "  forming: a bundle led by %s, no member yet, its hold kept until its lane opens\n", termsafe.Sanitize(f.Lead))
		} else {
			fmt.Fprintf(w, "  forming: a bundle led by %s, with %s so far, each held until its lane opens\n",
				termsafe.Sanitize(f.Lead), termsafe.Sanitize(strings.Join(f.Members, ", ")))
		}
	}
	if len(res.HandBacks) > 0 {
		fmt.Fprintln(w, "  handed back by their lanes or the host judgement:")
		for _, r := range res.HandBacks {
			fmt.Fprintf(w, "    %s\n", termsafe.Sanitize(loop.DrainSummaryLine(r)))
		}
	}
	if len(res.TakenIn) > 0 {
		fmt.Fprintln(w, "  taken in from the notes a drive kept outside this checkout:")
		for _, r := range res.TakenIn {
			fmt.Fprintf(w, "    %s\n", termsafe.Sanitize(loop.DrainSummaryLine(r)))
		}
	}
	if len(res.Flags) > 0 {
		fmt.Fprintln(w, "  handed back by the rule (flags; written nowhere):")
		for _, r := range res.Flags {
			fmt.Fprintf(w, "    %s\n", termsafe.Sanitize(loop.DrainSummaryLine(r)))
		}
	}
	for _, p := range res.PendingHandBacks {
		fmt.Fprintf(w, "  hand-back pending: %s (%s), routed %s, not yet on origin: %s\n", p.Issue, p.Kind,
			p.At.UTC().Format(time.RFC3339), termsafe.Sanitize(p.Why))
	}
	for _, s := range res.Skips {
		fmt.Fprintf(w, "  held back: %s since %s, the reason given %q\n", termsafe.Sanitize(s.Target), s.At.UTC().Format(time.RFC3339), termsafe.Sanitize(s.Reason))
	}
	for _, p := range res.Passed {
		fmt.Fprintf(w, "  passed: %s (%s): %s\n", p.ID, p.Check, termsafe.Sanitize(p.Reason))
	}
	counts := map[capture.DrainOutcome]int{}
	for _, v := range res.Dispositions {
		counts[v.Outcome]++
	}
	parts := make([]string, 0, len(drainOutcomes))
	for _, o := range drainOutcomes {
		parts = append(parts, fmt.Sprintf("%d %s", counts[o], o))
	}
	fmt.Fprintf(w, "  ledger: %s (`abcd drain --dry-run` lists each)\n", strings.Join(parts, ", "))
	if res.Origin != nil {
		renderDrainOrigin(w, res.Origin, "")
	}
	if wt := res.OriginWait; wt != nil {
		fmt.Fprintf(w, "  origin: waiting (%s) since %s, %d probe(s); next at %s\n", termsafe.Sanitize(wt.Kind),
			wt.Since.UTC().Format(time.RFC3339), wt.Probes, wt.NextProbeAt.UTC().Format(time.RFC3339))
	}
	renderDrainCounts(w, res.Counts)
	if res.NextEligibleAt != nil {
		fmt.Fprintf(w, "  next_eligible_at: %s\n", res.NextEligibleAt.UTC().Format(time.RFC3339))
	}
	if res.WaitingUntil != nil {
		fmt.Fprintf(w, "  waiting_until: %s (%s)\n", res.WaitingUntil.UTC().Format(time.RFC3339), termsafe.Sanitize(res.Waiting))
	}
	switch res.Stopped {
	case loop.DrainStoppedCap:
		fmt.Fprintln(w, "  ended: the cap is reached")
	case loop.DrainStoppedEmpty:
		fmt.Fprintln(w, "  ended: nothing eligible is left")
	case loop.DrainStoppedOutage:
		fmt.Fprintln(w, "  ended: the run gave up on a lost connection")
	case loop.DrainStoppedOrigin:
		fmt.Fprintln(w, "  ended: the drain gave up waiting on origin")
	}
	fmt.Fprintf(w, "next: %s\n", termsafe.Sanitize(res.Next))
}

// renderDrainCounts is the summary's counts (itd-82 scope 8): the lanes by
// outcome and the pull requests they opened, the hand-backs by route, the
// rule's flags, the judgements, the passed issues, and the spend in agent
// runs, named a floor when a lane's run could not be read.
func renderDrainCounts(w io.Writer, c loop.DrainCounts) {
	fmt.Fprintf(w, "  counts: %d lane(s) opened (%d in progress, %d pull request(s) opened, %d handed back); "+
		"hand-backs routed: %d promoted, %d flagged for a decision record, %d flagged with a home; "+
		"%d flagged by the rule; %d host judgement(s); %d passed\n",
		c.LanesOpened, c.InProgress, c.PullRequests, c.LanesHandedBack, c.Promotions, c.DecisionRecords, c.Homes,
		c.RuleFlags, c.Judgements, c.Passed)
	floor := ""
	if len(c.Spend.Unread) > 0 {
		floor = "at least "
	}
	fmt.Fprintf(w, "  spend:  %s%d agent run(s) (%d implementer(s), %d validator(s)) across the drain's lanes, the unit the budget check counts in",
		floor, c.Spend.AgentRuns, c.Spend.Implementers, c.Spend.Validators)
	if floor != "" {
		fmt.Fprintf(w, "; the state of %s could not be read", termsafe.Sanitize(strings.Join(c.Spend.Unread, ", ")))
	}
	fmt.Fprintln(w)
	renderHandBacksByPR(w, c)
}

// renderHandBacksByPR is the hand-backs per pull request the drain opened:
// one line for each pull request, its hand-back count and kinds, none left
// out for having none, then the hand-backs no pull request carries. A drain
// that opened no pull request and routed no hand-back has no lines.
func renderHandBacksByPR(w io.Writer, c loop.DrainCounts) {
	for _, p := range c.HandBacksByPR {
		kinds := ""
		if len(p.Kinds) > 0 {
			kinds = " (" + termsafe.Sanitize(strings.Join(p.Kinds, ", ")) + ")"
		}
		fmt.Fprintf(w, "  pull request #%d, %s: %d hand-back(s)%s\n", p.PR, termsafe.Sanitize(p.Issue), p.HandBacks, kinds)
	}
	if c.HandBacksNoPR > 0 || len(c.HandBacksByPR) > 0 {
		fmt.Fprintf(w, "  no pull request: %d hand-back(s)\n", c.HandBacksNoPR)
	}
}

// isDrainRuleRefusal reports whether err is the rule load refusing: every one
// of drainrule's sentinels.
func isDrainRuleRefusal(err error) bool {
	for _, s := range []error{drainrule.ErrUnrecorded, drainrule.ErrMalformed, drainrule.ErrAmbiguous, drainrule.ErrUnreadable} {
		if errors.Is(err, s) {
			return true
		}
	}
	return false
}

// drainOutcomes is the order the counts line names the dispositions in.
var drainOutcomes = []capture.DrainOutcome{
	capture.DrainEligible, capture.DrainHandBack, capture.DrainIneligible,
	capture.DrainSkipped, capture.DrainUnreadable,
}

// renderDrainPlan is the dry run's text: the rule's record, the order, one
// line per open issue, and the counts. Every runtime string is sanitised.
func renderDrainPlan(w io.Writer, plan capture.DrainPlan) { renderDrainPlanBundled(w, plan, nil) }

// renderDrainPlanBundled is renderDrainPlan with, under each issue that would
// lead a bundle, the members its next lane would take.
func renderDrainPlanBundled(w io.Writer, plan capture.DrainPlan, bundles []loop.DrainBundlePreview) {
	fmt.Fprintf(w, "abcd drain --dry-run: %d open issue(s) classified by field; writes nothing\n", len(plan.Dispositions))
	fmt.Fprintf(w, "  rule:  %s, this repository's own record (which issues need no decision)\n", termsafe.Sanitize(plan.Record))
	if len(plan.Loosened) == 0 {
		fmt.Fprintln(w, "  floors: the rule loosens none of abcd's floors")
	} else {
		fmt.Fprintln(w, "  LOOSENED: this repository's rule lets a drain take what abcd's baseline hands to a person:")
		for _, f := range plan.Loosened {
			fmt.Fprintf(w, "    - %s\n", termsafe.Sanitize(f))
		}
	}
	switch {
	case plan.Anchor != "" && plan.AnchorStale != "":
		fmt.Fprintf(w, "  anchor: %s is stale: an open record is deferred past %s, a release tag this checkout lacks, so every record deferred past a tag it lacks is handed back; `git fetch --tags` and drain again\n",
			termsafe.Sanitize(plan.Anchor), termsafe.Sanitize(plan.AnchorStale))
	case plan.Anchor != "":
		fmt.Fprintf(w, "  anchor: %s (a deferral past it is live)\n", termsafe.Sanitize(plan.Anchor))
	}
	if plan.AnchorUnknown {
		fmt.Fprintln(w, "  anchor: unknown: this checkout holds no release tag (a shallow clone fetches none), so every record carrying a deferral is handed back; `git fetch --tags` and drain again")
	}
	fmt.Fprintf(w, "  order: %s\n", termsafe.Sanitize(plan.Order))
	for _, v := range plan.Dispositions {
		kind := strings.TrimSpace(string(v.Severity) + " " + string(v.Category))
		if kind != "" {
			kind = " (" + kind + ")"
		}
		fmt.Fprintf(w, "  %-10s %s%s — %s\n", v.Outcome, termsafe.Sanitize(v.ID), termsafe.Sanitize(kind), termsafe.Sanitize(v.Reason))
		if i := slices.IndexFunc(bundles, func(b loop.DrainBundlePreview) bool { return b.Lead == v.ID }); i >= 0 {
			fmt.Fprintf(w, "  %-10s its lane would also take %s, one pull request for %d issues\n", "",
				termsafe.Sanitize(strings.Join(bundles[i].Members, ", ")), len(bundles[i].Members)+1)
		}
	}
	counts := make([]string, 0, len(drainOutcomes))
	for _, o := range drainOutcomes {
		counts = append(counts, fmt.Sprintf("%d %s", plan.Counts[o], o))
	}
	fmt.Fprintf(w, "  counts: %s\n", strings.Join(counts, ", "))
	if plan.Counts[capture.DrainEligible] > 0 {
		fmt.Fprintln(w, "  the host judgement over each eligible remedy has not run; it can only hand an issue back")
	}
}

// renderDrainBundles is the dry run's line on bundling: the cap the next move
// bundles under and where it came from, and what may make each bundle
// smaller; nothing under a cap of 1, where every lane takes one issue as
// before.
func renderDrainBundles(w io.Writer, pv loop.DrainPreview) {
	if pv.BundleMaxIgnored != "" {
		fmt.Fprintf(w, "  bundle cap: %s\n", termsafe.Sanitize(pv.BundleMaxIgnored))
	}
	if pv.BundleMax.Value <= 1 {
		return
	}
	fmt.Fprintf(w, "  bundles: drain.bundle_max is %d (%s, %s): a lane takes up to %d issues of one kind in one place",
		pv.BundleMax.Value, termsafe.Sanitize(pv.BundleMax.Layer), termsafe.Sanitize(fsutil.RedactHome(pv.BundleMax.Origin)), pv.BundleMax.Value)
	if len(pv.Bundles) == 0 {
		fmt.Fprintln(w, "; no eligible issue has another of its kind in its place")
		return
	}
	fmt.Fprintf(w, "; %s\n", termsafe.Sanitize(pv.BundleNote))
}

// renderDrainOrigin is the view of origin's default branch a plan was read
// from: the branch and commit, the view's age, the commits this checkout is
// behind, and the issues open here that it has finished; or why there is no
// such view.
func renderDrainOrigin(w io.Writer, o *loop.DrainOrigin, unread string) {
	if o == nil {
		if unread != "" {
			fmt.Fprintf(w, "  origin: %s\n", termsafe.Sanitize(unread))
		}
		return
	}
	age := "at a time nothing here recorded"
	if o.FetchedAt != nil {
		age = fmt.Sprintf("%d minute(s) before, at %s", o.AgeMinutes, o.FetchedAt.UTC().Format(time.RFC3339))
	}
	fmt.Fprintf(w, "  origin: planned from %s at %s, as last fetched %s; this checkout is %d commit(s) behind it\n",
		termsafe.Sanitize(o.Ref), termsafe.Sanitize(shortCommit(o.Commit)), age, o.Behind)
	if len(o.Finished) > 0 {
		fmt.Fprintf(w, "  finished on %s, still open in this checkout: %s\n", termsafe.Sanitize(o.Ref), termsafe.Sanitize(strings.Join(o.Finished, ", ")))
	}
}

// drainSignalContext is the drain's context: the first interrupt or
// termination ends it, and the drain's handler is released as soon as it
// ends, so a second signal takes the default action and stops the process,
// even while a move waits on a network act that does not watch the context.
func drainSignalContext() (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx, stop
}
