# `/abcd:status` — Read Everyone's Status on the Shared Remote

`/abcd:status` is the people's view of what everyone else is doing on the
project (itd-2609151838312703, spc-2610150728396006 step 3, decision 21 of the
intent): the announcements every session posted with `/abcd:announce`, on this
computer, under a colleague's account on another computer or in a hosted cloud
session, then who holds which reservation and each release being cut. It is a
person's verb, listed in the records group. Its text is a summary in the
CLI's output style, a short warning per thing not read and one fact per count;
the full listing lists the announcements and reservations. The same announcements reach a
running session through the prompt hook, once each, from disk alone (below).

## Sub-verbs

> _Machine-checked (`surface_coverage`, spc-27): each row records the verb's
> adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a
> non-assessment verb) and its existence (`shipped` / `staged`). The existence
> fact is verified against the committed command-tree snapshot in both
> directions. The bucket cell is checked for membership of the closed adr-40
> vocabulary only: the snapshot carries no bucket field, so a bucket that is
> wrong but legal passes, and that cell stays a review-grain claim._

| Verb | Bucket | Status |
|---|---|---|

## What it reads

The verb reads the remote once. It lists the status branches on `origin`
(`git ls-remote origin refs/heads/abcd/status/* refs/heads/abcd-status/*`,
the second the name an older release wrote, read until a later release drops
it, a name held under both counted once), then fetches, in one
command, the reservations with `origin`'s release tags, the first 500 status
branches whose names are holder ids or GitHub usernames in lower case (the
names status branches had before the holder id, iss-2610290809526033), in
`origin`'s order,
each by its own refspec, and `origin`'s default branch, and stamps when in the
local tier. Such branches past the 500 are counted and not fetched. A branch under
`abcd/status/` (or `abcd-status/`) by any other name is never fetched: two names that differ only
in case make every fetch fail on a case-insensitive filesystem, and the
no-deletion ruleset would keep the bad branch for ever (decision 10), so such
names are counted as doubtful, never shown: a pusher chose each, and agents
read both outputs. The per-branch refspecs travel on `git fetch --stdin`, which needs git 2.29
or later, so
no number of branches passes the argument limit, and before the fetch every
tracking ref under the namespace that is not among the names it fetches is
deleted, since named refspecs prune nothing: a branch deleted on `origin`
leaves nothing to read. Then it asks the forge, through `gh api`
(the repository's activity record, `GET /repos/{owner}/{repo}/activity`, one
call per status branch named by a username), who pushed each standing
announcement it has not asked about before (C17). A branch named by a holder id
names no account the forge's record could match, so it is not asked about and
its senders stay claimed. A push's record names the tip it left, so every
first-parent commit after the tip it moved from takes the same pusher, at
most the walk's limit per push, and a push made by an app judges no commit,
leaving its sender claimed; when it is the newest push to the tip held here,
the record has reached that tip, and once a record read in full has judged a
commit it is not asked about again. One fetch asks about
at most ten branches, the one waiting longest first, and a branch asked goes
behind every branch still waiting, so each is asked within a bounded number
of fetches. It pushes nothing.

## The latest scheduled verdict

A workflow a schedule runs on the default branch can stay red with no session
told, since no merge reads it (iss-2611050035192370). The alert's purpose is that
it does not go silent while the workflow is red, and does not read like green when
nothing is known.

**Asking.** A fetch that succeeded also asks the forge, through `gh api`
(`GET /repos/{owner}/{repo}/actions/workflows/{file}/runs`, on `origin`'s default
branch with no status filter, 30 to a page, once for the `schedule` event and once
for `workflow_dispatch`, read together newest by when each was created, never by
when it last changed, which a re-run moves), within five seconds, and then, within
five more, for the jobs of the newest run that completed and of older ones under
two days old while none reached a macOS verdict, at most four
(`GET /repos/{owner}/{repo}/actions/runs/{id}/jobs`, each its latest attempt), for
the runs of the one workflow the repository names as `status.scheduled_workflow`;
the Keeping paragraph below says why both. A
dispatched run on the default branch is the same full run as the schedule's, and a
release cut dispatches one because the forge can start a schedule hours late
(iss-2612021227080192), so both count, and a dispatched red is named as
dispatched. A list of jobs that is not all of the run's, or that does not come in
time, leaves the runs' answer kept without them, and `abcd status` says the jobs
were not read. A session may never run the verb, so the prompt hook
also starts the same ask in a detached process when the answer is missing or an
hour old, at most once in 15 minutes; the hook itself never touches the network and
spends no more of its deadline than starting a process, and it starts none when its
deadline is near. The core asks through a lookup its front door hands it, as it asks
who pushed, and the forge is the adapter (invariant 2).

**Keeping.** What the runs say is kept in the machine's store,
`~/.abcd.noindex/scheduled-runs/<root-sha>/`, one file per origin and workflow, since
a fork shares its upstream's root commit and not its runs and one workflow's answer
says nothing of another's. Each run named keeps the event that started it and the
commit it ran on. The macOS reading is kept beside that answer in a file of its
own, which a release that predates it never writes, so the installed release's
prompt hook rewriting the answer cannot erase it. The runs are asked for whatever
their status, since a run whose failed jobs are re-run is in progress again under
the time it was first created and a list of completed runs leaves it out until the
re-run ends; the verdict is read from the runs that completed, and a run newer than
all of them that is still going is kept beside it, so the reading waits for it.
The jobs are asked of the newest run that completed and then of each older one
under two days old while none has reached a macOS verdict, at most four, on the
jobs question's own five seconds, so a red behind a later run whose shard lost its
runner is read even by a machine that never asked while it was the newest. Of the
jobs it keeps only counts: how many ran on a macOS runner (a label beginning
`macos`, in any case), and how many of those passed, failed on their runner
(`failure` or `timed_out`), were cancelled on their runner, or ended without a
runner ever taking them (GitHub could not give one, or the run was cancelled
first); a job skipped or neutral reached no verdict and is none of these. A
refresh that read the same run as it last ended but not its jobs carries the
counts kept for it forward. It keeps too the latest run whose macOS jobs refused
and the runs after it whose macOS jobs all passed, the oldest three of them, so a
red is not forgotten when a later run reaches no macOS verdict, and a green off
`HEAD`'s line cannot bring back a red a green on it answered. Three is what the
file holds with every field at the longest its check admits (a run's page at 256
characters, a SHA-256 commit), since the file is read back only up to 4 KiB; the
oldest are the ones kept because the default branch only grows, so a `HEAD` that
holds a later green's commit holds every earlier one's too. A refresh whose reading
would not read back, past that size or otherwise, keeps the reading it found and
says so, rather than writing one that reads as none. When the jobs of an earlier
run it went back for could not be read, the reading names that run, and `abcd
status` and the cut say a red behind the latest run is not known. A refresh carries
these forward from the reading it finds however it is dated, since one that ended
while this one was asking is dated after the clock `abcd status` read before it
asked; whether a reading is dated ahead is the cut's question. `launch` reads it
as the macOS suite's latest verdict (`04-launch.md`, § 1). Every checkout of the
repository reads it. A failed attempt
keeps its time and a fixed class of reason beside it, never the forge's words, because
the background refresh's stderr goes nowhere and this is how a prompt learns of it.

**Reading.** `failure`, `timed_out` and `startup_failure` are a red verdict and
`success` a green one; every other conclusion is no verdict and is read back past,
so a cancelled night over a red leaves it red, and only a green replaces it. A latest
run with no verdict has a line of its own naming it and the last verdict, and is not
called a failure: a job past its `timeout-minutes` arrives as `cancelled`, so silence
could hide a real fault. A green is silent while it is recent, and past three days, or
three of the workflow's own cycles (the median gap between the scheduled runs read, a
dispatched run keeping no cycle) when that is
longer, one line says no verdict has been reached, so a weekly workflow is not called
overdue between its runs. A green that a person dispatched is measured from the
schedule's own last run instead, so a dispatch before each cut never hides a
schedule that has stopped. The state reads as unknown, naming the last successful ask
and the last verdict kept, once a due refresh has failed; when a refresh started over a
minute ago has kept nothing and the answer is six hours past due, as when the process
died; when it was asked for more than two days ago or is dated ahead of now; and when it is
missing, names another workflow or does not read back. An answer that only aged through
an idle night says nothing, since saying so each morning would teach people to skip the
line: the first prompt starts the refresh and the next carries what it found. The age is
of the last successful ask and not of the run, so a nightly's start slipping by hours moves
nothing. Each stale answer has one line per session. A due refresh whose stamp cannot be kept, from a full disk, a changed mode, or a link or a folder another account can write in the store's path, starts nothing and adds one line to the block, where a green would otherwise say nothing for up to two days: the background refresh could not be started and its stamp could not be kept, with the reason in fixed words chosen by its class and never the error's own text, which goes to stderr, home-redacted, for the operator. No stamp starts the cooldown, so that line repeats on every due prompt while the store stays unwritable (iss-2611051719396028). The age is of the asking, so a fresh answer that the last verdict failed a
week ago is still named, with its age. A failure to ask (no `gh`, no login, an origin on
another forge, no answer inside the five seconds) is said by the verb in one line,
changes no exit, and leaves what was kept as it was.

**Off, and what is trusted.** The key is read from the `.abcd/config.json` at the tip
of `origin`'s default branch as last fetched, never a working tree, so another branch
can neither switch the alert off nor point it elsewhere, and only `origin/HEAD` says
which branch that is, so a branch that happens to be called `main` says nothing of it.
Naming no workflow differs from not being able to tell: the tip is listed first, with
its size and no blob read, so a config that cannot be read here, as in a partial clone
that does not hold it, or that is over 1 MiB, says the state is unknown. With no
`origin/HEAD`, which is every repository started locally and pushed, a checkout whose own
config names a workflow is told how to set it, and any other reads as off, since a line
in every such repository would say nothing to most of them; in such a checkout a branch
whose config drops the key does read as off. A repository that names no workflow is off: nothing is asked, kept, read or said, so every managed repository,
whatever its workflow is called, and one with none, reads alike. A value that is not a
plain file name of at most 64 characters ending `.yml` or `.yaml` is said by the verb
and at the prompt, in words that do not repeat it, and never reaches the forge. A kept
answer reaches an agent's reading, so its URL is held on read to the same shape as on
arrival, a run's page on the forge, and its conclusion to the forge's own words; an
answer that fails either reads as unknown. The default branch's name is free text from
`origin`: one outside letters, digits, `.`, `_`, `/` and `-`, or past 64 characters, is
neither asked about nor kept, and every line says "the default branch" and names
nothing.

## The intake

One intake serves the verb and the prompt hook. It walks each status branch
from where this checkout last read it (the bounded history walk of step 1),
reads every commit the walk added that this checkout has not read before, at
most 100 in one intake, in one batch of two `git cat-file` commands per
branch, each through the announcement's own validator, and keeps in `.abcd/.work.local/status/` the announcement's
validated fields and when this checkout first fetched it. What it keeps there
is written without a flush to stable storage: losing it costs only a read
made again, and a flood of new announcements then fits the prompt hook's
deadline.
A branch holding more new commits than the intake has left to take in is not
marked read at its tip, and is kept with the turn it was left at. The next
intake walks every branch left unread before any other, the one left first
first; a branch walked and left again goes behind every branch already
waiting, and one left without a walk keeps its turn, so no branch waits
behind more than the branches left before it. A branch already left, cut
short by the cap or left without a walk, takes half its share, rounded down,
from its newest unread commits and the rest from its oldest, and is marked read at the newest commit beneath which every
commit is read, so every unread commit is read within a bounded number of
intakes while the commits above the mark stay within the walk's limit of
1,000. Once more than that lies above the mark, the walk reads only the
newest 1,000 and the mark passes what lies beneath them unread; the branch is
then shown as doubtful, since more was added than one read covers.
The commit's raw text is never kept and never shown. An announcement stands
for the life it was sent with from that first fetch, not by the sender's
clock (C9); one whose own expiry passed more than an hour before the first
fetch is history a first read brought in, and is not counted anew.

A sender is shown as verified when the forge's record of who pushed names the
branch's owner, as doubtful when it names someone else, and as claimed when
the forge was not asked or cannot say: the native default, with the forge
lookup the adapter (invariant 2). These are doubtful, each with its reason,
while every other branch is still read (C11): an announcement whose sender is
not its branch's owner; a commit that does not read as an announcement, such
as one that changes a file, shown only by its branch and the reason; a branch
that moved back or was rewritten, passed a merge, gained more than one read
covers since it was last read here, or holds more than one read covers at its
first read here ("continuity not verified"); and a branch
whose name is neither a holder id nor a lower-case username, counted and never
named. A branch that gained more new commits than one intake takes in is not
doubtful: it is counted as not read yet and left for the next intake, as the
intake above says.

## A release whose catalogue pin is owed

In a repository that publishes a plugin archive, the catalogue moves to a new
release on a change of its own after the tag (`04-launch.md`, *The pinned plugin
archive*), and a cut called done at the tag leaves every install and update on
the previous release with nothing in the repository saying so
(iss-2612222305158750). Both facts are on disk in any checkout that has fetched,
so the view compares them at `origin/HEAD` and touches no network: the newest
release `CHANGELOG.md` dates there whose tag this checkout holds (among its own tags and those `abcd status` last
fetched), and the release whose archive the catalogue there names for the plugin
`.claude-plugin/plugin.json` names. The files are read only where `origin/HEAD`
points at a branch of `origin`: unset, or left pointing at a branch that is gone,
it says nothing, though a tag of that name, or a branch `HEAD` on `origin`, would
answer for it. While the first is later, one line names both releases and says how
to move the catalogue. The changelog says what a release is and the tag that it
was cut, so a stray tag raises no line that no command could clear, and no history
is walked to place one. The line is built from the parsed version numbers alone,
never a file's or a ref's text. It is quiet where the version-location contract
does not declare `publishes_plugin_archive`, where the catalogue names no
release's archive or one at or past the release, and where a file does not read:
the release gate judges a wrong pin (`04-launch.md`), and this only says one is
missing. A release withdrawn after its tag was fetched still reads as owed until a
later one is pinned.

At the prompt it is read last, on at most a third of what is left of the read's
deadline, so a slow repository loses this line and leaves the rest of that time to
drawing the holds and announcements beside it; a line it had no time for is not
marked shown, and the next prompt reads it again.

## What it shows

The text form lists the announcements newest first, by when this checkout
first fetched each, then by the time it carries, each by the line the prompt
hook shows it by, `h_0123456789abcdef0123456789abcdef (claimed): merging #1012, for 30 min`
(the full id, here an invented one; a sender
named by a username, on a branch made before the holder id, shows as
`@maya (verified): …`), with the time sent; then each doubtful branch; then the
scheduled workflow's lines, each on its own line: A red verdict, a latest run
that reached no verdict, an overdue green or an unknown state (a red and a
doubt beside it, such as a later run that reached none, show two), and the
line saying this fetch's ask failed when it did; nothing on a recent green;
then the line of a release whose catalogue pin is owed;
then the reservations block `/abcd:peers`
lists, release holds, a live drain lane's stage and each holder's hand-backs
from the last day included, each by the line the land fence counts it by;
then the line that an announcement informs and grants nothing. A failed fetch
lists the status as last fetched, with its age and a line per namespace saying
it is unread since then and why ("status unread since 09:12 UTC: <reason>"),
and an empty list is said ("none standing") only after a fetch that
succeeded (C10). The JSON document carries `status_view`, `announcements`,
`doubtful`, `unread`, the counts `unread_names`, `branches_not_read`,
`branches_left_to_read` and `announcements_not_read`, `grants`, and the
reservations block's own fields, with `senders_unchecked`, `not_dropped`,
`local_tier_missing`, `read_error`, `scheduled_failure` (the red verdict's
workflow, branch, conclusion, URL, end, age and the runs since that reached none),
`scheduled_doubt` (`ended_without_verdict`, `no_verdict`, `unknown` or
`invalid_name`, with its line), `scheduled_unread`
(why this fetch's ask could not be read), `pin_owed` (the release tagged, the one
the catalogue names, and the line), `holder_ids_refused` (the class of the
guarded read's refusal of the declared ids' file) and `holder_id_refused`
(the class of the refusal of the reader's own holder id) when each has
something to say.

## The prompt hook's block

The prompt hook appends a `## STATUS` block to the text it injects
when this checkout holds something it has not shown: a failed fetch per
namespace, a release being cut ("release v0.16.0 being cut by
h_0123456789abcdef0123456789abcdef (claimed): merges are held; the hold lapses
at <time> unless the cut renews it", C8, a holder id not the reader's marked
claimed), each release cut that lapsed within the last
week ("release v0.16.0: the cut by h_0123456789abcdef0123456789abcdef (claimed) lapsed
at …; no merge is held", iss-2610241107191205), a red, overdue or unknown scheduled
workflow from the machine's store (once per run in each session, so every new session
is told, and a failure the next night is new to all; like the rest of the block, this
needs the local tier that keeps what was shown, so a checkout without one, a bare
`git worktree add` among them, shows none of it), a release whose catalogue pin is
owed (once in each session while it stands), then the newest
announcement per item, then the doubts,
at most two one by one and otherwise one line that sums them up and always
keeps its place, at most ten lines in all, then a count of the rest and the
command that lists them all (C18). Each line is shown once, kept by commit or by what it says, save the line that a due refresh's stamp could not be kept, which repeats on every due prompt while the store stays unwritable, and the
block is dated by the last stamped fetch ("as of the last fetch 4 minutes
ago", C12) and ends with the line that an announcement grants nothing (C6). It
reads only the local tier and touches no network, and the read runs under a
deadline inside the hook's one-second budget: when the deadline passes first,
the block says the status is unavailable rather than show nothing, and the
prompt is never held. A checkout with no remote named `origin`, or without its
local tier, shows nothing. The block is emitted on the rules loader's error
path too: the two share the hook, and a `rules.json` that will not load does
not switch the status off.

## Exits

Exit 0 when the fetch succeeded and what it fetched was read, and in a
checkout with no remote named `origin`; exit 1 when the fetch failed, when
what it fetched could not be read, or in a checkout with `origin` but without
its local tier, the failure named on stderr; exit 2 outside a git checkout or
with an operand.

## Where this sits

- The intent and its decisions: itd-2609151838312703; the design record:
  spc-2610150728396006.
- The writer: [`38-announce.md`](38-announce.md); the reservations block and
  the release hold: [`37-reserve.md`](37-reserve.md).
- The plugin surface: `commands/status.md`.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd status`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--list` | bool |

<!-- surface-appendix:end -->
