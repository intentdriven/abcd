---
name: launch
description: "Preview the release cut, the launch bundle, its secret scan and the gates: Writes its pre-flight report and timing to the local tier; refuses without --dry-run."
argument-hint: "[--dry-run [--list | --show <part>] [--deep-smoke] [--baseline <vX.Y.Z>] [--fetch-baseline]] | ship [--changelog-json <path>] [--payload-dir <dir>] [--allow-dirty] [--fetch-baseline] [--refreeze <reason>] [--dry-run] | archive --out <dir> [--tag <vX.Y.Z>] [--verify] [--repository <owner/name>] | manifests --tree public|dev [--root <dir>] | receipts [--carry <sha>] | reland [<pull request>] [--assisted-by <Vendor>:<model-version>] | pin [--tag <vX.Y.Z>] | scaffold [--confirm] [--dependency-reauthor]"
block: people
---

# `/abcd:launch` release preview and release cut

<!-- generated: ask-the-binary -->
Before you fill in an input for this command, run `"${CLAUDE_PLUGIN_ROOT}/abcd" explain launch`, and where its answer and this page disagree, follow the binary, since this page may be older than it.
<!-- /generated -->

`abcd --help` lists `launch` in the person's release group. The preview
(`--dry-run`) also renders the release cut the next ship would make; there is
no separate changelog command.

Two flows over the abcd binary, kept apart on purpose:

- **preview** (`dry-run`) — the bundle, the scan, the pre-flight gates, and the
  release cut: the version the release would carry, the records it is made of,
  and the guard verdict. Its writes are its pre-flight report, under the
  gitignored `.abcd/.work.local/logs/launch/`, and its line in the cut-timing
  log (below).
- **ship** — the release cut: derive the version from what shipped, compose the
  changelog prose and the release page, write them. It writes the dated section
  of `CHANGELOG.md`, the release page `RELEASE.md`, the outgoing page's copy
  under `.abcd/development/releases/`, the `target_release` line of every
  planned intent whose target the cut passed, moved to `next`, and, in a
  repository whose `.abcd/config.json` declares `release.digest`, the cut's
  release appended to that JSON file (its tag, the tag it was cut from, and
  each changelog line with the records it cites and their impact; abcd's own
  is the digest its binary embeds); in a repository that publishes a versioned
  plugin it also renders the release's plugin archive and reports its address
  and digest, but leaves `.claude-plugin/marketplace.json` naming the previous
  release's archive, which exists.
  It **never publishes**.

Neither flow publishes. Where the repository has the
`.github/workflows/auto-release.yml` abcd writes, tagging is that workflow's job:
it reads the dated heading `ship` writes once that reaches the default branch. A
repository that keeps its own `release.yml` or `release.yaml` is written no such
workflow (*Scaffold*, below), and nothing tags the merge there: you tag the
merged commit and push the tag. A third verb, **archive**, is the release
workflow's half: it renders the plugin archive from a commit and proves the
committed pin names either the previous release's archive or exactly this one.
A fourth, **pin**, moves the marketplace entry to the new release's archive
once the release serves it and it matches a render of the tagged tree (step 7),
so a listed archive always exists.

## The artefact declaration

Every verb runs against what the repository says it ships, declared once in
`.abcd/config/artefact.json`:

```json
{
  "kind": "binary",
  "lockstep": ["package.json", {"path": "app/meta.json", "json_pointer": "/release/version"}],
  "site": false
}
```

- `kind` — `plugin` (a harness plugin: the payload, manifests and catalog the
  gates already judge), `binary` (a built program, a Go binary in the first cut)
  or `application` (an application with its own build and publish steps). Any
  other value is refused by every verb, naming the kind and the accepted set,
  before anything is written. `binary` and `application` behave identically in
  every verb: the same preview, lockstep check, scaffold file set and release
  gate. Neither names a toolchain; the verify job's Go leg follows `go.mod`, not
  the kind. The two names record what the repository ships, and choosing one
  over the other changes nothing the release does.
- `lockstep` — for a kind other than `plugin`, the JSON files held in lockstep
  with the version-location primary: each carries the version at its own
  `json_pointer`, or at the primary's when it names none. A plugin's lockstep is
  the pinned manifest table, so a list declared for one is refused. A cut writes
  no version into any of these files: the change you release sets it. The
  primary is named in `.abcd/config/version-location.json`, which a list needs:
  `{"outcome": "accept", "blocked": false, "manifest_path": "package.json",
  "json_pointer": "/version"}`. Where the files carry no version they are left
  so; where any carries one, every one must agree with the primary.
- `site` — the release-rendered site opt-in, read and validated but not yet
  acted on.

The keys are read exactly as written: a key the declaration does not admit, a
key repeated at any level, and a lockstep entry key spelt in another case
(`PATH` for `path`) are each refused, before anything is written.

`ahoy install` writes the declaration: a repository carrying
`.claude-plugin/plugin.json` adopts `kind: plugin` without being asked, and any
other is asked its kind. The preview and the scaffold choose what to read and
write by the kind, so they refuse a repository that has declared none, naming the
file and the kinds; `ship`, `archive` and `receipts` read an absent declaration as
the plugin shape and hold a present one to the same reader. The cut itself — the
derived version, the changelog, the findings gate and its deferral read — is the
same for every kind.

## Release day: what a human actually does

The rest of this page describes the verbs. This section describes the **day** —
what you click, what runs on its own, and where it stops and waits for you. Read
it if you are cutting a release and are not the person who built the machinery.

Nothing here publishes by accident. The release is decided at the merge, which
waits for the sign-off on the cut (step 2a) and passes the required checks and
the merge queue. Publishing cannot be undone, so a repository can add a second
stop after the merge: A required reviewer on the deployment environment its
release job runs in. Without one, the run publishes as soon as it reaches that
step.

### The shape of it

| # | Step | Who |
| --- | --- | --- |
| 1 | Run the two semantic passes; record their receipts | you, with the agent |
| 2 | Prove the release gate locally | you, one command |
| 2a | Sign off the cut, once step 2 exits 0 | you; the agent under your standing permission |
| 3 | Open the release PR, wait for green, merge | you, in GitHub, or the agent under that permission |
| 4 | Tag the release | automatic with `auto-release.yml`; otherwise you |
| 5 | Build, checksum, attest, create the Release as a draft | automatic, or **stops and waits for your approval** when the `release` environment carries a reviewer |
| 6 | Attach the website, publish the Release, deploy the website | automatic, after step 5 |
| 7 | Update your plugin and check what you got | you, locally |
| 8 | Run the release's retrospective and file it | you, with the agent |

Where `auto-release.yml` tags the merge, steps 4-6 are one GitHub Actions run.
Where the repository has no such workflow, step 4 is yours, and what the pushed
tag then starts is the repository's own. You do not visit Cloudflare: the site
deploy is invoked by the release workflow, so step 6 follows step 5 in the
same run, and an approval of step 5, where one is required, releases step 6
with it. The Release stays an unpublished draft until step 6 has attached the
website's archive to it, so it becomes public with every asset already
attached; there is nothing extra to click.

### Before step 1 — make the release's worktree

The cut has a worktree of its own. abcd refuses an agent a commit, a switch of
branch or a restore in a repository's main checkout (`/abcd:guard`); a person at
their own terminal is not refused. Make the worktree first:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy worktree add release-vX.Y.Z
```

It makes a new branch of that name from the default branch, the release branch,
and prints the worktree's path. Run the cut from that path: the reservation, so
that the freeze is noted in the copy that cuts, then the roll, the receipts and
their check. Every commit of the cut is made there. Any other change this page
asks for, such as a fix to the default branch, a repair or the retrospective, is
committed in a worktree of its own, made the same way under another name, and
lands like any other change.

### Before step 1 — hold everyone else's merges

From that worktree, the copy that will cut it, reserve the release before
anything else in the cut:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve rel-vX.Y.Z --json
```

While that reservation is live, every other session's land step (an
`implement step` arming a merge, or `abcd land`, under any account, on any
computer) refuses to arm, names your holder id and the release, and leaves its pull
request open for you to merge or hold; `/abcd:peers` shows other sessions
"release vX.Y.Z being cut by <your holder id> (claimed): merges are held; the hold
lapses at <time> unless the cut renews it" (the `h_…` id `abcd reserve
--holder` prints), and shows this copy "you
are cutting release vX.Y.Z from this copy: every other session's merges are
held". It takes no footprint and holds for a day. If the cut runs longer,
run the same command again from the same copy to renew it for another day.
Unrenewed, it lapses at that time: from then no merge is held, and other
sessions land without waiting for anyone to say so. It ends by itself once the
tag `vX.Y.Z` is on `origin`, pushed by the `auto-release.yml` workflow where the
repository has the one abcd writes and otherwise by you; if you
abandon the cut before then, release it with
`"${CLAUDE_PLUGIN_ROOT}/abcd" reserve rel-vX.Y.Z --release --json`. `launch
ship` does not take or release it for you: it pushes no tag, and the ship steps
run many times in one cut. The hold
binds abcd's own land steps, the implement loop's and `abcd land`; a person merging by hand on the forge is not
stopped by it, which is why step 3 still says to tell people.

The reservation also takes care of the merges armed before it. Reserving the
release withdraws every pull request into the default branch that has
auto-merge on or sits in the merge queue, the release pull request from this
checkout's branch excepted: it records each on the reservation with the form
it was armed in and its head, then turns the auto-merge off and takes the
entry out of the queue (`withdrew` in `--json`, a `withdrew:` line in the
text). The cut starts from a frozen branch. Each withdrawal is made through
`gh` under its token's account, and none is made when that account is not
yours as the reservation names you. One release is cut at a time: a second
release reserved while this one is still being cut backs off, whether its
lease is live or lapsed with pull requests still withdrawn or admitted. A
tombstone over it that its holder did not push ends nothing, so the second
release still backs off; and while the forge's record of pushes cannot settle
whether a tombstone ends it, it is read as still being cut, and the back-off
says why, until the record settles it or this copy has failed to settle it
for 14 days. To let one of them into the
cut, admit it from the same copy:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" reserve rel-vX.Y.Z --admit 1234 --json
```

which records it admitted, then re-arms that pull request in its recorded
form, pinned to the head it had when withdrawn; one whose head moved since is
refused, for its owner to re-arm, and the launch check passes an admitted one
only at the head it was admitted at, and only as your own newest push to the
release's branch records it. Every other withdrawn pull request is
re-armed the same way when the release ends. It ends on `--release` from
this copy, on a tombstone that is its holder's own newest push to its branch
(as the forge's record of pushes says), or with its tag on `origin`; after a tag or a
tombstone another copy pushed, the next reservation act of any copy of
yours (a reserve, a build or drain start), or its next `abcd peers`,
re-arms them (`abcd status` fetches the reservations and re-arms nothing). **A lapsed lease ends the cut five minutes later.**
The reservation holds for 24 hours and nothing renews it by itself: past that,
while it still holds pull requests withdrawn or admitted, the launch check
refuses the cut and `abcd peers` reports the lapse; five minutes after it
lapsed, the next act of any copy of yours ends it and re-arms what it withdrew
(dcn-2610271926369425). To go on with the cut, renew it first by reserving the
release again from this copy. A lapsed release that holds
nothing is abandoned: it is neither reported nor a reason to refuse, and the
check judges the merges armed as for a copy holding no release. One whose head moved,
that was closed or merged meanwhile, or that can merge now with no merge
queue to put it in (abcd never merges it for its owner), is skipped and named
for its owner. A copy of another person never re-arms your withdrawals: it
names them instead. The hold also comments on each pull request it
withdraws, admits, re-arms or leaves for its owner, one fixed sentence naming
the release (see `/abcd:reserve`), so its owner sees why it stopped and when
the hold ended.

A withdrawal the forge refuses (no permission, no network) is named by number
and reason (`forge_failures`, and a `warning:` line on stderr) and the
reservation stands, recording it `kept`: reserving the release again from this
copy tries the withdrawal again. Pass every such line on to the user. The launch check
below then refuses the cut while that pull request is still armed.

**The reservation is the freeze.** It notes the commit `origin`'s default
branch names as its own fetch left it (`freeze` in `--json`, a `freeze:`
line, which says whether the freeze was noted now or kept from an earlier act),
in this copy's local tier. Only a reservation made afresh takes one: a
renewal, a take-over or a cut resumed after its lease lapsed keeps the note its
copy holds, and a take-over into a copy that holds none takes none, so a cut
resumed there is never refused for the branch it was already cut from
(dcn-2612030049145636). A renewal or a take-over that finds no note names both
ways on, since a renewal after a take-over reads like one in the copy that first
reserved the release: that copy's note, copied here, keeps the freeze, and
`--release` then reserving again takes a new freeze and drops the old one. `--release` clears the note, and so does a `--release`
that finds the reservation already released. Cut the release branch
from that commit, not from a default branch that moved since: in the release's
worktree, `git merge --ff-only <commit>` brings a branch made before the freeze
up to it. `launch ship` names the freeze and the time since it, and
the roll refuses (exit 2, nothing written) a cut whose base on the default
branch is any other commit, naming both and how many commits the default
branch moved, unless `--refreeze <reason>` says why the cut takes the later
base; the report carries the reason. A pull request still open at the freeze
waits for the next release rather than holding this one
(iss-2612022218224985).

### Before step 1 — refresh the rate table

In abcd's own repository alone. Before each cut, and at least every 14 days, read
again every page named under `pages` in `internal/core/spendlimit/rates.json`:
the provider's pricing page (`pricing`), its model versions page (`versions`),
its thinking guide (`thinking`) and each model's own page. An entry's age runs
from the oldest page it reads, so one page left out keeps it as old as it was.
Update every price, window and limit
that differs, and set the day under `read` of each page you read, by its UTC
date.

Fill each entry's `by_location` from the pricing page too. Where the page gives
the model one price, `several` is `false` and nothing is listed. Where it gives
several by location, `several` is `true` and they are listed by kind: under
`prices`; under `long_prompt_prices` where the entry has a long-prompt price; and
under `change_prices` and `change_long_prompt_prices` for the prices after an
announced change. A tier lists at least two figures for every kind the entry
prices in it, one that costs the same in two places written twice, and none for a
kind it does not price there. The entry's own price is at least the highest
listed. abcd refuses a table that leaves `by_location` out or breaks one of these.

Then have a second reader, who has not seen your figures, read the same
pages the same day and write down their own; compare the two field by field, and
settle a difference from the page, never by taking one side's figure. A page that
cannot be read, or a figure that is not on it, stops the refresh: never fill an
entry from memory. The check holds the dates in the table and cannot tell that a
page was read, so the dates are the reader's word.

### Before step 1 — learn the macOS suite's verdict

In a repository whose release workflow runs a macOS suite (abcd's own does, in
`release.yml`), a red suite stops the release only after the release pull request
has merged, and the run that failed waits for someone to look. Learn the verdict
first. The workflow `status.scheduled_workflow` names (`ci.yml` in abcd's own
repository) runs the same suite nightly, but the forge can start a schedule hours
late, so dispatch a run of it on the default branch and wait for it to complete:

```bash
gh workflow run ci.yml --ref main
```

Then ask the forge for its verdict and read it back:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" status
"${CLAUDE_PLUGIN_ROOT}/abcd" launch --dry-run --json
```

`abcd status` keeps the latest scheduled or dispatched run's verdict on this
machine; the preview's `macos-suite` row reads it without asking the forge. It
refuses on a macOS job that failed, timed out or was cancelled on its runner (a
shard past its `timeout-minutes`, or one stopped by hand, arrives cancelled), and
such a red under two days old keeps refusing until a run that passed on `HEAD`'s
line comes after it. It passes on a green whose commit is `HEAD` or an ancestor of
it, read from an ask under six hours old. It warns, refusing nothing, on
everything that is not a verdict on the code: shards that never got a runner, a
newer run still going (re-running a run's failed jobs makes one, so run
`abcd status` again once the re-run ends), no such run in the last 48 hours, or a
reading that is missing, stale or unreadable.
For a failure, read the run, land the fix from a worktree of its own, dispatch
again and repeat; for a shard stopped on its runner, dispatch again or re-run
the job; for a shard that never got a runner, re-run that run's failed jobs
(`gh run rerun <run-id> --failed`), then `abcd status` again. The cut's own
pre-flight (step 3 of *Ship* below) refuses on the same failure before it writes
anything.
A fix landed after the reservation moves the default branch past its freeze, and
a release branch cut from the freeze never sees the green on the fix, so the red
keeps refusing there. Cut the release branch from the fix instead (in the
release's worktree, `git merge --ff-only <fix>`), and pass
`launch ship` `--refreeze <reason>`: the hold stays on and the report carries
the reason. First list what that later base takes in, with
`git log --oneline <freeze>..<fix>` (the freeze commit is the one the `freeze:`
line names), since a merge made by hand on the forge can land after the freeze
too, and let the reason name each commit it lists. Releasing the reservation to
take a new freeze is no way past here: the release ends the hold and re-arms
every pull request it withdrew before the new freeze is taken.

### Step 2a — the sign-off, after the receipts

The sign-off is asked for last. Ask the technical facilitator, who approves the
cut, under a `Tech` chip, and only when `abcd launch receipts` (step 2) exits 0
on the head to be merged: every review `release.yml` requires, in abcd's own
repository both docs reviews, then has a passing receipt naming the content
commit, and nothing that review reads has changed between that commit and the
head. A review that runs after the yes brings corrections, and each one needs
its reviewers again
(iss-2612281624101979). A later commit that changes what a review reads makes
that review owed again, and the sign-off waits for the check to exit 0 once
more. The preview's `semantic-receipts` row says which of the two states holds.
Only the sign-off waits: an owed review never refuses the reservation, or its
renewal, take-over, admission or release. abcd cannot stop the question being
asked early, so hold it yourself. While the technical facilitator is on auto,
the question gives the line
`Only you: release-signoff, commands/launch.md leaves this to you`.

The yes is the person's. One thing lifts it: their standing permission to
release while the technical facilitator is on auto, recorded in the
repository's own rules (`.abcd/rules.json`) and naming the repository it was
given for, by owner and name. Only the person gives or widens one; a session
never writes one of its own accord. Read it only as origin's default branch
holds it, at the time of the step:

1. Check with `git remote get-url origin` that origin is the repository the
   permission names. A copy under another owner gets nothing from it.
2. Fetch the default branch (`git fetch origin <branch>`), then read the rule
   with `git show FETCH_HEAD:.abcd/rules.json` and `facilitator.mode` with
   `git show FETCH_HEAD:.abcd/config.json`, never from the checkout's copy. A
   rule or a decision on another branch, or in an old checkout, gives nothing.
3. If the fetch or a read fails, or the default branch commits no
   `facilitator.mode`, there is no permission: ask the technical facilitator,
   with the line
   `Only you: release-signoff, commands/launch.md leaves this to you`.

Where the permission holds and the mode reads `auto`, take the step yourself on
the same condition, and tell the person when the release is out, or that it
slipped. abcd reads no such permission and grants none, so auto alone is not
one. The permission covers the sign-off and no other act, and every gate still
has to pass. A required reviewer on the release environment (step 5) still waits
for that reviewer.

### Step 3 — merging, and the one hazard

Merge the release PR the normal way, from the PR page's **Merge pull request**
button (or the merge queue if the repository uses one). Where step 2a was yours
under the person's permission, land it the way you land your own finished work.

**Then let nothing else merge until the tag exists.** This is the only part of
release day with a trap in it. A change that merges in the gap can be published
with no reviewer having read it: the release job judges the receipts you just
recorded by the commit they name, not by what merged afterwards, and if the
release run fails or is replaced before it tags, the next push's run tags the
newer commit, that change with it. The changelog does not list it either. Where
`auto-release.yml` tags, the window lasts until the `tag` job runs, which waits
for `verify` (and, in abcd's own workflow, the macOS suite's `macos-gate`) to
pass.
Where you tag by hand, tag the release pull request's own merge commit, not
whatever is newest on the branch, and the window lasts until that tag is on
`origin`.
The release reservation you took
before step 1 holds every other session's land step until the tag exists, and
withdrew every merge armed or queued before it. Right before you merge the
release PR, run the preview once more (`"${CLAUDE_PLUGIN_ROOT}/abcd" launch
--dry-run --json`): its `merge-hold` row refuses while any pull request into
the default branch is armed or queued and the reservation has not admitted
it, such as one a person armed by hand on the forge since, naming each. Tell
anyone else working in the repository by hand to hold too.

### Step 5 — the approval gate, when there is one

Step 5 builds four platform binaries stamped with the tag, renders the plugin
archive (`abcd-plugin-vX.Y.Z.zip`) and proves the catalog still names the
previous release's archive (or exactly this one), checksums exactly those bytes, signs a provenance attestation, creates the
GitHub Release as a draft with the binaries and the archive attached, and
verifies the draft's downloads against that attestation. Step 6 then attaches
the website's archive, checks every asset of the draft again, publishes the
Release and deploys the website from the tag. It is the step that puts bytes in
front of the public, so a repository can gate it: A required reviewer on the
deployment environment the release job runs in (`release`, in abcd's own
workflow) pauses the run here. The reviewer requirement lives in
the repository's environment settings rather than in a workflow file, and the
scaffold-parity test fails any edit that drops the `environment:` binding from
abcd's own job. A managed repository's release workflow binds no environment
until it adds one, so a reviewer alone pauses nothing there.

**With no reviewer**, the run goes on to publishing once `verify` (and, in
abcd's own workflow, `macos-gate`) has passed and `tag` has tagged the commit.
There is nothing to approve, and the next thing to do is step 7.

**With a reviewer**, the release pauses when it reaches the `release` job,
once the jobs before it have passed. **It
will not continue until you approve it**, and nothing tells you unless you look.

Where to look, easiest first:

1. **Your GitHub notifications.** You are a named reviewer on the `release`
   environment, so GitHub emails you and shows a notification when a deployment
   needs review.
2. **The repository's Actions tab** — `https://github.com/<owner>/<repo>/actions`.
   The top run shows a yellow **Waiting** badge.
3. **The run page itself**, `https://github.com/<owner>/<repo>/actions/runs/<run-id>`.

On the run page a banner appears at the top: **"Review pending deployments"**.
Click it, tick the **release** environment, optionally leave a comment, and click
**Approve and deploy**. What you are approving is everything step 5 and step 6
do, described above.

**If the banner does not appear**, the run has not reached that job yet. The
jobs before it check the commit the tag will name (`verify`, which in abcd's
own workflow reads the merge queue's Linux check on that commit instead of
running the tests again, and there `macos-gate`, which needs each of the five
macOS suite shards to have passed, or to have been unable to run while a passed
`ci.yml` run of the schedule or a dispatch on exactly this commit stands in),
then `tag` tags it. Wait for each job before `release` to go green.

**No install window.** The release PR leaves the catalog on `main` naming the
previous release's archive, which exists, so a plugin install or update during
the run, or after a run that failed, gets the previous release rather than a
404. The catalog moves to this release only in step 7, after the Release is
published (iss-2612040956085416).

### Step 7 — afterwards, move the catalog and check what you actually got

The cut is not done at the tag: until this step lands, every install and update
gets the previous release. While it is owed, `abcd status` and the prompt's
STATUS block say so in every session (`pin_owed`, `/abcd:status`).

Once the Release is published, move the plugin marketplace entry to its archive
from a worktree of its own, brought up to `main`, and land the change.
A release cut from a maintenance branch is pinned from that branch: `launch pin`
refuses a tag whose commit is not on HEAD's first-parent line.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch pin            # or --tag vX.Y.Z
```

It first renders the plugin archive from the tree the release's tag names, in
a private clone, exactly as the release gate renders it, so fetch the tags
before you run it. The tag's commit has to be on HEAD's first-parent line. Where
pull requests land as merge commits, a commit that arrived inside one is not on
that line; where they land by rebase or fast-forward, every commit of a pull
request is on it and passes. A tag off that line is refused before anything is
rendered or fetched, and so is a shallow checkout that cannot tell
(`git fetch --unshallow`). The check judges the line, not which branch is
checked out, so run it on the default branch or the maintenance branch the
release was cut from. **A tag on neither branch's first-parent line must not be
pinned**: anyone who can push tags may have placed it, so never check out another
branch to make it pass. It then fetches the release's `checksums.txt` and plugin
archive from the repository `plugin.json` names, refuses unless the served
archive, its checksum and the render all agree, and pins
`.claude-plugin/marketplace.json` to the archive's address and the render's
digest, refreshing the surface snapshot beside it. A served archive the tagged
tree does not render is refused even when `checksums.txt` agrees with it, so
the catalog's digest always answers to the tagged tree. It exits 1 and
writes nothing while the release does not serve the archive, so run it again
once the publish finishes; it never moves the entry back to an older release. The release run cannot make this move itself: it pushes to no
branch, its commit would carry a bot author the attribution gate refuses, and
`main` takes changes only through the merge queue.

Publishing does not change the copy of abcd on your machine. Once the moved
entry has landed, take a plugin update in your agent harness (in Claude Code: `/plugin`, then update the abcd
plugin — the update downloads the pinned archive of the release you just cut,
which needs Claude Code v2.1.224 or later), then start a new session and check:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" --version
```

It should report the version you just released. If it still reports `dev` or the
previous version, the update has not taken effect — the plugin's binary tracks
the newest **published release**, and its provisioning skips the check when a
binary is already in place, so it needs the plugin update to fetch a new one.

### Step 8 — close the cut with its retrospective

A cut is not finished until its retrospective is filed. Once the Release is
published, look back on it while it is fresh: the cut's last line says the
retrospective is owed and names the commands. In a host session, run
`/abcd:reflect <release-tag>`: it renders the seed (`abcd reflect
<release-tag>`), dispatches the `reflection-composer` agent, which asks the
product thinker the four questions one at a time, and files the answers with
`abcd reflect write <release-tag> --answers <file>`. With no host session, the
person runs the same interview from a Terminal with `abcd reflect interview
<release-tag>`, which files it through the same write. The README it writes to
`.abcd/development/retrospectives/<release-tag>/` is committed like any other
record: write it from a worktree of its own, brought up to `main`, since an
agent may not commit in the main checkout, and land it. A release that shipped
no intent has nothing to reflect on and owes none.

Until it is written, the board (bare `abcd`, either view) names the releases
whose retrospective is owed, newest first: the newest three, a count of the
rest, and `abcd reflect <release-tag>` for the newest. It reads at most the 40
newest release tags. A release whose retrospective is present is never named, and
the store starts at its oldest retrospective: a release cut before the
repository kept retrospectives is not owed, and a store that holds none yet
owes the newest release's alone.

The seed shows how long the cut took beside the previous cut. Each phase abcd
runs appends one line to `.abcd/.work.local/logs/launch/cut-timing.jsonl` in
the main checkout, so a cut made in a linked worktree outlives the worktree:
the preview (`launch --dry-run`), the emit step, and the ingest step's
pre-flight, release record and payload render, each with its start, its end
and whether it was refused. A practice run (`--dry-run` beside
`--changelog-json`) times nothing, and an ingest that refuses the composed
changelog adds no line of its own; a pre-flight that ran before it keeps its
line, and a practice run's plan names the log wherever the real run would
append to it. The lines are filed under the cut's base
tag, the newest release tag when the phase ran, so every run before the tag
counts toward the same cut. abcd does not time the steps it does not run: the
docs review, the fixes, CI, the merge queue, the tag and the publish. The
gaps between the timed phases hold them. A failed timing write prints one
line on stderr and refuses nothing.

### When it goes wrong

These failures are worth recognising, because each looks like something else.
A repair below that takes a commit is made in a worktree of its own
(`abcd ahoy worktree add <name>`), since an agent may not commit in the main
checkout.

- **The run says `Waiting` for a long time and nothing happens.** With a
  reviewer on the `release` environment, that is the approval gate, not a
  hang. Approve it.
- **`site / docs`, `site / render` or `site / publish` failed.** The Release is
  still an unpublished draft, so nothing new is public and installs stay on the
  previous release. Re-run the failed jobs of the same run (**Re-run failed
  jobs** on its page, or `gh run rerun <run-id> --failed`): the render attaches
  the website's archive to the draft and `publish` publishes it. Where another
  run had stood in for a cancelled macOS shard, this runs that shard again too,
  so the publish waits on `macos-gate` once more; `tag` finds the tag it made
  and pushes nothing. The dispatch
  below does not help here, because it deploys published releases only, and
  neither does a later push to `main`: `auto-release` then fails its `detect`
  job and names this same remedy, since only the run of the tagged commit can
  finish its Release.
- **The Release is published and its run shows as failed.** In abcd's own
  workflow, `macos-gate` passed because another run stood in for a shard that
  was cancelled or never got a runner. The forge still counts that job, so the
  run ends red, and `runner-retry` leaves it alone. You see a red
  `auto-release` run whose `macos-gate` is green, with the notice *Another run
  stands in for macOS shards*, beside a published Release. The Release is
  complete: re-running the failed jobs only ends at `release` refusing a
  published tag. The project site follows only a successful release run, so it
  stays on the previous release until the next successful run on `main`, or
  until you dispatch it:

  ```bash
  gh workflow run project-site.yml --ref main
  ```

  With no tag input it renders the newest published release.
- **The release succeeded but `site / deploy` failed.** Known, recorded as
  iss-2608231912566984, and not a release failure: the binaries, checksums and
  attestation are published and correct, and only the website is behind. Deploy
  it with one command, which is the dispatch path `site.yml` documents as its
  emergency redeploy and treats as production by definition:

  ```bash
  gh workflow run site.yml
  ```

  With no tag input it resolves the newest published release. Reach for it when
  the chain's own deploy fails; a workflow reached by `workflow_call` resolves
  its environment secrets perfectly well, provided every caller above it passes
  `secrets: inherit` — measured on a canary secret, and pinned by
  `TestReleaseChainPassesSecretsAtEveryLevel`.
- **The emergency redeploy, or a provenance check, refuses a release older
  than v0.15.0.** Releases up to v0.14.2 were signed from the tag's ref,
  before the release chain moved to signing from `release.yml` on `main`. The
  pinned checks (`site.yml`'s redeploy, the chain's own verify, and the
  provenance check of `abcd update`) accept only the `main` identity, so they refuse those
  releases by design. v0.15.0 is the first release they accept. Do not
  loosen the pin to redeploy an old release: cut a new one, or dispatch
  `site.yml` with a tag at or after v0.15.0.
- **`verify` fails on `Semantic-gate receipts`.** The receipts do not match
  the commit the workflow derived from the receipts directory. On the
  `auto-release` path the gate runs before the tag, so nothing was tagged and the
  version is still free: land a follow-up pull request carrying the missing or
  corrected receipts, and its merge retries. A tag pushed by hand releases
  nothing: its own run stops at the `pushed-tag` job, and `verify` is skipped.
  The tag stands all the same, and `auto-release` never moves it: it releases
  from the tagged commit or not at all, so where that commit fails this gate the
  version is consumed. Step 2 exists to catch this before the merge — run it.
- **`verify` fails on `Plugin archive reproduces the committed pin`.** The
  catalog names neither the previous release's archive of this repository (the
  release CHANGELOG.md dates before this one) nor exactly the archive this
  commit renders: it names an older or a later release, or it was moved to this
  release by hand with a digest the commit does not reproduce, or the address
  is not this repository's release, because `plugin.json`'s `repository` names
  another one. On the `auto-release` path the proof runs in `release.yml`'s
  `verify` job, which the tag job needs, so nothing was tagged and the version
  is still free. Land a follow-up pull request that fixes `main`: put
  `.claude-plugin/marketplace.json` back to the previous release's entry, or
  correct `repository`. Its merge re-runs `auto-release`, which tags once the
  proof passes. A tag pushed by hand starts no proof (`pushed-tag` refuses its
  run and `verify` is skipped), and `auto-release` releases only from the tagged
  commit, so where that commit fails the proof the version is consumed: cut the
  next one. Catch it before the merge instead: in a source checkout of the
  release branch,
  `go run ./cmd/abcd launch archive --out "$(mktemp -d)" --tag vX.Y.Z --verify --repository <owner/name>`,
  naming the repository the tag will be pushed to, exits 0 when the release
  will pass. Without `--repository` a pin whose address names another
  repository passes locally and is refused in `verify`.
- **A test fails after the ship pull request merged.** The commonest
  failure: in abcd's own workflow `macos-gate` stops the run when a macOS
  suite shard's tests fail, as on a test that lapsed the morning of a cut, and
  a scaffolded `verify` stops it the same way on its own test step. On the
  `auto-release` path either runs before the tag, so in a run that has made no
  tag yet nothing was tagged and the version is still free. Re-run the failed
  jobs of the same run (`gh run rerun <run-id> --failed`; where `macos-gate`
  names a shard that stood down, all jobs, `gh run rerun <run-id>`); if the test
  fails again and no tag was made, land a pull request that fixes `main`, and
  its merge re-runs `auto-release`, which tags once the tests pass. The tag can
  exist already: an earlier attempt of the run made it (another run stood in for
  a shard that got no machine, a later job failed, and the re-run is what runs
  that shard), or a pushed tag is what started `verify` (a tag pushed by hand,
  or the repository's own release workflow calling abcd's gate). Then re-run the
  failed jobs the same way, and if the test fails again the version is consumed,
  so fix `main` and cut a new one. Until a release is published the catalog
  still names the previous one (**No install window**, above), so installs and
  updates get that release, not a 404.
- **The first release of a plugin archive.** A repository that has just
  declared `publishes_plugin_archive` has no previous release's archive for the
  catalog to name, so `verify` refuses, and its refusal prints the address and
  digest of the archive the commit renders. Pin those by hand: set the plugin's
  `source` in `.claude-plugin/marketplace.json` to `{"source": "archive", "url":
  "<the printed url>", "sha256": "<the printed digest>"}`, land that change, and
  the release proceeds; from the next release on, the catalog carries the
  previous release's pin and `launch pin` moves it. Until the first archive is
  published, that hand pin names an archive that is not there yet, so installs
  fail closed for that one window.
- **A new release never starts, and an older run sits `Waiting` forever.**
  Release runs are serialised, so one run parked at an approval that never
  came blocks every later one. Cancel
  the stale run from its page (**Cancel workflow**), and the queued one starts.
  Cancel it *after* your release PR has merged, never before.
- **Other people's pull requests stay disarmed after a cut, or the
  `merge-hold` row refuses on a lapsed reservation.** The release reservation
  withdrew them, and nothing re-arms them until the release ends: its tag on
  `origin`, `--release`, or a tombstone on its branch its holder pushed (one
  they did not push ends nothing, and is named), or five minutes after its
  lease lapsed, at your next act from any copy while the cut's tip is your own
  newest push. To finish the cut, renew it
  from the cutting copy first (`abcd reserve rel-vX.Y.Z`); to abandon it, end
  it with `abcd reserve rel-vX.Y.Z --release`. When the
  cutting copy is gone (a crash, a deleted worktree), end it from another copy
  of yours: `abcd reserve rel-vX.Y.Z --take-over`, then `--release`. An
  `--admit` cut off before it armed its pull request is finished by running
  the same `--admit` again, or by the release's settle. A release named
  `unplaced` is one where the forge's record of pushes could not place your
  own newest push to its branch, so nothing of yours was acted on: the next
  abcd act of a copy of yours asks again, and when an app pushed above it,
  re-arm yours by hand (`/abcd:reserve` says more).

## Preview (`dry-run`)

Run:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch --dry-run --json
```

Then summarise the JSON for the user:

- `version` — the version the release would carry.
- `kind` — the declared artefact kind the preview ran against.
- `scanned_tree` — which tree the bundle and its scan cover: the plugin payload
  (the include set in `.abcd/config/launch-payload.json`), or, for a kind other
  than `plugin` that declares no include set, the tree the release tag would
  archive — `git archive`'s view of `HEAD`, `export-ignore` honoured — minus the
  record namespace, denied by the same rule a plugin payload is held to. Links in
  that tree are excluded (`symlink`): an archive carries a link as the path it
  names, not as content.
- `bundle.files` — the files the bundle would include (an array; report its length as the count).
  Each entry names its file relative to the repository, `resolved_path` included.
- `blockers` — the next cut's blocking findings by id, read against the latest
  release tag whether or not the cut can be read: `unfixed`, `deleted` and
  `uncommitted`, each empty when none (the plain render says none);
  `blockers_error` says why they could not be read.
- `scan.hard_fails` — secret/PII findings that would block the release.
  `scan.findings` keeps at most 10,000 of them; `scan.findings_omitted`, when
  present, counts the rest, and `scan.hard_fails` counts every one. In a
  repository that armed gitleaks in `.abcd/config/gitleaks.json`, gitleaks runs
  over every text file of the payload beside the native scanner and its
  findings count here too. Armed with no gitleaks binary installed, the scan
  lists the gap in `scan.unscanned` (as `(configured scanner augmenter)`, the
  reason in `scan.unscanned_why`) and counts it as a hard fail, so the release
  refuses until gitleaks is installed or the config sets `enabled` to `false`.
- `scan.unscanned` — payload files the scan could not cover, each with its
  reason in `scan.unscanned_why`, and the release refuses on every one. Only
  abcd's bundled list of binary extensions and filenames counts as reviewed.
  A file an entry in `.abcd/config/pii.json` sends to byte-only scanning is one
  of the unscanned unless its extension or name is on that bundled list: a skip
  fragment (`skip_path_fragments`) matches a path, not a kind of content, an
  extension or filename the repository adds (`skip_extensions`,
  `skip_filenames`) is the repository's own say-so, and byte-only scanning does
  not count as scanned.
- `scan.excluded` — payload files left out of the scan by choice, each with the
  reason its exclusion gives in `scan.excluded_why`. They are not read, never
  count as scanned, and do not refuse on their own; a payload the exclusions
  leave with no file scanned in full still refuses. An exclusion is declared
  in `.abcd/config/pii.json`, one entry per path fragment, and each entry needs
  a fragment and a reason:

  ```json
  {"exclude_path_fragments": [{"fragment": "testdata/vectors/", "reason": "published third-party test vectors"}]}
  ```

  A fragment matches whole path segments, wherever they appear in the path:
  `docs/notes.md` excludes that file and not `olddocs/notes.md`, and a
  fragment ending in `/` names a directory, so `generated/` excludes every file
  under a `generated` directory and nothing under `regenerated/`. A fragment
  starting with `.` and holding no `/` is extension-shaped: `.jar` excludes
  every file whose name ends `.jar`, and not `lib.jar.d/notes.md`.
  `scan.excluded` names every file it matched. A fragment that matches no
  payload file leaves nothing out, so a misspelt one would read as working:
  `scan.unmatched_exclusions` names it and the report carries a warning
  naming it, which refuses the release under `strict_warnings`. Correct or
  remove the fragment. An exclusion takes precedence over every skip entry,
  so it is the way to leave out a file a repository-added skip extension or
  filename matches. An entry with no
  reason, a blank fragment, a fragment of slashes alone, a fragment of
  punctuation alone (`.`), or a single-character fragment (`e`) makes the
  scanner unavailable, and the release refuses.

  A repository adds its own detections under `patterns` in the same file, each a
  new name with a `regex`. Three limits keep them quick to load and to run: at
  most 64 added patterns, each regex at most 4096 bytes long and compiling to at
  most 4096 instructions, and at most 32768 instructions across all of them. A
  file past any of these makes the scanner unavailable, and the release refuses;
  shorten a long alternation, or split the work across fewer, simpler patterns.
- `smoke.ok` — whether the payload would install (a plugin only; for another
  kind the `installability-smoke` row is `not_armed`, as are `hook-compliance`,
  the deep tier and the parity diff, each naming the declared kind): both plugin manifests parse,
  the marketplace source resolves, and every declared command, agent, skill and
  hook path is carried. `smoke.findings` names any path that is not.
- `deep_smoke` — present only when the preview was run with `--deep-smoke`: the
  installability smoke's deep tier. It materialises the payload in a private
  temporary directory and re-runs the binary there as an isolated child
  (`abcd launch smoke-pages`, hidden and operator-internal: its working
  directory, `HOME` and `TMPDIR` are the throwaway tree), which renders every
  declared command, skill and agent page's help and frontmatter. `deep_smoke.ok`
  says whether every page loads; `deep_smoke.findings` names each page that
  resolves on disk and would not load — a frontmatter block never closed, a line
  that is not a YAML mapping entry, a duplicated key, bytes that are not UTF-8, a
  skill with no name or description, a page with no help at all. Frontmatter is
  read as YAML reads it: a value continued on indented lines, a quoted or
  non-ASCII key, and a block closed by `...` all load. The tier costs a copy of
  the payload and one child process. The cut always runs this tier; offer
  `--deep-smoke` when the user wants the preview to say what the cut will.
- `parity` — the file-level diff between this payload and the previous
  release's. `parity.baseline` is the tag it was measured against (the newest
  release tag, or the tag given with `--baseline <vX.Y.Z>`), `parity.source` how
  that payload was read: `render-at-tag` (a fresh render of the tag in a private
  temporary clone, from this checkout's own git objects), `release-asset` (the
  tag's published plugin archive, fetched only with `--fetch-baseline`) or
  `none` (no previous release: a first launch, and every path is `added`, with
  `parity.note` saying why). A checkout missing the previous release's tag —
  cloned without tags, shallow, or a fork or mirror whose newest tag is older
  than the release `CHANGELOG.md` dates newest — is not a first launch and is
  not measured against an older release: `parity.refused` names the release
  `CHANGELOG.md` dates and the remedy (fetch the tags and history, or
  `--fetch-baseline`, whose verified archive is then the only baseline, since
  there is no tag to render at). Between a cut and its tag the checkout reads
  the same way — `CHANGELOG.md` dates the release just cut, which has no tag
  yet — so the preview refuses there too, naming the release as not tagged yet
  and `--baseline <newest tag>`, which measures against the release before it;
  the cut itself diffs before it writes its heading, and a second cut in that
  window refuses as a release in flight (exit 1) before any pre-flight runs.
  `parity.entries` lists
  every path `added`, `changed` or `removed` with its `digest` and
  `baseline_digest` (SHA-256); report the counts and the paths. The two stamped manifests are compared with their
  version keys removed (`parity.normalised`), and against a release asset the
  catalog, which the archive omits by construction, is named in
  `parity.not_compared`. A render at the tag is a shared clone of this checkout
  checked out at the tag in a private temporary directory, removed afterwards:
  a few seconds and a working tree the size of the tag's, on every preview and
  on every cut that renders a payload, which has no opt-out. A baseline that
  cannot be read sets `parity.refused` with a `refusal_reason` and lands in
  `would_refuse_on`; it is never an empty diff. A `--baseline` that is not a release tag in this checkout exits 2 by
  name.
  `--fetch-baseline` is the one network read the preview makes, and only on that
  explicit ask: it fetches the tag's `checksums.txt` and plugin archive from the
  repository `plugin.json` names, announces each fetch on stderr, refuses an
  archive whose digest the release's own `checksums.txt` does not vouch for, and
  falls back to a render at the tag, saying so, when the release publishes no
  archive. Its connection honours no proxy or CA variable (`HTTPS_PROXY`,
  `SSL_CERT_FILE` and their kin), as `abcd update`'s does, and every one that was
  set is named in `parity.env_ignored`, on the `--list` preview, and in the refusal
  when the fetch fails; the environment itself is left as it is. Never add the
  flag on the user's behalf.
- `gates` — every release gate and its disposition. Report the whole array,
  not a summary. Each row carries a `status` (`ran`; `not_armed` where the
  repository has not adopted what the gate reads, such as the documentation
  audit without a `.abcd/docs-lint.json`; `not_implemented`; `host-run`), a
  one-line `detail`, a `tier` (`hard-fail` refuses, `warn` surfaces) and its
  located `findings`. The pre-flight suite's rows are `marker-block`,
  `change-narration`, `dirty-tree`, `merge-hold` (hard-fail) and
  `documentation-auditor`, `hook-compliance` (warn). `merge-hold` lists every
  open pull request into origin's default branch with auto-merge on or in the
  merge queue, through `gh`, and refuses on each that this copy's release
  reservation has not admitted at its current head, the release pull request
  opened from the checked-out branch excepted, on an admission your own
  newest push to the release's branch does not record, or when that push
  cannot be found or placed in the forge's record of pushes, and on this copy's release
  reservation when its lease lapsed before the release ended while it still
  holds pull requests withdrawn or admitted; a listing the forge does not give
  refuses too. A `merge-hold-lost` row (warn) appears only
  when a recent release's branch dropped the record of withdrawn pull requests.
  It is `not_armed` where origin is not one repository on github.com.
  `macos-suite` (hard-fail) is the macOS suite's latest verdict on the default
  branch: the macOS jobs (a runner label beginning `macos`) of the latest
  completed run of the workflow `status.scheduled_workflow` names that a schedule
  started or a person dispatched (the latest by when it was created, never by
  when it ended), read from the macOS reading `/abcd:status` keeps on this
  machine in a file of its own, which a release that predates it never
  rewrites. The preview and the cut ask the forge nothing for it; `abcd status`
  asks. A macOS job that failed or timed out on its runner refuses, and so does
  one cancelled on its runner with no shard lost beside it, as a shard past its
  `timeout-minutes` or stopped by hand arrives; the line names the way out
  (`gh workflow run <workflow> --ref <branch>`, or re-run the job). Each is named
  in `would_refuse_on` as `macos-suite: …` with the run's URL, its commit and its
  age. Such a red under two days old keeps refusing until a run that passed on
  `HEAD`'s line comes after it: through a later run with no macOS verdict, a later
  green off `HEAD`'s line, and a later ask of the forge that failed. Once a green
  after it passed on `HEAD`'s line, a later green off that line does not bring the
  red back. A green passes on a commit that is `HEAD` or an ancestor of it, read
  from an ask under six hours old with no newer run still going, and the `--list`
  preview names that run, its commit and its age on a `macOS suite:` line.
  Every other reading is a warning that refuses nothing, even under
  `strict_warnings`: red only from jobs no runner ever took (GitHub could not give
  one, or the run was cancelled first; siblings cancelled beside such a shard are
  fail-fast's), jobs that ended with no verdict (skipped or neutral), a run that
  did not succeed with no job on a macOS runner (one that never started, say), a
  green on another line of history, a pass read from an ask over six hours old, a
  run newer than the latest completed one that was still queued or in progress
  when the forge was asked (a run whose failed jobs are re-run is one: the line
  names it and says the verdict waits for it, so re-read once it ends), no such
  run in the last 48 hours, jobs the forge did not list (with what the run
  concluded), and a
  reading that is missing, more than two days old, unreadable, or standing after a
  refresh that failed. Each says how long ago the forge was asked and names `abcd
  status`, which asks again, and `launch ship` prints the warning at the cut as a
  `warning:` line (`macos_suite_warning` in `--json`). The row is `not_armed`
  where the repository names no scheduled workflow, or the latest run succeeded
  with no job on a macOS runner. Relay a
  `macos-suite` warning as plainly as a refusal: it means nobody knows whether the
  suite passes on what is about to ship. `rate-table` is the table of model
  prices built into abcd, read from the tree being cut
  (`internal/core/spendlimit/rates.json`) by the UTC day each entry was read. It
  refuses in `would_refuse_on`, as `rate-table: …`, a preview's entry read more
  than 16 days before the cut and a fixed version's read more than 76, each of
  which stops pricing within 14 days, naming the entry, its read date and the
  refresh above; an entry whose read date is after the day of the cut; and a
  table that cannot be read or holds no entry. It is
  `not_armed` in a tree that holds no table, which is every repository but abcd's
  own. `semantic-receipts` (`host-run`) runs the check `launch receipts` runs on
  this checkout and says whether the sign-off on the cut may be asked (step 2a):
  it may where the receipt of every review `release.yml` requires names the
  content commit with a passing result, and otherwise the row says the sign-off
  waits and names each review still owed. A content commit whose version is
  already tagged is no roll, so there it waits too. That row is the one a
  release fails on most expensively, so never omit it.
- `would_publish` — **always `false`** in a dry-run: this command previews and
  never publishes, so it is not a verdict on the release. Read `gates` and
  `would_refuse_on` for that.
- `lockstep` and `retention` — the manifest-lockstep result and the release
  retention plan. For a kind other than `plugin` the lockstep check reads the
  primary from `.abcd/config/version-location.json` and every declared lockstep
  file, reads no plugin manifest, and refuses a declared file it cannot read by
  name; a kind with neither a contract nor a list holds nothing in lockstep, and
  the result says so. A source tree that commits a version is read at the
  `public` polarity, and `lockstep.tree` says so. Both feed `would_refuse_on`, so a lockstep drift or a
  retention refusal is invisible to anyone who reads only the gate list.
- `would_refuse_on` — if non-empty, every finding the pre-flight checks would
  refuse on, from every gate at once, so the user can fix them in one pass. A
  dirty working tree is among them: the preview has no override.
- `gates_run_in_cut` — whether `launch ship` runs those checks by itself. It does
  only where the repository publishes its plugin archive (a plugin can also ask
  with `--payload-dir`, and then a dirty tree is refused unless it is passed
  `--allow-dirty`). Where it is `false` the cut does not check these, the preview
  prints `the cut does not check these; settle them before you cut`, and you
  relay that with the list. The rate table is the exception: `launch ship`
  judges it whatever this field says, refusing with exit 2 and nothing written,
  and on a provider route before the composer there is paid. Where it alone
  refuses the preview prints no such line, and beside other refusals it prints
  `the cut checks only the rate table; settle the rest before you cut`.
- `warnings` — the warn-tier concerns. They refuse nothing, unless the
  repository's `.abcd/config/launch-payload.json` sets `"strict_warnings": true`,
  in which case each also appears in `would_refuse_on`.
- `report_path` — where this preview's pre-flight report landed
  (`preflight.json` and `preflight.md`), or `report_error` saying why it could
  not be written.
- `targets` — every planned intent that names a release it must land by
  (`target_release`, written by `abcd intent target`): its `id`, `path`, the
  `target_release` it names, and `invalid` when the value is not a legal
  target. The `--list` preview prints each on a `targeted:` line, in the cut
  below when the cut was read, and the pre-flight report lists them under
  *Targeted, not shipped*. A target is a report and never a refusal: it adds
  nothing to `would_refuse_on`. Relay the list, so the user sees what was
  meant to land and has not.
- `cut` — the release cut the next `launch ship` would make, read from HEAD at
  the checkout root: exactly what its emit step derives (*1. Emit the cut*
  below), with no prose, so no agent runs in a preview. Relay the derived
  `next_tag` and `impact`, the records under `added` and `removed`, which of
  them the release page would cite (`in_press_release`), the guard verdict
  (`guard`) and the findings verdict (`findings`). A refused cut (`ready`
  false) carries its `refusals`, each naming what blocks it; relay them as
  information. A refused cut changes nothing about the preview's exit: the
  preview exits 0 whenever it runs. When the cut could not be read at all, `cut_error` says
  why in its place. The `--list` preview renders the cut after the bundle report,
  under its own `abcd launch --dry-run —` line, as `launch ship` renders it.

In a terminal, `abcd launch --dry-run` without `--json` draws a summary: a short
warning for each gate row that did not run, a macOS verdict not confirmed
(`abcd status` reads it), docs wording warnings (`abcd lint docs`) and any other
warning; then one line per thing to act on, number first, with the command that
shows it on a grey line beneath, and the one command to run next:

      abcd launch dry run

      ! Not run: merge hold, receipts
      ! macOS suite not confirmed
        abcd status
      ! Docs wording warnings
        abcd lint docs

      ✗ 513  secret or PII hits
             abcd launch --dry-run --show scan
      ✓   5  checks passed
         31  stale markers
             abcd launch --dry-run --show markers
          2  records in the next cut
             v0.18.2 · fix

      Run abcd launch --dry-run --show scan

The scan's hard-fail findings are the hits; every other `would_refuse_on` line
is counted as a refusal (`--show refusals`); a check passed is a gate row that
ran with no finding and no refusal; a refused cut is a `cut refusals` line
(`--show cut`). The next cut's blockers are a `cut blockers` line, marked
when there are any and `0 cut blockers` since the latest release tag when there
are none; a blocker list that could not be read is a warning. The Run line
names the hits, else the refusals, else the refused cut, else the cut blockers,
else the stale markers, else `abcd launch ship`. `--show <part>` lists one
part: `scan` (each hit's `file:line` and kind), `refusals`, `markers` (each
stale marker's `file:line`), `warnings`, `blockers` (each blocker's id and
kind), or `cut` (the cut as `launch ship` renders it). `--list` is the whole detail described above. The summary is
never wider than 52 columns; with no colour it is the same text with no
escapes. `--json` is the same payload with or without `--list`; `--show` with
`--json`, `--show` with `--list`, and a `--show` naming no part refuse with
exit 2. The preview exits 0 whichever is asked.

This is preview-only: publishing is not driven from this command.

A repository with no `.abcd/config/artefact.json` is refused, naming the file
as the declaration's home and the kinds it accepts; relay it and point the user
at `ahoy install`. A repository that declares `kind: plugin` with no
`.abcd/config/launch-payload.json` has no plugin payload to preview: the preview
says so and names the release path a repository that ships no plugin has —
declaring its kind as `binary` or `application`, `launch scaffold`, `launch ship`
writing the dated CHANGELOG heading, and the auto-release workflow (a repository
that keeps its own release workflow is written none, and tags the merge by
hand). Relay that; it is not a misconfiguration.

The include set and the pinned scripts closure
(`.abcd/config/scripts-closure.json`) are read only as regular files inside the
repository: a symlink, a FIFO or device, a file reached through a directory that
links out of the repository, or an include set over 64 KiB is refused as
unreadable before anything is read from it.

## Ship — the release cut

A release cut is **three steps over two Go entry points**, with a host-run agent in
the middle. It is the `disembark` synthesis shape: a deterministic step, a
delegated composition, a validating ingest.

Those three steps write the CHANGELOG heading. They do **not** finish the
release. Two host-run semantic passes must also run and record receipts, and the
release branch has to carry them in a second commit — see *Semantic receipts*
below. A branch that skips them merges cleanly and then fails `release.yml`'s
fail-closed receipt gate, which is the most expensive place to find out: the
release run is spent, and the fix is another pull request. The emit step ends
with this protocol as a numbered checklist, so the report you read before
composing already says what follows it.

**A computer with the write protection off cuts no release.** Where the
environment `abcd launch ship` starts in holds `ABCD_PROTECT_RUNS=1`, which a
repository's own script sets, and the person's `protect.off` is set in
`~/.abcd.noindex/config.json`, every form of the verb is refused on macOS before
anything is read or written (exit 2), the dry run included. Tell the person;
their setting is theirs to change, and no agent writes it. No repository is read
for the request, so an installed `abcd` started by hand, without the variable,
does not refuse, and nothing refuses on a system abcd cannot protect (Linux
among them). Only `protect.off` refuses it: a cut goes on where only part of the
list is protected, as where a listed folder holds the home, and a preflight
receipt saying `protection partial` does not stop it.

### 1. Emit the cut (deterministic, writes only its timing line)

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch ship --json
```

The binary derives everything the release is allowed to be: the base tag, the
`next_tag`, the deciding `impact`, the record set (`added` and `removed`), the
surface guardrail's verdict (`guard`), and the unfixed-findings guardrail's
verdict (`findings`). Each entry carries `in_changelog` and `in_press_release`:
the second marks the intents the release page must cite (the user-facing intents
that entered `shipped/` since the base tag; never an issue, an `impact: internal`
intent, a removed intent or anything still planned). The human render lists them
under `release page:`, or says `release page: none` for a cut that ships fixes
alone. Read-only preview of the same thing: the `cut` in
`abcd launch --dry-run --json`. Every git read behind the cut and both
guardrails reads objects as git stores them, with no replace ref, graft file or
commit-graph in force, so a record, a tree or which tags lie behind the base
tag reads as the push and the tag send it.

A project that keeps no command snapshot gets no surface check: `guard` reads
`not_armed`, its line says a change to a command surface was not checked, and the
impact each record declares decides the version. A repository that has never
released (no tag of any name, a full clone, and a `CHANGELOG.md` whose one
`## ` heading is `## [Unreleased]`, with no version number in any heading) is
cut from `0.0.0`, over every record in the terminal folders.

With no tag of any name and no `CHANGELOG.md`, the cut is refused as
`no-changelog`: commit one holding `## [Unreleased]` and it is a first release.
A project that has released before fetches its tags, or tags that release's
commit, first. A committed file that is only missing from the working tree is
restored, and one written and not committed is committed. An agent makes such a
commit or restore in a worktree of its own, never in the main checkout, and
lands it before the cut; a person at their own terminal may make it where they
stand.
A shallow clone is told to run `git fetch --unshallow --tags`. Where a cut
otherwise asks for a release tag, tag the commit your last release was made
from; if nothing has been released yet, tag the commit before your first
finished record, for example `v0.0.0`, not the commit you are on, because what
is finished before the tag is never listed. Pushing the tag starts a release
where the tagged commit carries a release workflow that a pushed tag starts and
that does not refuse it: abcd's own, and a scaffolded plugin workflow with
semantic gates, refuse such a run and release nothing. Only tags that start with
`v` are read, so a release tagged `1.4.0` needs a `v1.4.0` beside it.

**The emit names the freeze it cuts from.** When `abcd reserve rel-<next_tag>`
noted a freeze in this copy, the render's `freeze:` line (`freeze` in
`--json`: the note itself under `freeze.freeze`, with `release`, `commit`,
`branch` and `at`, beside `tip`, `base`, `held`, `later` (left out at 0),
`waited_seconds` and, on a refrozen roll, `refreeze`) names its commit, when it was taken and how long ago, the
commit the freeze's branch names as this copy last fetched it (`tip`), and
whether the cut's base on the default branch (the merge base of HEAD and that
commit) is the freeze; a base past it says the roll refuses it
without `--refreeze <reason>`. The emit refuses nothing on it. Nothing in the
cut fetches, so run `git fetch origin` before the roll: a tracking branch read
stale can pass a cut that took later default-branch commits by a route that
left the branch where it was, and, in a copy that last fetched before the
freeze, refuse a cut on the freeze. `tip` shows either (dcn-2612030049145636). A copy with no
note for the release says so on a `freeze:     NONE RECORDED` line
(`freeze_unrecorded`) and judges the cut against none: the freeze stays in the
copy that reserved the release, and copying its note here judges the cut
against it. `freeze_unjudged` says why a noted freeze could not be read or
judged.

**The cut is read from HEAD, so an uncommitted record move refuses it.** The
record set comes out of git at HEAD, never the working tree, so a spec close or
an issue resolve made and not yet committed would be missing from a cut that
otherwise looks plausible. The derivation therefore refuses (exit 1) under
`uncommitted-records` whenever a record file in `intents/shipped/` or
`issues/resolved/` differs from HEAD — added, moved, edited, deleted or only
staged — naming every path in the refusal's `reason`. It reads the tree through
the same reader as the pre-flight's dirty-tree gate, narrowed to those folders:
dirt anywhere else is not the derivation's concern (the ingest's pre-flight
judges the whole tree), and `--allow-dirty` does not waive it, because the cut
would still be read from HEAD. Commit the records in the release's worktree (or
discard the change there) and run again. The preview (`launch --dry-run`)
carries the same refusal in its cut, rendered `REFUSED` with the paths, and
still exits 0.

The cut also lists every planned intent that names a release it must land by
(`targets`, one `targeted:` line each in the render, and `targets_error` when
the intent store could not be read): targeted and not shipped. The list never
refuses the cut and never changes the exit code; relay it with the report, and
the ingest in step 3 reports the same list beside what it wrote, and moves
each target the cut passes to `next` (below). The cut names those moves before
anything is written: `target_moves` (`id`, `path`, `from`) lists every target
the cut passes — `next`, which names this release, or a tag at or below the
derived `next_tag` — and the render ends each such `targeted:` line with `; the
cut moves it to next`. A target past the cut keeps its line unmarked, and a
refused cut derives no version and lists no move. The ingest moves exactly
this list, so relay it as what the write will change.

Relay `reports_not_read` too (one `reports:` line each in the render): a
cited record whose report address was not read, so its line acknowledges
nobody. Its `reason` says why: the field fails the address rule, which a
hand repair of the record ends, git did not say where `origin` is, which
running the cut again may, or an ssh `origin` uses an alias, a port or a
host under the forge's, which an `origin` on the forge's own host ends, as
does a `url.<base>.insteadOf` rule in the repository's own git
configuration (abcd reads none from the global one).

The emit render ends with the **receipts protocol**, a numbered checklist the
binary composes from the committed `release.yml`: run each semantic gate the
release job requires before the roll, the changelog review reading the composed
payload itself, whose `entries` and `press_release` the roll writes word for
word, with the practice run (`launch ship --changelog-json <file> --dry-run`)
checking it against the cut, and commit the fixes first, a prose fix in the
payload, so the roll happens once; keep each reviewer's return, which no one
turns into a receipt by hand; roll; write the receipts for the roll with
`launch receipts write`, naming the commit the reviewers read and each commit
after it whose changes they read again; commit the receipts on top so the
branch is the roll and then the receipts naming it, and carry them to any fix
committed after, which `launch receipts` refuses until they are; disposition
every finding as fixed, invalid or deferred, with one open issue record per
deferred finding committed before the roll or after the receipts; then run
`launch receipts`. Each of those commits is made in the release's worktree, and
the checklist says so.
`--json` carries it as `receipts_protocol`
(`required_gates`, `steps`). Relay it with the cut; in a repository whose release
workflow arms no semantic gate it says no receipt is required.

Exit codes gate the flow:

- **0** — the cut is ready. Continue to step 2.
- **1** — the cut **REFUSES**. Render the whole report to the user and **stop**.
  Every refusal names the specific record, version, or surface that blocks it — a
  release in flight, a record move left uncommitted (`uncommitted-records`), a
  merged feature whose intent still sits in `planned/`, a missing surface
  baseline, a surface break with no `breaking` record, a
  consequential finding outside the standing backlog left unanswered, or an open
  issue record left uncommitted (see *The findings gate* below), or a record
  citing a record the tree being cut does not hold (`unlanded-reference`, see
  *The references gate* below), or a refusal code the last release carried and
  the tree being cut has dropped or brought back from retirement
  (`refusal-codes`), or no `CHANGELOG.md` to write into (`no-changelog`: one
  holding the line `## [Unreleased]` is enough). A refusal is a result to relay, not a crash, and not
  something to work around.
- **2** — a structural fault (the repository could not be read). Relay it and stop.

**The cut needs a docs review for the commit it runs on.** When any intent
reached `shipped/` since the base tag, the cut runs the doc-fidelity gate over
all of them and refuses (`doc-fidelity`, "run the docs review first") until a
review is saved for HEAD:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" docs fidelity record --verdict-json verdict.json
```

`/abcd:docs` (its `fidelity` section) says how to compose the verdict. The
review is labelled with the commit it read and kept in the checkout's local
tier, so a review saved on a feature branch or in another worktree does not
carry over: the release's worktree needs one recorded there for the `main`
commit it cuts from, which means running the reviewer after the merge. A head
whose tree is a reviewed commit's own stands on that review, and the cut report
says so under `docs review:` (`fidelity_note` in the JSON). When the brief, the
command pages or the public docs at HEAD differ from the commit the last
docs-currency or brief cross-check receipt HEAD commits read, the report adds a
`docs owed:` line naming the gates owed and
`abcd launch receipts --carry <that commit>` (`docs_review` in the JSON, gate
by gate); it is a report, never a refusal, and the dry run and `launch
--dry-run` show it too, so those reviews run before cut day (see *Running the
passes ahead of the cut*). A cut that ships no intent needs no docs review, but
it still refuses (`doc-fidelity`) a verb, sub-verb or agent the binary ships
that no brief chapter names.

### The references gate

A record is cited by id, never in words, even while the record it cites is
still in review on another pull request: record-lint accepts such a citation as
a pending reference (`prose_citation_pending`, reported, never refused). The cut
is where it must have landed, so both renders of the cut read every record's
prose citations the way record-lint does, with nothing pending:

- **What refuses.** A citation of a record the tree being cut does not hold
  refuses the cut under `unlanded-reference`, whether record-lint accepted it as
  pending or its line carries `<!-- record-lint: forward-looking -->`. The
  refusal names every citing line (`<file>:<line> cites <id>`) and lists the ids
  in `records`. Relay it and stop: the way out is to land the record it names,
  by merging the pull request that carries it, or to correct the reference. An
  `illustrative` marker and an entry in `.abcd/prose-citations-baseline.json`
  are the record's own rulings and refuse nothing.
- **What is reported.** A forward-looking marker whose every cited record is
  now in the tree prints one `stale marker:` line each, naming the file, the
  line and the ids, and is in `--json` as `references.stale_markers` (`file`,
  `line`, `ids`). It never refuses and never changes the exit code; relay the
  lines so the markers are removed, since a marker that outlives its reason
  makes a pending citation look like a dead one. `references.unlanded` (`file`,
  `line`, `id`, `marked_forward_looking`) carries the refusing citations on the
  same cut.

### The findings gate

Both renders of the cut — in `abcd launch --dry-run` and in `abcd launch ship`
— carry two lines about the issue ledger, and they are the two most easily
skipped lines in the report:

```
  findings:   failed (2 unfixed finding(s) recorded, raised or reopened since v0.7.0) (1 record(s) deleted from the ledger since v0.7.0)
    deferred: iss-2609012313465609 [major] — the CI split lands next cycle
```

**What refuses.** An issue record that is in `open/`, is graded `major` or
`critical`, and is not part of the standing backlog refuses the cut under the
refusal kind `unfixed-finding`. That kind is not about grades alone: an open
issue record that differs from HEAD refuses under it too, at any severity (see
*An uncommitted open record* below). A refused cut carries **no derived version**,
so nothing downstream has a release to make. A record whose `severity` is
missing, misspelled, or outside the ledger's enum refuses too: it has not been
judged, and "not judged" must not read as "not serious".

**A deletion refuses too**, under its own kind `deleted-finding`. A record the
anchor tag held in `open/`, graded the same way, that sits in no status directory
at HEAD has been removed from the ledger rather than answered — and the ledger's
status signal *is* folder membership, so a record in no folder has no status left
to read. Every other route leaves a trace the next reader can follow; this one
leaves nothing to audit, which is why it is named separately: the record has to
come back before it can be resolved, wontfixed or deferred. A first cut has no
earlier tag to compare with, so it cannot see a finding that was deleted before
it. Nor is every later deletion seen: a finding the tag held closed, or open
under a lower grade, that was reopened or raised and then deleted passes.

**An uncommitted open record refuses too**, under `unfixed-finding`. The gate
reads the ledger at HEAD, so it cannot judge a finding captured, regraded,
deferred or removed in the working tree: whenever any issue record under
`.abcd/work/issues/open/` differs from HEAD — added, edited, deleted or only
staged, at any severity — the cut refuses and the `reason` names every path.
That covers an uncommitted edit, an uncommitted waiver and an uncommitted
regrade alike. It is a refusal entry of its own, beside an unfixed or deleted
finding's when either is present too, so one run names every reason, each
once. `--allow-dirty` never waives it, because the gate
would still read HEAD. Commit the records in the release's worktree (or discard
the change there) and run again.

The anchor is what bounds it. The standing backlog is what the last tag already
held in `open/` under a grade that holds a cut (`major`, `critical`, or one that
cannot be read). Those records are never this cut's to answer, whatever has been
edited in them since, unless one that was `major` at the tag is `critical` now.
That one, and any other open record under such a grade, is in scope: one
first recorded since the tag, one raised to that grade since, and one that was
closed at the tag and has been reopened. The refusal marks the last two beside
the path, as `(raised from minor since v0.7.0)` or `(reopened since v0.7.0)`.
"It was already there when I started" is therefore not available as a defence
for anything the gate names.

**What the render shows.** The `findings:` line gives the verdict, the count of
unfixed findings and the anchor they were counted from, the count of deleted
records, the count of open records that differ from HEAD, and the count
deferred; the refusals below it name the records and paths.
One `deferred:` line follows per waiver, naming the record, its severity and the
reason recorded on it. Report both to the user verbatim — a deferral nobody sees
in the report they actually read is indistinguishable from a finding that was
ignored. The whole verdict is on the cut's `findings` JSON key.

**The four routes out.** Relay them; do not pick one for the user.

1. **Fix it and resolve the record in this cut** — the intended answer. The
   change and its `Resolves:` trailer are committed in the release's worktree
   and land in the release branch, the record
   reaches `.abcd/work/issues/resolved/`, and the gate stops seeing it.
2. **`abcd capture wontfix`** — the recorded decision not to fix. It clears the
   gate with no special case, because the gate looks only at `open/`, and a
   wontfix carries a stated reason. That is the conscious, cited non-action the
   rule asks for, not a loophole in it.
3. **The waiver pair.** Write it with
   `"${CLAUDE_PLUGIN_ROOT}/abcd" capture defer <iss-N> --after <anchor tag> --reason "<why>"`,
   which sets `deferred_after` and `deferral_reason` in the record's frontmatter
   and appends a dated `## Deferral` section, refusing a tag that is not the
   current anchor, an empty reason, and a record that is not open or not
   `major` or `critical`.
   `deferred_after` names the **anchor** — the tag the cut is measured from, not
   the version being derived — which is what makes the waiver single-use: at the
   next release the anchor moves and every waiver written against the old one
   lapses, so the finding is re-asked rather than forgotten. Half a waiver does
   not stand. One field without the other, or an anchor that is not this cut's,
   leaves the record blocking and the report says which of those it was.
4. **Re-grade the record honestly**, if and only if the severity was wrong when
   it was written. Downgrading a finding to get past the gate is the failure the
   gate exists to catch, and the record's history shows the edit.

Routes 2 and 3 write records, so a cutting session run by an agent makes them
from a worktree of its own and lands them before the cut, never on the default
branch in the main checkout: there `capture wontfix` and `capture defer` refuse
an agent's session with exit 3 and name the command that makes a worktree, as
every record writer does (iss-2612111035265445). The cut then reads the
records from the default branch once they have landed.

Never delete the record to clear the gate — the cut refuses under
`deleted-finding` when you do — and never hand-edit `CHANGELOG.md` to route
around a refusal.

**Model-tier routing.** Both steps of `launch ship` dispatch the
`release-changelog-composer` agent, and each resolves that agent's model tier
before anything else runs: an invocation override, over the repository's
`.abcd/config/oracle-routing.json`, over the machine's
`~/.abcd.noindex/oracle-routing.json`, over abcd's bundled proposal (which applies only
once a table is accepted). The override is `--route
<agent>=<tier>[@<connection>][?k=v,...]`, naming the one agent this invocation
dispatches (a second `--route` is refused, not merged), with the tier one of
`local`, `economy`, `frontier` or `host-decides`; it governs this run alone. A
ready cut's `--json` result carries the request block as a `routing` member
(`agent`, `tier`, `fan_out`, `source`, `origin`, `override`, `connection`,
`fallback`) and its text a `routing:` line: run the composer at that tier where
the harness lets you choose one, and pass the same `--route` to the ingest step
so its receipt records the override. The ingest's `--json` result carries a
`route` receipt (`tier_asked`, `connection_tried`, `connection_used`,
`fallback_reason`, `override`, `settings_sent`, `model_reported`,
`provider_call`, null until a provider adapter answers the step, and
`unpinned`, the harness leg's list of the fields it could not pin, each with
its reason, and null on a provider leg, whose `provider_call` carries its own)
and its text a `route:` line; relay it with the result. When no configured
provider can serve the tier, one stderr line says the step goes through the
harness instead. A
`--route` naming an agent this invocation does not dispatch, a tier outside the
set, a connection this machine has not configured, or a routing table that
cannot be read exits 2 before anything is written. With no table accepted and no
`--route`, the step asks for `host-decides` on the harness and no stderr
fallback line is printed; a ready emit's `routing:` line and the ingest's
`route:` line still report `host-decides` via `harness`.

**A step routed to a provider has already run.** When the person has pointed
`oracle.roles.release-changelog-composer` at a provider in
`~/.abcd.noindex/config.json`, the emit step sends the emitted cut there itself,
ingests the answer as the ingest step would, and prints the ingest's result
with a `route` receipt whose `connection_used` names the provider. **When
`route.connection_used` is not `harness`, the cut is already ingested: skip
step 2 and relay the result.** A provider that holds a key takes only
self-contained agents (ruling DR5 of 2026-09-29); the composer reads records
at their paths, so pointed at such a provider the emit exits 2 before anything
is sent, naming the rule and `oracle.bundled_context_providers`. A provider
that could not be reached leaves the step to you with one stderr line. A
`--changelog-json` you composed while the composer is routed to a provider is
refused at exit 2; `--route release-changelog-composer=host-decides` keeps one
run on the harness. A dispatched cut stages no `--payload-dir`.

### 2. Compose the prose (host-delegated)

Run the **`release-changelog-composer`** agent
(`agents/release-changelog-composer.md`) over the emitted cut and the records it
names. It returns one payload (`schema_version` 2) carrying both documents:
`prompt_version`, `next_tag` echoed verbatim, `entries[{section, records, text}]`
for the changelog, and `press_release` for the release page —
`headlines[{records, text}]` (the intents told as prose), `listed[]` (every other
intent in the set, by id; the binary renders each as its title) and
`quotes[{record, text, attribution}]` (persona quotes carried word for word from
the press release of a told intent). `press_release` is `null` exactly when no
intent is marked `in_press_release`. The page looks back only: no date, no
future release, nothing planned. The agent owns
the **wording** and the choice between the two writable **Keep a Changelog
sections**, `Added` and `Fixed`; the version, the date, the heading, the section
order, the inclusion set and the writable set stay the binary's. `Changed`,
`Deprecated`, `Removed` and `Security` are claims about the previous release's
surface, which the composer cannot see, so the ingest refuses a payload carrying
one and the dated section says so under its heading (iss-2609011207114761). A
`breaking` record is an `Added` line that states the break.

**LOUD STAGE — if the composer cannot run in this context, the flow STOPS here.**
No fallback exists and none may be improvised:

- Do **not** hand-write the changelog lines yourself. Hand-written prose is the
  exact thing this flow abolishes, and prose written outside the composer carries a
  `prompt_version` that traces to no prompt — a provenance lie the payload has no
  way to express.
- Do **not** write a partial section, and do **not** invoke the ingest step with a
  payload covering some of the records "for now". The bijection would refuse it
  anyway; a partial cut is not a smaller release, it is a false one.
- Do **not** edit `CHANGELOG.md` or `RELEASE.md` by hand to unblock the release.

Say plainly that the composer is unreachable, that **nothing was written**, and
that the cut from step 1 is still valid and can be shipped once it is reachable.

### 3. Ingest the payload and write the release

Write the agent's payload to a file and hand it back to the binary:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch ship --changelog-json <path>   # or - for stdin
"${CLAUDE_PLUGIN_ROOT}/abcd" launch ship --changelog-json <path> --payload-dir <dir>   # also stage the payload
"${CLAUDE_PLUGIN_ROOT}/abcd" launch ship --changelog-json <path> --dry-run   # check it; write nothing
```

**Practise before it counts.** Add `--dry-run` to judge the payload against the
cut exactly as the real ingest does: it prints each file the cut would write
(the archived page, `RELEASE.md`, the digest, `CHANGELOG.md` and any intent whose
target moves to `next`) with its size, and, where the ship renders the plugin
archive, that it renders it to report its digest; the catalog and the surface
snapshot are not listed, because the ship writes neither and `launch pin` moves
them once the release is published. Then it names the tag, push and release that
follow once the heading reaches the default branch, none of them made by this
command, and who makes each: the `auto-release.yml` workflow where the
repository has the one abcd writes, and otherwise you, who tag the merged commit
and push the tag, with publishing left to whatever the repository itself runs. A
refused payload
gives the real run's refusal, its reasons and exit 2. Where the ship renders a
payload the pre-flight gates run as well, and the report they would leave is
named, not written. Nothing is written: no release record, pre-flight report,
rendered archive or staged payload. It reads the parity baseline already in the
checkout, so `--fetch-baseline` with `--dry-run` is refused (exit 2); where the
checkout cannot read the baseline, the parity gate's refusal says the real run
needs `--fetch-baseline`. `--dry-run` without `--changelog-json` is refused too:
the emit step writes nothing but its timing line.
With `--json` the result carries the usual fields plus `"dry_run": true`,
`would_write` and `would_do`.

**The roll cuts from the freeze.** When this copy noted a freeze for the
release the cut derives (`abcd reserve rel-<tag>`; *Before step 1* above), the
ingest and its practice run judge the cut's base on the default branch against
it before anything else is read. A base that is any other commit is refused
(exit 2, nothing written), naming the freeze, the branch's commit it was judged
against as this copy last fetched it, the base, how many commits the
default branch moved past the freeze and how long the cut has waited since it;
`--refreeze <reason>` takes the later base, and the report's `freeze` carries
the reason. A noted freeze that cannot be read or judged (a note that does not
read as a freeze, or a branch it names that no longer resolves) is refused the
same way, naming the ways past it: `--refreeze <reason>`, which cuts without
judging it and reports `freeze_unjudged` beside the reason as `refreeze`;
fetching `origin`; or, when the note itself is unreadable, releasing the
release from this copy and reserving it again, which takes a new freeze at the
default branch as it stands then, after the release has re-armed the merges it
withdrew, and drops the old one with no reason recorded
(dcn-2612030049215303). The freeze is judged for the release the cut derives,
the tag the ingest holds the payload to, never for a tag read out of the
payload; a cut the derivation refuses is refused by its own reasons, and one it
cannot derive is refused (exit 2, nothing written). `--refreeze` with an empty
reason, or on an emit step that rolls nothing, is an operand error (exit 2). A
copy with no note cuts and says so (`freeze_unrecorded`): a take-over or a
renewal takes no freeze of its own, so a cut moved to another copy is judged
against none there unless the note of the copy that reserved it is copied
across.

In a repository whose version-location contract
(`.abcd/config/version-location.json`) declares `"publishes_plugin_archive": true`
— the statement that its release workflow uploads the plugin archive — a written
heading is followed by the **archive render**: the binary renders the release's
plugin archive from the working tree and reports its name, its download address
(derived from `plugin.json`'s `repository`) and its digest. It does not touch
`.claude-plugin/marketplace.json`: the catalog keeps naming the previous
release's archive, which exists, until `abcd launch pin` moves it once the
release serves the new one (iss-2612040956085416), so the ship pull request
never lists an archive that is not there yet. Before anything is written it
refuses a payload with uncommitted changes, because the release renders the
archive again from the tagged commit.

`--payload-dir` stages a plugin payload, so a repository that declares another
artefact kind has it refused before anything is read or written (exit 2).

Without that declaration the catalog is left untouched, and the report says so
(`archive: not pinned — …`, or `archive_unpinned` in `--json`). The contract alone
is not enough: it says where the version lives, not that a release uploads an
archive, and the workflows `scaffold` writes for a managed repository upload
none — a catalog pinned there would name an asset every install fails to fetch.
A declaration that is not `true` or `false` is refused before anything is
written.

With `--payload-dir` the binary additionally stages the release payload in that
directory — an empty directory outside the repository — with the derived version
stamped into the payload's copies of `plugin.json` and `marketplace.json`. The
repository's own manifests are never touched: they carry no version, and the
version belongs to the artefact. The staged payload is proved consistent before
the command returns, so a stamp that missed a pinned location is a refusal rather
than a published half-state. The report's `payload.dest` names that directory
with the home directory written as `~`. Every refusal the staging step can make is checked
BEFORE the dated heading is written, and a refusal that slips past that check
rolls the heading back — so a ship that exits non-zero leaves no release record
behind for the next attempt to trip over. Without the flag nothing is staged;
`--payload-dir` on its own (no `--changelog-json`) is an operand error, because
only a completed cut has a version to stamp.

**The pre-flight gates run first.** A ship that renders a payload — it was
given `--payload-dir`, or the repository publishes its plugin archive — runs
the same gate suite the preview reports, before anything is written: the
secret/PII scan, marker-block sanity, change narration in the shipped docs, the
dirty tree, the merge hold (no armed or queued merge the release reservation
has not admitted), the macOS suite's latest verdict (no recent macOS job that
failed or was stopped on its runner; read from what `abcd status` kept, never
asked of the forge here, and, when it is not known, a warning the cut prints as a
`warning:` line and keeps in the pre-flight report), the installability smoke at both tiers (the deep tier always runs in
the cut), the parity diff against the anchor tag, and the warn-tier rows. A file the bundler
rejected stops it at once; otherwise it refuses with every finding from every
gate together (exit 2). It writes its pre-flight report whatever the verdict; the refusal names where it landed, and `--json` carries it as
`preflight_report`. The hosted release run reuses no test result. A working
tree with uncommitted changes, compared with `HEAD` as git stores it (no replace
ref or commit-graph stands in for it), refuses unless the
ship is passed `--allow-dirty`, which carries them into the cut and records the
override, with every path it carried, in the report (`allowed_dirty` in
`--json`). The flag waives the dirty-tree gate and nothing else: never lockstep,
never the archive render's refusal of an uncommitted payload file, and never the
cut's own `uncommitted-records` refusal (step 1), and never the findings
gate's refusal of an uncommitted record under `.abcd/work/issues/open/`
(`unfixed-finding`; see *The findings gate*). On a ship
that renders nothing it is an operand error, because there is no gate to
waive. Relay the refusal and let the user decide; do not add `--allow-dirty` on
their behalf (to the technical facilitator on auto, ask with the line `Only you: other-reserved, commands/launch.md leaves this to you`). The ship's report, its `--json` (`parity`, `deep_smoke`) and its
pre-flight report carry the parity diff and the deep tier's verdict. A page that
would not load, or an anchor tag whose payload cannot be read, refuses the cut
before anything is written. `--fetch-baseline` reads the anchor tag's published
archive instead of rendering the tag, under the same verification the preview
applies; like `--allow-dirty` it is an operand error on a ship that renders
nothing, and it is the user's call, never yours.

The binary re-derives the cut, then proves the prose describes it — the
**completeness bijection**: the set of record ids the payload cites must equal
`(added ∪ removed)` minus the records marked `in_changelog: false`. On any
mismatch it writes **nothing** and names three groups apart, because the fix
differs for each:

- **MISSING** — a shipped record no line cites; the release record would lie by
  omission.
- **INVENTED** — a cited id that is not in this cut at all.
- **INVENTED (declared `impact: internal`)**: A cited id that *is* in the cut
  but declares `impact: internal` (reason `changelog-internal`); those records
  earn no changelog line.

The release page is held to the same rule: every intent marked
`in_press_release` is told in a headline or listed, once, and nothing else is
cited. Every quote must match, word for word and with its attribution after
`said` or `says`, a whole quoted sentence in the `## Press Release` section of an intent a
headline tells. The rendered page and the rendered changelog section are both
checked against the outbound policy (no session URL, no tool attribution
footer), and the page against the repository's persona registry
(`persona_registry`, which record-lint cannot reach at the root).

On success it writes, in this order, only after every check has passed:

0. **the moved targets** — every planned intent whose `target_release` the cut
   passes (`next`, which named this release, or a tag at or below the derived
   one) targets `next` — the following release, whatever version it derives —
   and its record is rewritten in the same write when it named a tag. A target
   past the cut stays. The dated section names every move in one line under
   its notice, ahead of the first change-type heading: `Targeted and not
   shipped in this release, so each targets the next release (next): itd-N
   (targeted vX.Y.Z), …`. A record whose target changed since the cut read it
   stops the cut. The report prints one `moved:` line per intent and the JSON
   carries `moved_targets` (`id`, `path`, `from`).
1. **the archive** — the outgoing `RELEASE.md` moves to
   `.abcd/development/releases/<its version>.md`, the version read from its own
   heading. It never overwrites: an archive page already standing there stops
   the cut.
2. **the page** — the new `RELEASE.md`, whose heading `# Release X.Y.Z
   (YYYY-MM-DD)` names the release it describes.
3. **the digest**: In a repository whose `.abcd/config.json` declares
   `release.digest`, the cut's release appended to that JSON file. In abcd's
   own repository each breaking line must also have an update-news action in
   `internal/core/afterupdate/act.go`, keyed on the breaking record ids it
   cites: a line with none, or with an incomplete one, stops the cut and its
   practice run before anything is written, naming each key and that file.
   Add the action in the same change and cut again. Any other repository's
   digest is held to nothing more.
4. **the changelog** — the dated section, spliced directly beneath
   `## [Unreleased]`, the insertion anchor, which must **exist** and be **empty**
   (a derived cut never folds hand-written prose into a generated section). It is
   written last, so the file that names the version to tag (the one
   `auto-release.yml` reads, where the repository has it) lands only after the
   page did.

**The reporter's acknowledgement is the binary's, not the composer's.** Where a
record a changelog line cites holds `reported_in` with an address in `origin`'s
repository, the ingest appends `The reporter is acknowledged: <address>.` to that
line before the citation, one link for each address among the cited records, and
the digest keeps the same line. Do not write it in the payload, and do not name
the reporter. A line the sentence would take past the line cap is refused
(`text-oversize`): shorten its text, or, where the refusal says the addresses
alone leave no room, the `reported_in` lists of the records it names.

If a later write fails, the earlier ones are rolled back, and the report says so
— or says `THE ROLLBACK FAILED — recover by hand` and names each file. On the
**first** cut no `RELEASE.md` exists, so nothing is archived and a rollback
removes the new page. A cut that ships **fixes alone** writes no release page:
`RELEASE.md` and the archive stay as they are, while the changelog section, a
declared digest and any moved target are still written, and the report says
`No release page written: no user-facing intent shipped in this cut; RELEASE.md
stays on <version>`.

Exit codes, same shape as step 1:

- **0** — written. Report `heading`, `path`, `lines`, `cited` (the proof set) and
  `page` (the page's path, heading and counts, and `archived` when a page moved;
  or its `reason` when none was written).
- **1** — the **cut** refuses. Nothing was written, whatever the payload said.
- **2 with `payload_refusal`** — the **payload** is refused: nothing was written,
  and the composer must rewrite it. See *The retry loop* below.
- **2 without `payload_refusal`** — a **stop**: the repository cannot take the
  cut (unreadable, a degraded scanner config, an outgoing `RELEASE.md` without a
  release heading, an archive collision, a missing or non-empty
  `## [Unreleased]`, a breaking line with no update-news action in abcd's own
  repository, or a failed write that was rolled back). No rewrite of the
  payload can fix it. Relay the report and stop.

### The retry loop: a refused payload is recomposed

A refused payload is rewritten automatically, with **no attempt limit**. With
`--json` the refusal reads:

```json
{"cut": {}, "written": false, "payload_refusal": {"reasons": [{"code": "quote-not-verbatim", "at": "press_release.quotes[0]", "detail": "..."}]}}
```

Loop until the ingest exits 0 or stops:

1. **Tell the user at once** that attempt N was refused, and list every reason
   (`code`, `at`, `detail`). The loop runs in the open, so an autonomous run shows
   it as it happens.
2. On `stale-cut`, re-run step 1 first: the record set moved under the composer.
3. Re-invoke the composer with the cut, its previous payload and the reasons, and
   ingest the new payload.

In the final cut report, **report every refused attempt** and its reasons before
the written result. The loop stops only on success, on a stop (exit 2 without
`payload_refusal`, or exit 1), or when a person stops it — a composer that keeps
making the same fault loops until someone does, and the per-attempt report is
what makes that visible. If the composer cannot run at all, the LOUD STAGE above
applies: nothing is hand-written.

The reason codes:

| Code | The payload |
| --- | --- |
| `payload-oversize` | is over the 1 MiB cap |
| `malformed-json` | is not one JSON document |
| `unknown-field` | carries a key the contract does not have |
| `trailing-data` | carries data after the document |
| `schema-version` | is not `schema_version` 2 |
| `prompt-version` | carries no semver `prompt_version` |
| `stale-cut` | echoes a `next_tag` this cut no longer derives |
| `text-oversize` | carries a text over 4096 bytes, or too many entries, headlines, quotes or records on one line |
| `malformed-id` | cites something that is not `itd-N` or `iss-N` |
| `no-citation` | has a line or headline citing nothing |
| `empty-prose` | has a line or headline with no prose |
| `no-entries` | carries no changelog lines |
| `section` | names a section Keep a Changelog does not register |
| `section-not-writable` | names `Changed`, `Deprecated`, `Removed` or `Security` |
| `fixed-new-surface` | puts under `Fixed` a record about a surface the anchor tag did not have (its `found_at` is a path new since then, and not a rename); fold it into that surface's `Added` line, or, where the behaviour shipped and only its code moved, correct the record's `found_at` to the path the release had |
| `changelog-missing` | leaves a required record uncited in the changelog |
| `changelog-invented` | cites a record not in this cut in the changelog |
| `changelog-internal` | cites an `impact: internal` record in the changelog |
| `missing` | leaves an intent in the page's set neither told nor listed |
| `outside-set` | cites on the page an id outside its set (the detail says why: not in this cut, an issue, internal, or removed) |
| `duplicate-citation` | cites one intent, or carries one quote, twice on the page |
| `no-headline` | tells no intent on a page that has a set |
| `page-for-empty-set` | carries a page for a cut that ships fixes alone |
| `heading` | has a page text opening with `#` |
| `fence` | has a page text carrying a code fence |
| `blockquote` | has a page text opening with `>`, or a headline attributing words with `said <Name>,` |
| `quote-source` | quotes an intent no headline tells |
| `quote-not-verbatim` | carries a quote that is not word for word from its intent's press release, with its attribution |
| `outbound-policy` | would put a session URL or a tool attribution footer in the page or the changelog |
| `persona-registry` | would put on the page words attributed to a persona the registry does not hold |
| `privacy` | would put a secret, a key, the caller's own home path or identity, or another account's home path in the page or the changelog (a username is allowed) |

Then show the user the written heading and the diff, so a human reviews the release
record before it is committed, on the release branch, in the release's worktree.
This command never commits, tags, or publishes.

## Semantic receipts — the second half of the cut

`release.yml` arms `receipt_gate` fail-closed against the release **content**
commit. It refuses unless every required gate has a PROMOTE receipt naming that
exact commit, pinning a judge model, and declaring the matching detector. CI
cannot produce these: they spawn LLM agents, so they are host-run, and an un-run
pass is never a silent pass.

**The release branch is the roll, then the receipts.** A receipt names the
commit its reviewer read and must live in a LATER commit — it can never sit in
the tree of the commit it names, because adding it would change that commit's
sha. So:

1. **The CHANGELOG roll** — the release-content commit, written by the three
   steps above: the dated section, and on a feature cut the release page and its
   archive move. This is what the reviewers read.
2. **The receipts** — a commit recording the semantic verdicts that name commit 1.
3. **The captures**, when a review deferred a finding — a commit after the
   receipts holding one open issue record per deferred finding, so the merged
   tree the release job reads holds them.

All three are committed in the release's worktree (*Before step 1*).

On merge, `release.yml` derives the content commit from the receipts directory
of the released tree: of the commits on the released lineage that a
`.abcd/work/reviews/<full-sha>/` directory names, the nearest one carrying this
release's own CHANGELOG version. A directory carrying another version is passed
over, so an earlier release's receipts never stand in for this one's and a
batch-mate's receipts never shadow them. The released tree's newest release
heading must be a dated `## [X.Y.Z] - <date>` heading: a pre-release or undated
head, or a tree with no dated release, refuses, because there is no version to
bind the receipts to. The derivation, and the release gate's reads of the
release tags, their trees and their ancestry, read history as git stores it,
with no replace ref, graft file or commit-graph in force.
A one-commit branch breaks this: no receipt can name the commit that carries it,
so the release has no receipts for its content and the gate refuses.

### Running the passes

Run both in the agent harness against the commit the release branch rolls
from, keep each one's return, and write the receipts after the roll (below):

- **`docs-currency-reviewer`** — verifies every user-facing claim still matches
  the code. The agent is `agents/docs-currency-reviewer.md`.
- **`iss35-brief-surface-crosscheck`** — the brief's surface prose against the
  shipped binary's actual behaviour. Its scope, depth and prompt are pinned by
  [`.abcd/development/release-gate/manifest.json`](../.abcd/development/release-gate/manifest.json),
  and a receipt echoes that file's sha256 as `manifestHash`.

Receipts live at `.abcd/work/reviews/<content-sha>/<gate>.json`. The shape is
[`.abcd/development/release-gate/receipt.example.json`](../.abcd/development/release-gate/receipt.example.json),
whose `manifestHash` is a placeholder: a real receipt carries the hash computed
at the commit it names, and the gate refuses the placeholder. `launch receipts
write` computes it, so no receipt is written by hand;
the full procedure, including the tiered depth a release's impact class requires,
is the adr-37 runbook at
[`.abcd/development/release-gate/README.md`](../.abcd/development/release-gate/README.md).

A receipt is bound to its gate by its `policy.detector` value, not its filename,
and a mismatched, malformed, HOLD, model-less or wrong-detector receipt blocks.

**Every finding a receipt records is `fixed`, `invalid` or `deferred`**, spelled
exactly, and a deferred finding names its own open issue record in a separate
`record` field:

```json
{"where": "04-surfaces/16-lint.md:12", "disposition": "deferred", "record": "iss-<id>"}
```

Capture each deferred finding with `abcd capture` before writing its receipt,
one record per finding. The gate refuses any other disposition word, a
deferred finding with no record, a record that is not open in the issue ledger
or that the ledger's reader refuses, a record on a `fixed` or `invalid`
finding, and one record named by two deferred findings across the release's
receipts. The rule arms from the release-gate manifest's `schemaVersion` 2, so
a commit from before it keeps the free-text dispositions its receipts were
written to.

The gate also refuses, in the manifest era, a release whose version is not
newer than every release tag, unless it re-gates its own tagged commit and every
newer release tag descends from it; a version already tagged at another commit
is refused too. So a point release on an older line, a patch to one minor
version once a later minor version is tagged, is refused: cut the next version
on `main` instead. Before 1.0 only the
newest release is offered (the product thinker's ruling of 2026-10-14), and
`ComputeRetention` refuses an out-of-order ship already. A tag pushed by hand
releases nothing and cannot be deleted or moved; where `verify` then refuses its
commit, the version is used up, so roll the next one.
Report a HOLD to the user and stop: a HOLD is a result, not an obstacle to route
around, and the receipts cannot be hand-written to unblock a release.

### Write the receipts from the reviewers' returns

After the roll, abcd writes each required gate's receipt for the content
commit from its reviewer's return:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch receipts write --return-json <gate>=<file> [--return-json <gate>=<file>...] [--read <sha>] [--fix [<gate>=]<sha>...] --dry-run --json
```

Give one `--return-json` per gate the committed `release.yml` requires, each a
file in the shape `"${CLAUDE_PLUGIN_ROOT}/abcd" explain launch receipts write
--input return-json` prints: `schema_version` 1, the pinned `judge_model`
(a rolling or bare family alias is refused), the `tier` the review ran at, an
optional one-line `provenance`, and `findings`, `[]` when the review raised
none. Each finding carries a one-word `category`, `where`, a one-line
`summary`, and its `disposition`: `fixed`, `invalid`, or `deferred` with the
`record` it is captured as. A return is read strictly, within 1 MiB: a
repeated or unknown key, trailing data, a control character or a field past
its bound refuses.

The receipts name HEAD, which must be the roll: the newest release
CHANGELOG.md names there must not be tagged yet. abcd fills in the rest: the
subject, the verifier, the time, `verificationResult` PROMOTE, the
`manifestHash` of the release-gate manifest HEAD carries, the policy (the gate
as its detector, the manifest's prompt hash for the cross-check, the released
version), and the category tally. When the reviewers read an earlier commit,
name it with `--read <sha>`: each receipt carries it as `carriedFrom`, and each
commit after it on HEAD's first-parent line that changes a path a gate being
written reads must be named as a commit whose changes that gate's reviewer
read again (a fix, or the roll once the changelog review has read what it
wrote): `--fix <sha>` names it for every gate written, `--fix <gate>=<sha>` for
that gate alone, and each receipt's `fixCommits` lists its own. A commit a
written gate reads and none of its fixes names is a problem naming its paths;
a gate not written is not held to it. A gate given no return keeps the
receipt already naming HEAD, a carried one; with none there it is a problem.

`--dry-run` is a practice run: it composes the receipts and writes nothing.
It judges the returns, the commits since `--read` and the ledger, but it does
not run the release gate over the receipts already kept at HEAD, so a clash
with one of those (two deferrals to one record, say) shows only when the write
runs the gate, which then keeps nothing. Without it, each receipt is created exclusively, never over one already
there, and then judged by the release job's own receipt gate; if the gate
refuses, everything the run wrote is removed and the report names why. Commit
the receipts on top of the roll, in the release's worktree, then run
`launch receipts`.

Exit codes:

- **0** — every receipt was written and the gate admits it (with `--dry-run`,
  would be). `receipts` lists each gate's path, findings and categories.
- **1** — the gate would refuse: `problems` names each, among them a receipt
  already naming HEAD, a deferral to a record that is not open, a tier too
  shallow for the release, and a commit after `--read` no reviewer read.
  Nothing was written.
- **2** — a malformed return, a return for a gate the workflow does not
  require, HEAD not an untagged roll, a `--read` or `--fix` that is not a full
  sha on HEAD's first-parent line, a `--fix <gate>=` naming a gate not written,
  or a repository that cannot be read.
  Nothing was written.

### Running the passes ahead of the cut

The two passes are LLM work the host runs, and CI holds no model keys, so no CI
job runs them; they run in the days before the cut instead of on cut day
(dcn-2612130920522867, dcn-2612131008543286). Each pass is judged on its own:
the commit it last read is its committed receipt under `.abcd/work/reviews/`
that the branch reaches nearest its tip, read from the tree the branch commits,
never the working tree. Once `.abcd/development/brief/`, `commands/` or `docs/`
on the branch differ from that commit, the board (bare `abcd`, the
facilitator's view) and the cut report name that pass's review as owed, with
`abcd launch receipts --carry <that commit>`, which names what each reviewer
reads again. A carry that moves one pass's receipt leaves the other owed
against the commit it read, and a pass with no committed receipt the branch
reaches, once the other's arms the check, is owed in full. Run the
passes against the default branch's tip, commit their receipts under that
commit's directory from a worktree of its own, and land them; on cut day
`launch receipts --carry` moves each receipt whose reads did not change since to
the content commit, and only what changed since is reviewed again.

### Prove the gate before you merge

`receipt_gate` runs in `release.yml`'s `verify` job, on the merged commit. On
the `auto-release` path that is before the tag, so a refusal leaves the version
free — but it still spends the release run and needs another pull request to
fix. So run the same gate on the release branch first, while nothing has merged:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch receipts --json
```

It is the release job's receipt gate, not a model of it: it reads the
required-gate names from the committed `release.yml` (which owns that list), derives
the content commit from the receipts directory the way the release job does, and
runs the release job's own check over it. It judges the repository at the
checkout's root, wherever in the checkout it runs. It reads the working tree, so it
refuses on an uncommitted receipt or capture — the release job reads the
committed tree and would not see it. A file git ignores or one marked
skip-worktree is beyond what it can see, and a clone with no release tags, while
CHANGELOG.md names an earlier release, is refused until `git fetch --tags`.

Exit codes:

- **0** — the release job's receipt gate admits this state (or `release.yml` arms
  no semantic gate, and nothing is required). The sign-off may be asked now
  (step 2a); merge once it is given.
- **1** — it would refuse. The report names each missing or non-PROMOTE receipt
  and the full sha of the commit it must name (`commit`; `derived` says whether it
  came from the receipts directory or is the roll at `HEAD`, before any receipt
  exists). It also refuses each gate whose reads changed between the commit its
  receipt names and HEAD, naming the paths and the carry below: a fix committed
  over the receipts is content no reviewer read, which the release job, judging
  a receipt by the commit it names, would admit
  (dcn-2612030049218475). Nothing after the merge refuses such a fix, so this
  check is the only one: merge only on its exit 0. Relay `problems`, fix the
  receipts commit in the release's worktree, and run it again. It costs an
  amend; nothing has merged.
- **2** — a structural fault (the repository or its workflow could not be read).

### Carry the receipts instead of reviewing again

A fix a review asks for, or the roll itself after a review before it, makes a new
content commit, and every receipt still names the commit its reviewer read.
Carry them rather than run every review again:

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch receipts --carry <sha> --json
```

`<sha>` is the full sha the receipts name, the directory under
`.abcd/work/reviews/`, and must be an ancestor of HEAD: a carry moves a review
forward along one line, never across to another. Each required gate's receipt
moves to HEAD's directory when no path that gate reads differs between `<sha>`
and HEAD as git stores them, a submodule bumped between them included whatever
its `ignore` setting says: its `subject.digest.gitCommit` becomes HEAD,
`carriedFrom` names the commit its reviewer read, and nothing else in it
changes. A gate whose reads changed keeps its receipt where it was, and its
entry in `gates` names each changed path (`changed`, then `more_changed` past
fifty); have that gate's reviewer read only those paths and record its receipt
for HEAD. A receipt already naming HEAD is never replaced: the carried one is
written by one exclusive create. Which gates are required, where the receipts
live and which release digest is declared are read from HEAD's tree, never from
an uncommitted edit. No gate reads the working tier
(`.abcd/work/`); the docs-currency reviewer reads none of the design record
(`.abcd/development/`) but its `releases/` and `release-gate/`; the brief
cross-check reads neither `docs/` nor the cut's own outputs (the changelog, the
release page, the archived release pages, the release digest, the catalog and
the surface snapshot); any other gate reads every path but the working tier.
The release job reads a carried receipt as it reads any receipt naming the
content commit; nothing about the gate changes.

Exit codes:

- **0** — every required gate's receipt now names HEAD (or `release.yml` arms no
  semantic gate). Commit the receipts in the release's worktree and run
  `launch receipts`.
- **1** — a gate's receipt was left: `reason` says why. Relay the paths to
  review again, or the receipt to fix.
- **2** — `<sha>` is not the full sha of a commit this clone holds, is HEAD
  itself or is not an ancestor of HEAD, or the repository, its workflow or the
  record-lint config could not be read. Nothing was moved.

## Archive — the release's pinned plugin archive

`archive` renders the plugin archive of the release the newest dated CHANGELOG
heading names, from the checked-out tree, and writes
`<plugin>-plugin-vX.Y.Z.zip` into an existing directory. The archive is
reproducible — sorted entries, stored uncompressed, one fixed timestamp, modes
normalised — so the same commit renders the same bytes on any machine. The
catalog is left out of it, because the catalog is what names its digest. The
report's `archive.path` names the written archive relative to the repository
when `--out` is inside it, and with the home directory as `~` otherwise.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch archive --out <dir> [--tag vX.Y.Z] [--verify] [--repository <owner/name>] --json
```

- `--tag` refuses unless the newest dated CHANGELOG version is that tag.
- `--verify` refuses unless the committed catalog pins the previous release's
  archive of this repository — the release CHANGELOG.md dates immediately
  before this one — at exactly the address that release publishes it at (the
  state the ship leaves it in), or exactly this archive's download address and
  digest. An older release's pin is refused, and so is any carried-over pin
  when CHANGELOG.md dates no earlier release (see the first-release bootstrap
  under troubleshooting). `release.yml`'s `verify` job runs it on the
  commit it releases, before anything is built and, on the path
  `auto-release.yml` calls, before the tag is made; the publish job runs it once
  more, where the verified archive is the file it checksums, attests and
  uploads. With `--verify` no dirty-tree gate runs: a pin naming this release
  refuses a payload file that differs from the commit, since the digest changes,
  while a pin naming the previous release's archive is not held to this render's
  digest and passes it, so check from a clean checkout. Without it, an
  uncommitted change in the working tree refuses the render (exit 2). `--verify` does not
  judge the merges armed on the forge: it reproduces a committed pin and cuts
  nothing, and the commit it renders is the one pushed, which a merge armed
  since cannot change. Without `--verify` the render judges them, as the cut
  does.
- `--repository <owner/name>` refuses unless the archive's download address lies
  under that repository's
  `https://github.com/<owner>/<name>/releases/download/<tag>/`, compared
  case-insensitively. The address derives from `plugin.json`'s `repository`,
  which a rename, a transfer or a fork leaves naming another repository —
  `--verify` passes on it and every install fails to fetch. Every run in the
  workflows passes `--repository "${GITHUB_REPOSITORY}"`.

Exit codes: **0** the archive was written (and every gate asked for passed);
**1** `--verify` or `--repository` refused — the report names both digests or
both addresses, and the archive is removed so no later step can publish it;
**2** a structural fault (no dated release, a `--tag` naming another release, a
`--repository` that is not `owner/name`, an unusable `--out`, a render refusal),
with nothing left behind.

A repository that declares an artefact kind other than `plugin` ships no plugin
archive, and `archive` refuses there (exit 2) before anything is rendered.

Relay `archive.name`, `archive.sha256`, `url`, `pin` and `repository`. Between releases, `main`
pins the last release's archive, which is the version CHANGELOG.md dates
newest, so `--verify` on a branch tip refuses until the next cut: it proves a
release commit, not a branch tip.

## Pin — move the marketplace entry to a published archive

`pin` moves the plugin's entry in `.claude-plugin/marketplace.json` to a
release's archive, and only once the release serves it (iss-2612040956085416).
It first renders `<plugin>-plugin-vX.Y.Z.zip` from the tree the release's tag
names, in a private clone of this checkout, as `archive --verify` renders it;
the tag must be in the checkout. It then fetches the release's `checksums.txt`
and archive from the repository `plugin.json` names, refuses unless the served
archive, its checksum and the render all agree, writes the archive's address
and the render's digest, and refreshes the committed surface snapshot. Every
fetch is announced on stderr.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch pin [--tag vX.Y.Z] --json
```

- Without `--tag` the release is the one CHANGELOG.md dates newest.
- A catalog already naming a later release is refused: the entry never moves
  back.
- A catalog already naming exactly this archive is left alone (`changed:
  false`).

Exit codes: **0** the catalog names the release's published archive; **1** the
release does not serve its archive or `checksums.txt` yet, and nothing was
written; **2** a structural fault (no dated release, a `--tag` that is not a
release tag, a tag the checkout does not hold, one not shown to be on HEAD's
first-parent line, a render refusal, a repository that does not declare `publishes_plugin_archive`, a catalog pinned to a later
release, a served archive that fails its checksum or is not the archive the
tagged tree renders, a failed fetch), with nothing written.

Relay `version`, `pin.url`, `pin.sha256`, `previous.url` and `changed`. The
move is a working-tree change: run it in a worktree of its own, since an agent
may not commit in the main checkout, and land it like any other.

## Manifests — the manifest lockstep check

`manifests` runs the manifest lockstep check over a tree, at the polarity the
caller names: the check the preview runs at `dev` over the source tree and the
cut's render runs at `public` over the staged payload. It reads and never
writes, and it has no flag that waives a finding.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch manifests --tree public|dev [--root <dir>] --json
```

- `--tree public` requires the version-location primary present as strict
  SemVer and every pinned secondary in `.claude-plugin/marketplace.json` to
  agree with it (adr-20). Use it on a public tree: a marketplace install or a
  release source archive.
- `--tree dev` requires every version key absent (adr-19), as a development
  checkout carries them. A kind other than `plugin` whose files carry a version
  is checked for agreement instead, and `tree` reads `public`.
- `--root` names the tree; the default is the working directory. The tree's own
  `.abcd/config/version-location.json` and artefact declaration are read.

Exit codes: **0** consistent; **1** drift, with one `drifts` line per field;
**2** an input that cannot be read (`unreadable` with its `detail`), or a
`--tree` that is neither polarity. Relay `tree`, `ok` and each `drifts` line.

## Scaffold — the release-gate scaffolder

`scaffold` writes the changelog-driven release machinery into a **managed repo that
lacks it** — a different job from `ship` (which cuts a release in a repo that
already has the machinery). The command itself publishes nothing: it writes
files. The `auto-release.yml` it writes does publish, on a push to the default
branch, within the bound below.

```bash
"${CLAUDE_PLUGIN_ROOT}/abcd" launch scaffold --json
```

What it writes follows the declared artefact kind (see *The artefact
declaration* above); a repository that has declared none, or a kind abcd does not
know, is refused with exit 2 before anything is written. Every file is wired to
the repo's own default branch and Go version and to the check names its own
pull-request CI reports. `kind` in the report names the kind it followed.

For **`kind: plugin`**, four files:

- `.github/workflows/release.yml` — verify → tag → build → publish. With semantic
  gates configured, `verify` arms the receipt gate against the reviewed
  **content** commit it derives from the receipts directory of the released
  tree, so the first public release cannot hit the receipt-vs-tag
  self-reference, and it first refuses a release tag that is not `v` plus the
  released tree's newest dated CHANGELOG version (`record-lint
  --released-version`, the reader the receipts are bound with), so a tag cannot
  publish under another version's receipts. A run started by a pushed version
  tag is then refused by its first job, `pushed-tag`, before anything is built:
  releases are made by `auto-release.yml` from the default branch.
- `.github/workflows/auto-release.yml` — newest dated CHANGELOG heading → tag that
  commit → call `release.yml`. `GITHUB_TOKEN`-only, no personal access token. It
  holds back the versions already dated when it arrived, within the limits below.
- `.abcd/development/release-gate/README.md` — the adr-37 runbook, including the
  merge gate: the repo's own pull-request check names, to require on the default
  branch.
- `.abcd/development/release-gate/check-reviews.sh` — the reviews charter (RD001):
  dated review directories keep their shape, and the sha-keyed receipt
  directories are exempt. The scaffolded `verify` job runs it.

The `build` job in a managed repository's workflow is **empty by design**: abcd
lays the gate plumbing and does not guess how the repository builds. It carries
one step to fill (or to replace with a call to the repository's own build) and
names `dist/` as its output: the publish job attaches every file left there to
the GitHub Release, and with none the Release carries its generated notes alone.
The verify job's Go leg (setup-go, gofmt, build, vet, test, race) is written only
for a repository with a `go.mod`.

For **`kind: binary`** or **`kind: application`**:

- `.github/workflows/abcd-release-gate.yml` — the gate as a workflow of its own:
  the same verify, tag, receipt and publish plumbing with the same empty `build`
  job, rendered from the one template. It is only ever *called* — never triggered
  by a tag push — so it cannot race a tag-driven workflow the repository already
  runs, and a caller that builds and publishes itself passes `publish: false`.
- `.github/workflows/auto-release.yml`, calling the gate — only when the
  repository has no release workflow of its own.
- `CHANGELOG.md` holding only the empty `## [Unreleased]` anchor, when the
  repository has none. History before adoption is not represented; an existing
  changelog is the release record and is reported `kept`, never changed.
- The runbook and the reviews charter, as above.

A repository with its own `.github/workflows/release.yml` (or `.yaml`) keeps it
**byte-for-byte**: the report lists it as `kept`, "left alone", and prints the job
to add to it so it calls the gate before its build step (`call_stanza` in
`--json`). Relay that stanza verbatim; the scaffold never edits the repository's
own workflow.

Every file the scaffold reads or writes resolves inside the repository. Where a
directory on the way to a planned file is a symlink leading out of the
repository (a committed `.github` that links elsewhere), the run stops with an
error and writes nothing there, with or without `--confirm`, and the workflows
behind that link supply no check name.

### What the first push releases

The push that brings `auto-release.yml` in is its first run. The workflow finds
the commit that last added it on the default branch (the merge, for a pull
request) and releases no version it finds dated in the changelog as that commit
holds it: not on that push, not on a later one, and not after its tag and Release
are deleted. A version heading that arrives in the same pull request as the
workflow is not released, merged or squashed; the next dated heading is. Before
the next cut, tag the commit that dated the unreleased version, for example
`v0.0.1`: without that tag the cut is refused. A rebase merge lands each commit on
its own, so there only a heading in or before the workflow's commit is held.

Three limits to tell the operator. The date must stand on the heading's own line:
one on a line below is not seen. Bring the workflow to the default branch by a
pull request, since a local commit joined by `git pull` can hide a version dated
before it. A changelog renamed into place after the workflow arrived counts as
new, and so does each version in it.

A `CHANGELOG.md` that is a link is read only where it leads to a file inside the
repository. A shallow checkout, or a history that cannot answer, stops the run and
releases nothing. When the run writes the workflow for the first time, the report
names that version (`will_not_release` in `--json`): relay it. Where
`CHANGELOG.md` cannot be read, `changelog_unread` is true and no version is
named: relay that instead.

A repository that ran an older scaffold keeps its old file, and no other command
reports that it is out of date, `abcd ahoy` included. A re-run of
`launch scaffold` does: it refuses, naming every file that differs. `--confirm`
rewrites all of them, a filled `build` job included, so have the operator commit
first, then restore from git whatever they had changed on purpose and keep the
new `auto-release.yml`. Those are the operator's own steps in a terminal; where
you take them, work in a worktree of your own, since an agent may not commit or
restore in the main checkout. Where the repository's own release workflow calls the
gate, the scaffold writes no `auto-release.yml` and leaves an old one as it is:
it is the operator's to delete.

### Dependency-bump re-authoring (opt-in)

`launch scaffold --dependency-reauthor` opts the repository in to re-authoring a
bot-opened dependency bump as its owner, so the bump passes the attribution gate
with no person re-authoring it by hand. The opt-in is the declaration it seeds,
`.abcd/config/dependency-reauthor.conf`: while that file exists, every scaffold
run keeps the rest current, and a repository without it receives none of this.
Three files:

- `.abcd/config/dependency-reauthor.conf` — the declaration, the repository's own
  once written (reported `kept`, never rewritten): `owner_name` and
  `owner_email`, the person the re-authored commit names as author and
  committer, both empty until that person sets them; and one `ecosystem=` row per
  ecosystem, `<bot login> <branch prefix> <directory> <file name>...`, the
  directory written as the bot's own configuration writes it (`/`, `/docs`).
- `.github/workflows/dependency-reauthor.yml` — runs on every pull request, from
  the pull request's base, with a read-only token.
- `.abcd/development/release-gate/dependency-reauthor.sh` — the bound and the
  push.

A pull request is re-authored only inside the bound: opened by a declared bot,
in a run that bot's own event started, from a branch in this repository under
that bot's prefix for a declared ecosystem, carrying one commit by that bot that
only modifies the row's files at the row's directory (an added file is never a
bump). Anything else is left alone and the run names the clause it failed
(`author`, `actor`, `head-repo`, `branch`, `ecosystem`, `commits`,
`commit-author`, `diff`). The bound judges which files change, never their
content, so tell the operator that a manifest's content inside it is
re-authored unreviewed. An in-bound bump is replayed with the owner as author and committer, a
message naming the bot and the workflow, and `Assisted-by: None`; a GitHub App
pushes it under a lease, and the run's summary records the bot, the bump and
both commits. The App is never an identity on the commit.

Tell the operator what stays theirs: set the owner in the declaration, create a
GitHub App with `Contents: read and write` on the repository, install it, and
store its id and private key as the **Dependabot** secrets
`DEPENDENCY_REAUTHOR_APP_ID` and `DEPENDENCY_REAUTHOR_APP_KEY`. Until all of
that is done an in-bound bump is refused by name and stays a person's to land,
and the refusal names `abcd launch reland`.

### Relanding a bump by hand (`launch reland`)

`launch reland` is how a person lands a bot's bump while the workflow cannot.
Bare, it asks the forge for the open pull requests a declared bot opened from a
declared branch prefix in this repository and lists each with the command that
relands it; it writes nothing, and in a repository without the declaration it
says so. `launch reland <number>` fetches origin's default branch and the pull
request's branch, then judges the pull request with the workflow's own script
against the declaration the default branch stores: the same clauses, with the
actor read from the forge's activity record of the branch. An in-bound bump's
commit is applied onto the default branch's tip as stored, with no working tree
written, and committed under the checkout's own git identity on the local branch
`reland/pr-<number>`; its message names the bot's commit and carries
`Supersedes #<number>`. It refuses, with exit 1 and nothing written:

- a bump outside the bound, naming the clause it failed;
- a change that conflicts with the default branch: tell the operator to redo the
  bump on the default branch with the ecosystem's own tool (`go get` and
  `go mod tidy`, for example) and commit it as their own, a step of theirs in
  their own terminal;
- a default branch that already holds the change;
- a machine identity as author or committer (the attribution gate's list);
- a branch `reland/pr-<number>` already there, which it never moves.

The commit carries `Assisted-by: None`, or the model `--assisted-by
<Vendor>:<model-version>` names. Inside an agent's session the flag is required
(exit 2 without it), so pass the model you run, never `Co-Authored-By`. It pushes
nothing and opens nothing: relay the next step it prints,
`abcd ahoy worktree add reland-pr-<number> --branch reland/pr-<number>` then
`abcd land` from the path it prints, after which the bot closes its own pull
request. The workflow never runs it.

While the declaration has no owner, the status board's facilitator view adds a
`bumps` row naming origin's branches under a declared prefix as this checkout
last fetched them. It reads the disk alone; `launch reland` is the forge's
answer.

The check names come from the repo's workflows triggered by `pull_request` or
`merge_group`; a name only a run knows (a matrix job, an expression-named job, a
reusable-workflow call) is left out rather than guessed. Relay `ci_checks` and tell
the operator to require them on the default branch — the scaffold holds no token
and sets no branch protection. An empty `ci_checks` means no pull-request CI was
found, and the runbook says so, unless `unread_workflows` names files the scaffold
could not read: then `ci_checks` is short by whatever those report, the runbook and
`release.yml` name them, and neither claims no CI was found. Tell the operator to fix
them and re-run.

The workflows come from one embedded template that abcd's own release
workflows are regenerated from (self-scaffold parity), so every abcd release
exercises the exact machinery a managed repo receives. The scaffolded `release.yml`
carries a `workflow_dispatch` **rehearsal**: run it green once before the first
real release — it arms the full gate against a simulated changelog roll and
reviewed-content commit, proves the gate admits, and publishes nothing (no tag,
Release, or attestation).

abcd's own tests audit every workflow profile it renders for duplicate keys and
template injection. That audit is not a full zizmor stand-in for the bare
profile a managed repo receives: action pinning, job permissions and credential
handling are not checked there. Only abcd's own workflows run under zizmor in
its CI. The scaffolded runbook says so. Tell the operator to run their workflow
auditor over the written files.

It is idempotent and fail-safe. Exit codes gate the flow:

- **0** — every file written, or already current (a no-op re-run). Report the
  per-file disposition.
- **1** — a file exists and **differs** (hand-edited or stale); the report names
  it and **nothing was written**. Relay it; re-run with `--confirm` to overwrite.
- **2** — a structural fault (the repository or a template could not be read), or
  no artefact declaration, or a kind abcd does not know. Nothing was written.

A refusal is a result to relay, not a crash. Never hand-edit the workflows to work
around it: re-run with `--confirm` when the operator intends to replace the drift.

**Binary resolution.** Run `"${CLAUDE_PLUGIN_ROOT}/abcd"` — a plugin install
provisions the binary into the plugin root, so this is the rung that fires for a
plugin user. If that path does not exist, try `abcd` on `PATH`; if that fails
too, you are in a source checkout of this repo, where — and only there —
`go run ./cmd/abcd` works, the published payload carrying no `cmd/`. To put a
binary on `PATH`, run `ahoy install` through whichever rung just resolved:
`"${CLAUDE_PLUGIN_ROOT}/abcd" ahoy install`, `abcd ahoy install`, or
`go run ./cmd/abcd ahoy install` in a source checkout. In a checkout the
person has listed in `~/.abcd.noindex/dogfood-roots`, or a worktree that
checkout records, `"${CLAUDE_PLUGIN_ROOT}/abcd" hook dogfood-binary` prints
the path of a build of the reviewed branch's tip, as the remote that line
declares last reported it, once it is ready: run that path in place of the
plugin-root binary, and the plugin-root binary while it prints nothing.

<!-- generated: command-facts -->
**Command facts, format version 3.** Where this block and `"${CLAUDE_PLUGIN_ROOT}/abcd" explain launch` from the running binary disagree, follow the binary.
<!-- Written by `make command-facts-sync` from the command tree; change the command in internal/surface/cli or internal/core/surface, never this block. -->

- `abcd launch [--dry-run [--list | --show <part>]] [flags]`
  - An example call is `abcd launch --dry-run`.
  - What usually follows:
    - `abcd launch ship --dry-run`, to preview the release cut alone.
    - `abcd launch ship`, once the preview and the gates are clean, to cut the release.
- `abcd launch archive --out <dir> [--tag <vX.Y.Z>] [--verify] [--repository <owner/name>] [flags]`
  - An example call is `abcd launch archive --out dist`.
  - Nothing usually follows: the archive is written for the release job; nothing usually follows.
- `abcd launch manifests --tree public|dev [--root <dir>] [flags]`
  - An example call is `abcd launch manifests --tree public`.
  - What usually follows:
    - `abcd launch --dry-run`, to preview the rest of the release gates.
- `abcd launch pin [--tag <vX.Y.Z>] [flags]`
  - An example call is `abcd launch pin --tag v1.2.3`.
  - What usually follows:
    - `abcd land`, to push the branch carrying the moved entry and queue its pull request.
- `abcd launch receipts [--carry <sha>] [flags]`
  - An example call is `abcd launch receipts`.
  - What usually follows:
    - `abcd launch --dry-run`, to preview the rest of the release gates.
- `abcd launch receipts write --return-json <gate>=<file> [--return-json <gate>=<file>...] [--read <sha>] [--fix [<gate>=]<sha>...] [--dry-run] [flags]`
  - Reads `--return-json`, the reviewer return, at schema_version 1; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain launch receipts write --input return-json` prints its shape.
  - An example call is `abcd launch receipts write --return-json docs-currency-reviewer=docs.json --return-json iss35-brief-surface-crosscheck=cross.json --dry-run`.
  - What usually follows:
    - `abcd launch receipts`, once the receipts are committed, to run the release job's receipt gate.
- `abcd launch reland [<pull request>] [--assisted-by <Vendor>:<model-version>] [flags]`
  - An example call is `abcd launch reland 1618`.
  - What usually follows:
    - `abcd land`, to push the relanded bump and queue its pull request.
- `abcd launch scaffold [--confirm] [--dependency-reauthor] [flags]`
  - An example call is `abcd launch scaffold`.
  - What usually follows:
    - `abcd launch scaffold --confirm`, only when the person says yes to what a practice run listed.
    - `abcd launch --dry-run`, to preview the release gates it scaffolded.
- `abcd launch ship [--changelog-json <file|->] [--payload-dir <dir>] [--allow-dirty] [--fetch-baseline] [--refreeze <reason>] [--dry-run] [flags]`
  - Reads `--changelog-json`, the composed changelog, at schema_version 2; `"${CLAUDE_PLUGIN_ROOT}/abcd" explain launch ship --input changelog-json` prints its shape.
  - An example call is `abcd launch ship --dry-run`.
  - What usually follows:
    - `abcd launch ship`, after a --dry-run, to cut the release.
    - `abcd launch pin`, once the release is published, to move the plugin marketplace entry to its archive.
    - `abcd reflect <release-tag>`, once the release is cut, to open its retrospective.
<!-- /generated -->

**User input:** $ARGUMENTS
