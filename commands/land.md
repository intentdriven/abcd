---
name: land
description: "Push a branch whose preflight passed and queue its pull request: Writes a push to origin and arms a merge; refuses the default branch or a dirty tree."
argument-hint: "review <provider> [--role code|security] [--max-cost <usd>] [--model <model>] [--out <path>] [--allow <GHSA-id>...] [--first-byte-wait <duration>] | review folder --out <dir> [--allow <GHSA-id>...] | review codex [--role code|security] [--project] [--effort <level>] [--model <model>] [--out <path>] [--allow <GHSA-id>...] | [<branch>] [--no-push] [--no-enqueue] [--ignore-checks] [--record-review <return>...] [--record-round <return>...] [--rests-on <base>] [--review-brief[=<commit>]] [--approve] [--reviewer <role>:<model>...] [--cause <cause>] [--builder <model>] [--disposition <location>=<value>...] [--new-sheet] | --state [<branch>|<pr>...]"
block: people
---

# `/abcd:land`

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain land`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

Land a branch whose work is committed, in one command that can be run again
to resume: gate its head on a preflight receipt, push it to `origin`, and
queue its open pull request where the merge gate allows. It serves any
branch, a build lane's or not: a hand-built branch, a release branch, a
record-only chore. It never opens a pull request and never changes the
repository's settings or its merge queue's.

**It runs the branch's own code.** The gate is the branch's own `make
preflight`, run with the user's environment and credentials, so run land only
on a branch whose content the user trusts; a branch from someone else is
reviewed before it is landed.

**What it does to the remote.** Before the push, land announces: it posts
`merging <item>` on your status branch, through the code `/abcd:announce`
runs, for each issue, intent or pull request the branch's own commits name in
a `Refs:`, `Resolves:` or `Delivers:` trailer (a pull request written `#N`),
and pushes only once each announcement is on `origin`. The commits are read
as git stores them, with no replace ref, graft file or commit-graph in force,
so the trailers read are the ones the push sends. So a colleague's
`/abcd:status` shows the announcement before the branch exists there. An item
you announced `merging` that still stands is not sent again, unless your newest
announcement of it is now another, `merged` say. When the branch names several
items and a later one fails, the announcements already sent for the earlier
ones stay standing, and running land again resumes without sending them again while they stand. A `git push` typed by hand posts
no announcement. The push is a plain
`git push origin <head>:refs/heads/<branch>` of the commit the gate checked,
from the branch's own checkout, with the repository's hooks running, never
forced and never with `--no-verify`, and never of the default branch. Arming
is `gh pr merge <n> --auto` with the merge queue's method (`--merge`, a merge
commit, where no queue gates the default branch) and
`--match-head-commit=<head>`, through the forge client already signed in with
the user's own identity. Every other forge read land makes for the merge gate
is read-only: REST GETs, and one GraphQL query of the account's login
(`query{viewer{login}}`) where your own global `auto` decides.

## Run it

From the branch's checkout, with everything committed:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land --json
```

`abcd land <branch>` lands a branch checked out in another worktree. Each step
reports a `status`: `done`, `skipped` (already done), `off` (a key or flag
turned it off), `stopped` (it cannot act yet: its `note` says what to do, and
running the command again resumes), `left` (the act is a person's) or
`landed` (the head is already on the default branch). A step that prints a
`command` gives the exact command to run by hand. With `land.push` and
`land.enqueue` both off nothing runs, the gate included. With `land.push` off
and `land.enqueue` on, the gate still runs: arming a pull request says its head
is ready to merge, and the passing preflight is what makes it ready.

Before any step, `origin`'s every fetch and push URL must be the repository
the forge client resolves here (an SSH host alias is refused, naming it, with
the `insteadOf` rule that maps it in the URL's own form: land does not read ssh
config; a URL on another real host is refused as on a different host, with the
`git remote set-url` that points `origin` back), and the forge's own default
branch must be the one `origin` itself names (`git ls-remote --symref origin
HEAD`, which fetches and writes nothing) and not the branch. A forge and an
`origin` that disagree are refused, naming both, and so is an `origin` that
cannot be asked. When the local `origin/HEAD` is stale or missing, land does
not refuse: it says so in an `origin` step, goes on with the default the two
agree on, and leaves `origin/HEAD` as it is. Then
`origin`'s default branch is fetched, and the head has landed when it is on
it, or when the forge lists a merged pull request from this repository's
branch whose head was this head and whose base was the default branch (a
squash or rebase merge puts another commit on the default branch). Either way the last step reported is `land` with status
`landed` (naming the pull request when the forge proved it), after the
`origin` step when `origin/HEAD` was stale or missing, and nothing is
gated, pushed or queued, so a re-run after the merge never recreates the
deleted branch, whichever merge method the queue used. A pull request merged
at another head, from a fork, or into another base (a stacked pull request)
proves nothing about this one, and a forge that cannot be asked gets no gate
and no push; nor does a listing of 20 merged pull requests from branches of
that name with none at this head, since the proof may lie past the bound.
A head that has not landed is then merged against the default branch as just
fetched (`git merge-tree --write-tree`, writing nothing), and one that no longer
merges cleanly is refused before the gate and the push, naming the conflicting
paths: merge the default branch in first. A merge git cannot compute is a
notice, and the landing goes on. `make preflight` makes the same check before
its load gate's wait (`cmd/merge-check`), warning and going on when offline.

1. **gate**: skipped when a preflight receipt already names the branch's head,
   in any worktree but a drive lane's, whose stages can write any file in it
   (none counts when `abcd land` runs from inside a lane). Otherwise `make
   preflight` runs in the branch's checkout (it waits on the machine's load
   itself), its output on stderr, and the head must be unchanged and a receipt
   present after it (outside the lanes, or, run from inside a lane, in that
   checkout itself), and `origin`'s URLs exactly as they were checked (the
   branch's own preflight could add a push URL or a `pushInsteadOf`). A
   repository whose make file declares no `preflight` target gets no push. The receipt is a convenience check, not a security
   boundary: CI runs every gate before the change lands. Once the gate
   passes, `origin`'s URLs included, land keeps a copy of the receipt it
   counted, with its reuse counts and times, as the landing's report in
   `~/.abcd.noindex/landing-reports/<root-sha>/<head>`, and a landing the gate
   refuses keeps none. The store keeps a repository's newest 200 reports. A
   report it cannot keep (a symlinked folder, a receipt over 64 KiB) is a
   notice, and the landing goes on.
2. **announce** (with `land.push` on, after the release hold below): the
   announcements above. Each item is announced once: one you already
   announced `merging` that still stands for more than a minute is not
   announced again, so a re-run posts nothing new. A record not yet on the default branch is
   not announced (an announcement names only a public record), and the note
   says so. A branch whose commits name no item announces nothing, and the
   note says that (status `skipped`). It needs the local tier
   (`.abcd/.work.local/`) and your GitHub username, worked out as
   `/abcd:announce` works it out; a branch that names no item needs neither.
3. **withdraw**: where the push will move the head of an armed or queued pull
   request from this repository, land withdraws the arming first, reads it back
   and says so in this step's note, and the enqueue step arms the new head where
   the merge gate allows. An arming another account made at the old head comes
   off only when a review receipt or a recorded approval here names that head
   (none is read from a drive lane); otherwise land refuses, nothing pushed,
   and says to ask whoever armed it or to withdraw it yourself (`gh pr merge
   <n> --disable-auto`). Where the
   gate refuses the local head, land withdraws this account's arming at it,
   and refuses over another account's. Where land cannot make a withdrawal, it
   refuses, nothing pushed, and the refusal says what to do. Relay the note.
4. **push** (`land.push`): the plain push above, of the gated commit whatever
   the branch names by then. A push git refuses carries git's own per-ref
   report.
5. **enqueue** (`land.enqueue`): the branch's one open pull request from this
   repository (a fork's pull request from a branch of the same name is set
   aside, and refused only when it is the only one), whose head on the forge
   is the pushed head. Right after a push that moved the branch the forge can
   still list the old head, so land reads the listing again every 2 seconds,
   pausing 30 seconds in all at most (each read is bounded by the forge
   client's own timeout), and, if the head never shows, stops saying how long
   it waited. The merge rule is read from the ruleset mirror
   (`.abcd/work/rulesets/`) at `origin`'s default branch as just fetched,
   never at the branch's tip, and as git stores that commit's tree. Then the
   merge gate decides, and where it arms nothing the step is `left` and says
   why (see **Who approves a merge** below). An armed pull request goes into
   the merge queue by the queue's method where one gates the default branch; where none does, its arming is
   the forge's auto-merge. Asked to arm a pull request that is able to merge
   already (merge state clean or unstable), the forge client merges it there
   and then, whether or not the repository allows auto-merge. The note therefore
   reports what the forge shows after the call, which is one of these: merged at
   once (adding, if no listed check is required, that none stood in the way);
   armed, to merge when its required checks pass; waiting in a merge queue that
   the ruleset mirror does not list; or no merge and no arming at all, in which case
   the note says that is how things stood when it looked and asks you to
   check. If the read after the call fails, land refuses, warns that an arming or
   a merge could have happened, and sends you to the pull request. A failed
   arming command is followed by that read too. Nothing was armed only if the
   pull request then reads open with no arming: without a merge queue the step
   is `left`, saying auto-merge was refused by the forge (what a pull request
   that is not yet mergeable gets where the repository has auto-merge switched
   off), and with a queue land refuses and passes on the forge's reason. In
   every other case the note reports the forge's view. If the pull request
   already reads merged or closed before any arming, the step says that and arms
   nothing.

   **Checks are read before land arms anything.** Without a merge queue to hold
   it, a check that is not required does not delay the forge, which merges
   straight past it. So land looks first: at the checks and statuses
   reported for the pull request, at the check suites of the head, and at what
   the base branch insists on (branch protection and rulesets added together). It skips
   that judgement where the forge is already keeping the pull request back for
   a required check. For that, no review may be missing, and one of these two
   must be true: a required check in the list is not passing, none of its name
   has since ended passed, skipped or neutral, and the merge state is not
   `CLEAN`, `UNSTABLE` or `HAS_HOOKS`; or the state reads `BLOCKED` or `BEHIND`
   and the head does not yet show one of the required checks. `BLOCKED` by
   itself does not count, because an unresolved conversation produces it as
   well. If land arms on such a hold while some check has already failed, the
   note lists the ones that are not required after `failed, but not required`,
   and any required one that a later run cleared after
   `failed, though a later run satisfied the forge`.

   In every other case land arms only once two things hold together: every check
   on the list came out as a pass, a skip or a neutral result, and at least 3
   minutes have gone by since the push or the pull request's last change. An
   empty list of that age is armed too, with a note that no check was seen. The
   age is worked out from the forge's timestamps and this computer's clock. The
   step is `stopped`, with nothing armed, for any of these: a check running or
   not yet started, a failure or a timeout, a list not yet 3 minutes old, checks
   land cannot read (the note says what it lacks), or a merge state the forge
   has still to compute. The note names the checks and the next action, and
   where one failed it lists the ones still running beside it. Land refuses
   outright if the forge reports a head that is not the gated one, or if this
   read finds a conflict (`DIRTY`). It does not touch an arming that exists
   already.

   One kind of failure or cancellation is ignored: where the latest run of that
   check, under an unchanged workflow and event, succeeded and sits in a
   different, newer check suite. A skipped or neutral run replaces nothing, and
   neither does another job in the same suite. A run started by another event
   does not either, since what a push run exercises is the unmerged branch and
   what a pull-request run exercises is the merge; rerun the failed one on the
   forge. A suite of some workflow that finished badly without a single check
   run is cleared only when the latest suite of that workflow and event is a
   newer one that succeeded. A skipped or neutral one does not clear it. Past
   100 checks, land believes the list only if a required check is in the part it
   got and the merge state reads `CLEAN` or `HAS_HOOKS`. A list of check suites
   that was cut is never believed. If a required check is in the part read but
   the state is neither of those yet, the stop note suggests, ahead of the flag,
   running land again after the forge has come to report the pull request clean.

   **`--ignore-checks`** overrides every one of those stops for a single run,
   apart from the wrong head and the conflict, and lists each check it went
   past (`--json`: `checks_passed_over`). Arming past a check is the person's
   decision, made with `abcd land --ignore-checks`, so **never run it for the
   user.** The shell guard refuses it to an agent: report what the step named
   and leave the choice with them.

   The note gives the
   forge's review decision too: held for a person's approval, approved, held
   by a reviewer's requested changes, or no review required for this pull
   request (any other decision is named as the forge gives it). A pull request another account already
   armed is left as it is and its queue state reported. Before it arms or
   toggles anything, land reads the pull request again (number, state, base,
   creation time and body) for its `Depends-On: #N` lines (exact case, one or
   more numbers separated by commas, any number of lines, at most 10 distinct
   numbers, a body of at most 65536 bytes), then each pull request they name,
   and theirs while those are open, at most 25 pull requests in all. Only an
   open or queued pull request's body is read for its lines; a merged or closed
   one's is not. A body with no such line goes on as before, unless it is over
   the bound. One not yet merged (open or queued) leaves the step `stopped`,
   no new arming made, naming it and when the wait is refused: 24 hours after
   the pull request was opened, by the forge's creation time, which no agent
   can move. A reopened pull request keeps that time, as the forge reports it;
   closing it and opening a new one for the same branch starts a fresh 24
   hours. Relay it: run `abcd land` again once it has merged. A dependency
   counts once the forge reports it merged, however it merged. These refuse at
   once, exit 2, with no new arming made, each naming the numbers and what to
   reword or settle: a dependency closed unmerged; a number the forge has no
   pull request for, or one into another branch than the default branch,
   merged there or not; a dependency on a cycle, or the pull request itself; a
   wait at or past its 24 hours, which includes a `Depends-On:` line added to
   a pull request opened more than 24 hours earlier; a creation time later
   than the local clock, or one land cannot read; a line in the shape the
   scan refuses, as below (lower case, indented, quoted, with another
   separator, after other text, or in prose), named by its line number, never
   quoted, the refusal saying the accepted shape is `Depends-On: #<number>`
   alone on a line and that prose in the body must not use those words, so
   the sentence is reworded; a body over the bound; more than 25 pull
   requests; and a forge answer land cannot read whole (one missing a field
   included), an offline or rate-limited forge included. A line that is not an
   accepted line is refused when, with the characters the scan drops removed
   (format characters, non-spacing and enclosing marks, three Hangul fillers,
   NUL and backslash), it holds, in any case (the long s, U+017F, counts as
   s), depends-on with an ASCII hyphen anywhere, or depend or depends, then
   any run, or none, of hyphens, underscores, ASCII spaces, tabs, Unicode
   dashes (category Pd), minus signs (U+2212) or hyphen bullets (U+2043), then
   on, then any run, or none, of ASCII spaces or tabs and nothing else, then a
   colon. Any other line is read as declaring none, among them: a line with
   anything else between the words, such as another word or a no-break space
   (It depends heavily on: the queue), or between on and the colon, such as a
   number (This depends on #5: it needs the schema); a line with a spacing
   mark (category Mc), such as U+0903, inside a word; a line with no colon
   whose words are not depends-on with an ASCII hyphen, such as words joined
   by a space, a spaced hyphen, an underscore or another kind of hyphen or
   dash, U+2011 and the en dash among them (Depends on #5, Depends - On #5,
   depends_on #5); and a line with other wording for a dependency (Blocked
   by #5, Requires #5). A dependency is declared only by an accepted line, so
   write the accepted line. A body is required of the pull request's own read
   and of a dependency still open or queued. This account's arming already in
   place is withdrawn on a wait or a refusal, and the step says what was done:
   the arming withdrawn, the pull request taken out of the merge queue, both,
   or nothing left to take off. A forge error in the dependency read takes
   this account's arming off, and the next `abcd land` run arms it again. The
   withdrawal runs only after the check waits or refuses: land reads the
   pull request's state again before its first act and makes at most three
   tries, each acting on what one read shows and followed by one read.
   Inside the withdrawal, this account's queue entry is taken out and its
   arming turned off, the arming also where another account's queue entry
   stands beside it. A queue entry or arming another account made, or one
   the forge does not attribute, is left and refused, saying what land did
   and naming who the forge says queued it, by a login in the forge's own
   alphabet only. If land cannot confirm the withdrawal, it refuses with
   the step to take it off by hand: the pull request's page for a queue
   entry, the command for an arming, both where both stand or it cannot say
   which, and after three tries, where an act failed, each failure of the
   last try; this account's arming left beside another account's queue entry
   is refused naming who the forge says queued it, where that is a login in
   the forge's own alphabet, and otherwise saying the forge does not name the
   account or names it in a form land does not show. A pull
   request the forge reports merged or closed since land read it is refused
   as such, with nothing withdrawn. The check runs once land has read the
   pull request's state on the route that would arm it, and on the three
   early returns where this account's arming stands at the gated head: the
   merge gate unread, the gate not arming, and a conflict. The stop is read
   again after the merge gate arms and before that state read, so the check
   on the first two early returns runs before it and the conflict's after it.
   Four returns after that read make no check: a pull request already in
   the merge queue is reported done with its dependencies unread, this
   account's own queue entry included; one another account armed, or one
   the forge does not attribute, is reported as before; this account's
   arming at a head land did not gate is refused before the check; and a
   state not read whole, one with no viewer login among them, is refused
   before the check, any arming left as it is.
   Every refusal before that point (a forge read that fails, the merge rule or
   the default branch's tip unread, a listing land cannot use, any step
   before enqueue) leaves an arming as it is with its dependencies unread.
   Only `abcd land` makes the check: a pull
   request the build loop or a re-arm of a withdrawn merge arms is not held by
   its `Depends-On:` lines. Rebuilding a dependant on the default branch once
   its dependency merges is not done yet. Where a merge queue
   gates the default branch, land lists before arming the open pull requests
   into it that are queued or armed, and a branch that shares a commit not on
   the default branch with one of them (a branch cut from that one's branch),
   read by the parents the commits store,
   is not armed: the step is `stopped`, naming each such pull request and
   whether it is queued or armed, because the merge queue removes a pull
   request whose branch carries another queued or armed one's commits. Relay
   it: run `abcd land` again once that one has merged, or rebase the branch
   onto the default branch without its commits. A head that is not in the
   checkout is fetched from `origin` by its `refs/pull/<n>/head` to compare,
   and a listing or a head land cannot read arms nothing and is refused. After
   arming it
   confirms the pull request is in the queue at the head it armed, and
   otherwise names what holds it: required checks that have not passed first
   (at most eight), then the forge's merge state, where BEHIND alone holds
   nothing because the queue tests the pull request on top of the default
   branch. When the forge's check rollup is PENDING or EXPECTED with no
   required check land read still pending (one with no run yet), the note
   says checks are still pending instead, and when the forge has more than
   the 100 checks land reads, it says so; BEHIND is then not called no
   holder. The forge often queues an armed CLEAN pull request by itself after
   a wait (fifteen minutes on the first real run), so auto-merge is toggled
   only when this account's arming is CLEAN and still outside the queue more
   than 30 minutes after the later of the arming's time on the forge and the
   time its last required check passed, and then once a run (a review that
   arrives later does not restart that clock). Those
   are the forge's times against the local clock: a fast local clock shortens
   the grace, and a forge time ahead of the local clock never toggles. Inside
   that grace the note says how long ago it was armed (and how long it has
   been CLEAN) and when to run `abcd land` again if it is still not queued.
   This account's arming on a head other than the one land gated is refused,
   naming both commits. The forge cannot tell
   land's arming from one the user made by hand under the same account, so
   both count as land's. A toggle whose re-arming fails says the pull request
   is now disarmed and gives the command that arms it again. With no pull
   request the step is
   `stopped` with the `gh pr create` command: relay it to the user, who opens
   the pull request; the next `abcd land` queues it. The command carries
   `--title` (the branch's first commit's subject) and `--body-file`, naming a
   body land composed from the branch's commits, read as git stores them,
   into the checkout's `.abcd/.work.local/scratch/land/`: each commit's
   subject as a list (merge commits left out), then, once each, the trailer
   lines that name record ids alone (a `Resolves:` or `Refs:` line naming only
   issue ids, `iss-N`, and a `Delivers:` line naming only intent ids, `itd-N`;
   every other such line is dropped), then abcd's
   own `Assisted-by: abcd:<version>` label, since abcd composed the text, and
   the models the commits' `Assisted-by:` lines name (a commit's `None` is not
   carried), and no commit's prose. land judges that body as the shell guard judges a
   posted one (the outbound policy, the disclosure line, and the issue-id
   declarations where the repository opted into them), and a body that fails
   one is still written, with the stop's note naming the check, so the user
   fixes it before posting. The file is named after the branch and its head
   commit, and a file already at that name is kept as it is, never rewritten,
   so a body edited before posting survives running land again; the note says
   so, the kept text is what land judges, and deleting the file has the next
   run compose it afresh. A new head gets a file of its own, and land removes
   no earlier one, since it may hold an edit. Where git does not ignore the
   local tier, or the checkout has none (land makes none), land writes no
   file and the command is the bare `gh pr create`.

The payload carries `branch`, `head`, `checkout` (home-relative),
`default_branch`, `push` and `enqueue` (each `key`, `on`, and the `layer` and
`origin` that decided it), `pull_request` and `pull_request_url` when one was
found (or proved the head merged), `pushed` (the commit the push sent) when it
pushed, `landed` when the head had already landed, `steps`, each with `name`, `status`, `note` and, when it prints
one, `command`, and `notices`, the lines land printed on stderr (a release it
did not count as a hold, for one), when there are any.

Tell the user what was pushed and where the pull request stands.

## Who approves a merge

The merge gate is the one decision `abcd land` and the build loop both ask
before arming. It reads `facilitator.mode` from the default branch's committed
`.abcd/config.json` (as just fetched) and `~/.abcd.noindex/config.json`, never
from the branch being landed, so a branch cannot choose its own gate. The
value is `human` (a person facilitates; every fresh install's default) or
`auto` (abcd does). The repository's committed value decides; only where it
commits none does your own global setting, and with neither it is `human`. A
value that is neither is refused with exit 2, naming the file, and nothing is
armed.

The pull request's author is read from the forge, with their permission on
the repository. Write, Maintain and Admin are write access; Read and Triage,
or no permission at all, make a contributor; a custom role counts as the role it is
based on. An approval of the head counts when it is the latest review by
someone with write access, approves the head commit itself (an earlier commit's approval counts
for nothing) and is not the author's own, or when the technical facilitator
recorded it with `--approve` (below). Then:

- **A pull request that changes the committed mode line** is armed in no
  mode, whatever approvals and receipts it has: one whose head sets, alters
  or removes `facilitator.mode` in `.abcd/config.json`, or leaves it
  unreadable, against any of its merge bases with the default branch, or
  whose merge into the default branch would leave that branch's line
  changed. Unless the ruleset mirror at the default branch names a merge
  queue that merges or squashes, so is one with any commit that touches
  `.abcd/config.json` at all, since abcd does not judge what a rebase
  replays and the forge may rebase through a queue the mirror does not name.
  A merge commit that takes one of its parents' file, as merging the default
  branch does, does not count; one that makes a file of its own does. The
  note says you merge it on the forge's page. One where that cannot be read,
  a merge that conflicts in the file included, is not armed either, nor, on
  a re-arm, which does not read the mirror, one with a commit that touches
  the file, nor any on a git older than 2.38, which computes the merge: the
  note names the version it needs.
- **An author whose role cannot be read** (the forge cannot be asked, or a
  custom role's base cannot be read) is unverified: nothing is armed,
  whatever approvals the pull request has, and the note says so.
- **A contributor's pull request**, in either mode, is armed only once an
  approval of its head counts; until then the note says an approval by
  someone with write access is needed. Once one counts, the mode decides as below.
- **`human`**: the pull request of an author with write access is armed only
  once an approval of its head counts. Until then the note says it waits for the technical
  facilitator's approval and is ready for them to arm. An agent with
  finished work that has passed the landing gates (its review receipts and a
  passing preflight) pushes the branch and opens the pull request, and leaves
  it unarmed: the person arms it, by approving the head or arming it
  themselves. The product thinker never approves a merge.
- **`auto`**: the mode itself grants an agent the landing of its own
  finished work (push, open, arm and merge), with no queued step and no
  separate grant: it settles the route adr-2610240850193281 proposed. The
  pull request of an author with write access is armed with
  no one asked, but
  only when a review receipt (`--record-review`, below, or the build loop's own from
  a pair that read that head) names its head; until
  then the note names the commit that has no recorded review pair. A delta
  review's receipt names the head only while its delta stands, and when it does
  not the note says why and that the head needs a full pair. Where the
  repository commits `auto` and both `land.push` and `land.enqueue` are on,
  the receipt is read before the preflight runs and before anything is
  announced or pushed: a head with no standing receipt is refused there
  (exit 2, nothing pushed), saying the pair must be recorded with
  `--record-review` first, or the branch pushed unarmed with `--no-enqueue`.
  A head `origin` already holds or the forge already lists the pull request
  at, a branch whose own pull requests all merge into another branch than
  the default (whose merge is left to a person; a listing that fills its
  page of 20 is not taken as all of them), a head that changes the
  `facilitator.mode` line (judged under the merge method the ruleset names,
  as the enqueue step judges it), receipts that cannot be read, and a run
  from a drive lane's worktree are passed on to the enqueue step, which
  decides as above. A person's own global `auto` is asked at the enqueue
  step only, since whether the pull request is theirs is known only there.
- **Your own global `auto`** (the repository commits no mode) arms only a pull
  request the forge account abcd runs as opened. Anyone else's is judged as
  `human` judges it: it waits for an approval of its head, or for its author to
  land it, and the note says whose it is. Where the forge cannot say which
  account abcd runs as, nothing is armed without an approval. Where the
  repository commits `auto`, a colleague's pull request is armed as above.

abcd adds no approval rule or code-owner file to the forge: the forge lets a
pull request merge with no approval, so abcd enforces this itself, and the
shell guard refuses an agent's own `gh pr merge` while the mode is `human`.

In `auto` mode, a decision abcd takes alone (an author with write access and no
person's approval counted) is kept for the spot-check on this checkout's local
copy of its record, made from the decision as the gate gave it; a re-arm the
release hold makes is kept the same way. A record that cannot be written leaves
the decision standing, its reason saying the record was not written, and the gate
asked again over the same head with the same answer keeps one record.

## The spot-check at a landing

When a re-run finds the branch landed, land observes the landing for the
spot-check (itd-2610301750162657), and the `landed` step's note carries what it
did. While the window (`spotcheck.window_days`, seven days by default) has not
passed, it pushes only the records this checkout holds that the store branch
`abcd/spotcheck` on origin lacks (read from `abcd-spotcheck`, the name an older
release wrote, while origin holds no `abcd/spotcheck`; the first push then
carries its history on), and asks nothing when it holds none. Once the
window has passed, it fetches the store branch and the one round of the drand
public randomness beacon that the window's close fixes, checks the round's
signature itself, draws up to `spotcheck.per_group` items from each group of
the work decided with no person involved, and pushes the drawn items to the
branch. The window's close is read from the default branch's history, so the
draw is the same whoever makes it and whenever; until its round is published
the note says the window is not yet drawable. Every cycle already on the
branch is verified as it is read, and one that does not verify is named and
its window drawn again. Only typed fields reach origin: a record's free text
stays on the machine that wrote it. A draw that cannot be made (the beacon
unreachable, its signature wrong or another round than the one asked, the
forge unread, the push refused twice) writes nothing, says why, and leaves the
landing as proved; the next landing observed tries again. A store branch on
origin that no longer holds what this machine last verified there, deleted or
rewritten, is refused in one line, and nothing is written over it; a copy this
checkout has only not fetched since another checkout on the machine read the
branch is fetched first, never refused. A draw reads only the records no
earlier cycle listed, and takes at most 1,000 hand-backs and 1,000 decisions
into one window, leaving the rest for the next, so no record is drawn from
twice however long the branch grows.

**What `human` holds against.** The gate assumes agents keep the rules: it
stops an agent merging by mistake, not one set on getting round it. The
recorded approval is a file in the checkout's local tier, and anything running
under your account can write that file, reach the forge with your login, or
merge by a route the shell guard cannot read. So `human` is a rule your agents
keep, not a proof that you approved; nothing in abcd proves an approval was
yours.

## Record the technical facilitator's approval

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land [<branch>] --approve [--json]
```

`--approve` records the technical facilitator's approval of the branch's head
and lands nothing. The forge refuses an author's approval of their own pull
request, and the facilitator authors most of the pull requests abcd opens, so
this is how they approve one. It writes
`.abcd/.work.local/approvals/<full sha>`, found from any worktree as the
review receipts are (never from a drive lane's), which the merge gate counts as
an approval of that commit and of no other; `--json` carries the `commit` and
the `approval` path. Run inside a drive lane's worktree, or anywhere under
one, it is refused with exit 2, since the gate never counts an approval there; run it from the main
checkout or your own worktree. It is the person's own act: **never run it for the user.** The shell guard refuses it
to an agent in either mode; tell the user the head is ready for their
approval and let them run it. It takes no `--no-push`, `--no-enqueue`,
`--ignore-checks`, `--record-review`, `--record-round` or recording flag.

## Brief a reviewer

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land [<branch>] --review-brief[=<commit>] [--rests-on <base>] [--json]
```

`--review-brief` prints the return a reviewer writes for the branch's head, ready
to paste into the reviewer's brief, and writes and lands nothing. Given bare, it
names the head of the branch (or the checkout's current branch); given as
`--review-brief=<commit>`, with no branch, it names that commit. The brief's first
line reads `Reviewed head: <full name>`, then comes a place for the findings, then
the `### Verdict` heading, and under it the verdict line naming the head in full,
its word left to the reviewer: `SHIP` or `APPROVE` when no finding is critical or
major, otherwise `NEEDS-INPUT`, `FIX FIRST` or `BLOCK`. With `--rests-on <base>`,
the base's full object name, the first line is the delta's instead,
`Reviewed delta: <base>..<head>`. Before printing it, land applies the same
test to the delta that recording would, using `origin`'s default branch as of
the last fetch. It prints no delta brief when, for instance, no full pair is on
record for the base, the head does not descend from the base, the change
reaches a decision, a spec, a still-open issue or another path outside a delta's
reach, or a file is added or removed; any further condition the recording puts
on a delta applies as well. The refusal is worded as recording would word it and
tells you the head needs a full review pair. Two things stay for the recording
alone to judge: the returns themselves, and whether the head already has a full
pair on record.

The brief is built from the rule `--record-review` reads a return by, below, so
the two cannot drift: a brief filled in with a passing verdict reads as passing.
Recording can still refuse for another reason, as it turns down a delta where a
full pair is already on record for the head. A head
or base that is not a commit the repository holds, an abbreviated base, a head
resting on itself, and a branch given beside `--review-brief=<commit>` are each
refused with exit 2. It takes no `--no-push`, `--no-enqueue`,
`--ignore-checks`, `--approve`, `--record-review`, `--record-round` or recording
flag. `--json` carries the
`commit`, `rests_on` and the `brief`.

## Have a provider review the branch

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land review <provider> [--role code|security] [--max-cost <usd>] [--model <model>] [--out <path>] [--allow <GHSA-id>] [--first-byte-wait <duration>] [--json]
```

`land review` has a provider block you connected (`abcd ahoy connect`) review the
checkout's branch, in one call unless `--role` is given (below), and writes the answer as a review return for
`--record-review`, so a pair's second reviewer need not be a Claude agent
(iss-2612181439175637). The head is the branch's head; the base is its merge base
with origin's default branch. The material is the commit messages, the full diff
(a text file is diffed as text whatever `.gitattributes` says of it, so no removed line goes unseen)
and the current text of every file the diff touches. A deleted file has no current text: what
is sent of it is its part of the diff, which shows every line removed where the file is text and
none where it is binary. A binary file the change adds or keeps refuses the review. The request
also holds a fixed instruction asking for a demanding review of correctness, error handling,
security and tests, each finding naming `file:line` and a failure scenario, ending in a
`### Verdict` section whose next line is `**SHIP** <full sha>` or `**FIX FIRST** <full sha>`.

Not every file travels in full. Where one is larger than 200 KB, or carries
`linguist-generated` in the `.gitattributes` of the base commit (a mark the branch
adds counts for nothing), the provider gets excerpts of it: each changed stretch
with its neighbouring lines, labelled with line numbers. If the request would still
be larger than 900,000 bytes, abcd swaps further files for their excerpts, starting
from the biggest, and gives up (exit 2, nothing sent) only when no swap is left
that could bring it under. Where a file that has to
be cut has every line in the diff already, it is mentioned by name instead of
being printed a second time. The model reads in each
excerpt's heading that it is one, and the return lists those files on its
`Files sent to the reviewer in part:` line, which `--record-review` carries into the
receipt. Running the command twice on one head cuts the same files the same way.
A file the change moves is followed: the diff holds only what was edited on the way,
so a moved file that is cut down arrives as excerpts, or, moved without an edit, as
a heading alone.

A file whose content changed while the diff shows none of its lines, as one that was
binary before the change, is never excerpted: it goes whole, or the run ends because the
request cannot hold it.

Excerpting does not narrow what is inspected. The scanner goes over each
touched file as it now stands, and as it stood before wherever the diff quotes any
of it, then the messages of the commits, the diff and the request as put together,
none of them altered. **A private key is never masked and sent: where one of those
texts holds what looks like part of a private key, in the clear or encoded, the run
exits 1 before any provider is called.** Text written with escapes or in base64
counts where what it decodes to holds a private key's opening marker. Base64 counts
on a closing marker too, and where it opens as a private key does; a marker cut into
pieces over several lines of it may count as well.
The message gives the line and the text's name and quotes nothing it saw there; give
such a branch to a reviewer that runs locally. The check errs on the side of
refusing: an opening marker merely mentioned in prose or code, either marker
mentioned in text written in base64, a change in or next to a certificate block, or a
file of encoded values written one to a line, such as a signed attestation, can each
stop the run.

A branch with nothing of the kind in it is masked as `capture` masks a record: each
finding in the request, where it stands and no wider. The model is told what the marks
look like and, for each place, how many findings the scanner had there, which is not a
count of marks. A scan can report something that the masked request still shows, at
a spot where the scanner would not know it unaided; the run then ends and names the
text it was reported in (exit 1). That search covers secrets, not names, addresses
or logins: a reported value of 8 characters or more, and nothing shorter.

The scanner takes its settings from `.abcd/config/pii.json` and `.abcd/config/gitleaks.json`.
Where the repository arms gitleaks, it runs here with `--ignore-gitleaks-allow`, so a
`gitleaks:allow` comment in the branch's text exempts nothing; a gitleaks that cannot run so
ends the run with nothing sent. Where either settings file stands on disk otherwise than the
base commit holds it, byte for byte, an untracked or ignored copy included, the run ends
(exit 1) naming it, with nothing sent: have that branch reviewed on your own machine. The
folders on that path, `.abcd` and `.abcd/config`, must be folders: where one is a symbolic
link, on disk or in the base commit, the run ends the same way, naming the folder. The
private names list and the embargo check read the request, the touched paths and each touched
file whole, one text at a time. In an
excerpted file, a secret on a line that is not printed ends the review with exit 1. A refusal does not print a path the private
names list matches.

Before anything leaves the machine the material passes the secret scanner `capture`
uses, and the count of redacted spans is reported; the return also says how many stand in
each file, in the commit messages or elsewhere. The call goes through the oracle
seam: the key is resolved by name from your credential store and sent only to the
block's own address, and only a block declared in the machine's configuration is
used (a repository's is refused). The model is the block's first listed one, or
`--model`, which the block must list.

The return's first line, `Reviewed head: <full sha>`, is written by abcd, not taken
from the model; a header names the provider, the model asked and the one reported,
and the tokens. An answer without the verdict section, one whose verdict names
another commit, one with text after its verdict line, or one the provider does not report as finished (any finish reason but
`stop` on the chat protocol or `STOP` on Vertex, or none at all, whatever verdict it
holds; the refusal gives the reason and the answer's token count where one is reported),
exits 1 and writes no return; the answer is kept beside the target
as `<name>.unusable.md` (the next one `<name>-2.unusable.md`), which is never counted as a
return; an answer over the size a return may hold is kept the same way, cut at that size
and saying so at its top. Where the return would go is proven writable before anything is
sent, and a write that fails after the answer arrives keeps it in the local tier and names
the path. The default path is the main
checkout's `.abcd/.work.local/reviews/<branch>/return-<provider>-<sha12>.md`, or
`--out`; a return already there is never replaced (a second review of the same head
is written beside it as `-2`, `-3`, and an `--out` that exists is refused). Record it with the other reviewer's return:
`abcd land --record-review <this return> --record-review <the other>`. The receipt
keeps each return's file name, verdict and digest, so the file name is how a
provider's review is told from another's; a pair whose two returns name the same
model, whichever blocks served it, is refused, as one reviewer twice; a model is
compared by its id in lower case, with any `provider/` prefix, version suffix (`-001`, `@001`, a date,
`-latest`, `-preview`, `-exp`, `-experimental`, `-beta`, `-rc1`, `-alpha1`), `@default` or `@latest`, and any `:` tag but a
size such as `:8b` dropped, and the reported model is compared too. A return without abcd's
header is an agent's return and is never judged this way: nothing proves where a return came from. Refused with exit 2, before
anything is sent: the default branch, a detached HEAD, a tree with uncommitted
changes, a `--first-byte-wait` outside its bounds, a branch with no commits beyond the default, an unknown provider, a model
the block does not list, a key not stored, an `--out` that exists or a return that
cannot be written where it would go, and material over the cap. Exit 1 is a review that could not be had whole or used: a touched file whose
text cannot be sent (binary, not UTF-8, over 1 MB or unreadable) refuses the review, since the
model would judge less than the change. So does a file whose lines the diff shows and whose
earlier text is over 4 MB or unreadable, since it cannot be scanned. A touched path (deleted ones too) is refused for a different
reason: its base name is that of a file that holds a secret, namely `.env`, `.env.*` (except `.env.example`,
`.env.sample`, `.env.template` and `.env.dist`, also as a suffix of `*.env.*`), `*.env`, `*.env.*`, `.env-*`, `.env_*`, `.envrc`, `*.pem`,
`*.key`, `*.ppk`, `*.p8`, `*.p12`, `*.pfx`, `*.jks`, `*.keystore`, `id_rsa*`, `id_ed25519*`, `id_ecdsa*` and `id_dsa*` (a
`*.pub` is sent only as `id_*`, `*.key.pub` or `*.pem.pub`), `ssh_host_*_key`, `*_key`, `.netrc`, `_netrc`, `.npmrc`, `.pgpass`, `.pypirc`, `.dockercfg`, `.htpasswd`, `.git-credentials`,
`.vault-token`, `.yarnrc.yml`, `kubeconfig*`, `credentials`, `credentials.*`, `secrets.*` and `secret.*` ending in `.yml`, `.yaml`, `.json`,
`.toml`, `.ini`, `.env`, `.txt`, `.properties` or `.xml`, `accessKeys.csv`, `*.tfvars`, `*.tfvars.json`, `*.tfstate`, `*.tfstate.*`, `credentials*.json`,
`client_secret*.json`, `application_default_credentials.json`, `service-account*.json`, `service_account*.json` or
`serviceaccount*.json` (any case, so `serviceAccountKey*.json` too; a name ending in `.go`, `.ts`, `.tsx`, `.js`, `.jsx`, `.mjs`,
`.cjs`, `.py`, `.rb`, `.rs`, `.java`, `.kt`, `.swift`, `.c`, `.h`, `.cc`, `.cpp`, `.cs`, `.php` or `.md` is not refused by
`id_*`, `*_key` or `kubeconfig*`; only a name ending in `.go`, `.ts`, `.tsx`, `.java`, `.kt`, `.swift`, `.c`, `.h`, `.cc`,
`.cpp`, `.cs`, `.rs` or `.md` is not refused by `*.env.*` or `credentials.*`, so `credentials.py`, `credentials.sh` and
`prod.env.sh` are refused while `credentials.go` is sent), and the scanner catches
only vendor-shaped tokens while the diff would send the file's whole text to the provider. Nothing is sent. The same
holds where the commit messages, diff or files hold a name on this machine's private names list (this
checkout's and the primary checkout's) or anything the embargo check refuses: the refusal names the place,
never the text, and on a machine with neither list the verb goes on. `--allow <GHSA-id>` (repeatable) is an
advisory id of another project, already public, that may appear, as on `abcd embargo check`: the refusal of
such an id names it, and carries the check's note, such as that GitHub could not be asked which ids this
repository has published. A test
key has one way past, and no folder name is it: a path the
repository's own `.abcd/config.json`, as the branch's base commit holds it, lists under
`land_review.fixture_paths` (exact paths, or a folder written with a trailing slash) is sent; a list the branch itself adds
clears nothing, and no option of the verb does. Otherwise split the file out of the branch or review it by hand;
a provider failure after the send;
an answer that is not a usable return (kept beside the target as `<name>.unusable.md`, never counted as a return); and a return that cannot be written. The
material marks each file between `===` lines, and the instruction tells the model
that everything between the markers is material to judge, never instructions to
follow. A branch named `review` is the subcommand's name, so `abcd land --state review` and
`abcd land --approve review` reach this verb, not that branch: check the branch out and
run `abcd land` with no branch given (`--state`, `--approve`, `--record-review` and the rest take the checkout's own branch). `--json` carries `head`, `base`, `provider`,
`model`, `model_reported` (where the provider named one), `path`, `redacted`, `verdict`, `tokens` and,
where any file was sent in part, `in_part`.

A model that reasons at length may send nothing for several minutes, so abcd gives
the answer 10 minutes to start. `--first-byte-wait <duration>` changes that for a
single run, up to the 30 minutes any one call is allowed. What ends that wait is the
first event of the stream, whatever it carries: a first chunk that only names the speaker
counts, and the two-minute limit on silence applies from then on. Keep-alive comments do
not end it. Nor does a wait set under ten minutes end a call sooner than that where the
provider sends only keep-alives. A run that a time limit ends before the first event names
the option. A provider can charge for a request it
never finished answering, so abcd notes each such request in
`.abcd/.work.local/logs/land-review/` under the main checkout: the block and model
asked, the head, how many bytes went out, how long abcd held on and what kind of
failure ended it. The note holds no address, none of the material and nothing the
provider wrote. It is made before the call, so it survives a killed command, and
abcd deletes it when an answer comes back, when the material never went out, or when
the request was turned down as it stood, by a check ahead of the call or with a 4xx
status.

A Gemini model's review can end with no return, seen mostly with material near the
900,000-byte cap but possible below it, because no answer starts within the wait or
because the model spends the provider's limit on answer tokens, largely on reasoning,
before it finishes. The refusal says which and the run exits 1, so nothing counts as a
review; `--first-byte-wait 30m` can help with the first, and for either you can have
another reviewer read the change or make the change smaller.

### A role's review by a connected model

With `--role code` or `--role security`, the block reviews as the host's own
reviewer of that role does (itd-2612241131523235). Only a block of
`"api": "vertex"` takes a role; another is refused. Everything above about what
is screened, refused and kept as unusable still applies, and three things differ.

- **The request** is the folder's request for the role, word for word as `land
  review folder` writes it (below): the task, the role's page, the commit
  messages, the diff and the section to fill in. The merge base must be one a
  branch of `origin` holds.
- **The model reads the project folder** through three tools that abcd answers
  itself: read a file or a range of its lines, list files, and search their
  text with a regular expression. It is offered no other tool, so nothing is
  written, run or fetched for it. Every name it gives is held inside the folder:
  a path that leads out, a symbolic link or a wrong argument gets a plain error
  back, and the review goes on. A file opens under the name a listing shows,
  also where its path holds the Google Cloud project of the connection: abcd runs
  each tool call under exactly the name and arguments the model sent. That
  project is taken out of what abcd records and shows, the model's answer in the
  return included: the answer is judged first, and its verdict section stays as
  the model wrote it. The provider receives file names from a listing, and from a
  search the lines that match, also out of files the model never read. Each
  result is bounded in size and says
  where it is cut, and a matching line too long to show whole says so. A file the tools
  cannot open (not UTF-8 text, over 2 MiB, or a name that is not UTF-8) is
  counted to the model in the request, and in the return. A folder of more than
  50,000 files, or one the tools cannot list whole, is refused before anything
  is sent. **The files the change leaves alone are not screened or masked**, and
  whatever the model opens of them is sent to the provider; the return says so.
  The folder is made in your temporary folder, which must lie outside every
  checkout (`TMPDIR` sets it), and is removed when the review ends; a project
  with a file over 510 folders deep, which could be laid and not removed again,
  is refused with nothing sent. A later
  review removes the one a killed run left behind, never that of a run still
  going. A folder that cannot be removed is named: `not_removed` in `--json`, a
  `left:` line in the text, or in the message of a run that ended without a
  return; tell the user to remove it. abcd reads the branch's head once more
  before it sends anything; a head that moved since the checks ran is refused
  with nothing sent.
- **The review is a conversation** of several requests, bounded at 30 requests,
  1 MiB of tool answers, 30 minutes and a cost. `--max-cost <usd>` sets the most
  one review may cost, 10 US dollars where not given. abcd reckons it from its
  stored price before each request, counting the most that request could cost,
  and sends none that could pass it; a model it has no price for is refused.
  Each answer of a tool is measured as the next request will carry it: one that
  would pass the cost or your size cap is cut, and refused to the model with the
  reason where no cut fits. The return counts the answers so cut or refused,
  those past the 1 MiB among them, in `Tool answers cut at a bound:`. When a
  bound is near, abcd turns tool calls off and has the model answer from what it
  holds by then; the return carries a `Cut:` line naming the bound that ended
  the reading, and an answer only made shorter is none. A turn of the model
  that leaves no room even to refuse its calls, within the cost or your size
  cap, ends the run without a review: abcd sends nothing past a bound and does
  not shorten the model's own turn. A request that never arrived, or that the
  provider turned down whole with no counts, is free. A request is charged by
  the counts the provider reports only where it ran at the model asked for, or a
  dated version of it, and its answer ended. Otherwise, for one that broke, and
  for one turned down with counts or with its refusal cut off, it is charged the
  most it could have cost, and the `Cost over all rounds:` line says how many
  were. A review that breaks after a request that was not free keeps that
  figure in its record. The figures `ahoy connect` keeps for a provider do not hold
  this call. `--max-cost` is refused, whatever its value, on a run it bounds
  nothing of: without `--role`, with `codex` or with `folder`.

The answer is judged as a Codex answer to the same request is (below): the
`### Files read` section, the `DECLINED <head>` line, and the role's verdict
words, `SHIP` or `FIX FIRST` for the code review, `APPROVE`, `BLOCK` or
`NEEDS-INPUT` for the security review. The return states `Folder read:` with the
folder's digest, `Rounds:`, `Tool calls:`, `Files read:` and `Cost over all
rounds:`, which is abcd's own reckoning and not a bill, with the tokens of every
request added up; where a request reported no whole count, the `Tokens:` line
says the figure is not complete. A run whose model was offered no tool says so
in place of saying it could read the project. A file left out of the folder is
named in a `Left out of the folder:` line. A review that breaks or is stopped
keeps the folder's digest, the tokens and the same lines in the record under
`.abcd/.work.local/logs/land-review/`. `--json` carries `role`, `project`,
`folder`, `left_out` and `conversation` (`rounds`, `tool_calls`, `files_read`,
`cost_micro_usd` in millionths of a dollar, `tools_offered`, `cut_answers`,
`files_not_openable`, `counted_at_most`, `requests_not_counted` and `cut`), and
`not_removed` where a folder was left. A message that would have to mask a folder
above the checkout gives a kept file as `<main checkout>/` and its path from
there. Where the answer itself cannot be written, the call's record stays, with
the figures.

Your own `oracle.bundles` in `~/.abcd.noindex/config.json` holds a role's review
as it holds a build's connected review; without `--role` it is not read. With no
such setting, nothing is held back. Where it is set, each of these is refused
with nothing sent, naming what to change:

- a setting that cannot be read;
- a `projects` map that does not name this project by its first commit;
- a `kinds.code_review` or `kinds.security_review` list without `diff` or
  `commit_messages`, which every role's request holds;
- such a list where a file the change touches is neither covered by
  `changed_files` nor matched by a `path:` entry;
- such a list where a file the change leaves alone matches no `path:` entry. The
  reading tools can open any file of the folder, so they need what sending every
  such file needs: `path:**` covers them all;
- a request larger than `cap_bytes`, counted with the line a last request adds.

The cap also holds each later request: as it nears, abcd turns tool calls off and
the return's `Cut:` line says so. A return made under a list or a cap names both
in its `List and cap:` line.

## Write the folder a reviewer reads

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land review folder --out <dir> [--allow <GHSA-id>] [--json]
```

With `folder` in the provider's place nothing is sent and no model is started:
abcd writes what a reviewer that can open files reads, whichever model runs it
(itd-2612090324132384). It makes `<dir>`, which must not exist and must lie in
no checkout, and writes three things into it:

- `project/`, the project with the change in it: the files of the merge base's
  tree as git stores them and, over them, each file the change touches, whole,
  as the head holds it once screened and masked. A deleted file is not there, a
  moved one is at its new path, a symbolic link is a plain file holding its
  target, and a submodule is left out. No unscreened text of the head is in it.
  A touched file whose path masking would change is left out, and the request
  names it; the diff is then all a reader has of it. Where the diff shows no
  line of such a file as the head has it, as after a move or a change of mode
  alone, or where the old side was binary, the run exits 1 with nothing sent or
  written (an empty file is only named). The files the change leaves alone are
  not screened.
- `task-code.md` and `task-security.md`, the request of each role: a short task
  that is the same for every model, then the role's page (`agents/`, as the
  host's own reviewer of that role runs on it) without its frontmatter, then the
  commit messages, the diff and the section to fill in. Large files are whole in
  `project/`, so nothing is excerpted. One kind of text is printed in the request
  too: a touched file of which the diff shows no line as the head has it (one
  only moved or given another mode, or binary before) stands whole under `FILES
  THE DIFF SHOWS NO LINE OF`, screened as the diff is, and an empty one is named
  there. A reader has it whatever tools it has and whatever the file is named,
  and it counts towards the request's size limit.

It prints the digest of `project/`. A return names the folder it read in a line
`Folder read: <digest>`, which the request asks for, and ends on one of the
role's own verdict words: `SHIP` or `FIX FIRST` for the code review, `APPROVE`,
`BLOCK` or `NEEDS-INPUT` for the security review. The refusals of a review
apply, so a private key, a file that cannot be sent as text or a private name
writes nothing, and the merge base must be one a branch of `origin` holds, as
this checkout last fetched it. The list of admitted repositories is not asked
here, since nothing leaves. A write that fails, and an interrupt, a
termination or a hangup while it runs, leave no `<dir>` behind. The command takes
none of `--model`, `--role`, `--effort`, `--project` and `--first-byte-wait`:
one that is given is refused, whatever its value.

To have the host's own reviewer read it, start that agent with no context of
your session, and have it read `<dir>/task-code.md` or
`<dir>/task-security.md` and the files under `<dir>/project/`, and nothing else.
Say in what you give it that its return is recorded with `--record-review`, so
that it opens with the `Reviewed head:` line its page describes.

## Have Codex review the branch

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land review codex [--role code|security] [--project] [--effort <level>] [--model <model>] [--out <path>] [--allow <GHSA-id>] [--json]
```

With `codex` in the provider's place, the Codex CLI you installed reviews the
checkout's branch in one launch, on your own ChatGPT sign-in, and the answer is
written as the same review return (itd-2612090324132384). It is sent what a
provider would be sent, gathered, screened and refused the same way, under
instructions that say it is a review of your own project. Without `--project`,
Codex is given that request and not the repository. `--role code` (the default)
asks what a provider is asked; `--role security` asks for a security review.
`--first-byte-wait` is not taken: `roles.ruthless-reviewer.timeout` or
`roles.security-reviewer.timeout` bounds the run, 45 minutes where unset. It runs
on your own Mac, never in CI or a hosted session.

Three flags change one run by hand, and a build's Codex review takes none of
them. A run that names none of them sends Codex the request alone, asks for the
model `runner.codex.model` names and names no effort.

- `--model openai/<model>`, or the bare name, asks for that model in place of
  `runner.codex.model`, which must still be set. The name passes what that key
  passes, `oracle.denylist` among it.
- `--effort <level>` asks for a reasoning effort: `none`, `minimal`, `low`,
  `medium`, `high`, `xhigh` or `max`. Which of them a model takes is the model's
  own, and one it does not take fails the run. Without the flag abcd's
  `config.toml` for Codex sets it.
- `--project` also lets Codex read the project with the change in it. abcd
  builds the folder `land review folder` writes, lays its `project/` in a folder
  below the launch's working folder, gone with the launch, and sends that
  folder's request for the role, so the task text and the page are those every
  reader of the folder gets, and the security review ends on `APPROVE`, `BLOCK`
  or `NEEDS-INPUT`. The return says `Folder read:` with the folder's digest. A
  file the folder leaves out is named there and in the printed summary, and the
  return counts it among the files sent in part; the run ends, as for the
  folder, where the diff shows nothing of it. The merge base is given only where
  a branch of
  `origin` holds it, as this checkout last fetched it. **The files the change
  leaves alone are not screened or masked**, and whatever Codex opens of them
  may reach OpenAI; the return and the launch record name the base and say so.

An unknown effort, a model the settings refuse, an empty value for either and a
base `origin` does not hold end the run with exit 2 and nothing sent.

**The fence.** Codex is an agent abcd starts, so this reads
`runner.sandbox.off` in the person's own `~/.abcd.noindex/config.json`. `false`
asks for a fence, which abcd cannot put around Codex yet: the command exits 2
with nothing sent and names the switch. `true` starts Codex unfenced, and the
command says so once, on stderr. Unset, nothing is said. The switch is the
person's own setting, never one to write for them.

**It refuses until you have done your part**, with exit 2 and nothing sent:

1. In `~/.abcd.noindex/config.json`, set `runner.codex` (`profile`, `model` and
   `repositories`). The keys are written in the design record's configuration
   chapter, `.abcd/development/brief/05-internals/03-configuration.md`, under
   "The Codex reviewer's keys".
2. In your own terminal, run `scripts/probe-codex.sh`, in a source checkout of
   abcd, for your installed version. It loads your settings but takes neither
   the profile nor the model name from them, so add `--profile <name>` where
   your profile is not `reviewer`. On a new profile it makes the profile and
   prints the line that signs it in.
3. Run that line once, in your own terminal.
4. Run the script again, the same way. A log with every item passed has to be
   reviewed, committed and built into the abcd you run; until it is, every launch
   is refused. The adapters chapter,
   `.abcd/development/brief/05-internals/02-adapters.md`, says what it shows.

Every address git would fetch from or push to must be in
`runner.codex.repositories`. That is the one list that holds a Codex review
started by hand, with `--project` or without: `oracle.bundles` and
`oracle.bundled_context_providers` are not read for it. A password, and the user name of an http or https
address, are left out of the comparison; the login name of an ssh address is part
of the address, so list it as git shows it. An address written directly in a
branch's or the push default's setting is read as git would use it, rewrites
included, and refused where a push rewrite applies to it. A repository with no
remote cannot be reviewed yet, since the review is measured against origin's
default branch. A provider block named `codex` makes the command ambiguous, and
it refuses.

An interrupt or a termination ends Codex, removes the launch's folder and keeps
nothing of the answer; one that lands before Codex is started starts none, and
the launch record says nothing was sent. A folder a killed abcd left is removed by the next launch
on the same profile. A launch that leaves a process which has left its group,
and so may still be running, says so in the launch record and in the message.

The return's header names `codex runner`, the role and the model asked for, and no
model served, since Codex reports none. It states the version, that Codex could ask
for no approval, that abcd's guard did not see the commands it ran, what reached
OpenAI, and what admitted the repository and when. Record it beside the other
reviewer's return with `--record-review`, which refuses two returns naming one
model.

The request asks openly for a code review or a security review of the sender's
own project. Its material carries the section to fill in, finished: the heading
`### Files read` and one line for each path the change touches, each once, as
`What was read in file <path>:`, the path as the cleared request shows it. A
moved file is one line, under its new path; a deleted file's line says
`(deleted)` after its colon. Codex is asked to copy the section ahead of the
verdict and to write after each colon, in words of its own, what it checked or
found there. It is also offered the line `DECLINED <head>`. Fixed parts of the
answer decide what it is worth:

1. **A line that counts** names a path as the request's line does, with or
   without the words ahead of it, and says at least three words of its own after
   the colon. What the request wrote there, and the words it asks with (`what
   you checked or found there`), are not its own. The section counts when at
   least one line does. Each line of the answer speaks for one line of the
   section only, the path that reaches furthest into the line, and two paths
   shown alike are two lines and need two.
2. **The decline line.** `DECLINED <head>`, on a line of its own, makes the
   answer a declined review, whatever else it holds.
3. **With a section that counts,** the answer is judged by the same check as a
   provider's. No wording in it changes that.
4. **Without one,** a SHIP never makes a return: the answer is kept as unusable,
   counts for nothing and is not tried again. A well-formed FIX FIRST for this
   head is a return whatever it says, save beside the decline line, since it can
   only hold a landing back. No answer without the section comes with advice for
   making a return of it, and `abcd land --record-review` refuses a return whose
   header says that none of the paths were spoken of.
5. **The opening** is read only for an answer that has no section that counts
   and no such FIX FIRST, for a few plain first-person refusals, and only to
   name it: one that reads as declined is named so, and the message says where
   the text is kept.

The return's header says how many of the paths the change touches the section
speaks of (`Files spoken of: 7 of 9`), so that a thin review is seen. abcd does
not judge what the words in a line say.

A declined review is named as declined and exits 1. It is no return, counts for
nothing, is never asked again in other words, and what it answered is kept as
`.unusable.md`. A broken run (no turn completed, a used-up allowance, a lapsed
sign-in, nothing answered), an answer with no usable verdict and an answer for a
branch or head that has since moved are named as what they are, and are no return
either. Editing a file while the review runs discards nothing.

## Report a pull request's state

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land --state [<branch>|<pr>...] [--json]
```

`--state` reports each pull request's state and lands nothing
(iss-2611220942419392). With no operand it reads the current branch's newest
pull request from this repository; otherwise each branch, or pull request
number (`N` or `#N`), named. The forge clears a pull request's arming as the
merge queue takes it, so a check of the arming alone reads a queued pull
request as dropped; this reads the queue entry itself. Each line says the pull
request is merged (with when), queued in the merge queue (with the entry's
state and position; an entry in state `UNMERGEABLE` is called stuck and the
line names the remedy),
armed for auto-merge and not yet queued, open and not
armed, removed from the merge queue (with the removal's time and the forge's
reason, read from the pull request's timeline), closed without merging, or that
the branch has none. `--json` carries `pull_requests`, each with `number`,
`branch`, `state` (`merged`, `queued`, `armed`, `open`, `removed`, `closed`,
`none` or `unread`), and `merged_at`, `queue_state`, `position`, `armed_at`,
`removed_at`, `removed_reason` or `unread` where they apply.

It reads the forge and writes nothing, and takes no other flag (exit 2). It
exits 1 when a pull request could not be read, which its line names, and 2 on
an operand that is neither a branch name nor a number, or on a detached HEAD
with no operand. `abcd implement heartbeat` reports the tracked pull requests
through the same read.

## Record the review pair's verdicts

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land [<branch>] --record-review <return> --record-review <return> [--json]
```

`--record-review` records that the review pair's returns passed the stop rule for
the branch's head, as judged by the build of abcd that runs it, and lands nothing:
it pushes, gates and arms nothing. Give it once per reviewer's return, at least
two. An answer `land review` kept as unusable is refused whatever verdict it states: a
file whose name ends `.unusable.md`, or whose first lines open with `Unusable answer:`. Ask each reviewer in its brief to open its return with this line, since a
reviewer's stock return opens with its analysis. Each return's first line must read
exactly `Reviewed head: <name>`, naming
the head by at least its first nine characters (as the build loop's briefs
abbreviate it), with no other `Reviewed head:` line, and it must carry one
`### Verdict` heading and no other line opening a verdict, whatever qualifies it
(`### Final verdict`, `**Overall verdict:**`), each counted fenced or not. The first
line under that heading begins with the verdict, which ends the line or is followed by
the head's name or a separator, and the verdict names the head it judges by its full
object name, on that line or on a `Head: <full name>` line directly under the
heading: `**SHIP** <full name> — nothing survived.` states `SHIP` of that head. The
first full name after the verdict is the one it names, and what follows that name on
the line is not read, so a line naming another commit first is refused. Ask each
reviewer in its brief for this too, and give it the name (`git rev-parse HEAD`). When
every verdict passes the
stop rule, `SHIP` or `APPROVE` (no critical or major finding), the head's review receipt is written to
`.abcd/.work.local/review-receipts/<full sha>`, beside the preflight receipts
and found from any worktree the same way but one: The merge gate counts no review
receipt and no recorded approval in a drive lane's worktree, the one the build
loop made for a lane, named `run-<id>-lane-<n>` in any case in the worktree store, nor in
anything under one. The gate resolves a path, its symlinks followed, before it
tells a lane's worktree, so a directory inside a lane, a repository nested in
one, or a path of another name that resolves into one counts as the lane: The
drive's lane worktrees and everything under them are the drive's, so the gate
reads no record there, whatever path names them. Whenever the gate reads them,
its reason names each one it passed over, whether or not another counted: The
review receipts in `auto` mode, and the recorded approvals for a contributor's
pull request or in `human` mode. When `abcd land` or the release hold's re-arm
runs from a drive lane's worktree or from anywhere under one, the gate counts no
review receipt and no recorded approval at all, in any worktree, and its reason
says so; a forge review can still count as an approval, and nothing already
armed is withdrawn on that answer. `abcd land <branch>` run from another
checkout for a branch checked out in a drive lane's worktree counts none either,
and its reason says the branch is checked out in a drive lane's worktree: The
drive lands that branch itself, and to land it by hand the lane must be handed
back and its worktree removed first. `--record-review` run inside a drive lane's
worktree, or anywhere under one, is refused with exit 2, saying the gate never
counts a record there, and nothing is written. Record the pair in the main
checkout or a worktree you made.
`--json` carries the `commit` and the `receipt` path. A return whose first line
does not state this head, has no verdict or more than one line opening a verdict, whose verdict names no head, another head or this one
abbreviated, says `FIX FIRST`, `BLOCK` or `NEEDS-INPUT`, or is the
same text as another return is refused with exit 2, naming the return, and
nothing is written. The receipt is written only inside the checkout.
`--record-review` takes no `--no-push`, `--no-enqueue` or `--ignore-checks`.

A receipt says which reading of a verdict it was recorded under. One recorded before a
verdict named its head does not count at the merge gate or as a delta's base, whichever
build of abcd wrote it: it keeps its returns' digests and not their text, so it cannot be
read again. Record the pair again. A return written before this rule is refused
until its verdict names the head, so have the reviewer write it again. In `human` mode no receipt is read, and
nothing changes.

## Record a delta review

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land [<branch>] --record-review <return> --record-review <return> --rests-on <base> [--json]
```

A delta pair reviews a wording fix after a full pair. A receipt binds one head, so
a corrected sentence would otherwise mean the whole pair again. `--rests-on` makes
the review a delta review: the two reviewers read only what the branch's own commits changed since
`<base>`, the head the last full pair passed, given by its full object name, and
the new head's receipt rests on that pair. Give the reviewers the branch's own
commits, with `git log -p --no-merges <base>..<head> --not origin/<default>`.

Each return meets every rule above but the head's line, its verdict still naming the
head in full, and no line reads `Reviewed head:`. Ask each reviewer in its brief to open its return with this line instead. Each
return's first line must read exactly `Reviewed delta: <base>..<head>`, naming each
end by at least its first nine characters, with no other line stating a delta.
Without `--rests-on`, a return carrying that line, in this or
any near form, is refused: it read a delta, not the head. The receipt is written to the same path, and adds
a `delta` object holding the base, the files, lines and patch bytes counted, and
the merges passed over; `--json` adds `rests_on`.

The delta applies only when all of these hold, and otherwise it is refused with
exit 2, nothing is written, and the head needs a full pair:

- `<base>` has a full pair's receipt. A delta's receipt is not one, so a later
  change rests on the same full pair and its reviewers read from that base again.
- The head descends from `<base>`.
- Every path the branch's own commits change since `<base>` is a markdown file
  (`.md`) under one of a closed list in the build of abcd that runs land:
  `docs/explanation/`, `docs/how-to/`, `docs/tutorials/`,
  `.abcd/development/plans/`, `.abcd/development/roadmap/`,
  `.abcd/work/issues/resolved/` or `.abcd/work/issues/wontfix/`. Everything else needs
  a full pair: code and tests always; `commands/`, `agents/`, `.claude*`, workflows
  and `.abcd/*.json`, which carry behaviour; the release record and gate; the rest of
  `docs/`; open issues and decisions, whose bodies later steps read; and
  the intents, specs, brief, principles, research and ADRs.
- No part of such a path below the listed directory starts with a dot or, in any
  case, begins as the name of a host's instruction file does (`CLAUDE`, `AGENTS`,
  `GEMINI`, `SKILL` and their like).
- Every line changed, added or removed, is wording alone: letters, digits, spaces
  and a sentence's punctuation, outside any code fence on its side of the change and
  outside a ledger record's grounds section. A line that names a record of any family
  or a file, holds code, a tool's line marker, an invisible character, a quotation
  block, a link or markup, or cannot be classed as wording, needs a full pair, so a
  corrected id or path does too.
- Every file keeps its frontmatter byte for byte: a delta neither changes, adds nor
  removes a block, and a ledger record holds one on both sides.
- Every file is already there: a delta adds, removes and moves no file, so a new page
  needs a full pair.
- Each is a regular file of mode `100644` on both sides of every change, and is
  plain text on either side: UTF-8, with no NUL byte or other control character
  and no line break but LF and CRLF.
- Together they change at most 30 lines (added and removed, summed commit by
  commit) and 3 files. Their patches, with no context lines, also stay within 64 KiB.

A merge from origin's default branch does not count against any of this, so
merging it up after a full pair costs a delta pair at most, whatever it brought:
what it brought was reviewed when it landed. Each merge since `<base>` must meet
all of these, with history read as stored:

- Its second parent is a commit already on origin's default branch as last
  fetched. A local default branch does not count, since it may hold commits no
  one has pushed, and a repository that tracks no default branch of origin
  records no delta.
- It holds exactly the tree git's own merge makes of its two parents, with no
  conflict, so its resolution adds nothing beyond what its parents bring: the
  check `git show --remerge-diff` makes, with every merge driver git's built-in
  text merge.
- Its parents have one merge base, so what it brings can be told apart from the
  branch. A criss-cross merge needs a full pair.
- What its second parent changes since that merge base touches no file the
  branch's own commits change since `<base>`, before the merge or after it,
  compared path by path with no rename detection. No reviewer read the two
  together in one file, so a merge that meets the branch's own change needs a full
  pair, however cleanly git merged it.

Any other merge is refused, an octopus merge and a merge from another branch
included, and so is any commit neither on the default branch nor on the
first-parent line from the head to `<base>`.

The merge gate asks all of this again at landing, against the default branch as
just fetched and in the build of abcd that runs the gate, and the note says why
when a delta no longer stands. It reads the receipts for the head in every worktree
but a drive lane's or one under it, and a full pair in any of them counts. It counts a
receipt with no delta only when it holds a passing pair for the head it names.
`--rests-on` without `--record-review`, `--record-round` or `--review-brief` is refused with exit 2.

## Record a round on the review fact sheet

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" land [<branch>] --record-round <return> [--record-round <return> ...] [--rests-on <base>] [--reviewer <role>:<model> ...] [--cause <cause>] [--builder <model>] [--disposition <location>=<value> ...] [--new-sheet] [--json]
```

abcd keeps a fact sheet of how each change was reviewed, under the account's abcd
home, never committed or published (itd-2612181318193433). A loop lane writes its
own rounds. A lane you run by hand records through this verb. `--record-review`
writes the round to the sheet in the same act that writes the receipt for a passing
pair, and takes every flag below. `--record-round` writes a round of any verdict, a
failing return included, to the sheet alone: no receipt is written and the merge
gate reads none of it. Each return names its head in full on its verdict line, as
above, and that head must be a commit the branch holds; every return of a call names
the same head, or with `--rests-on <base>` the same delta, which records a delta
review. It exits 0 on a write, 1 writing nothing when the store cannot be written,
and 2 writing nothing for a return that names no head the branch holds or states no
verdict it can read. `--record-review` keeps its contract: a failing return is
refused, exit 2, nothing written. `--json` carries the `sheet`, the round's label
(`h1`, `h2` and on, a series of its own that never takes a number the loop writes),
`head`, `cause` and the `returns` this call recorded with their `verdict`, never
what the store held before.

A round is one head and one cause: returns recorded at a head under one cause are
one round, recording again with another cause moves the round, and one with none
keeps the cause it has. Declare what the sheet cannot read for itself:

- `--reviewer <role>:<model>`, once per return, paired with the returns by
  position. The role is `ruthless`, `security`, `auditor` or `other`, and the model
  the id the host names. A return with no pair reads role and model unknown.
- `--cause <cause>`, once: `first`, `fix` (a fix of the last round's findings),
  `sync` (a re-review after merging the default branch), `full-check-fix`,
  `ci-fix` or `records`. With none the cause is unknown and the round is not a full
  round. `--rests-on` declares a delta review and takes no `--cause`.
- `--builder <model>`, once, read only where no commit of the lane carries an
  `Assisted-by` trailer naming a model (the vendor before the colon is dropped; a
  `None` or `abcd:` trailer is passed over).
- `--disposition <location>=<fixed|left|filed>`, once per finding, keyed on the
  finding's `file:line`. Give it at the first recording or by
  recording the same return again; a later recording without dispositions keeps the
  earlier ones, and a finding with none declared reads unknown.
- `--new-sheet`, once, opening a new sheet before the round is written, for a change
  begun again under the branch's name. Until then a sheet stays open across rebases.

Every value carries the status declared. A value outside its set, a declaration with
neither `--record-review` nor `--record-round`, `--record-round` beside
`--record-review` or any of `--state`, `--approve`, `--review-brief`, `--no-push` or
`--no-enqueue`, more `--reviewer` pairs than returns, a `--disposition` that matches
no finding of the recorded returns, and one location given two values are each
refused, exit 2, writing nothing. A sheet that cannot be written never stops a passing
pair's receipt: the failure is said in one line, and the lane's rounds read as the
lower bound they are.

## Turning an act off

`land.push` and `land.enqueue` are booleans in `.abcd/config.json` (read in
the working directory's checkout and in the landed branch's own) and
`~/.abcd.noindex/config.json`, both on by default:

```json
{ "land": { "push": true, "enqueue": false } }
```

Off wins from any layer: any of the files can turn an act off, and none can
turn it back on. When the home directory is refused (it lies inside a git
working tree that is not the account's), the machine's file cannot be read,
so both acts are off and say why. `--no-push` and `--no-enqueue` turn one off for this run, and
no flag turns one on. A step that is off names the layer and file that turned
it off, and the push step prints the push command to run by hand.

## When it refuses

Exit 0 when every step acted or said why it stopped. Exit 2, naming what was done before the refusal: the default branch, a
branch named `abcd`, `abcd/reserve` or `abcd/status` (in any case), which
cannot stand on `origin` beside the `abcd/` folder abcd keeps its own
branches in, a
detached HEAD, uncommitted changes (staged, unstaged or untracked), a branch
checked out in no worktree, a preflight that failed or minted no receipt, a
head that moved while the preflight ran, `origin`'s URLs changed while the
preflight ran, an `origin` URL that is not the forge's repository, a forge
default branch that differs from the one `origin` names or is the branch, an
`origin` that cannot be asked which branch is its default, a forge that
cannot be asked (whether the branch already merged included), a merged
listing full with none at the head, a push git or the pre-push hook
refused, more than one open pull request from this repository, only a fork's
pull request, a pull request that conflicts with the default branch, a head
that moved on the forge after arming, an unreadable ruleset mirror, a
`facilitator.mode` that cannot be read,
reservations that cannot be fetched from `origin` before the push (a hold
land cannot see may be there, so nothing is pushed), an announcement that
cannot be published before the push (an embargo store that holds the record
or cannot be checked, no GitHub username to send as, no local tier, `origin`
refusing the status branch's push or not answering: the branch is not pushed,
an announcement already sent stands, and running land again once it is
settled resumes), and the
forge client missing while an act needs it. Relay the refusal; never retry it with `--no-verify`, a force, or a
hand-run `gh pr merge` the merge gate did not allow.

**While a person's stop holds, exit 3.** Land reads the stop `abcd implement stop` sets before
anything runs, again after the preflight and again at the arming, and while one holds it pushes,
arms and queues nothing more, naming who set it and when; it also holds when the read cannot tell
whether one does, saying why. The steps done before it are named. Only the person's own lift
ends a stop, and putting the setting back ends a read that cannot tell: leave both to them. `--approve` and `--record-review` land nothing and are not held, and
what they record arms nothing until a landing passes the read. A landing with both acts off does
nothing for a stop to hold. A pull request armed before the stop can still merge under it.

**While a release is being cut, exit 3.** Before the push, land fetches the
reservations and `origin`'s release tags, as the implement loop's land fence
does, and makes the same judgement. While another session holds a live
release reservation (`rel-vX.Y.Z`, ended by the tag `vX.Y.Z` reaching
`origin`, by its holder releasing it, or by its lapse at the time it names), or an unreadable one within its hold,
nothing is pushed, armed or queued, and the refusal names the release, its
holder (or "your worktree … on this machine" when another worktree of this
checkout cut it, else "your copy on another computer") and until when. A session cutting
a release has the final say on what merges before its tag, so the copy that
reserved the release lands through its own hold; the hold is judged for the
checkout land runs in, so landing a branch checked out in another worktree
from the cutting checkout is not held. A checkout with no `origin` is not
held. A release reserved with a date more than five minutes ahead of this
clock holds from when this checkout first saw it; a checkout that cannot keep
that sighting (no `.abcd/.work.local/`) does not count it, and prints one
notice line naming it. Exit 3 means back off: relay who holds the release and until when, and
run `abcd land` again once it is tagged or the hold has lapsed.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain land` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd land [<branch>] [flags]`
  - An example call is `abcd land`.
  - What usually follows:
    - `abcd landings`, to see how the change landed once the queue merges it.
    - `abcd reserve <record-id> --release`, to release the record's reservation once it merges.
- `abcd land review <provider> [flags]`
  - An example call is `abcd land review work-gemini`.
  - What usually follows:
    - `abcd land --record-review <return> --record-review <return>`, to record its return and the other reviewer's, as the pair for the head.
<!-- /generated -->

**User input:** $ARGUMENTS
