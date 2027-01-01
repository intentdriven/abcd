# `/abcd:land` — Land a Branch Whose Preflight Passed

`/abcd:land` is one landing path for any branch whose work is committed, not
only a build lane's: it gates the branch's head on a preflight receipt, pushes
the branch to `origin`, and queues its open pull request where the merge gate
allows (iss-2610150524235929, iss-2610150524246898, and the queue confirmation
of iss-2610090642376032 for this verb). Before it, a branch landed outside the
implement loop was pushed only if someone remembered to, and ready pull
requests reached the merge queue one at a time. It is listed in the
person's records group beside `build`, and its page is on a person's `/abcd:` menu.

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
| `review` | review | shipped |

## The steps

A landing takes at most one operand, the branch, and lands the checkout's
current branch without one, and is refused on the default branch, on a
detached HEAD and on a tree with uncommitted changes. A named branch is landed from the worktree that
has it checked out, because the preflight runs in the branch's own checkout.
Every step is idempotent, so running the verb again resumes where it stopped.
A person's stop is read before anything runs, again after the preflight and again at the
arming, and holds the landing at any of the three (see Exits).
The preflight is the branch's own `make preflight`, run with the person's
environment and credentials, so the verb is for branches whose content the
person trusts. With `land.push` and `land.enqueue` both off nothing runs. With
`land.push` off and `land.enqueue` on the gate still runs, by design: arming a
pull request says its head is ready to merge, and readiness is the gate.

The state report lands nothing (iss-2611220942419392): it takes any number of
operands, each a branch or a pull request number, or none for the current
branch, and says of each pull request whether it is merged and when, queued in
the merge queue with the entry's state and position, armed and not yet queued,
open and not armed, removed from the queue with the removal's time and the
forge's reason from the pull request's timeline, closed, or absent. The forge
clears a pull request's arming as the queue takes it, so a reader of the arming
alone takes a queued pull request for a dropped one; the report reads the queue
entry itself. It is one listing to resolve a branch and one GraphQL read for
each pull request (`landing.PRStates`), every field pinned in
`internal/ghcontract`, and it writes nothing. A pull request it cannot read is
reported so, never left out, and exits 1. The implement verb's heartbeat
([`27-implement.md`](27-implement.md)) reads its tracked pull requests through
the same primitive.

Before the steps, the origin and the forge's default branch are checked (see
the trust boundaries), and then `origin`'s default branch is fetched. A head
already on it has landed (the implement loop's own ancestor check,
`landing.Landed`). A squash or rebase merge leaves no such ancestry, so when
the ancestor check says no the forge is asked for a merged pull request from
this repository's branch whose head was the head and whose base was the
default branch (the landing package's merged-pull-request check); one there has landed too. Either way the verb ends with one `land` step,
status `landed` (naming the pull request the forge listed), after an `origin`
step when the local `origin/HEAD` was stale or missing, gating, pushing
and queueing nothing, so a re-run after the merge never recreates the branch
the merge deleted, whichever method the queue merged by. A pull request merged
at another head, from another repository, or into another base (a stacked
pull request, whose work is not on the default branch) proves nothing, and a
forge that cannot be asked is a refusal: no gate and no push. So is a listing
its bound (20) filled with none at the head, since the proof may lie past the
bound: the refusal says so and gives the push to run by hand.

1. **Gate.** When a preflight receipt names the head in any worktree of the
   repository but a drive lane's, the gate is skipped: the drive runs model
   stages in a lane's worktree, and they can write any file there, so a receipt
   standing only there (or any receipt, read from inside a lane) does not.
   Otherwise `make preflight` runs in the branch's checkout. It is run
   directly, never wrapped in a second load wait, because the target already
   waits on the machine's load waiter. After it the head must be
   unchanged, a receipt must name it (one outside the lanes, or, when land runs
   from inside a lane, the one in that checkout itself), and `origin`'s fetch and push URLs must
   read exactly as they were checked: the preflight is the branch's own and
   could add a push URL or a `pushInsteadOf`. A repository whose make file declares
   no `preflight` target has no gate that mints a receipt, and gets no push.
   The receipt is a convenience check, not a security boundary: CI runs
   every gate before the change lands. Once the gate passes, whether the
   preflight ran here or its receipt already stood, land keeps a copy of the
   receipt it counted as the landing's report, in
   `~/.abcd.noindex/landing-reports/<root-sha>/<head>` (the head's full commit
   id, in a folder per repository named by its root commit): the receipt names
   the commit, its scope, how many packages each test stage reused and the
   times the run printed, and a worktree's receipts go with the worktree. The
   folder is the account's alone and the file read and written by it alone,
   written through a temporary file and a rename; a symlinked level, a symlink
   at the report's name, or a receipt over 64 KiB is not kept, and the newest
   200 reports are kept. A report not kept is a notice beside the steps, never
   a refusal: the landing goes on. The drive's landing of a lane keeps its
   receipt the same way, through the same writer, once its push succeeds. The
   copy is data, read back only by the developer tool that measures reuse over
   the last landings.
2. **Announce** (with `land.push` on, after the release hold). Before the
   push, the verb posts `merging <item>` on the person's status branch for
   each issue, intent or pull request the branch's own commits (those not on
   `origin`'s default branch as just fetched) name in a `Refs:`, `Resolves:`
   or `Delivers:` trailer (a pull request written `#N`: a bare number is a
   word of the trailer's text, as in `Refs: spc-9 step 3`), each once, the
   commits read as git stores them (no replace ref, graft file or
   commit-graph in force), through `claim.AnnounceBeforePush`, the
   code `abcd announce` runs, and the push waits until each announcement has
   reached `origin` (iss-2610161645224876, dcn-2610170655202547,
   dcn-2610170704191129). So a colleague's next `abcd status` shows the
   announcement before the branch is on `origin`. An item the person already
   announced `merging`, standing a minute more, is not announced again, so a
   re-run posts nothing new, unless the person's newest announcement of it is
   now another (`merged`, say), which a reader shows instead, and then
   `merging` is sent anew. A record not yet on the default branch is not
   announced, since an announcement names only a public record, and the step
   says so; a branch whose commits name no item announces nothing, and the
   step says that too (status `skipped`). An announcement that cannot be
   published (an embargo store that cannot be checked or holds the record,
   no username to send as, `origin` refusing the push or not answering)
   refuses the landing with the reason, and nothing is pushed
   (dcn-2610170704189712): run the verb again once it is settled. When the
   branch names several items and a later one fails, the announcements already
   sent for the earlier ones stay standing, and the re-run resumes without
   sending them again while they stand. A push a
   person types by hand with `git push` posts no announcement; no hook
   announces.
3. **Withdraw** (before the push). Where the push will move the head of an armed
   or queued pull request from this repository (`landing.ArmingsQuery`), the verb
   withdraws the arming, reads it back and says so, and the enqueue step arms the
   new head where the merge gate allows. Another account's arming at the old head
   is withdrawn only when a review receipt or a recorded approval here names that
   head (none is read from a drive lane), and is otherwise refused, nothing
   pushed. Where the gate refuses the local head, the
   verb withdraws this account's arming at it, and refuses over another account's.
   Where it cannot make a withdrawal, it refuses, nothing pushed, and the refusal
   says what to do. The committed pre-push hook refuses a fast-forward it reads as
   moving an armed pull request's head, naming this verb.
4. **Push** (`land.push`). A plain `git push --porcelain origin
   <head>:refs/heads/<branch>` from the branch's checkout, through the
   networked git runner, with the repository's hooks running: never forced,
   never `--no-verify`, never the default branch. The source is the commit the
   gate checked, never the branch's ref and never its configured upstream, so a
   branch that moves after the gate cannot change what is pushed. The push of a branch other
   than the default is not a merge, so it does not wait on the facilitator.
5. **Enqueue** (`land.enqueue`). The branch's one open pull request from this
   repository is armed where the merge gate (below) allows, pinned to the head
   (`--match-head-commit`), and, where a queue gates the default branch,
   confirmed in the merge queue at that head, through the forge's GraphQL API (the forge client's pull-request
   view has no merge-queue field), asked of the repository the forge client
   named when `origin` was checked. The same query reads the forge's review
   decision, which the note reports (REVIEW_REQUIRED: held for a person's
   approval; APPROVED: approved; CHANGES_REQUESTED: held by a reviewer's
   requested changes; none: no review required for this pull request; any
   other value: named as the forge gives it), never an approval hold asserted from the ruleset mirror alone,
   whose approval rule covers only the paths code owners own. A pull request
   outside the queue is reported with what holds it: the required checks that
   have not passed (`isRequired` for this pull request; at most eight,
   sanitised) before the forge's merge state, and BEHIND alone named as no
   holder, since the queue tests the pull request on top of the default
   branch. The checks are read one page at the forge's maximum of 100. BEHIND
   is never called no holder when land cannot see every holder: when the
   forge's rollup is PENDING or EXPECTED and no required check land read is
   pending (a required check with no run yet, just after a push), the note
   says checks are still pending and names the rollup's state, which is the
   authority; and when the forge has more checks than the page held, it says
   the forge lists more checks than land read. Auto-merge is toggled once a
   run, and only when this account's arming is CLEAN and still unqueued more
   than 30 minutes after the later of the arming's `enabledAt` and
   the newest time a required check passed (a check run's `completedAt`, a
   commit status's `createdAt`), all the forge's own times, with no local
   clock state: on the first real run (pull request #1018) the last required
   check passed at 12:59:42Z, the pull request was seen CLEAN at 12:59:47Z and
   the forge queued it by itself at 13:15:01Z, a 15m14s wait which a toggle
   would only have churned, and the grace is about twice that. Those times
   are compared with the local clock, and the verb makes no forge call to
   read the forge's: a local clock running fast shortens the grace by its
   lead, and the verb never toggles when `enabledAt` or a check's time is
   later than the local clock. Inside the grace the note says how long ago
   the arming was made (and how long it has been CLEAN, when its checks
   passed after the arming) and when to run the verb again if the pull
   request is still not queued. An arming of this account's on a head other
   than the one gated is refused, naming both, as after a fresh arming. The
   forge cannot tell land's arming
   from the person's own under the same account, so both count as land's; an
   arming another account made is left as it is and reported, with the
   person's way on: wait for the forge, or withdraw and re-arm it with the
   exact `gh pr merge` commands the note gives. A toggle whose re-arming fails
   says the pull request is now disarmed and gives the command that arms it.
   Before it arms or toggles, the step reads its own pull request again, and
   the pull requests its body's `Depends-On: #N` lines name, and theirs while
   those are open, at most 25 in all, through one GraphQL query of each
   pull request's number, state, `isInMergeQueue`, base, `createdAt` and body
   (dcn-2610180720362692, spc-2610230758581403 step 2a). The body of the
   pull request itself and of each one still open or queued is read by
   `coord.ParseDependsOn`, which fails closed and quotes no body text: a
   line it refuses is named by its number, prose included, and the refusal
   says the line is not in the accepted shape, a `Depends-On:` line naming
   its pull requests by number alone on a line, and that prose in the body
   must not use those words, so the sentence is reworded. A line that is not
   an accepted line is refused when, with the characters the scan drops
   removed (format characters, non-spacing and enclosing marks, three Hangul
   fillers, NUL and backslash), it holds, in any case (the long s, U+017F,
   counts as s), depends-on with an ASCII hyphen anywhere, or depend or
   depends, then any run, or none, of hyphens, underscores, ASCII spaces,
   tabs, Unicode dashes (category Pd), minus signs (U+2212) or hyphen bullets
   (U+2043), then on, then any run, or none, of ASCII spaces or tabs and
   nothing else, then a colon. Any other line is read as declaring none, among
   them: a line with anything else between the words, such as another word or
   a no-break space (It depends heavily on: the queue), or between on and the
   colon, such as a number (This depends on #5: it needs the schema); a line
   with a spacing mark (category Mc), such as U+0903, inside a word; a line
   with no colon whose words are not depends-on with an ASCII hyphen, such as
   words joined by a space, a spaced hyphen, an underscore or another kind of
   hyphen or dash, U+2011 and the en dash among them (Depends on #5,
   Depends - On #5, depends_on #5); and a line with other wording for a
   dependency (Blocked by #5, Requires #5). A dependency is declared only by
   an accepted line, so write the accepted line. A merged or closed one's body
   is not read. A body over 65536 bytes is refused even with no such line. The
   records go to the coordination pass, `coord.Pass`, whose decision for the
   verb's own pull request alone is acted on: queue goes on as before, and a
   body with no such line is that case; wait leaves the step stopped, with no
   new arming made, naming the dependencies and the deadline; refuse refuses,
   with no new arming made, with the pass's reason and what to reword. A
   dependency counts as satisfied once the forge reports it merged into the
   default branch, however it merged. The wait's start is the pull request's
   `createdAt`, which no agent can move: a reopened pull request keeps it, as
   the forge reports it, while closing it and opening a new one for the same
   branch starts a fresh 24 hours. Its limit is 24 hours
   (`coord.MaxWaitLimit`), its clock the local one, and a start later than
   that clock is refused, with no allowance for skew. A `Depends-On` line
   added to a pull request opened more than 24 hours earlier is refused at
   once, as a wait past its deadline, with the pull request's opening time and
   the deadline it passed. What only the forge can know is refused before the
   pass: a number the forge has no pull request for, a dependency into another
   base than the default branch, merged there or not, a state outside OPEN,
   MERGED and CLOSED, an answer it cannot read whole, a creation time it
   cannot read, and a walk past 25 pull requests. A body is required of the
   pull request's own read and of a dependency still open or queued, where an
   empty body is no line. Offline or rate-limited, the extra read
   refuses, exit 2. This account's arming already in place is withdrawn on a
   wait or a refusal, since it could merge the pull request before what it
   depends on, and the note or refusal says what was done: the arming
   withdrawn, the pull request taken out of the merge queue, both, or
   nothing left to take off. A forge error in the dependency read takes
   this account's arming off, and the next land run arms it again. The
   withdrawal runs only after the check waits or refuses. It reads the pull
   request's state whole (`autoMergeRequest`, `isInMergeQueue`, the queue
   entry and who queued it, the viewer's login and the node id) again before
   its first act and makes at most three tries, each acting on what one read
   shows and followed by one read. Inside the withdrawal, a queue entry
   this account made is taken out by its node id, and this account's arming
   is turned off, also where another account's queue entry stands beside
   it. A queue entry counts as queued whatever the flag says. An arming or
   queue entry another account made, or one the forge does not attribute,
   is left and refused, saying what land did and naming who the forge says
   queued it, by a login in the forge's own alphabet only. A state not read
   whole, a read that fails, or this account's arming or queue entry still
   there after three tries refuses with the step that withdraws it by hand:
   the pull request's page for a queue entry, the command for an arming,
   and both where both stand or land cannot say which. After three tries,
   where an act failed, the refusal also gives each failure of the last
   try, and this account's arming left beside another account's queue
   entry is refused naming who the forge says queued it, where that is a
   login in the forge's own alphabet, and otherwise saying the forge does
   not name the account or names it in a form land does not show. A pull
   request whose own read
   shows it merged or closed is refused as such, with nothing withdrawn.
   The check runs once land has read the pull request's state on the route
   that would arm it, and on the three early returns where this account's
   arming stands at the gated head: the merge gate unread, the gate not
   arming, and a conflict. The stop is read again after the merge gate arms and before
   that state read, so the check on the first two early returns runs before
   it and the conflict's after it. Four returns after that read make no
   check: a pull request already in the merge queue is reported done with
   its dependencies unread, this account's own queue entry included; one
   another account armed, or one the forge does not attribute, is reported
   as before; this account's arming at a head land did not gate is refused
   before the check; and a state not read whole, one with no viewer login
   among them, is refused before the check, any arming left as it is. Every refusal before that point (a forge
   read that fails, the merge rule or the default branch's tip unread, a
   listing land cannot use, any step before enqueue) leaves an arming as it
   is with its dependencies unread. The other routes that arm a pull request
   (the build loop's land and queue steps, and the re-arm of a withdrawn
   merge) make no dependency check: a dependant one of them arms is not
   held. Rebuilding a dependant on the default branch once its dependency
   merges is the spec's step 9 and is not done yet.
   Where a merge queue gates the default branch, a branch that shares a commit
   not on it with another pull request queued or armed into it (a branch cut
   from that one's) is not armed: the step stops naming it, since the queue
   would remove this one, and names the two ways past. One is to run land
   again once that pull request merges; the other is to rebase the branch onto
   the default branch, leaving out the commits it shares, and run land again.
   A head not in the checkout is fetched from `origin`
   by its pull request's ref to compare, and a listing or head land cannot
   read arms nothing.
   With no
   pull request the step stops with the `gh pr create` command; the verb never opens one (ruling R2), and the next run
   queues it. The command names a body land composed from the branch's commits as git stores them, merge commits left out (iss-220): each subject, then,
   once each, the trailer lines that name record ids and nothing else, which are a `Resolves:` or `Refs:` line
   naming only issue ids (`iss-N`, several separated by commas) and a `Delivers:` line naming only intent ids
   (`itd-N`, likewise). Every other `Refs:`, `Resolves:` or `Delivers:` line is dropped: `Refs: spc-9 step 3`,
   `Refs: itd-N` and `Refs: #12` are among them, and the announce step's reading of those trailers is its own,
   not this one. Then come abcd's own `Assisted-by: abcd:<version>` label and the
   models the commits' `Assisted-by:` lines name (ruling R4). The body is written to the checkout's local tier (land makes none) and
   judged with the shell guard's checks of a posted body, the failing check named in the stop's note, so the body
   the hosted checks read was checked before it was posted.

## A provider's review

The review sub-verb sends the checkout's branch to one provider block declared
in this machine's configuration, in one call unless a role is asked for (below),
and writes the answer as a return for the review act. It asks the first model the block lists unless another of
them is named. It sends a fixed instruction, the commit messages since the
merge base, the full diff and the current text of each touched file that is not
deleted, 900,000 bytes at most, with what the secret scanner finds redacted
first. A file too big to travel in full (over 200 KB), or one
the base commit flags as generated, is excerpted: the changed stretches and their
neighbouring lines go in its place. Should the request still top the cap, more
files are excerpted, biggest first; the diff is never shortened, and only the base
commit's own attributes decide what is generated. Excerpted files are named to the
model, on the return and in the receipt; a moved file is among them only where it
was cut down, and is otherwise sent whole. Where a file that has to be cut has
every line in the diff already, it is named and not printed again.

An exemption written in the text counts for nothing here: an armed outside scanner
must honour none, and one that cannot run so stops the review.

Every text the request is drawn from is read for secrets as it was written: each
touched file as it now stands, and as it stood before wherever the diff quotes any
of it, the messages of the commits, the diff, and the request as put together.
Where any of these holds what looks like part of a private key, in the clear or
encoded, the run ends before a provider is called. Text written with escapes or in
base64 counts where what it decodes to holds a private key's opening marker. Base64
counts on a closing marker too, and where it opens as a private key does; a marker
cut into pieces over several lines of it may count as well.
The message gives the line and the text, quotes nothing it saw there, and sends the
person to a reviewer that runs locally. The rule errs on the side of refusing: an
opening marker that prose merely mentions, either marker mentioned in text written in
base64, a change in or next to a certificate block, and a file of encoded values
written one to a line, such as a signed attestation, can each end the run. No
provider's opinion is worth putting a private key at risk, and going without it still
leaves the branch open to a reviewer on the person's own machine.

Otherwise the request is masked finding by finding, as a record is, and looked over
once: a reported value that the scanner does not know where it still stands cannot be
masked there, so it stops the review and the text it was found in is named. Short
values are not searched for. A scan setting on disk that is not what the base commit
holds stops the review, as does a symbolic link in place of a folder above one, on
disk or in that commit, or a secret on an omitted line. The model and the return are
both told, place by place, how many findings were masked, which need not equal the
number of marks. A file the diff shows nothing of, although it changed, is sent whole.
The private names list and the embargo check read the request, the touched paths and
each touched file as separate texts.

An answer has ten minutes to start, which one run may change within the thirty that
any call gets. The first event of the answer's stream ends the wait, whatever that
event carries; keep-alive comments do not. A
request that went out unanswered and may be charged for is noted in the local tier
with its provider, model, byte count, duration and kind of failure, and nothing the
provider wrote. abcd writes the
return's first line, which names the head, and the answer must end in one
verdict section naming that head, with nothing after the verdict line. An answer counts only where the provider says the
model finished it: one cut at a limit, ended for another cause or given no cause at
all is refused, whatever it holds. The return goes under the main checkout's
local tier unless another path is named, and a return already there is never
replaced.

It exits 2, with nothing sent, on the default branch, a detached HEAD,
uncommitted changes, a branch with no commits of its own, a provider, model or
key this machine lacks, a return that cannot be written, a wait out of bounds,
material that sending files in part cannot bring under the cap, and a scanner or
embargo check that cannot run. It exits 1 on a touched file
that is binary, over 1 MB or named like a secret (save a path the base
commit's `land_review.fixture_paths` lists), a private name or embargoed text,
a provider failure, an answer with no usable verdict and a return that cannot
be written after the call. An unusable answer is kept beside the return's path
and is never counted as one.

### The folder a reviewer reads

Where a folder is asked for in a provider's place, nothing is sent and no model is
started: abcd writes what a reviewer that can open files reads, whichever model
runs it (dcn-2701011446535223). The folder is one abcd makes, new and outside
every checkout. It holds the project with the change in it and, for each of the
two roles, one request.

The project is the merge base's tree, read from git's objects as stored, and over
it each file the change touches, whole, as the head holds it after the screening a
provider's material passes, with what is found masked. No path the change touches
is taken from the base. A deleted file is gone, a moved one stands at its new
path, a symbolic link is a plain file holding its target and a submodule is left
out. Two paths that the volume would take for one file, or for one folder, refuse
the run. A touched file whose path masking would change is left out and named in
the request, which is allowed only where the diff still gives a reader lines of it
as the head has it, or it has no text there. Otherwise the run ends with nothing
sent or written. No byte of the head reaches the folder without having been read
by the screening, and what refuses a provider's review refuses the folder. The
files the change leaves alone are not screened, and the base is taken only where a
branch of origin holds it; that question to git ends with the run's deadline or a
stop, and is then reported as one. A folder whose writing fails or is stopped is
removed.

A request is a short task that holds for any model, then the page the host's own
reviewer of that role runs on, then the commit messages, the diff and the section
to fill in. The binary carries the two pages, held to the plugin's own byte for
byte. The task names the folder's digest, which the return repeats, and the words
the role's page ends on, which for the security review are three. A digest is a
name for the bytes laid at each path, so two readers given the same digest read
the same files.

### Codex in a provider's place

Naming codex where a provider block is named asks the Codex CLI the person
installed, on their own ChatGPT sign-in, in one launch (itd-2612090324132384).
It is asked for the code review, which asks what a provider is asked, or for the
security review; either request opens by saying that this is a review of the
sender's own project. The material is what a provider would be sent, gathered,
screened and refused by the same code. Unless the person says otherwise for the
run, Codex is given that and not the repository.

For one run the person may change three things, and a build's review changes
none of them (dcn-2701011319017054). They may name the model, held to what their
setting passes, and a reasoning effort, one of the levels codex's own sources
name that set how hard a model thinks and nothing else. And they may let Codex
read the project with the change in it, so that it and a reviewer that opens the
repository are given the same thing. Codex is then given the folder of the section
above and that folder's request for the role, laid into a folder below the one
Codex starts in, so that the project's own instruction files are not loaded as
Codex's; a tree over a bound on files and bytes is refused. The untouched files
are not screened or masked, and the return and the launch record say which commit
they are of and that what Codex opened of the folder may have left the computer.

The command refuses, with nothing sent, until the person has done their part:
the runner is turned on in their own settings, the profile is signed in, and a
probe log for the installed version of codex, every item passed, has been
reviewed, committed and built into abcd. What they set and sign is written with
the [Codex reviewer's
keys](../05-internals/03-configuration.md#the-codex-reviewers-keys), and the
probe with the
[adapters](../05-internals/02-adapters.md#reviewer-routes--the-command-line-runner-and-repoprompt-over-mcp).
The repository has to be one they named, by every address git would fetch from
or push to. A repository with no remote cannot be reviewed yet, since the review
is measured against origin's default branch. A provider block of the same name
makes the command ambiguous, and it refuses.

The request asks openly for a code review or a security review of the sender's
own project. Its material carries the section to fill in, finished: the heading
`### Files read` and one line for each path the change touches, each once, as
`What was read in file <path>:`, the path as the cleared request shows it. A
moved file is one line, under its new path; a deleted file's line says
`(deleted)` after its colon. Codex is asked to copy the section ahead of the
verdict and to write after each colon, in words of its own, what it checked or
found there. It is also offered the line `DECLINED <head>`. Fixed parts of the
answer decide what it is worth (dcn-2612300709597724):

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
   making a return of it, and `abcd land`, asked to record a review, refuses a
   return whose header says that none of the paths were spoken of.
5. **The opening** is read only for an answer that has no section that counts
   and no such FIX FIRST, for a few plain first-person refusals, and only to
   name it: one that reads as declined is named so, and the message says where
   the text is kept.

The return's header says how many of the paths the change touches the section
speaks of (`Files spoken of: 7 of 9`), so that a thin review is seen. abcd does
not judge what the words in a line say (iss-2612300811395043).

The return is a provider's in form. Its header names codex, the role and the
model asked for, and no model served, since Codex reports none; it states the
version, that Codex was given no permission to ask for approval, that abcd's
guard did not see the commands Codex ran, what reached OpenAI, and what admitted
the repository and when. The review act takes it beside an agent's return and
refuses two returns that name one model. A review Codex will not make is named
as declined, apart from a broken run, an answer that is no review and a review
with findings: it is no return, counts for nothing and is not asked again in
other words. An answer is discarded where the branch or its head moved while it
was being made; a file edited meanwhile discards nothing. An interrupt or a
termination ends Codex and keeps nothing of the answer; one that comes before
Codex is started starts none. A launch that leaves a
process which has left its group, and so may still be running, says so in the
launch record and in the message.

### A role's review by a connected model

Asked for the code review or the security review, a block of the Vertex protocol
reviews as the host's own reviewer of that role does (itd-2612241131523235); a
block of any other protocol takes no role and is refused. It is sent the
folder's request for the role and nothing beside it, and the project folder is
laid outside every checkout for as long as the review runs. The same screening
and the same refusals apply as for any review, and the base must be one a branch
of origin holds.

The model is offered three tools, which abcd answers itself: read a file or a
range of its lines, list files, and search their text. There is no tool that
writes, runs a command or reaches the network. Every name the model gives is
taken as untrusted and held inside the folder: a path that leads out, a symbolic
link or a wrong argument gets a plain error back, and the review goes on. A file
opens under the name a listing shows, also where that name holds the
connection's project, so a call's name and arguments reach the tools as the
model sent them. That project is taken out of what abcd records and shows, the
stored answer included, once the answer has been judged, and its verdict section
stays as written. A listing discloses names; a search discloses each line that
matches, whether or not its file was read. Each result is bounded and says where
it is cut. A file the tools cannot open is counted to the
model and in the return, and a folder that cannot be listed whole is refused. The
files the change leaves alone are not screened or masked, and what the model
opens of them is sent to the provider; the return says so. The folder is removed
when the review ends, a later review removes one a killed run left, and abcd
reads the branch once more before it sends anything.

The review is then a conversation of several requests, bounded in requests, in
the bytes its tools hand over, in time and in cost. abcd reckons the cost from
its stored price before each request, counting the most that request could cost,
and sends none that could pass the bound, which the person may set for one run.
Each tool answer is measured as the next request will carry it, and cut or
refused to the model where it would pass the bound or the size cap, and the
return counts the answers cut or refused. A request that never arrived, or that
was turned down whole with no counts, is free. Any other is charged by the
reported counts only where it ran at the model asked for, or a dated version of
it, and its answer ended; otherwise it is charged the most it could have cost,
and the return says how many were. A conversation that breaks after a charged
request keeps its note and its figure. A model with no stored price is refused.
When a bound is near, the model's tools are turned off and it answers from what
it holds by then; the return records that the reading was cut short, naming the
bound that ended it. A turn of the model that leaves no room even to refuse its
calls ends the run without a review, since nothing is sent past a bound and the
model's own turn is not shortened. The figures a person keeps for a provider do
not hold this call yet.

The answer is judged as Codex's answer to the same request is (above): by the
section to fill in, the decline line and the role's own verdict words. The return
states the folder's digest, the number of requests and of tool calls, the files
read, any file left out, and the tokens and abcd's own reckoning of the cost
over all requests, marking counts that are not complete. It does not say the
model could read the project where no request offered a tool. A conversation
that breaks or is stopped keeps the same in the note the local tier holds for a
request that may be charged for.

The person's own `oracle.bundles` holds this review as it holds a build's
connected review ([configuration](../05-internals/03-configuration.md)), and a
review asked for without a role reads none of it. Where the setting names no
project, only its cap applies. Where it does, a project it does not name is
refused, and so is a written list for the role that lacks the diff or the commit
messages, or that does not cover a file the change touches. The reading tools are
counted as the widest thing a list can name: under a written list, every file the
change leaves alone must be matched by a path entry, since the model may open any
of them. A request over the cap is refused before anything is sent, and later
requests are held under it. The return names the list and cap applied.

## The merge gate

Whether the verb arms a merge is decided in one function, `mergeGate`
(`internal/core/landing/facilitator.go`), which the build loop's arm asks
too, so abcd and every managed repository take one code path (ruling R3). It
replaces ruling AM1 (dcn-2609300000000025) (itd-2610150602547271).

Its inputs:

- **The facilitator mode**, `facilitator.mode` in `.abcd/config.json`: `human`
  (a person is the technical facilitator; the bundled default, so installing
  abcd changes nothing about who merges) or `auto` (abcd is). It is read from
  the default branch's committed file at the tip just fetched, beside
  `~/.abcd.noindex/config.json`, never from the branch being landed, so a
  branch that commits `auto`, or deletes the default branch's `human`, does
  not decide its own gate (dcn-2610230058333177). The repository's committed
  value decides; only where it commits none does the person's own global
  setting, and with neither it is `human` (adr-2611262044127943). A value that
  is neither is refused, naming the file, its text masked for the terminal,
  and nothing is armed.
- **Who the author is.** One seam reads the pull request author's
  permission on the repository from the forge (`role_name`): Write, Maintain
  and Admin are write access; Read and Triage, a 404 or no role make a
  contributor; a custom role counts as its base, read from the same
  answer's legacy level. A permission the forge cannot be asked for, or a
  custom role whose base cannot be read, is unverified.
- **The approvals of the head.** An approval counts when it is the latest
  review by someone with write access, approves the head commit itself and is
  not the author's own; or when the technical facilitator recorded it through
  the verb's approval act, which writes `.abcd/.work.local/approvals/<sha>`,
  found in any worktree but a drive lane's, as a review receipt is.
  The second exists because the forge refuses an author's approval of their
  own pull request, and the facilitator authors most of the pull requests
  abcd opens. It is the person's act, and the shell guard refuses it to an
  agent ([`17-guard.md`](17-guard.md)).
- **A review receipt** naming the head, recorded through the verb: the record
  that the review pair's returns passed the stop rule for it. The review act, which takes the review switch
  once per reviewer's return, lands nothing. It needs at least two returns, no two
  the same text, each with a first line reading `Reviewed head: <name>`, naming
  the head by at least its first nine characters, and stating
  under its one `### Verdict` heading, with no other line opening a verdict, whatever
  qualifies it, a verdict that passes the stop rule
  (SHIP or APPROVE: no critical or major finding) and names the head it judges by its
  full object name, on the verdict's line or on a `Head: <full name>` line directly
  under the heading. A head's name is a hash over the text a review reads, so that text cannot hold it. It
  then writes
  `.abcd/.work.local/review-receipts/<sha>`, holding the commit, the reading of a
  verdict it was recorded under, when it was
  recorded and each return's name, verdict and SHA-256; the gate finds it in
  any worktree of the repository but a drive lane's. A drive lane's worktree is
  one the build loop made for a lane, named `run-<id>-lane-<n>` in any case in the
  worktree store, and the loop's model stages run in it. The gate resolves a path, its
  symlinks followed, before it tells a drive lane's worktree, and anything under
  a lane's worktree counts as the lane: A directory inside it, a repository
  nested in it, or a path of another name that resolves into it. The drive's
  lane worktrees and everything under them are the drive's, so the gate reads no
  record there, whatever path names them. Read from a checkout that is not in a
  lane, the paths git lists come from the repository's own worktree records, so
  nothing written inside a lane changes them. The gate counts no review receipt
  and no recorded approval found in a lane. Whenever it reads them, its note
  names each one it passed over, whether or not another counted: The review
  receipts in `auto`, and the recorded approvals for a contributor's pull request
  or in `human`. Asked from a checkout that is a drive lane's worktree or lies
  inside one, the gate counts no review receipt and no recorded approval at all,
  in that worktree or any other, since git lists the worktrees from inside the
  lane there. Its note says so, and a forge review alone can count as an
  approval. `abcd land` run from another checkout for a branch checked out in a
  drive lane's worktree counts none either, and its note says the branch is
  checked out in a drive lane's worktree: The drive lands that branch itself,
  and to land it by hand the lane must be handed back and its worktree removed
  first. Either answer is one the gate could not read, so nothing already armed
  is withdrawn on it. The review act and the approval act refuse to run in a
  drive lane's worktree or anywhere inside one, exit 2, saying the gate never
  counts a record there and to run them from the main checkout or the person's
  own worktree, and nothing is written. A return that falls short is refused,
  exit 2, naming it, and nothing is written. A receipt recorded before a verdict named
  its head does not count, at the gate or as a delta's base, whichever build wrote it:
  it keeps digests and not text, so it cannot be read again, and the head records its
  pair again.
  Where the mode is `auto` the build loop records this itself, in its own process
  and never through a stage, and only from a pair that read the head it pushes. The
  landing's records commit moves that head, so the commit takes a review round of its
  own before anything is pushed, scoped to that commit, and the round's returns are
  the receipt. The lane parks before any round, naming which, when the commit moves an
  issue's record the lane's full round was not told of or holds more than plain
  markdown of mode 100644, since that full round is told each resolution and judges it.
  A round that does not pass takes no fix round: the lane goes on to its pull request
  and is left open, naming the finding, for a person, and a drive passes it over. In
  `human` no such round runs and the loop records nothing.
- **A delta review**, a receipt for a later head that rests on an earlier full
  pair: a delta pair reviews a wording fix after a full pair, so a corrected
  sentence costs a pair over that fix and not a pair over the branch. The review act names the base
  head, and each of the two returns' first line reads exactly
  `Reviewed delta: <base>..<head>` in place of the head's, with no `Reviewed head:`
  line and its verdict still naming the head in full; a return carrying that line, in this or any near form, is refused for a full
  pair. A delta applies only when the base has a full pair's receipt (a
  delta's is not one, so a later change rests on the same pair and its reviewers
  read from that base again), the head descends from the base, and the branch's
  own commits since it stay within the bound of 30 lines and 3 files, with no
  more than 64 KiB of patch, and change only plain text markdown files of mode
  `100644` under a closed list in the build of abcd that runs land:
  `docs/explanation/`, `docs/how-to/`, `docs/tutorials/`,
  `.abcd/development/plans/`, `.abcd/development/roadmap/`,
  `.abcd/work/issues/resolved/` and `.abcd/work/issues/wontfix/`. Every changed line
  is wording alone: letters, digits and a sentence's punctuation, naming no record and
  no file, holding no code, no tool's line marker and no invisible character, and
  outside any code fence or ledger record's grounds section on its side of the change.
  No part of such a path below the listed directory starts with a dot or begins as
  the name of a host's instruction file does, every file keeps its frontmatter byte
  for byte, and no file is added, removed or moved. Anything
  else needs a full pair: code and tests, `commands/`, `agents/`, `.claude*` and
  `.abcd/*.json`, the release record and gate, the rest of `docs/`, open issues and
  decisions, whose bodies later steps read, and the intents, the specs, this brief, the principles, the research and the ADRs. A merge of a commit on origin's default branch, as last
  fetched, counts for nothing, so merging the default branch up needs no full pair,
  when it is exactly the merge git makes of its two parents with no conflict (so its
  resolution adds nothing, as an empty remerge-diff shows), its parents have one
  merge base, and what its second parent changes since that base touches no file
  the branch's own commits change since the base head; any other merge is refused,
  an octopus merge and one from a local default branch included. The gate judges
  all of this again at landing, reads the receipts for the head in every worktree
  but a drive lane's (and none when it runs from one or lands a branch checked
  out in one), and counts a receipt with no delta only when it
  holds a passing pair for the head it names.
- **A review brief**, the return a reviewer writes, printed before the review so
  the reviewer is told the shape and not left to learn it from a refusal. The act
  names the branch's head, or a commit, and prints the first line naming it in full
  (the delta's line when a base is named), a place for the findings, the one
  Verdict heading and the verdict line naming the head in full, its word left to
  the reviewer. It is built from the rule the review act reads a return by, so the
  two cannot drift. A delta's brief is refused, in the recording's words, where
  the delta does not stand, judged as recording it judges it, against origin's
  default branch as last fetched: the base's full pair, the descent, the paths
  and what the change does to each file. What the recording judges beside that,
  the two returns and a full pair already recorded for the head, is judged there
  alone. It writes and lands nothing.
- **A round on the review fact sheet**, the record a hand-run lane keeps of how
  its change was reviewed (itd-2612181318193433). The act that writes a passing
  pair's receipt writes that round to the sheet too, in the same act, and a second
  act writes a round of any verdict to the sheet alone, at the head the returns
  name in full, which the branch must hold: it writes no receipt, so the gate reads
  none of it, and it exits 0 on a write, 1 writing nothing when the store cannot be
  written, and 2 writing nothing for a return that names no head the branch holds or
  states no verdict it can read. The review act keeps its contract: a return that
  falls short is refused, exit 2, with nothing written, the sheet included. A
  round is one head and one cause, so the returns recorded at a head under one cause
  are one round, a recording again with another cause moves the round, and one with
  none keeps the earlier cause. The author declares each reviewer's role and model by
  its place among the returns, the round's cause (a delta review is declared by the
  base alone), the lane's builder, which is read only where no commit of the lane
  carries an Assisted-by trailer naming a model (the vendor's name is dropped, so a
  hand-run lane and a loop lane of one builder read alike), and what became of each
  finding, keyed on its location; each carries the status declared, a round with no
  declared cause is not a full round, and a finding with no disposition declared reads
  unknown. A declaration outside its set, a recording declaration with nothing to
  record, a disposition naming no finding, one location given two values, more
  reviewer pairs than returns, and a delta beside a cause are each refused, exit 2,
  with nothing written. A sheet that cannot be written never stops a passing pair's
  receipt: the failure is said in one line and the lane's rounds read as the lower
  bound they are. A new sheet opens on request, for a change begun again under the
  branch's name. The act's document carries the sheet, the round's label, head and
  cause, and the returns this call recorded with their verdicts, and nothing the
  store held before.

The decision, in order:

1. A pull request that changes the committed `facilitator.mode` line of
   `.abcd/config.json` (sets, alters or removes it, or leaves it unreadable),
   read at its head against each of its merge bases with the default branch's
   tip, and in the merge of its head into that tip, which git computes from
   the object store as stored with the built-in merge driver, against the
   tip; and, where the ruleset mirror at that tip names a merge queue that
   rebases, a pull request with any commit between the tip and its head that
   touches `.abcd/config.json` (a merge commit counting only where its file
   is none of its parents'), since abcd does not judge what a rebase
   replays: nothing is armed in any mode, whatever the approvals and
   receipts, and the note says the person merges it on the forge's page.
   Where that cannot be read, a merge that conflicts in the file included,
   and, for a pull request with such a commit, wherever the mirror does not
   name a queue that merges or squashes (it names none, there is none, or a
   re-arm reads none), nothing is armed either, and nor on a git older than
   2.38, which computes the merge and which the note names
   (adr-2611262044127943, dcn-2611270500324630).
2. An unverified author: nothing is armed, whatever the approvals, and the
   note says the role is unverified.
3. A contributor's pull request, in either mode: nothing is armed until an
   approval of its head counts, and the note says an approval by someone with
   write access is needed. Once one counts, the mode decides as for an author
   with write access.
4. `human`: the pull request of an author with write access is armed only
   once an approval of its head counts; until then the note says it waits for
   the technical facilitator's approval. The product thinker never approves a merge: their
   part is to try the outcome and judge it.
5. `auto`: the pull request of an author with write access is armed with no
   one asked, but only when a review receipt names its head, a delta's only
   while its delta stands; otherwise the note names the commit with no recorded
   review pair, or says why the delta does not stand. Automated merging is never unreviewed
   merging: the reviews are automated, not skipped.
6. Where `auto` is the person's own global setting, not the repository's: only a
   pull request the forge account abcd runs as opened (`query{viewer{login}}`,
   compared without regard to case) is judged as in 5. Anyone else's, or one
   where the forge cannot say which account that is, is judged as in 4: it
   waits for an approval of its head, or for its author to land it, and the
   note says whose it is (the product thinker ruled on 2026-11-26 that a
   person's own global `auto` arms only their own pull requests).

`human` holds against an agent merging by mistake, not against one set on
getting round it, and the verb says so wherever it describes the mode. The
gate assumes agents keep the rules: the recorded approval is a file in the
checkout's local tier, which anything running as the person's account can
write, and an agent holds the person's forge login and can reach routes the
shell guard cannot read ([`17-guard.md`](17-guard.md)). The approval is a rule
agents keep, not a proof of who approved; nothing proves an approval was the
person's.

abcd's own repository commits `"facilitator": {"mode": "auto"}`: its pull
requests are opened by people with write access, so each is armed once a
review receipt names its head, the build loop's own from a pair that read it, and a contributor's still waits for an approval
by someone with write access. A person's own `human` in `~/.abcd.noindex/config.json`
does not hold them: the committed value decides over it.

An armed pull request goes by the ruleset mirror's method: into the merge
queue where one gates the default branch, and otherwise as the forge's
auto-merge with a merge commit; where the forge refuses auto-merge, the step
says so and arms nothing. abcd adds no approval rule or code-owner file to the
forge, and changes none of its settings: the forge lets a pull request merge
with no approval, so abcd enforces this itself. Every forge read the gate
makes is read-only: REST GETs and one GraphQL query of the viewer's login,
their fields pinned in `internal/ghcontract` after a live
read-only call, and a forge answer that cannot be read counts for nothing.

**What the step reports after arming.** The forge client does not leave a pull
request waiting when it is already able to merge: it merges it. So the step
takes its report from a read made after the arming call, not from what was
asked for, and the answer is one of three: merged, armed or neither. That read
is made when the arming command fails too, and the verb states that nothing was
armed only if the pull request is still open and carries no arming. Should the
read itself fail, the verb says an arming or a merge may have happened.

**Checks come before arming** (iss-2612231314447367, dcn-2612250053234426).
This applies to a pull request that the forge is not already keeping back for a
required check. It is kept back only with no review outstanding, and then in
either of two situations. In the first, a required check in the list has not
passed, nothing newer of the same name ended passed, skipped or neutral, and
the merge state is other than `CLEAN`, `UNSTABLE` and `HAS_HOOKS`. In the
second, the state reads `BLOCKED` or `BEHIND` and the head does not yet show
one of the checks that the base's branch protection or rulesets require.
Neither a missing review nor a bare `BLOCKED` counts: with a review missing,
merging over a red check would then need only the approval, and unresolved
conversations produce `BLOCKED` too. Arming under such a hold, the step names
the failures of checks that are not required. Apart from those, it names each
required check whose failure no longer counts with the forge because a later
run satisfied it.

For any other pull request the verb arms in two cases only: every check on the
list finished as a pass, a skip or a neutral result, or the list is empty (and
the step says it saw none). Either way at least three minutes must lie between
the reading and the later of the push and the pull request's last change,
measured with the forge's timestamps against the local clock. Otherwise the
step is stopped, nothing is armed and the note names what is in the way: a
check still running or not started, a failed one, a list too young to trust,
checks that cannot be read, or a merge state still being computed. A head that
is not the gated one is refused, as is a conflict this read finds, and the flag
below changes neither.

The reading lives in one function of the landing package, outside the merge
gate, because the gate also withdraws armings and a running check is no reason
to do that. It takes in the head's check suites as well: while a later job of a
workflow has not started, the listed checks can all be green although the suite
is still open. A suite counts if a workflow is behind it or it holds a check
run. A failure or cancellation drops out only when the latest run of that
check, under an unchanged workflow and event, succeeded in another, newer
suite. A suite that ended badly without a check run drops out only when the
latest suite of its workflow and event is a newer one that succeeded; a skipped
or neutral one leaves it standing. Past 100 checks the verb relies on the list
only with a required check in the part read and the state `CLEAN` or
`HAS_HOOKS`; past 100 suites it never does. With a required check in a cut list
of checks and neither state reached yet, the stop's first advice is another run
after the forge has come to report the pull request clean.

Whether to go past a check is for the person alone to decide. The flag does it
for a single run and names each check it went past, and the shell guard will
not let an agent use it. The verb leaves an existing arming alone, and neither
the re-arming after a release hold nor the queue watch looks at checks.

## The spot-check at a landing

A re-run that finds the branch landed observes the landing for the spot-check
(itd-2610301750162657, `internal/core/spotcheck`), and the `landed` step's note
carries the observation's line. In `auto` mode the gate's decision abcd takes
alone, and a re-arm the release hold makes, are each kept on the checkout's
local copy of the store (`refs/abcd/spotcheck`), with the mode's layer and
whether a review receipt named the head. While the window has not passed, the
observation reads the store as last fetched and pushes only records origin's
branch `abcd/spotcheck` lacks (read from `abcd-spotcheck`, an older release's
name, while origin holds no `abcd/spotcheck`, the first push carrying its
history on). Once it has passed it fetches the branch, takes
the verified round of the drand quicknet beacon that the window's close fixes
on the chain's pinned clock (asked by number once published, its signature
checked against the pinned key, ten seconds in all), draws by HMAC over the
round's randomness, and pushes the cycle over the tracking tip, tried once more
after a refusal. Every cycle read back is verified the same way and set aside
when it fails, and a branch that no longer holds this machine's high-water
mark is refused once a fetch confirms it (a copy only behind the mark, which
another clone on the machine moved, is fetched first). A draw reads only the
records no earlier cycle listed, and lists every record population whole, at
most 1,000 keys a window, the rest waiting for the next, so a later draw knows
each record already drawn from
([dcn-2611260013430233](../../../work/decisions/dcn-2611260013430233-the-technical-facilitator-under.md)).
Only typed fields reach origin, and an observation that cannot draw writes
nothing and leaves the landing proved. The branch takes no preflight receipt:
the pre-push hook admits it by a row of its own
([adr-2611251806496719](../../decisions/adrs/2611251806496719-the-spot-check-s-store-branch-is-pushed.md)).

## Trust boundaries

- The remote is `origin` alone, and its every fetch and push URL must be the
  repository the forge client resolves for the checkout. An SSH host alias (a
  host of one label, no dot) is refused by name, with the `insteadOf` rule
  that maps it in the URL's own form (scp-like or `ssh://`): the verb does not
  read ssh config. A URL on another real host is refused as a different host,
  and the advice is `git remote set-url`, or pointing the forge client at
  `origin` (`gh repo set-default`), never a rule that reroutes that host's
  traffic. The URLs are read again after the preflight, and a change
  is refused.
- The default branch the verb never pushes is the forge's own, asked in the
  same call, and it must match the one `origin` itself names (`git ls-remote
  --symref origin HEAD`, no fetch and no write); a forge and an `origin` that
  disagree are refused, naming both, and a forge or an `origin` that cannot be
  asked gets no gate and no push. The local `origin/HEAD` is no authority: a
  stale or missing one is reported in an `origin` step and passed over, the
  agreed default is the one the landed check fetches, and `origin/HEAD` is
  never written (iss-2610161831078335).
- A pull request from another repository is never armed (it is set aside
  when this repository's own is listed beside it), and one whose head on the
  forge is not the landed head is not armed. After a push that moved the
  branch, the pull-request listing alone is read again every 2 s, with at
  most 30 s of pauses in all (two real runs saw the forge lag the push by 12
  and 14 s; each read keeps the forge client's own timeout), and a head
  that never shows stops the step, naming the wait; nothing else repeats.
- The merge rule is read from the ruleset mirror at `origin`'s default branch
  as just fetched, never at the branch's tip: equally out of the branch's
  reach as the merge base, and fresher, so the branch cannot change the rule
  it lands by. The mirror is read from that commit's tree as git stores it.
  (The implement loop reads it at the lane's base.)
- The forge client's and git's environments are scrubbed of `GIT_DIR` and
  `GIT_CONFIG_*`, as the networked git runner's are. A local git command (the
  read of `origin`'s URLs) runs through `gitutil.LocalGit`, which adds none of the
  networked runner's settings. Under a test binary, networked git is
  restricted to local transports with no credential helper, so a test can
  neither reach a real forge nor ask anyone for a credential; outside one the
  person's own configuration applies unchanged.
- A credential in a URL that git or the forge client quotes
  (`scheme://user:token@`, `https://token@`) is dropped from every note and
  refusal.
- Nothing is written to the repository's or the queue's settings.
- What a provider review would send is held to the private names list and the
  outbound embargo check before the call. A public advisory id of another
  project passes only when it is named on the command line, and the refusal
  prints the check's own note.

## Configuration

`land.push` and `land.enqueue` are booleans, both true by default, read
through the layered configuration reader from `.abcd/config.json` and
`~/.abcd.noindex/config.json`
([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)).
The repository layer is read in the working directory's checkout and in the
landed branch's own, and both count. The precedence is deliberately
asymmetric: off wins from any layer, so the machine's file can switch an
outward act off for every repository and no repository's file switches it
back on. A home the reader refuses hides the machine's file, and with it any
off there, so both acts read as off and say why. A flag turns either act off for one
run (the appendix lists them); no flag turns one on. A step that is off names the layer and
file that turned it off.

## Exits

Exit 0 when every step did its act or said why it stopped or left the merge
to a person. Exit 2 on a refusal, which names the steps done before it,
reservations that cannot be fetched before the push and an announcement that
cannot be published before it included. The
JSON document carries `branch`, `head`, `checkout`, `default_branch`, `push`
and `enqueue` (each `key`, `on`, `layer`, `origin`), `pull_request` and
`pull_request_url` when one was found (or the forge proved the head merged,
the merged pull request's),
`pushed` when the push sent a commit, `landed` when the head had already
landed, and `steps`, each
with `name`, `status` (`done`, `skipped`, `off`, `stopped`, `left` or
`landed`; the steps are `origin` when it reports a stale default, `gate`,
`announce`, `withdraw` when it takes off or leaves an arming before the push,
`push` and `enqueue`, or `land` alone), `note` and an optional
`command`; and `notices` when there are
lines to show beside the steps (a release dated ahead that the hold did not
count, a stop file the read refused, a stop another account left). The review act's document carries `commit` and `receipt`, the
receipt's path, with `rests_on` for a delta review, and the approval act's carries `commit` and `approval`, the
recorded approval's path. The pull-request state report's document carries
`pull_requests`, one entry per pull request it asked about, and the review
brief's carries `commit`, `rests_on` for a delta, and `brief`, the text it
printed.

A landing a person's stop holds exits 3, contention: while a person's stop
holds, or the read cannot tell whether one does, nothing more is pushed, armed or queued, and
the refusal names who set it and when, or why the read could not tell, with the steps done before
it. Only the person's own lift ends a stop, and putting the setting back ends a read that cannot
tell. A file the read refused and a stop another account left
are no stop, and each is named among the notices. Recording an approval or a review lands nothing
and is not held, and a landing with both acts off does nothing for a stop to hold. A pull request
armed before the stop can still merge under it.

A landing a release cut holds exits 3, contention, as every verb that backs
off does (itd-2609151838312703 C7, spc-2610150728396006 step 4). After the
gate and before the push, the verb fetches the reservations, which reads
`origin`'s release tags with them, and makes the implement loop's land-fence
judgement through the one primitive both call (`claim.FetchMergeHold`): while
a release is being cut by any session but this copy's own, an unreadable
release reservation within its hold included, nothing is pushed, armed or
queued, and the refusal names the release, its holder and until when. The
push is held as well as the arming, because a push onto a pull request
already armed can merge it. A fetch that fails refuses the landing too, since a
hold it cannot see may be there, but as exit 2, not 3: nobody is known to hold
the release, and an automation backing off on 3 would wait on no one. A
checkout with no `origin` is not held. The copy cutting the release lands
through its own hold: under the concurrent-sessions rule the cutting session
has the final say on what merges before its tag. The hold is judged for the
checkout the verb runs in, whose copy key the reservation verbs there use,
not for the worktree that has the branch checked out.

A release reservation dated more than `lease.Skew` (five minutes) ahead of
this clock holds a day (an unreadable one two hours) from this checkout's first
sighting of it, which the judgement keeps in the local tier whichever fetch
brought it. A checkout that cannot keep that sighting, with no local tier or
one it cannot write, would count such a release from every reading, so it
does not count it at all: the landing goes on, and one notice line on stderr
(and `notices` in the JSON document) names the release. The tier is never made
for it. An honest cut is reserved on a clock within five minutes of the
reader's, so this lets no landing past one, with one limit: a cutting copy
whose clock runs more than five minutes fast is not counted by a checkout that
cannot keep a sighting.

## Where this sits

- The records: iss-2610150524235929, iss-2610150524246898,
  iss-2610090642376032.
- The shared primitives: `internal/core/landing`, which the implement loop's
  land stage also reads its receipt lookup, forge client and ruleset mirror
  through.
- The release hold: `internal/core/claim` (`FetchMergeHold`), shared with the
  implement loop's land fence.
- The announcement before the push: `internal/core/claim`
  (`AnnounceBeforePush`), shared with the implement loop's landing and the
  code [`abcd announce`](38-announce.md) runs.
- The plugin surface: `commands/land.md`.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd land`

Sub-verbs: `abcd land review`.

| Flag | Type |
|---|---|
| `--approve` | bool |
| `--builder` | string |
| `--cause` | string |
| `--disposition` | stringArray |
| `--ignore-checks` | bool |
| `--new-sheet` | bool |
| `--no-enqueue` | bool |
| `--no-push` | bool |
| `--record-review` | stringArray |
| `--record-round` | stringArray |
| `--rests-on` | string |
| `--review-brief` | string |
| `--reviewer` | stringArray |
| `--state` | bool |

### `abcd land review`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--allow` | stringArray |
| `--effort` | string |
| `--first-byte-wait` | duration |
| `--max-cost` | string |
| `--model` | string |
| `--out` | string |
| `--project` | bool |
| `--role` | string |

<!-- surface-appendix:end -->
