# `/abcd:drain` — Sort the Open Ledger by What Needs No Decision

`/abcd:drain` is the verb an agent or host runs to have the open issue ledger worked
unattended: the issues that need no decision are fixed, and the rest are handed
back to the place a person decides them (itd-82, spc-2609212015054359). This
chapter describes what ships: the rule that decides which issues a machine may
take alone, the order it takes them in, a dry run that counts what a drain can
fix and what it cannot by the command that clears each kind, with a full
listing showing every open issue's disposition, both writing nothing, and the run, which asks the host to judge each
eligible issue's remedy before its lane opens, hands each issue the judgement
does not hand back to the implement loop keyed by the issue, alone or, under a
bundle cap above 1, as the lead of a lane that carries issues of its kind in
its place beside it, one lane at a time unless `drain.in_work_max` or
its flag allows more (up to ten), routes every hand-back by its kind,
and is bounded by the pace rule's window and a cap on the lanes it opens.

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

## The rule

Which issues a machine may take alone is the drained repository's own decision
(the product thinker's ruling BX2 of 2026-09-29: the project must hold the
eligibility decision in its own record, added at setup for example, and the
drain refuses in that project until it does). The rule is read from an accepted decision record in the
repository's own store, `.abcd/development/decisions/adrs/`, whose frontmatter
carries four fields:

```yaml
drain_categories: [tech-debt, documentation, inconsistency, drift, bug, ux]
drain_severities: [nitpick, minor]
drain_security: handback
drain_remedy: required
```

Those values are abcd's strict baseline, bundled in the binary as the measure a
repository's record is judged against. abcd's own repository states exactly the
baseline in
[adr-2609291342092738](../../decisions/adrs/2609291342092738-a-drain-takes-an-issue-alone-only-when.md),
held there by invariant 19 in
[`02-constraints/03-invariants.md`](../02-constraints/03-invariants.md) and a test.
The setup verb offers the baseline to a repository without a record and
writes it only on the person's yes (see [`01-ahoy.md`](01-ahoy.md)).

A repository's record may narrow the fixable set and the severities. It may
loosen abcd's floors (ruling H11 of 2026-09-29, which lets a project allow the
drain to take major, critical and security issues): listing
`major` or `critical` in `drain_severities`, or setting `drain_security: take`.
It may not widen `drain_categories` past the fixable set, since the other
categories are decisions by kind, and `drain_remedy` has the one value
`required`, since the remedy is the brief a lane works from. A record that
misses a field, misspells one, states one twice, lists a value the field does
not take, or writes a list as anything but an inline `[a, b]` refuses; so does a
store with two accepted records carrying the fields. None of these falls back
to the baseline or to a looser rule.

The rule reads each issue's fields, and beyond them only the release tags a deferral is judged by and, for a consistency finding, the intent store (both below): nothing open in
`blocked_by`, no intent in `related_intents` (a consistency finding's aside,
below), a category the rule takes, a
severity it takes, no `decision_needed:` marker, and a `remedy:` other than `none (filed automatically)`, the value an automatic filer writes
when it has no fix. Every open issue receives exactly one disposition, from the
first rule that excludes it: skipped when blocked; handed back as `promoted`
when its `related_intents` names an intent, for `security`
(unless the record takes it), for a category outside the rule's set, for a
severity outside it, for the decision-record marker, for a remedy that waits on
a ruling, and for a deferral that is live; ineligible without a remedy or with the automatic filers' value until
a person writes one; and unreadable when the ledger reader refuses the record. A
record written before the field existed reads its `suggested_fix:` as its remedy.

One automatic filer writes a real remedy. An after-merge fidelity audit that
judges a criterion `NOT_MET` or `INCONCLUSIVE` captures one issue carrying the
check it leaves owed (ruling DQ1c; [`05-intent.md`](05-intent.md)), and its
remedy is the work that clears it: "fix, then re-run the audit" for a failed
criterion, "re-run the audit" for an undecided one. The rule judges such a
record by its fields as it judges any other, and the record names the audited
intent in `related_intents`, so it is handed back as `promoted` whatever its
severity: a failed audit's `major` `bug` and an undecided one's `minor`
`inconsistency` alike are the intent's, paid through a re-run of its audit. A
person's own build of the issue is let through the hand-back, the eligibility
row naming the intent, when no other rule would hand it back: the rule is asked
again with `promoted` set aside, so a failed audit's `major` issue is still
refused on its severity, and the undecided audit's `minor` one is the lane
route its reopened work takes (ruling DQ1a, which DQ1c subsumes;
dcn-2610161519047899).

Four hand-backs hold whatever the repository's record says. An issue whose
`related_intents` names an intent is handed back under `promoted`, naming each
intent: an intent already owns it, so a machine never takes it alone, and a
promotion one drain made is never judged or worked again by another that reads
the promoted record. A record the consistency pass files is the one exception:
the two intents it names are the ones its contradiction is between, not intents
that took it on, so it is judged by its other fields: one they do not hand back or skip first is ineligible, as any
automatic filer's record is, until a person writes its remedy (ruling H12).
An intent it was promoted into, one that names it back in `related_issues`,
still owns it, and that intent is read from the same commit as the ledger: a
plan read from origin's default branch reads origin's intent store, never the
checkout's, so an intent origin holds owns its finding in a checkout that lacks
it, and a draft half-written in the checkout refuses no plan (a store that
cannot be read there refuses it, dcn-2610161835529757). The
other three each mark a decision a person still owes: the decision-record marker, stated under the hand-back by kind below, and these two. A
remedy that opens "Waits on" as words, followed by a blank, a colon or nothing (the shape a remedy takes when its fix waits on an
unanswered ruling, compared case-folded), is
handed back under `waits-on-ruling`: taking it would make the ruling. A record
whose `deferred_after` names the checkout's current anchor tag, the newest
release tag, is handed back under `deferred`: a person carried it past this
release. A deferral past an earlier tag has lapsed and holds nothing back. A
record carrying both is named for the ruling, which says which decision is
owed.
The deferral verb writes a deferral only onto a `major` or `critical` record, but
a hand-written one on a lighter record is read the same way. The release tags are
read only when an open record carries a deferral, and not knowing whether a
deferral is live never lets its record through: a failure to read the tags
refuses the dry run, and a checkout holding no release tag (a shallow clone
fetches none) marks the anchor unknown and hands back every record carrying a
deferral, the dry run naming the missing tags and `git fetch --tags`. A checkout
holding only an older release tag (one not fetched since the last cut) is
caught the same way without asking a remote: a `deferred_after` newer than the
checkout's own tag, compared by core version, names a tag the checkout lacks, so
the anchor is stale. Every record deferred past a tag the checkout lacks is
handed back as `anchor stale`, naming that tag and `git fetch --tags`, and the
dry run names the stale anchor above them. A deferral past the local tag is
still handed back as live, since a tag named only in the ledger is not one the
checkout holds; it lapses when the newer tag is fetched. A `deferred_after` that is not a
release tag (`vMAJOR.MINOR.PATCH`) cannot be compared, and its record is handed
back too.

The fields are the rule because a model's judgement of its own ambiguity is
unreliable, and the failure runs one way: a machine that decides a thing needs
no decision, and then makes one. The host judgement over an eligible remedy is
therefore allowed only to hand an issue back (below); it does not run in the
dry run, and the dry run says so beside every eligible issue.

## The order

Eligible issues are taken by category in the order `tech-debt`,
`documentation`, `inconsistency`, `drift`, `bug`, `ux` (clean-ups and text
first, on the evidence that they merge most often), then `security` when the
record takes it; then by severity, `nitpick` before `minor` before `major`
before `critical`, as far as the record takes them. Within each group of one
category and one severity, the issues whose `found_at` names a file come before
those naming a directory or no path, and each part is taken oldest first in a
checkout with no remote named `origin`. Whether a path is a file is asked of the
commit the ledger was read from, each path on its own; a path that commit does
not hold (deleted since, or never there) is not a file, and sorts with the
directories, as do a submodule's gitlink and a path through a symbolic link. A
symbolic link itself is a file wherever it points, since git stores it as a
blob, and a checkout's working tree, read where there is no commit to ask, is
classified the same way, following no link. A
drain on `origin` takes each part in its own order instead: a rendezvous
(highest random weight) hash of the holder git's identity names with no network
act, the copy's key and the issue id, the first eight bytes of their sha256 read
as a number, heaviest first (`spreadWeight` in
`internal/core/capture/eligible.go`; dcn-2610161040368890). When git's identity
names no holder, that part of the key is empty and the copy's key alone tells
copies apart. Each account, and each of one person's copies, keeps one order
from move to move, and two of them start a group at different issues as often as chance allows, so drains
on several accounts spread across it with no coordinator. The copy's key is
minted at its first move, before that move plans, so the order the first move
asks a judgement in is the one the next keeps. The record's lists are sets: the
order is abcd's. The dry run's full listing states the order and lists the eligible issues
first in it, then every other open issue by id; it mints no key, so on a copy
that has none yet it takes each group oldest first and says, in `order` and in
`order_drawn_at_first_move`, that the copy's own order is drawn at its first
move.

The order is the order of a lane's lead. A bundle's members do not keep it
(the amendment of 20 Nov 2026 to
[adr-2609291342092738](../../decisions/adrs/2609291342092738-a-drain-takes-an-issue-alone-only-when.md),
dcn-2611201515310051): once a lead is judged, the issues of its category and
area are taken into its lane at either severity the record takes, so a `minor`
member is fixed ahead of an older issue, or a `nitpick` one, in another area.

## Lanes in work: the limit

A drain holds its lanes in work to a limit (itd-2611251809580662 decision 2,
spc-2611251810508418 step 2; `internal/core/implement/loop/drain_inwork.go`).
A lane is in work while the drain reads it in progress for any reason but the
withdrawal its hand-back owes: a lane whose landing armed its merge, or left
its pull request open for a person, reads as a pull request and leaves the
count, keeping its reservation until the merge and counting against the
person's `reservation.max_live`. A lane owing only its withdrawal is not
counted, and is still settled before another lane opens, since a drive drives
the lane the move names and a new lane beside it would leave that pull
request armed. A bundle's lane counts once. The drain's line for a lane in
work names three ways on: the step that drives it, the adoption of a pull
request opened for it outside the loop (iss-2610261739363732), which takes the
lane to its pull request so the drain opens the next one, and the discard that
ends a lane to be given up.

`drain.in_work_max` is the limit, a whole number from 1 to 10 and 1 by
default, so a drain works one lane at a time as it always has. It is the
repository's and the run's, never one machine's: it resolves once, when a
drain begins, from the run's own flag, then the repository's `.abcd/config.json`
read as stored at the commit origin itself names as its default branch's tip
(`claim.AskOriginDefault`, the read an act adding a reservation makes for
`reservation.max_live`), never from a working tree or another branch, then the
bundled 1. A `drain.in_work_max` in `~/.abcd.noindex/config.json` is refused
naming the file. A repository value outside 1 to 10 refuses the drain's start
naming the file at the branch; an origin that cannot be asked, or names no
default branch, leaves the bundled 1, the lowest the setting can be, and the
move says why. The limit is kept on the drain's state as `in_work_max` with
its layer and origin, and a running drain takes no new one; the flag naming
another while it runs is refused, as a differing lane cap is, and a drive
refuses the flag. A drive holds one lane in work whatever the figure, since
it drives each lane until its pull request is queued or it is handed back and
returns to a lane still in progress after a refused step: a lane opened beside
it would sit reserved with no one driving it. A drain a drive begins reads no
figure and records the drive's 1 with layer `drive`; one a drive takes up is
narrowed to it from that move on, for the rest of its life, the move saying
the limit it narrowed, and the stored layer agrees with its value and origin
or the state is refused. Both of the drain's resolvers claim the `drain`
namespace with both of its keys, from one list.

In the move, the loop over the drain's lanes counts the lanes in work. Below
the limit the move goes on to ask or open the next lane and names every lane
in work beside it; at the limit, or with nothing more it may open (the
reservation cap, the lane cap, held work only, nothing eligible), it names the lanes to drive and
neither stops nor waits. The result carries `in_work` (the count, the limit
and its layer and origin) and `held` (the person's live reservations, the
ceiling and the layer that set it, when the move's view could tell them), and
both wait sentences, the one naming the lanes to drive and the wait at the
cap, name both counts: "1 of 1 lane in work; you hold 7 of the 10
reservations the repository allows". `abcd peers` shows the drain's row under
the ceiling's, read from the drain's state through `loop.DrainInWork`, absent
with no drain in progress.

A lane whose connected review waits or is held is not in work
(spc-2612281014127771 step 5; dcn-2612281002409742;
`internal/core/implement/loop/connected_drain.go`). It keeps its reservation,
the drain carries on with other issues, comes back to a waiting lane at every
move and to a held one once a named step, a changed setting or a discard has
moved it, names each with why it stands and what moves it, and counts no
refused step against it, by number or by time, so it is never handed back as
stuck. A move left with nothing to do but such lanes writes `waiting_until`,
kind `review`, where a step may move one with no act first (a waiting review, or
one the person's settings now say otherwise about), and writes no time where
only held reviews stand, since only a person's or a session's act moves one.
For a waiting Codex review that time is never further off than a quarter of the
reservation's lease, and the move names Codex's own time where it is later, so
that a session comes back while the lane's reservation is held. At three or more
such lanes,
a fixed figure and no setting, the drain
opens no lane. While even one remains the drain does not end, whether no issue
is left or its lane cap is reached. A drive's drain holds none of this: the
drive sends no connected review and lets no other reviewer take its place, so a
lane a session opened, whose review for the named place waits, is held or first
falls due under the drive, is passed over to a session
(dcn-2612280908243992, dcn-2612280935514314), while the lanes a drive opened
are reviewed by it as before. A lane passed over so keeps its reservation,
which the drive renews like its other lanes': it waits on a session, not on
anything wrong with the lane. A busy run lock met while the drive passes a lane
over ends no drive, which lets its claim on the run go at a later move, at the
latest as it ends, and takes no lock for a run it holds no claim on.

## Bundles: the cap and who joins

A lane may take several issues of one kind in one place, one branch and one
pull request for all of them (itd-2611201450052326). `drain.bundle_max` caps
it: the most issues one lane takes, a whole number from 1 to 10, under a
`drain` namespace read through the layered configuration as the pace's keys
are, except that a repository may only lower it: the machine's
`~/.abcd.noindex/config.json` over the bundled default sets the cap, and the
repository's `.abcd/config.json` may lower it and never raise it, since the
repository's file is whatever its last committer wrote and the cap bounds how
many of the person's own reservations one lane holds. A repository figure
above the cap is ignored and named, in the dry run's `bundle_max_ignored` and
in the move that starts a drain. The default is 1 for
now, so a drain bundles only where a person sets the key; it rises once the
drain's figures exist. The namespace is
claimed, so a misspelt key is refused naming the file that holds it, as 0 and
11 are. The cap is read once, when a drain starts, and kept on the drain's
state as `bundle_max` with its layer and origin, as the pace is; a running
drain keeps it (`internal/core/implement/loop/drain_bundle.go`).

Who joins is a pure rule over the plan (`bundleCandidates`): the issues after
the lead in the drain order that are eligible, have exactly the lead's
category, and have the lead's area, which is the directory holding the path
the issue's `found_at` names, or that path itself when it is a directory in
the checkout. A `security` issue never joins, and neither does an issue whose
area is the repository's root. A member's severity may differ from its lead's,
so a member may be taken ahead of an older or a `nitpick` issue in another
area (the amendment of 20 Nov 2026 to adr-2609291342092738). The lead must
pass the same tests of area and category to take members at all; otherwise
its lane opens alone.

The dry run's full listing shows, under each eligible issue that would lead, the members its
next lane would take, and says that the judgements, the reservations and
`reservation.max_live` may make the bundle smaller; its payload carries
`bundle_max` and `bundles`.

The drain forms a bundle across its moves (spc-2611201455051897 step 4).
When the lead's judgement answers no, the cap is above 1 and the lead has
candidates, the lane does not open at once: the drain records `forming`, the
lead and its hold and the members judged so far with theirs. The rest of the
move, and each move after it, takes the next candidate as the drain takes an
issue: it passes over one that is held, skipped, lapsed or already run,
reserves the candidate and asks its judgement; a no adds it to the bundle, and
a yes routes it as a judgement's hand-back and leaves it out. The lead's and
the members' holds are kept across moves, never released by the move that
leaves them, and renewed at half their lease. The lane opens when no candidate
is left, when the cap is reached, or when the person's live reservations would
reach `reservation.max_live` with the next one, and then opens as it stands
rather than waiting. A bundle whose start is refused, for a reason that is not
its reservation's, is passed over as a single lane's lead is: its holds are
released, its lead is passed over for the rest of the move and of a drive, and
its members go back among the eligible issues, which the move goes on to in
the drain's order. A lead another holds counts as held work, so the drain
waits on it as it waits on any, and the drive looks at it again once that wait
ends. A lead whose found_at moved since it was reserved ends the move instead,
and the next move reserves it on its new path and forms the bundle again. A forming bundle may hold up to `bundle_max` of the
person's live reservations across several moves; lowering the cap is the
remedy for that cost. A stop, a pace window that elapses and an origin that
does not answer keep `forming` and its holds, as an awaited judgement is
kept. A drain that ends releases every forming hold plainly, with no
tombstone, and so does the drive's let-go, which clears `forming` and, when its
comparison stops it, names each hold it would have released. A member counts
as taken, so no other lane opens on it. A cap of 1, a lead that may not lead
and a lead with no candidates take the path a single issue takes, and no
`forming` is written. The default of 1 keeps all of this off until a person
sets the key.

The lane carries its members on its run and records them on the drain's
state as the lane's `bundle`. A member the receipt hands back alone is routed
as a lane's hand-back of its kind while the others go on. A bundle that fails
as a whole, its fix rounds spent, stuck, or its receipt standing past a late
writer, is split, not routed
(spc-2611201455051897 step 5): the step that hands it back releases every
issue it still holds plainly, with no tombstone, and the drain marks the
lane's `split`, keeps every judgement, so none is asked again for the same
remedy, and takes each of those issues up again in the drain's order as a lane
of one issue that it never bundles again. Only an issue that then fails its own
fix rounds is handed back. A member handed back alone before stays a
person's, a lane whose receipt handed every issue back is routed, not split,
and an issue a peer reserves between the plain release and the take-up is
passed over as held, with nothing routed for it. After a split the bundle's
run carries no issue, so a build of any of them resumes or opens that issue's
own run, never the bundle's. A pull request closed unmerged is a
person's word on the whole lane: every issue still held is handed back as
`closed`, as a single lane's is. A merged pull request finishes the lane for
every member. Each move's summary names every lane's lead and members, and
the bundle forming, with its lead and the members taken so far; the payload
carries a lane's members in `bundle` and the bundle forming in `forming`
(`lead`, `members`), absent when none forms.

The drain's state version 4 holds every field bundling needs: the drain's
`bundle_max` and `forming`, and a lane's `bundle`, `split` and `ci_minutes`,
each written only once the drain uses it. A version-3 state is read as a
drain that started with the bundled cap, its layer recorded as `bundled`; a
version-3 file carrying any of those fields is refused naming it, and
releases that write version 3 refuse a version-4 file as a newer abcd's.
Version 5 adds the drain's `in_work_max`: a version-4 state or lower is read
as a drain that started with the bundled limit of one lane in work and is
written back at 5, one of version 4 or lower carrying it is refused naming
it, and releases that write version 4 refuse a version-5 file as a newer
abcd's. Version 6 adds the wait on a connected review and is written only
while `waiting` says `review`: every other state is written at version 5, as
before, so a release that reads version 5 still reads it, and refuses only a
state that waits on a review, as a newer abcd's. A version-5 file whose
`waiting` says `review` is refused naming it, and a version-6 file without
that wait is read and written back at 5.

## The dry run's summary

The dry run draws its text through the CLI's one summary renderer
(`internal/surface/cli/summary`, the layout chosen on 4 Dec 2026): a title
block, a short warning for each thing that makes the count doubtful (a release
tag the copy lacks or holds none of, a loosened rule, an origin it could not
read or a copy behind it, a bundle cap ignored), the open issues a drain can
fix and those it cannot with each one's share, the second broken into one row
per command that clears a kind, largest first, and the one command to run
next. Each kind is read from the rule that decided the disposition: `category`
is notes and ideas (cleared by promoting the record), `promoted` planned
(cleared by a build), `severity` and `security` serious, `waits-on-ruling`
waiting on a ruling (cleared by a decision), `decision-needed` needing a
decision (cleared by an ADR), `blocked` and `remedy` not ready yet (cleared by
giving the record its remedy), `deferred` deferred, and the rest unreadable. Kinds a command shares are one row: under
`facilitator.mode` auto, read as the status board reads it, a serious issue is
built as a planned one is, and under a person's mode it is fixed by hand and
resolved. The detail stays in the full listing and in a narrowed one, which
lists the open issues of one kind; the payload is the same under every one of
them.

## The move's summary

A move draws its text through the same renderer
(dcn-2612071542147209): the move it made beside the title, each warning in a
few words with the command that clears it beneath (a session off a profile, a
loosened rule), what the move did in one or two lines (the drain ended and why,
a lane opened, a judgement taken or awaited, hand-backs routed, lanes finished,
the lanes in work, pull requests waiting, issues passed over, or nothing due
and until when), the drain's pull requests and hand-backs so far, the
hand-backs broken into one row per command that clears them, largest first,
and the one command to run next. A hand-back's row is read from its route and
kind: a user-visible change is a person's, or the technical facilitator's on
auto, to look at, from its `handed_back:` line; an earlier release's promotion
is an intent to plan; a trust rule needs a
decision record; a design finding or a second package needs a reviewed build;
a lane out of fix rounds and a pull request closed unmerged need the remedy
rewritten, which re-admits the issue; a
stuck lane is discarded; and an issue whose `found_at` names no file has no
command. The whole of what the move read and did, every lane, hand-back and
flag the rule raises, with the next step in words, is the full text a flag
asks for, and the payload is the same under both.

## Loud loosening

Every floor a repository's record loosens is named, measured against the
baseline, in this order: `severity major`, `severity critical`, `security`. The
dry run's summary names them in a warning, and its full listing prints a
`LOOSENED` block under the rule's record, or one line saying the rule loosens
none of abcd's floors; the machine-readable payload carries the list as
`loosened` beside the record's own values under `rule`; both modes also print a
warning on stderr naming each loosened floor; and the run's summary and stderr
name them at every move.

## The run

The run is driven by the host session, as the implement loop is (decision 5 on
itd-2609201916151817): each invocation of the bare verb performs one move and
exits. It reads the ledger afresh (the classification is re-derived at every move
that can read it and written nowhere, decision 8), then does the first of these
that applies.

The one exception is the drive (itd-2610222215485265,
[adr-2610222222326104](../../decisions/adrs/2610222222326104-abcd-drives-agents-with-no-host-session.md)):
typed in a plain terminal, on the person's own yes, it makes these moves itself, on
one separate login under `~/.abcd.noindex/profiles/`, one subscription and no other.
Where usage credits are switched on in the provider's account, work past the
subscription plan's limit is billed to them, and abcd does not yet read whether they
are in use (iss-2612240537541421). The start's last row says that they may be
billed (dcn-2612241110225004), and the full plan, the verb's help and its page tell
the person to switch them off or cap them there. A re-executed drive, which has no
plan, writes the credits line to its log.
On that separate login the harness takes a model of its own vendor by name,
with no provider block, when it is one the machine's class map resolves
(iss-2611080057001367) or the one `runner.claude.model` names, which is how the
implementer's model is set there (iss-2612081002083867; the configuration
chapter holds the rule); everything else keeps the provider allowlist. The map is
read at the drive's start and again as each run starts; a run in progress whose
model no map read during the drive names is refused at its next reviewer, naming
the model and the class map. The runner settings, the provider blocks and the
denylist are read once, at the start, and hold until the drive ends; the review
set is read again as each run starts, as the class map is; the full plan says
so (iss-2611110527425474). The start refuses, before anything is reserved, a
review set with a reviewer no route on the machine can launch, naming the role,
the model and the configuration to set (`runner.Config.CanLaunch`, the admission the
dispatch makes, asked of the configuration the drive's lanes launch on). It
refuses too where the make file at the root of the default branch cannot hold the
`preflight` target every lane lands through, and where it goes on without having
seen the word, the full plan says why the target could not be checked
(iss-2612231233281485).
Each iteration is one move under the drain's lock for that move alone; a
lane is driven in-process through `loop.Drive` and `DriveReview`, every role on the
launch on that login; a landing that waits for its receipt has its preflight run behind the
load gate; each wait a move names is slept to the earliest time it names, at least
thirty seconds. Three runner failures in a row, or a judge's failure, enter the
outage schedule (one minute, five, ten, then hourly), which hands nothing back and
ends the drive at eight hours.
A disk below the load gate's floor is a fault of the machine too, and is waited on rather
than counted: the drive reads the disk itself, against the floor the person's `config.json`
gives a preflight, before a lane's preflight, before the step of a lane at implement or
validate, and as a preflight fails, before what the run wrote is removed
(iss-2612231831480238). The look before an agent judges the volume of the person's Go build
cache and of abcd's home, the other two that of abcd's home alone. A short look before a
preflight or an agent first removes what the drive left (earlier preflights' Go folders, and
what the stages left in their home, except its git settings) and reads once more; where the
disk is still short it starts neither, and the drive waits five minutes (longer the longer
nothing moves, where the drive has an end time) and goes back to the drain's next move. A
preflight that ends with the disk short is not counted until it is make's own failure
(exit status 2) a second time in a row on one head, the head having waited for a further
4 GiB above the floor, or the fourth ending in a row on one head, whatever its status; then
it is handled as the failure it wraps. A step that starts no agent and moves no stage waits
on that same schedule. A rate limit starts no agent, the judge included, until the
reset the harness reports, or, with none reported, waits on that schedule; a limit
that outlasts eight hours ends the drive, saying when it resets. A wait on work
someone else holds, or on a contended lock, ends the drive after eight hours with
nothing moved, so no wait goes without a deadline, and a long wait renews what the
lanes still hold. A preflight that exits 0 and leaves no receipt runs once for a head, and
the lane then goes to the stuck check.

No preflight holds the drive for good (iss-2612222354166763). The drive sees the
preflight's program exit before it reaps it, ends what is left of the process
group it started it in, and only then reads the output to its end, so a server a
test left running goes with the run. A process that left that group is not the
drive's to end: its hold on the output is given ten seconds, after which a
preflight that exited 0 has passed, said in one line. A preflight is ended once
six hours have been counted against it since its load gate let it through, and
is no pass: its lane is handed back at once, since a second run would hold the
drive as long again, and the hand-back says what was counted. A wait for a turn
is not counted. Inside a run those are the first gate's second wait and the
narrow gate's, twelve hours each at most, the race gate's, two hours of a
stalled queue and twelve in all, and the wait for the check directory, four
hours, after which the race gate is passed again. The drive knows a wait by the
lines the gates and the test stage print, read from the start of a line. The
gates inside a run are built from the lane itself, so they could leave the drive
nothing surer than those lines, and a line can also be printed by accident. So
what is left out is bounded too, thirteen hours for one wait and fourteen days
for all of a run's, past which the time counts again (dcn-2701020313183720).
The drive's end time is no such bound and cuts no preflight short.

The start is a short tree (itd-2611141610192096 criterion 1,
spc-2611251805244246 step 2; the 11 Dec round of the live drive screen): the title,
the command in bold with the abcd that runs beside it in grey
(iss-2612111525367881), and five rows under it, each a grey label, its value and why in
grey: the lanes, with the cap and the estimate of agent runs; when the drive ends; what it
runs on; the review, its count and its reviewers' names (that intent's decision 4); and
that usage credits may be billed (dcn-2612241110225004), in the place where the mock had
the first check, which the full plan names. `drivescreen.StartLines` masks every value
and cuts each row to the window at a terminal; output that is no terminal, and a window narrower than 50 columns,
gets the rows whole, so no fact the yes covers is cut there. Where key mode can be
entered, the question is one key line under the plan (`drivescreen.LaunchKeys`,
`ESC cancel  y start  ? plan`), read a key at a time by `driveAskKeys`: `y` starts, ESC
or `n` cancels, `?` prints the full plan and the key line again, and any other key, keys
that came together (a paste) and any key but ESC read within 300 ms of the key line
appearing do nothing (`ask.KeyGate`). What the terminal held unread as key mode began is discarded
(`term.FlushInput`), a terminal that cannot discard it declines with a line saying so, and the first interrupt or termination cancels, with the key line
gone and the terminal restored. Where key mode cannot be entered the question is typed,
`Start? y start, ? plan, anything else cancels` (`drivescreen.Question`): `?` prints the full
plan (`drivescreen.PlanLines`), every labelled line the start used to show, the review's
models and efforts among them, each wrapped at word breaks to the window, and asks again
from the same reader (`ask.Lines`), which at a terminal drops what was typed before the
question; `y` or `yes` starts and anything
else is a no. A scripted yes prints the tree and asks nothing. The window is read through
`driveWindow`, a seam the tests pin. The drive's log is opened once in a process, by
whichever needs it first (the start once its own checks hold, a start tried again, the
way back to a kept copy), and handed to the live proof's wait, to the run and to every
later attempt, so a drive has one log. Where it opens, the drive writes once a header
(`drivescreen.HeaderLine`) carrying the command that started it, the abcd that runs
(`driveVersion`: a release's tag, or a build's branch, commit and kind), the n issues as
`n eligible` (so labelled, since n is below the ledger's open count, in a word short
enough to leave the clock in a window of 50 columns; iss-2612071554256792) and the
clock it started at, n being
the issues `loop.DrainDryRun` counts eligible from origin's default branch as last
fetched, left out where that plan cannot be read, and then the log's path
(`drivescreen.LogLines`): one line where the window holds it, two (the folder, then the
file) where it does not, and one whole line in output that is no terminal and in a window
narrower than 50 columns. Where no board is drawn the header, the path and the
interrupt line (`drivescreen.InterruptLine`) are said on the terminal too, with the
command that carries the drive on; where the board is drawn (`driveDrawsBoard`) they go
to the log alone, since the board's title, its start-up steps and its `?` help say the
same and `l` opens the log in a view of its own. No logo stands above the header or the
board. Times at a terminal the drive redraws (the `ends` line, the header's clock) are this machine's local
time with no zone; plain lines (output that is no terminal, the plain look, or an input that is not that terminal) and the log write UTC with its zone. The
full plan and the header head the log. The log is made in a
folder held to a real directory and never opened through a link: a name a link or
another file holds is passed over for the next free one. A log that cannot be opened is
said, wrapped to the window and never cut, and the full plan prints on the terminal
instead. A folder another account owns, or one another account can write, takes no log.

Once the run begins, everything the drive shows of it goes through one writer, `driveScreen`
(`drain_drive_screen.go`), which applies each `loop.DriveEvent` and `loop.DriveState` to
the drawing model of `internal/surface/cli/drivescreen`, writes each event's full
sentence and a `state:` line per change to the log, and draws. `driveWindow`
(`drain_drive_term.go`) decides how, in one place: where the output is a terminal, the
input is that same terminal, `TERM` is set and not `dumb` and the window is 20 columns
or more, the drive may read the terminal; where it may and the chosen look is not
the plain one, it keeps a region at the foot of the window and redraws it in place. The region
is the board of the 8 Dec ruling (dcn-2612080855587672; `drivescreen.Board`): the header
with the drive's end and age, the counts on one line, a row per run in hand and per run
that ended in the last hour, and the key line (`↑↓ choose  ENTER open  l log  s stop
? help  q stop all`), under a title line naming the abcd that runs; a run opened on
Enter, the yours view, the list of every run that ended, the help `?` opens and the log
`l` opens are views of the same board. The log view (`drivescreen` `pager.go`) reads the
drive's log, masked, and scrolls, searches with `/` and follows its end with `f`; its
hints offer no `q`, and `q` there does nothing, while the stop chord still asks. A judge's
start is a note naming its issue (`judging iss-<id>`, `Options.JudgeStarting`), and its
return a note with what it answered (`Options.JudgeEnded`, `loop.judgeSaid`), so a run of
judges reads as progress (iss-2612071601127378). An issue reaching an outcome becomes a
row of the runs that ended, not a line above the region, and before the first lane the
board names the stage in place of the runs (`judging 988 issues`, or `no lanes yet` in a
wait; iss-2612071558445690). No row wraps; a
narrow window cuts each line and sheds the board's oldest rows first. A line on
standard error, where it is the same terminal, prints above the region. While the region
stands the terminal is in key mode (`term.StartKeys` with `term.PassControls`, so a C-s
never stops the output and the drive's writes behind it), and one reader takes its
answers to the cursor question (only `ESC [ row ; col R` inside the window, within 200
milliseconds of the question) and hands every other read to the board's key reader
(`drivekeys.Reader`), so a key is not echoed and only the board's keys act. Key mode is ended on every way out: the drive's return, a panic, the
kill's exit and a re-execution, and around any answer loop. The cursor the board hides is
shown again on each of them, and on the two the drive's own calls never see: Ctrl-\,
which the key session relays, and a panic on its signal goroutine, where the session
calls its `Leaving` hook (`term.Hooks`) before it restores; the drive's hook, and the
kill's exit, close the screen under its lock, waiting for it no longer than
`driveLeaveWait`, and then show the cursor. A terminal another process
group left in key mode is told on standard error and in the log. No child the drive
starts takes the terminal as its input, and each runs in a process group of its own or
with its prompting off or nothing to ask. After the end the closing summary stands below the last region,
and below it the end with any command to resume whole on a line of its own.
The person chooses the look, standard, high contrast or plain: high contrast has no dim
text, bright colours and a word beside every mark; plain writes the plain lines. Where
no region is drawn the drive writes one plain line per event (the UTC time, the whole id
and what happened, an outcome's two lines with ASCII marks and words, and a `state:`
line per change), reads no input and enters no key mode. `NO_COLOR` turns colour off and
keeps the region.

Those eight hours are what a caller that passes no bound gets; a drive a person starts
never is one. Its start fixes one end before the yes (itd-2611251809580662 decisions 1, 6
and 9): seven days on, or the repository's `drive.until_days` (1 to 31) read at the commit
origin names as its default branch's tip (`loop.ResolveDriveDays`, 05-internals/03-configuration.md),
or a date or instant the person names on the command line, which is their own and held
to no default (adr-2610222222326104's amendment of 2026-11-05, dcn-2611050815115904). The
start's `ends` line names the end with its source in one word, and the full plan's
`bound:` line with its source in full; in the full plan a `default:` line says why no
repository figure was read where none was, a `restart:` line says that a reboot, a logout
or a crash ends the drive with nothing to start it again and names the one command that
carries it on to the same end (`loop.DriveResumeCommand`: the drive's start naming that
instant, the profile typed, and the cap's flag when the drive has a cap), printed once after the yes and named as the end's
way on while the end is ahead, and a `holds:` line names the one lane in work and the
person's reservation ceiling as this checkout last fetched it (dcn-2611280516141989). A
first interrupt before the question, during the read of origin included, ends the start
with nothing started, whatever a scripted yes would answer. The full plan heads the
drive's log, a scripted yes included, or prints on the terminal where no log opens. A re-execution passes the end in its arguments as that same instant, so a
resuming start reads no default and keeps its end; one given none runs unbounded.
A drive works many drains (spc-2611251810508418 step 4): the lane cap a person gives it is its own,
`TerminalOptions.MaxLanes`, counted each time a move opens a lane across every drain
it works, none by default, and a drain it begins has no cap of its own
(`TerminalOptions.Drain.Max` is refused). A drain in progress with a cap of its own is
driven to it, and the full plan's `cap:` line says so with the lanes it has left
(`loop.ReadDrainProgress`), so it never reads none above a `drain:` line naming a cap
(iss-2612071552396111). A drain that ends at its own cap is followed by the next; an outage or
origin ends no drain a bounded drive works, since its move waits them out inside it
(dcn-2611282046227426). The drive says "began drain <n> of this drive", and its next
move begins a drain, which resolves its
pace and bundle cap again, holds the drive's one lane in work, takes the start's pace
flags (`DrainOptions.paceNewOnly`: a typed start's first move also gives them to a
drain in progress it finds, as a bare move does; after that move, and on a
re-execution, they go only to the drains the drive begins), keeps the pending hand-backs and
takes the ended drain's skip list as its state left it (`carrySkips`). The drive clears
the list as it ends only where its drain has ended; a drive that ends with a drain still in
progress leaves the list on that drain, to clear as that drain ends (`clearKeptSkips`
passes over a live drain). An ended drain that opened a lane, asked or took a
judgement, or handed an issue back is copied to `.abcd/.work.local/run/drains/` as
the new one is first written (one that did none of these is not), named by the move's
clock, the newest twenty kept, and no copy is added to a folder holding more than
4096 entries (`drain_archive.go`). The drive's own cap ends it with
`TerminalCap`; at that cap it opens no lane and its drain ends at its cap once nothing
is in work (`DrainOptions.driveCapped`). No release is taken between two drains, and a
re-execution passes on the drive's cap and the pace flags it was given, and, in four
hidden flags a typed start refuses, its count of lanes opened and its drain's number,
so neither begins again, the counts of the drains it went on past
(`TerminalOptions.Carried`), and the review set its question showed
(`loop.CarriedReviewSet`), so the process it becomes compares each run with that set
rather than with the first one it reads after the move; a carried value that is not one
a drive writes is refused whole. A bounded drive waits on an empty ledger (spc-2611251810508418
step 5): a drain that stops `empty` is followed by one wait of `drainWaitMinutes`
(`terminal.awaitEmpty`), said once as "nothing is eligible; looking again at <time>", and
the next move begins a drain that reads origin afresh and takes the ended drain's skip list
(`DrainOptions.waitsOnEmpty` keeps it through `drainGoesOn`). Where the next look would
fall after the end time, the wait is said as "nothing is eligible; the drive ends at
<time>, before it would look again", is cut at the end time, and the drive ends there
with `TerminalUntil`. The wait's state reads
`waiting` on "an empty queue" with its `Until` at the next look, or at the end time in
that last wait, one of the four named
ends `driveWait` lists, so the empty ledger alone never makes it read `stalled`; a streak
of lanes handed back still does (`handBackStreak.over`). A drain that found nothing takes no
number and no copy under `run/drains/`; the "began drain" line after one that worked is
said at the next lane or judgement (`sayBeganOwed`). An unbounded drive, and a drain a
session steps, still stop as `empty`. The drive holds a lock of its own from before it
writes its first state to its end (`driveAliveLockRel`), which the kernel lets go however
the process ends, and the move that ends a drain with its list kept for the drive names
that drain under the drain's lock (`drainKeptRel`). A drain so named, while the lock is
held (`driveAlive`), left its skip list, empty or not, to that drive, whatever word the
drive's state shows: a move that only adds or removes a skip over it
changes the list and begins no drain (`keptSkipMove`), a drain begun over it takes the list
and keeps it if it ends in the same move, and the drive clears it as it ends where the
drain holding it has ended (`clearKeptSkips`). A list a drive left by dying is no one's, and a move over it begins a
drain without it. The drive's end and its state's lane counts sum every drain it worked
(`terminal.driveCounts`), and a re-execution carries the sum of the drains it went on past
(`TerminalOptions.Carried` and `Folded`), as it carries its lanes opened. The
start names the drain it finds, with its age (`loop.DrainAgeLine`), in the plan; after the
yes it says it in short facts with this machine's day and clock (`loop.DrainShortLine`),
and the approval prompts' notice as one short line, kept whole in the log
(iss-2612071558432120). The
yes names the end, as a time and not a limit on what
is spent, the run ends at that time with the lane on its branch and its reservation
released, an agent in a call finishing that call first, and until then no limit, outage
or stuck queue ends the run. A reset is waited for however far off, up to the bound; one
more than 35 days off reads as a misread field and as none. `runner.ProbeLimit` runs
under the bound every drive a person starts has: one launch on the profile asking
for no tools, on the model of the launch that met the limit, counting only the word it
asked for from a launch whose init event names an empty tool list, as version 2.1.318 of
the harness was seen to, and failing closed on any other. With no reset named it runs at one, five and
ten minutes and then every thirty, so a probe never disturbs the lane, and the lane's own
agent starts when one answers, or after three in a row that get no answer, when that
launch finds out instead. During a named wait it runs every four hours, or half an hour
in for a reset more than eight days off: a rejection changes nothing, and an answer ends
the wait, which is read as the reset having been wrong. Failures keep the outage schedule, at most an hour apart; a contended wait
backs off to fifteen minutes, as does a push or fetch origin refused while reserving;
origin is never given up on (`DrainOptions.KeepWaiting`); and a shared outage another
session gave up on holds the run until it is cleared. A limit the live check meets, and a
launch that came to no verdict on any check (`runner.LimitError`, `runner.NoVerdictError`),
are waited out the same way, the settings checked before each probe, and the check run
again (`loop.WaitOutProof`); only a verdict, or no harness to run, is refused then. A
launch the harness answers with `authentication_failed`, or whose failed result names
API status 401 in `api_error_status`, is such a verdict, at the live
check, a re-proof, a probe or any stage (`runner.LoginError`, `runner.ReasonLogin`): the
separate login has lapsed, which only a person can renew, so the drive waits nothing out
and ends on one line (`loop.LoginLapsed`) naming the profile, the login steps
(`runner.LoginSteps`: `CLAUDE_CONFIG_DIR=<profile dir> claude`, then the harness's `/login`
on the subscription account, a session already showing API Usage Billing being not that
login, then `/exit`) and the command that carries it on to the same end
(iss-2612071552382466, iss-2612071555493218). A profile with no login at all is refused
with the same steps and the profile's own directory, never a placeholder
(iss-2612071554421797). Under a bound `Failure.Blame` says what a
failed launch shows of its work. An answer the contract refused is the work's. A launch
that spent, read on every exit, may have lost the service afterwards, so spend decides
nothing by itself. With nothing spent, a launch that was retrying the model service, or a
result naming 401, 403, 429 or 5xx, says nothing of the work. An init event says nothing,
since version 2.1.318 was seen to write one before any contact with the model. Any other
failure is put to a probe, one short launch per failure: an answer shows the account is
alive, which leaves the work, and a rejection or no answer counts nothing. An implementer's
receipt refused for the work it reports is set aside, kept, in the same write as the refusal,
and the implementer started again (iss-2611071242184002). Each such receipt counts as a
refused step under one check, whatever it lacked, so at the stuck bound of identical refusals,
three by default, the lane is stuck, with a bound or without and across a fresh drive on the
same state, and the receipt that brings it there is followed by no further launch: the drive
gives the lane back on its next turn. The count is kept on the drain's issue runs, the only
runs a drive steps this way; an intent's run keeps its stop. A refusal of another kind
restarts the count, so such a lane is ended instead by three failed launches in a row under a
bound, and by the outage limit without one. Only at the implement stage's own receipt do the
report and the definition of done's output go aside with it, at the names the loop assigned
them; at a fix or sync round's, only the receipt goes; anything else a receipt names is left
in place. The runner's own hand-in of one is also a failed launch that is the work's, one of
the three in a row below; one found standing and consumed is a refused step and no launch. One
refused for anything else stays and stops the lane until the stuck bounds hand it back. A lane stuck by those bounds goes back from the drive to the
next move, which hands it back; given the same lane again, the drive first waits as an idle drive does,
thirty seconds at least, so the two never turn with no wait. Three in a row
that are the work's hand the lane back as stuck, the run going on to other issues, and the
same test decides whether a failed judge counts against its issue, beside the count of
judgements that gave no answer. Six launches in a row that spend and fail with no probe
answered hand the lane back too, or hold the issue back for a judge; a launch started with
the service unreachable was seen to spend nothing on 2.1.318, so an outage of that kind does
not get there, while one that spends and then loses the service does count. Six steps of one lane in a row that start no agent and move no stage hand it back,
worktree and branch in place, unless the shared outage holds an agent it wants or a claim
on one of its agents has yet to lapse; a step that started an agent ends the count. A forge
or remote answering 5xx in gh's or git's own form waits as a lost network does
(`implement.IsNetworkFailure`). One act read that way for two hours, from the first reading
with origin answering, sends the lane back, keyed on the act and not on what it printed;
another act, or a step that worked, restarts the clock. A drive under a bound joins the
shared run under a session of its own for its outages alone (`Options.OutageSession`),
claiming nothing there: an open record is then probed when due, its own probes never giving
up on it, and a probe answering stands in for the model service's canary. A record another
session gave up on is looked at hourly and cleared when the probes of every service down
answer.

A wait is measured twice: by the time slept and by the wall clock, whichever ends it
first. The production sleep also looks at the wall clock each minute, since a timer
stops while the machine sleeps, so a long wait wakes on time and renews at once; a
clock set back cannot stretch it. A wait renews what the run still holds, lanes parked at their
open pull requests included, the forge read first and only when one is due. After waits
that add up to an hour, short ones included, the lane's claim is read again from origin: a
claim that lapsed is revived on waking, and a peer who took the issue keeps it, the lane
going back as stuck, as it does when its reservation was released. A check that could not
be made stays owed. A repeated wait prints on a change of reason and every half hour, and
an agent's call or a preflight says when it starts and every half hour while it runs.

A limit that lasts lets the lane's issue go for the wait (iss-2611052230565049), so a run of
days does not hide it from every peer with a driver that is not working on it. The
threshold is an hour, `terminalReleaseAfter`: a reset named that far off or further lets go
at once, and any limit does at the first turn of its wait after holding that long. Releasing
and reserving again cost a commit on origin each, and a hold first costs one at an hour,
half the bundled lease, which is also where the outage schedule's quick looks turn hourly,
so short of it holding is the cheaper. With no reset named the release takes a probe to end
the wait, since otherwise the lane's own launch asks and needs the reservation each time,
and with no bound that wait has its eight hours. `letGoForLimit` saves the lane through the
stop's own `saveLaneForStop`, marking a role out with no agent as the stop marks a lost one,
and records `drive_released` as a drive's end does, keeping `reserved_at`, so renewals pass
it by, a stop settling it later still has a claim for its take-over to reserve again, and no
schema changes. A lane with an open pull request, an agent with a running claim in its call,
a tripped configuration or work a save could not take keeps what it holds, and the wait's
next turn asks again; a stop's mark leaves it to the stop. The lane goes back through the
next move to `takeUp`, which reserves through `reserveResumed` with the drain's mark, so a
hand-back standing on the issue backs it off as it backs off any drain, while a person
resuming the same run has no mark and goes over one, saying so. The reservation keeps the
paths a released tip of this copy names and the paths the run record says the lane widened to
beside the found_at, so a sweep that has deleted the tombstone loses none of them, and
tells the marked roles again in the same write. A take-over tells them nothing and restarts
them instead, since a role told again with no agent reads as one that may still be in its
call. A release that never reached origin is said as one, and notes the tip it left as
`drive_release_failed`: the tip stands, neither the wait nor a move renews what it let go, and
the listing says the tip holds, until a later release reaches origin: a stop's, or a drop's
retry, which records it as `reservation_released`. A session waiting in the checkout (`RenewRunsIn`) may renew it,
which reads the lane as held, so `takeUp` tells the marked roles again there too, and such a lane
kept its hold, as a short limit does, so what follows is not compared. Every release a drive or a
stop makes notes the record's blob on the default branch, after the release's own fetch, as
`drive_released_over`; a stop over a run a drive already let go keeps the note made then.
`reserveResumed` fetches and compares first, so every automated return shares the answer, and
looks at the run lock before it pushes a reservation, so a lock another invocation holds costs
origin no reservation commit; a moved record whose release failed earlier can still cost one, as
that release is pushed again before the lane drops. The note proves the record stood, so a readable branch with no file for it counts as a
change, while a fetch that fails or a branch that cannot be read is no comparison at all. On a
change a drain's act is refused with nothing pushed, the take-up, the take-over or the start
dropping the lane and saying so; with no comparison it waits. That drop tries a failed release
again only over the tip that release left, so a reservation made by hand from this copy during
the wait stands, and the reason says which happened. A person's act goes ahead and says the record
changed, is gone or could not be compared, in the form a person's reservation over a hand-back
uses, since the lane's brief reads it as it stood at the lane's base. A take-over reserves a run
a drive let go with no stop on it too, since no step would. A new drain itself does not resume a run left let go: it
passes the issue over while the run stands, and the start's comparison answers the race where
a concurrent build opened that run after the move read the runs. A branch behind
the default branch catches up at the landing's sync, as any does. A reservation backing off is
`dropLane`, which reads the view once more to say who the issue is with: finished, a standing
hand-back, a tip no one can read, this person's other copy, a peer, or the holder of the
overlap the refusal names. The lane is handed back as stuck with no reservation left on its
run, so no release is pushed and no hand-back is published over the issue, and later drains
may still take it. Its worktree, branch and asides stay until a discard, the hand-back naming
each, and the move goes on to the next issue. A bundle's take-up stops at the one issue whose
reservation backed off or whose record moved, having released plainly what it held again, and
the drop is recorded on that issue alone: the drain routes it alone, as a dropped lane of one
issue, and splits the rest, taking each up again on its own. Nothing about the release is a stop:
`waitsUntakenTo` does not read it, and a later drive takes the lane up rather than passing it
over. A run lock another invocation holds at the take-up is waited out, with nothing written on
the lane. The listing's `reserved` is false for a lane let go, since the run's `reserved_at`
outlives the release. A person's stop during the wait halts the run as ever, its page naming
what the limit saved aside, and the take-over then reserves it again, since the run still names
a reservation.

A take-up the judge of a whole save refuses, since the run's file states another schema version
and this drive may not save it, passes the lane over (iss-2611120957377169), and so does a
take-over of a run the drive's own signal halted, which that judge refuses. Where the checkout
has an origin and the halt released the issue, the judge refuses the take-over at its
reservation, before anything is pushed, and the stop's mark stays; a reservation pushed in the
window before the save, which a lock or a driver taken in between then refuses, is released
again. Where there is no origin, the halt held no reservation, or the record has already
finished on the default branch, the judge refuses the take-over at its save, after it has
cleared the stop's mark (iss-2611121517368816). In neither case does the lane keep a
reservation the take-over made. The drive
says once what it left, in the judge's reason and remedy, and keeps the lane's run id in its own
memory alone, never in the run's file, its control record or the drain's state. The pass lasts the rest of the drive
whatever the judge's reason, one that could change while it runs, such as a process table that
could not be read, among them. From the pass on, the drive writes nothing for the lane: every
move is given the list and leaves the lane, reading no outcome of it and neither pacing,
halting, renewing nor finishing it, and does not pick it as the lane in progress; the drive's
waits leave a passed lane's reservation and record alone; its halt, its signal's halt and its
let-go at the end pass the lane by; and no agent starts for it. Where the move would stop the
drain at its cap or as empty with such a lane in progress, it leaves the drain open and names
the lanes, and the drive ends on `passed-lanes`, exit 3, listing each with why and naming the
command that starts a drive, unless a lane it set aside is among them: that lane is the
drive's to try again, so it waits and tries it again once an hour, until its bound
(itd-2611141610197753 decision 9). The drain's other stops, on an outage a run gave up on and on
origin it cannot read, end it as before, a passed lane in progress or not. A passed lane another
session finishes still reads as in progress, so it keeps the drain open until a later drive
routes it. A later drive starts with an empty list, so its own claim and the same judge decide
the lane again.

**The drive's state, in one line** (itd-2611141610197753, spc-2611141617199772 steps 4 and
5). The loop composes the drive's state itself, as one value (`loop.DriveState`,
`drivestate.go`), and no surface reads it back out of a sentence: the state word, `working`,
`waiting`, `stalled` or `stopped`; since when, which for a wait is when anything last moved;
until when, only where the wait names an end (the pace window's next eligible time, a reset
the provider names, and the hourly retry while every lane left is set aside); on what, the
issue and its stage or the thing outside the drive; and the one act open to a person at a
terminal, never a remedy written for a host session. A wait with no named end reads `stalled`
once it has lasted `pace.stuck_minutes` since anything moved, whatever reasons the waits gave
in between, and so does a run of `pace.stuck_refusals` lane hand-backs in a row that share a
kind, a stage and a check; judgement, rule and reservation hand-backs neither count nor clear
it, and a lane that reaches its pull request clears it. The drive keeps opening lanes either
way. One function composes the line every surface shows (`loop.DriveLine`):
`<state> <elapsed> · on <what> · you: <act>`, reading `nothing to do` while working or waiting
and `needs a look` while stalled or stopped where no act is named. While a stop after the
lane in hand is set, the value carries it as `stop_after`, where it was set (at the keys, by
an interrupt or by the app) and when, and the line gains a segment before the act:
`· stops after this lane, set at the keys 09:17`, the time in the reader's zone; a stopped
value carries none. The drive writes the value
whole, by rename, mode 0600, to `.abcd/.work.local/logs/drive-state.json` each time a field
changes and at each renewal tick while an agent is in its call, with a version of its own, the
drive's process id and start time, when it was written and when it will have written again,
each word masked and the home redacted; it is not run state, and the next drive overwrites
it. The drive's log writes `state: <line>` when the word, what it is on or the act
changes, and its plain lines write the same change as a plain `state:` line. The board's facilitator view draws the whole line as its `drive:` row, and its
machine-readable form carries the value and the line under `drive`; the product thinker's
view draws only the state word and the wait's named end, as its first building line in
place of "nothing right now" (`building: drive waiting until 14:00`, the clock time in the
person's zone, with the day where it is not today and the year where it is not this year), since that view carries no record id
and no command (spc-2610031844142274; dcn-2611280725169564). The implement verb's
status render prints it as `drive: <line>` above the runs, for one run as for all, and
under `drive` in its machine-readable form ([`27-implement.md`](27-implement.md)). Both read the file through the loop
(`loop.ReadDriveState`, `drivestate_read.go`), which judges the recorded process as a run's
driver is judged, by the machine's process table with the slack the record keeps: a process
that is gone, or whose id is held by a process that started at another time, reads `stopped`,
not heard from since the value was written, and never `working`, while a value the drive
stored as `stopped` is its own last line and is kept. A record with no start, or a table that
cannot be read, is judged by the time the drive said it would write again instead. A file that
is not there shows no line and says nothing on either stream, since a checkout no drive has
run in is the ordinary case and an absent file hides nothing (dcn-2611280725158656). One that
is not a regular file, cannot be read, states a newer version, or carries a control code in
any word shows no line, and the surface says why on stderr; a drive writes every word masked,
so a file holding a control code is not one it wrote.

The value carries one more block, `checkout`, for a declined fast-forward of the drive's
checkout (spc-2611251808377435 step 6; `drivestate_checkout.go`): the count of commits
behind, the tip origin reported, the default branch, the kind (one word of the fast-forward's
fixed list), the sentence, at most five paths and since when, kept while each later
fast-forward is declined. The drive sets it when a fast-forward is declined, at its start or
at a boundary, and clears it when one moves or the checkout is found level; a judgement
that could not be read, or a boundary that could not ask origin, leaves it as it stood. The
reader drops it for a drive that reads `stopped`, gone or on its own last line, since nothing
keeps it current once the drive no longer runs and a person may have pulled since
(iss-2612051001121350). The kind and the count are fields of their own, apart from the sentence and the paths, so the
view of a person's drives across machines can publish them without naming a file of the
person's. `loop.DriveLine` does not read the block, so the state line is the same with it
set or unset; the implement verb's status render prints it on a line of its own under the
state line ([`27-implement.md`](27-implement.md)), and the board's views do not draw it,
though the board's machine-readable form carries it in the value under `drive`. The block
raised the file's version to 2, and the stop after the lane in hand raised it to 3,
the version a drive writes. The version rule: a field added raises the version by one,
and a reader takes a field only from a file of a version that writes it, so a file of
version 1 reads as a drive with no block, and one of version 2 as a drive with no stop
after the lane set, whatever it carries there. A block naming a kind
outside this abcd's list costs the block alone: the rest of the value reads as stored and
the status prints `checkout: not shown: <why>`, the kind masked, where the block's line
would stand (iss-2612051000577109). That drop is a defence against a file edited by hand or
damaged, not a path for a newer abcd's file: a kind added to the list raises the version, so
an older abcd refuses a newer abcd's file whole by its version and shows no drive line. A count below
none is not one a drive wrote, and the file shows no line; a control code in its sentence
or a path is masked as it is read.

An agent that goes silent cannot be told from a hung one on what is known today. It
is treated as a hang: its role's deadline kills its process group, its worktree is left
as it stood, and the role is retried; it counts against its lane only if a probe answers.
A launch that keeps retrying the model service is not silent: its stream names an
`api_retry` event each time, which version 2.1.318 was seen to write ten times over about
three minutes with the service unreachable before a failed result, and that reads as an
outage and, with nothing spent, counts against nothing. A stream
that reported a rejected limit before falling silent, and has not reported it lifted,
reads as that limit at the deadline. The harness's limit shapes the
runner reads are a rejected `rate_limit_event`, an assistant message whose error is
`rate_limit`, and a failed result naming the API's limit status, the stream's latest state
standing; which of them a headless agent really emits is unobserved, so the first limit a
run meets, and the first of each other kind of failure that may be one, leave a
`drive-limit-` or `drive-suspect-<kind>-` evidence file in the local tier's logs: the exit, the stream's shape with
identifiers dropped and free text reduced to its length, the redacted first stderr line,
the reset read, the loop's decision, each probe's answer and when the run resumed. The line
naming the file says what it holds in plain words (`evidenceWords`, iss-2612071554240041),
the kind's code name staying in the file's name. What the
harness wrote is redacted before it is cut; a file stops taking that detail at 64 KiB and
goes on taking the answers; the newest twenty of a kind are kept.

At its start, after the person's yes, the drive asks `origin` once for its default
branch's tip (`askStartTip`, wherever the repository has an `origin`), fetches it where the
repository does not hold it, and fast-forwards the checkout to it where that is safe
(`checkoutff.go`, spc-2611251808377435 step 4): one `git merge --ff-only
--no-overwrite-ignore --no-autostash --no-stat <sha>` naming the object origin reported, never a
ref, with hooks, auto-stash, submodule recursion and the branch's `mergeOptions` off for
that command, and the start's reading of what the drive holds compared immediately before
it. The fast-forward's reads of the person's settings and its merge run in the person's own
environment (`gitutil.PersonLocalGit`: their home, their global and system files), as their
own pull does, never the stage's narrowed one the lanes' commands get, so
`merge.verifySignatures` and settings such as `core.autocrlf` apply to it as to that pull. HEAD off the default branch or detached, a diverged branch, an operation in progress,
staged changes, a dirty path the range changes, anything in the way of a path it adds
(ignored files and intent-to-add entries included), an assume-unchanged or skip-worktree
entry it changes, a checked-out submodule it moves, a range past 20,000 paths or 4 MiB of
listing, a replace ref or a graft file (the judge reads every object as stored, and the
merge would not), any value of the default branch's `mergeOptions` in any of the person's files (the
drive cannot read one as git does; `merge.verifySignatures` stays git's to apply), and a lane in progress in any run of the checkout (one parked on its pull
request, handed back, held or discarded aside) each decline it with nothing run, and a
refusal git makes in the gap is declined the same way; a declined fast-forward is one
line, said once while its reason stands, and never ends the start, and it is kept in the
drive's state as its `checkout` block until a fast-forward moves or the checkout is found
level (the drive's state, above). A run's lane in
progress declines it only while the run is held (`ffabandoned.go`, iss-2612022203551074):
its control record names a driver, or a process that recorded an agent's launch, that
the process table reads as alive (a table or a control record that cannot be read
counts as held), or the run last moved (its state's date, its driver's claim, a launch,
its stop) within `lease.Max`, a day, the longest lease a run's reservation takes, since
the state does not record the term its own took. A run held by none of those is let go
only where the checkout is behind the tip and the rest of the judgement found nothing in
the way, immediately before the merge and after the comparison of what the drive holds:
a start declined for any other reason lets nothing go. It is said on one line naming the
run, why, and the discard of each of its lanes in progress that ends it for good; its
worktree, branch and lane are left as they are. Of each hold the run records, only one
this copy's view reads as this copy's, inside its lease and claimed or renewed no later
than the run last moved is released, fenced on the commit the view showed; a hold past
its lease pushes nothing ("its hold had lapsed"), which for a run idle a day is every
hold of its own, and one claimed or renewed after the run last moved is left standing.
A release is written to the run's record as a plain release, and the let-go as its own
mark (`ff_let_go`), both with the run's date left alone, so no later start takes the run
up, the run still reads as idle, and a later start names it no more, counting such runs
on one line. Each run that holds it is named on a line of its own with the act that
frees it, and the hooks' refusal names the same in its remedy in place of a bare
"settle that". A fast-forward that
moved says so on one line, and the drive reads its hold again and proves the checkout's
in-tree hooks against the same answer, so a pull request merged between two asks cannot
refuse a start that has just caught up. Where the fast-forward was declined and the
checkout is behind a tip with other hooks, the start refuses as before and its remedy
names what blocked it before `git pull --ff-only`. A checkout with no hooks in its tree
is not held back by an `origin` it cannot ask: it is not fast-forwarded, the line says
why, and it starts.

Between lanes the drive does the same (`boundaryFastForward`, step 5): at the top of a
pass, once the pass's comparison of what it holds has passed, with a move made since the
last boundary and nothing in hand, it asks `origin` once, through the run's shared outage,
and fast-forwards the checkout to that answer under the start's judge, whether or not a
release is looked for there, and before one is. A tip the repository does not hold yet is
fetched once, as the start fetches it, since the move that would fetch it comes after the
boundary (dcn-2611291703251232). A lost network, a tip still not held, or an outage record
that cannot be read makes no fast-forward, says nothing and holds nothing
(dcn-2611291703259429). The merge's runner asks the drive's check first, so the hold is compared
immediately before it. After a fast-forward that moved, the drive reads its hold again
under the same salt and proves the in-tree hooks against the tip it moved to, with no
second ask, and swaps the new reading in: each pass's comparison and the check registered
with git read it through the terminal. The new reading may differ from the old only in a
held file or hooks entry inside the checkout at a path the range from the old HEAD to that
tip changes, adds or removes, or a directory above one (`changedOutside`); a held setting,
a lane's own setting, or a file outside that range that differs ends the drive with the
refusal of a held value that changed. Only an entry written inside the checkout is ever
accounted for: an entry of a hooks directory outside it, or a held file outside it, that
differs ends the drive, its link's text or what it resolves to included, even where that is
a file the range changed (dcn-2611292146468518). Each held file and hooks entry whose difference was excused must hold what the tip holds
there, judged by the record the new reading itself took against one made from bytes proved,
as they are read, to be the tip's (`provedAsTip`, dcn-2611292224309185): other bytes, an
entry the tip does not hold, or a link the tip does not record as it stands, or whose target
is not a file the tip holds inside the checkout's tree, ends the drive with the same refusal.
A reading that waits waits as the start's does; one
that refuses ends the drive, saying the checkout was fast-forwarded. No agent runs between
the comparison and the new reading. Once the new reading is taken, each run parked on its
pull request, which the fast-forward passed over, has the configuration it recorded brought
up to it at the files the range admits, each as the tip holds it, and nothing else
(`rebaseParked`, dcn-2611292109037223), so its next step
is not refused over the commits the drive has just proved; each run is brought up on its own,
and every one that cannot be is named on the one line the drive says, and the drive goes on
(dcn-2611292244463995). The start does the same once it has fast-forwarded the
checkout and proved the hooks against the tip.

Before the first move the drive writes the profile directory's settings, abcd's hooks
as commands naming its own binary and the harness's own attribution, off, and nothing
else; moves the copy of the account's skills that the harness synced into the profile
directory at its login, when that copy stands alone in the skills folder, out to a folder of its
own in abcd's home, leaves the skills folder empty and closed to writes so the copy cannot be
synced back, and says where it went, while any other skill there is still refused under the
settings wall; resolves the harness to one file, which every launch of the run runs, the proof
and each stage alike, so a link moved after the start changes nothing that runs until a release check finds it and the new file carries the run's signing team and passes the run's proof; and
checks each wall, refusing and naming the one that fails: the login state, the settings, a git identity for the
checkout, and in one short live launch the tools the launch named, the approver as the
only server with the harness reporting it connected, no plugin but the harness's own
built-ins (every plugin the harness synced from the account into the profile directory,
read from its synced folder and its state file before each launch, is turned off by name in
the launch's own settings, up to 256 of them, past which no launch starts; one loaded all
the same is refused named as synced from the account, with the restart that turns it off,
and every stage judges the plugins its own launch reports the same way, failing the stage
on one not the harness's own, and on a report that names no plugins list, cannot be read
or is absent, unless the stage already failed for its own reason (dcn-2612082322134408);
iss-2612081401038761), no key, the guard refusing a command it is meant to refuse, the approver
having answered for the step that reads the shell, the home and the variable names a
stage's shell shows, and a settings file in the working tree having no effect, since the
launch's setting sources name the profile directory alone. That step reads the flags of
the shell it runs in, and the approver hands a command back to run under a shell it
starts itself, so the proof holds only when the flags are that shell's. A stage's shell
file takes the profile's directory, the name of the file the run proved and the harness's messaging variables back out of the
shell, and the wall refuses a name it holds under the harness's prefix that reads as a
credential, a key or a socket, along with any name outside the list it carries; a new
setting the harness adds under that prefix stops nothing. A drive's launch and its shell
run with the harness's own updates off. The launch runs in a repository of one empty
commit, the base the approver judges against, and a refusal from it says the harness's
version. Before each stage and each preflight the settings, the files a stage's shell
reads, the machine declarations, abcd's binary and the harness are compared with the
start, and a difference stops the drive, naming everything that changed, up to five parts
and then how many more, so one edit never hides another: each file, or in the machine's
`config.json` each key that changed, the deepest whose value changed, in quotes. That file is
compared member by member, every top-level member but two: `models` (the class map and the
effort) and `review` (the review set) are read again as each run starts, so an edit of either
is taken by the next run and stops nothing. An edit of any other member stops the drive, the
runner settings, the provider blocks, the denylist, the facilitator's mode, the landing's
switches and the drain's and pace settings among them, since a lane's own code runs as the
person and could otherwise change what runs after it; a file that no longer reads as one JSON
object is named by the file. The two exempt members are open to that same code, and the
exception is accepted because the person ruled that class and review changes are taken at the
next run: both review roles still run, only models the drive's separate login admits launch, the
denylist holds, and a run that starts on a review set other than the one the drive's question
showed says how in its record. A run whose reviewer the drive cannot launch is refused as it
starts, and the drive ends on that refusal, no further issue reserved or judged.

The harness is the one exception, and only where the file a run proved is gone or a release check finds its name now leads to another file the run's team admits. The start
reads that file's code-signing team with the system's own tool and keeps it where the system
verifies the file as that team's. At the point a stage would start the harness is resolved
again, and the system must verify the new file as signed by that team before anything runs
it; a stage in its call is left to finish. The login check and the full proof then run on
that file, from an empty stage home, before any stage. Passing, it is what the run pins, and
one line says what was checked and names the old version and the new. The proof shows what a
launch holds, not who wrote the file, and the team is what answers that, so a new file that
reads as another team's stops the run at once with a line saying why and what to do, and so
does a start that kept no team, as on a platform or an install whose file the system cannot
verify. That is when the file the run holds has gone, or at a start tried again; while it stands, a link moved to such a file costs a waiting release one line and each later check a look, and the run carries on with the file it proved. A file caught as it is written has no identity to read yet, so one with none, one
that fails verification and one that changes as it is read wait for another read, each wait
line saying which, and nothing runs the file meanwhile. New contents at a path the run holds
are no update, and stop the run wherever the run compares them, during a proof too. Only a resuming process's start, which pins afresh, holds them to the run's team instead, on its first attempt as on a later one, and an attempt after a failed one proves them.

A file that has gone with nothing yet in its place is waited for, since an upgrade leaves it
that way for a moment; a harness that stays gone ends the run at the outage's limit or the
bound, with the reason on its wait line. Going between the check and the launch costs the
lane nothing: the launch's own full check starts nothing on it, the next check finds the proof
owed, and the role runs again. A new file has three tries, minutes apart, across those reads
and its proof together, since a status can read as failed under load; a run's first proof has
one. The last failure ends the run as any wall does, exit 2 with the lane let go, naming the check
and the version; a new version whose environment the wall does not admit ends it this way
too. A limit or a launch with no verdict says nothing of a wall, so it waits as the first
proof's does, the other walls checked at each turn, and a wall that fails in that wait is the
reason the run gives. The login check is a verdict only on an answer of logged out or a harness that cannot be run: any other failure
to answer tells a person nothing to do, and is a launch with no verdict. The yes covers this
launch, which adds no prompt, and the screen says so in a line.

**A new release of abcd.** A drive on a release-installed binary takes each newer stable
release itself, on the yes whose question names the check
([proposed adr-2611062149324491](../../decisions/adrs/2611062149324491-an-unattended-process-replaces-its-own.md)).
The step runs in `loop.TerminalOptions.AtBoundary`, once after each drain move, with nothing
in hand and after the walls have held; the first pass of a run has none, since no move has
yet written the state a resume reads. A refused step comes back with its lane still in progress
and reserved, and a judgement holds its issue, so the step stays due until the next move has
settled each, for one check interval at most: a wait line says so once, and past that the step runs
beside them, renewing what the run holds. Only a skip the run gave and the next move has yet to
take holds it for longer. What a run held back stands in the drain's skip
list, and the process that goes on from it reports it, with the exit a held-back issue gives. At most about once an hour it asks the origin's
latest-release answer, one request; a tag not newer, or carrying a pre-release suffix, is
not taken. The bytes pass `Updater.FetchVerified` into the staging name beside the installed
binary. The staged binary then runs in the checkout, in a stage's sealed environment rather
than the drive's, as a process group of its own killed at a two-minute bound: it accepts the arguments its re-execution would be given, since the proof
exercises no drain verb, and answers the read-only drain's JSON form with `dry_run: true`. It then
serves as the approver and the hooks of `runner.ProveCandidate`, which is `ProveWall` with the
profile's settings naming the staged path for the launch and restored on every way out, so
that no wall is skipped and the run's baseline stands. The file is held to its verified digest
and to being a regular file immediately before each run of it and before the swap, and the
swap keeps the previous binary as `.<name>.previous`. The install record's digest and the release mark are written after it,
and never read to decide a swap. The installed file is held to the same digest, and the drive
then executes that name, read before the swap, so a drive started through a link runs what it checked.
Its arguments carry a hidden flag naming both versions, the yes and the profile by name; a caught
signal and every descriptor abcd opens, the drive's lock and log among them, end at the exec,
so a refused exec leaves the drive as it was, and it restores the kept copy and goes on.

The re-executed drive shows no question, and a drive moved onto a release proves no wall live,
since the process that started it did both on this path. A kept copy going on after a refused
start proves itself in one live launch. It writes the settings afresh, pins the new binary as its
baseline and goes on from the drain's own state, given none of what that state holds, so a change a person made
since the start stands, and a bound that
passed during the step ends the run in the loop rather than refusing the start. A resuming start that fails, on either copy, is tried again on a schedule of about three minutes in all, one line each time, and a stop during it, in a try or between them, ends the run with nothing restored and nothing launched, so a passing failure counts against no release. Only the last attempt says how the run ended, in one refusal document under the machine-readable form, and a rate limit at a resuming start's proof is waited out as one in the loop is, up to the same eight hours with no bound given. Each attempt after the first holds the installed file, the machine's declarations and the programs beside the harness to what the process began on and pinned before it pins anything, holds a harness that changed to the signing team the run pinned or verified as the process began, and proves itself in one live launch; a difference ends the run, as a comparison that fails in the loop does, naming the way back on a release just moved onto. A start that
keeps failing before its first move, a panic in it or a first move that refuses included, holds the kept copy to its own build claim and its build provenance
under the checkout's drive lock, restores those bytes, says one line naming both versions, and executes it with a second hidden flag naming that release, which is
how the tag stays tried. Another drive's hold and a stop go back to nothing. A copy found not to be that
release is never restored, and a verification with no answer is asked again over about two minutes, one line each try and the lock free between them, and then counts the same; a stop during that restores nothing. That, a restore or an exec that fails ends the run with
exit 2 naming the way back, and a run past its first move that ends on a failure names it too;
recovery there is the person's, by the kept copy when it verifies and otherwise by the update
verb with the tag. A verdict on the release, a digest or
provenance that does not hold, a failed proof or a failed start, changes nothing, is said once
and takes the tag off the table for the run. A failed rehearsal is said once per reason and
tried again at later checks, since it reads the checkout as it stands. `update.NoVerdictError`
marks what says nothing of it: a transport fault, any status but not-found, a body cut short,
a trusted root not fetched, a staging file not written. That goes back to the next check with
one line each attempt, as a limit or a launch with no verdict at the proof does, and as a harness update the run owes a proof of does around the proof, a link moved to a new file with the old one standing included. Before the swap the comparison runs once more, with the settings put back by then, so new bytes at the harness's own path, a changed program or a changed declaration swap nothing and the loop's own check ends the run on them: the run moves onto no harness the proof did not see, and its next check before a stage proves a new one the run's team admits. The check
itself is one request under its own short bound, so a dead network costs a boundary no more.

The decision reads the flag, the clock, the running build's own metadata and the installed
binary's kind, both read once at the start, and the origin over `urlguard`'s override-free
roots with no proxy read. The staging name, the
release mark and the install record are not inputs. The settings, the installed binary and what else the comparison holds can hold a swap back and never bring one in; the comparison before each stage stands,
and a difference in the binary or the settings ends the run before the next check. A failed rehearsal keeps a version out and never brings
one in. The client leaves the process's environment alone, since
the person's proxy still serves git, the forge and the agents. A source build, a plugin root's
binary, a package manager's and the track-latest shim never self-update, and the plugin root
and its pages are never touched.

**The drive's own copy of abcd.** A drive does not run the file it started from. As it starts,
before the runner's configuration names an approver, it copies that file, by digest, into a
read-only file named by that digest in the account's `~/.abcd.noindex/run/drive-bin/`
(`runner.RunFromCopy`), and from then on `runner.SelfBinary` names the copy: the hooks the
profile's settings name, the approver, each lane's preflight, the lane opening's cache trim
and the binaries the comparison pins are all the copy's. A relink of a source checkout's
build, a newer dogfood build or an update of the installed file changes nothing the drive
runs. Drives started from one build, in any
checkout, run the one copy, so the settings two of them write to one profile name the same
file and neither start ends the other. At a swap the drive that took the release re-executes
onto it and writes its profile's settings anew, naming the new release's copy: another drive
on that profile ends at its next comparison, and a drive on another profile carries on with
its copy. A change to the copy itself still ends the run at the next comparison, which names
the file the drive started from. Each drive holds its copy with a file of its own beside it
while it runs, and every change to the folder is made under one lock; a drive's end, or a
later start finding its process gone, marks its hold, which goes a day after, since a stage
it started may still run hooks that name the copy, and a copy no hold names goes
(dcn-2612120719577712).

While it runs the drive is on the account's record of running drives,
`~/.abcd.noindex/run/drives/<pid>.json`, naming its checkout, the file it started from, its
copy's digest, its end, its profile and its lane cap, and never a command
(`runner.RecordRunningDrive`). The folder is held as a home declaration's is: a linked level,
or one another account could write, names nothing. `abcd update`, after a swap, names each
drive that started from the file it replaced whose pid is held by a process that started when
the record says (the record carries the drive's start as the process table read it) and whose
copy stands in its checkout with the recorded digest, read without following a link or waiting
on a pipe and never past 512 MiB. A drive killed with no chance to remove its record is not
named once another process holds its pid, and no drive is named while the process table
cannot be read. It composes
the command that starts each again itself, from the end, the profile (a plain name only) and
the lane cap, and refuses nothing. About hourly, after a move, the drive compares the abcd it would start on now
(the file it started from, or for a dogfood build the store's verified reviewed tip) with its
copy and says a difference once, in a grey line on its screen and in its log. It calls that
build newer only where the store verified it or the release its file claims is later than the
drive's; otherwise it says the file has changed.

**Which profile.** `runner.DriveProfile` is the one function that answers it. With one
directory under `~/.abcd.noindex/profiles/` a drive runs on it. With several it refuses,
naming them and the flag that names one; it never chooses among them. A name is one plain path
element the folder holds exactly, in letters and digits with `.`, `_` or `-` after the first, so
a command that prints it reads the same pasted, and the one directory is held to that too. The
named directory takes every check the one directory takes, the link, the owner and the group or
other write among them, and each level of abcd's home above it takes the check every declaration
read there takes, so a name that fails is refused before the question and before anything is
reserved. A stage's files are made through each level of abcd's home the same way. The question
names the profile. The settings, the login, the live check, each launch and each limit's
probe are that directory's, so a limit pauses that drive until that profile's limit ends
and nothing moves it to another. Choosing by itself among several, a registry
and key profiles are itd-2611040344170206, which stays a draft; `abcd start` makes the
first profile on an account that holds none ([`43-start.md`](43-start.md)).

A run records the profile a drive started it on (`State.Profile`, schema version 22), and
the record and the listing of unfinished runs name it. A drive on another profile does not take
that run up, since that is another subscription: it is refused before the question when
the lane is the drain's in progress (`loop.LanesOnAnotherProfile`), and ends the run as a
check that no longer holds, before anything claims or reserves it, when a lane comes back
later, as one at its pull request does for its sync. A lane at its pull request needs no
agent, so it stops no drive by itself, and the run is what says so, since only a drain's own
move rewrites the outcome it stored. The refusal names the ways on: the name it started on,
another checkout, or a take-over from a session of the person's own, and the drive's last line
then names no command of its own to resume. A take-over says
which profile the run started on, since what that session starts runs on its own login. A
run that names no profile goes on, says so, and takes the profile that drove it once the drive
holds it, so a drive that only waited on another driver leaves it as it was.

Two drives on two profiles at once take two checkouts, since one drive holds a checkout
whatever its profile, and one that moves to a new release leaves the other running on its
own copy, since it writes only its own profile's settings anew; a drive that moves ends
another only on its own profile, whatever flags that one has. One drive to an account is the supported shape while a drive may take a release (dcn-2611070019463013), and a start that may take one says so in a line. Each checkout's drain and runs are its own, each profile and
checkout its own stage's files, and a stage writes only under its own directories, so
neither reaches the other's login or settings by a file tool or a line the guard can read,
though its shell reads what the account can. They share what any two drives on one
account share: the reservations on origin, which keep them off one issue and count
towards one cap; the load gate; a stop, which holds both; and the launch ledger.

A profile is a separate login and settings on this one account, not a boundary: a
stage's shell reads what this account can. A launch starts from an allow-list of
variables, a proxy's credentials taken out. Its shell's home is emptied at each launch
and holds the person's git identity and filters; Go's caches and the person's home for
abcd's shared records are named, and any other toolchain's cache starts empty. A Go on
PATH that abcd will not ask, or that names no cache, leaves the caches it did not name in
that home, and the drive says which at its start; a stage's shell and the preflight still
run that Go. The guard
reads a shell line against that home and refuses a further agent, the file the run proved
and any program named as a release is named among them, a moved home, a moved search for
a program, a program the same line writes or links, a copy, link or move of the proved
file or of anything in its directory, the
keychain tool, the land verb and every implement verb but the load gate and widening a hold.
It refuses a line the guard can read that names the harness's configuration variable or the
profile's directory; the stage's file tools are denied it by a deny rule of the launch's own,
and a profile whose path such a rule cannot hold is refused at the drive's start. A file tool, and a shell line the guard can read, write only in the
stage's working tree and run directories, its home and temporary files, and never the
hooks, the Makefile, the forge's workflow folder (`.github/`), abcd's configuration, a
preflight or review receipt or an approval, whatever the case of the name; other records under
`.abcd/` are written only where the work declares them. A program the guard cannot read
is not held to this. The hooks read the rules and the guard's registry as the lane's base
holds them, and the away mode, the checklist and recall stand aside on a stage.

The driver's commit, merge and reset hooks, and any filter run inside those commands, get
the same variables and home as a stage, and read the git configuration the drive wrote
rather than any a stage left in that home; its network commands, its other filters and its
forge calls keep the person's environment. A preflight runs
with what a stage carries too, but with a build cache and a `GOPATH` of its own in
place of the person's a stage is told: both are made afresh for each preflight, once
the stage's home is emptied, in a folder beside the stage's files that the drive makes
under a new name (an entry already at that name, a link included, refuses it), and
removed when the preflight ends, so nothing a stage built is reused and no test result
is replayed from one preflight to the next: every preflight is a cold build. Its module
cache is the person's own, as a stage is told it, so a dependency that cache holds, a
private one included, needs no network and no credentials. Before the preflight starts,
the drive checks the repository's own dependencies there with `go mod verify`, run with
the preflight's environment, first with `GOPROXY=off`, and with `GOFLAGS=-mod=mod` in
module mode (in workspace mode, which takes no `-mod=mod`, with the preflight's
`GOFLAGS` less any `-mod`): each module of the build list whose folder or zip the cache
holds is held to the hash Go recorded when it unpacked it, and the build then holds that
hash to `go.sum`; a module the cache does not hold is passed over and left to the
build's own download, which checks it against `go.sum`. Where the cache lacks a module's
metadata, the check runs again through the proxy the preflight carries, which fetches
that metadata and can download a toolchain the checkout selects. Each run is bounded at
five minutes, so the check adds up to two such runs to a preflight. A dependency changed
since Go unpacked it stops the preflight, naming it; so does a check that cannot be
made, in Go's words, and one that leaves `go.mod`, `go.sum`, `go.work` or `go.work.sum`
other than it found them, each put back first. Nothing is checked, and the preflight's
output says so, where the build reads its dependencies from `vendor/` (a
`vendor/modules.txt` beside the `go.mod` with a go directive of 1.14 or later, or beside
the `go.work` with 1.22 or later, and no `-mod` in the preflight's `GOFLAGS`, or
`-mod=vendor`), and where the checkout has no `go.mod` at its root. The check runs before
the load gate the preflight program waits at. What it does not cover stays open until
stages are confined: the Go toolchain a `go.mod` or `GOTOOLCHAIN` selects, a tool `go
install` or `go run` takes by version, and any other program this account can write that
the preflight runs, as does whatever a process that outlives its stage does. A lane whose
stage left a process holding the stage's output open, once what was left of the stage's
process group was killed and a five-second grace had passed, is not preflighted: the drive
hands it back at its landing, naming the role, since that process left the group and may
still be running. This sees such a process and fences nothing: one that closes its output
is not seen, and a stage that leaves a daemon holding its output on purpose has its lane
handed back. It runs with Go's own settings file off (`GOENV=off`) and
`GOWORK` left unset when the head tracks a `go.work` at its root, so Go finds the
nearest one the head tracks, never above the checkout for a Go command started in it, and off (`GOWORK=off`)
otherwise, and never in the lane's worktree: just before it the drive
reads again the settings it holds, those that change what a checkout writes among them,
with the hooks directories, `info/attributes` and the sparse-checkout patterns file git
names at the checkout (`git rev-parse --git-path info/sparse-checkout`), which `git worktree
add` copies into the checkout it makes,
then adds its own checkout of the lane's head as stored, in a directory of a random name
it makes under `~/.abcd.noindex/preflight-checkouts/` (made at mode 0700 when abcd makes
it, while one that already stands keeps its mode; the directory for each checkout is
always 0700),
compares that checkout with the head's tree by content before the preflight and after it,
through an index it builds itself in the environment the checkout was made in, so a
filter the checkout was written through reads it back, with sparse checkout switched off
for the comparison, so a file the copied patterns left out is a difference (the hold says
the checkout is missing files the head holds and names sparse checkout as the likely
reason), and removes it once the preflight has ended. Before the preflight any untracked file outside the checkout's local tier is a
difference, ignored or not; after it, an untracked file is a difference unless the head's
own `.gitignore` files ignore it (no other ignore source is read) or it is in the local
tier, and an untracked `.gitignore` or `.gitattributes` is a difference, ignored or not,
unless a directory above it is one the head's `.gitignore` files ignore as a whole, as a
tool's cache directory such as `.pytest_cache/` often is. A hold after a preflight that exited 0 stands for that head: the drive does not
run the preflight on it again. A drive reads once, as it begins, what its preflights run: a
fixed list of programs they start by name, the names in the folders on their `PATH` and, where
there is a `go.mod`, the Go root its `go` selects. A difference refuses a preflight; where the check before the next step finds one still, the drive
ends there and names it, since every later preflight would be refused too, and the lane keeps its
commits and reviews at its landing. Only a head the drive saw
pass there lands a lane, and the receipt that preflight minted is taken into the main
checkout's local tier, where the pre-push hook finds it. A lane at its landing that changes the Makefile, `scripts/`, the active
hooks, the forge's workflow folder (`.github/`) or abcd's configuration, receipts or
approvals, measured from what it last merged of the default branch, is handed back, and an issue that names one is passed over before a lane
opens, whatever the case of the name: that change needs a person's own session, and the
drive's last lines name each one. A stage's shell has no credential for
origin, so a stage reserves nothing: the driver, which holds it, reserves every path a
lane's branch changes beyond the issue's hold once the implementer hands its receipt back,
before it judges the receipt and before the validators start, again before each step at
the validators and at the fence before the landing's push (the implement verb's page). What the driver wrote of a run is compared after each agent's call, and a
difference, or a read that keeps failing, stops the drive, and a later drive, step or
hand-in refuses that run until a person discards its lanes or restores its state. One drive holds a checkout at a time, and each checkout has
its stage's home to itself. A credential variable the harness would bill
through refuses the start, naming itd-2611011230226453, and so does a start from
inside an agent's own session.

A stop is applied one way, whichever of the keys, a signal or the headless channel makes
it (spc-2611251808081374 step 3): it is set after the lane in hand, withdrawn, or made
now. A stop after the lane in hand lets that lane run to its end, opens no further lane
and takes no new release, writes a line on each lane in progress naming where it was set
and when, and ends the drive with exit 0, its drain left open; it can be withdrawn until
the lane ends. The drive reads keys only where it draws the board, so never in the plain
look. Where it reads no key, the first interrupt is that stop, the second a stop now
(exit 130), and any signal after that a kill. Where it reads keys, `q` on the board or an
interrupt from any view asks whether to stop after the lane, now, or not at all, and sets
nothing (the drive key ruling of 8 Dec); while a stop after the lane is set, the board's `n` opens
that question, where only `y` makes it now and `k` withdraws it, and an answer that comes within a tenth of a second of
the key before it, or in one read with other keys, is not taken and is asked for again;
a stop chosen there exits 0, a second interrupt within two seconds of the one that asked is
a stop now (exit 130), a later one asks again, and once the drive is stopping now any
interrupt kills. A termination or a hang-up is a stop now (exit 143 or 129) and a further
signal kills. Before the loop begins, during the start and its live proof, the first
signal of any kind is a stop now that exits 3. A drive that held an issue back exits 3
however it was stopped (dcn-2612022147133051; adr-2610222222326104 as amended on
2026-12-04). After the yes one line says what an interrupt does, in the wording for keys
read or no key read, and the full plan and the log of every start carry a `stop` line
with both cases.

A suspend pauses the drive whole (iss-2612080850202953). Before the drive stops on
Ctrl-Z it stops every agent and preflight process group it started, which the terminal's
own stop does not reach since each leads a group of its own, and writes a short paused
screen naming the runs in hand; on `fg` it continues those groups and says in one line how
long it stood paused. A start in the same checkout while a drive is paused names the
paused drive's pid and says that `fg` in its window resumes it and Ctrl-C there stops it.
From the board, `s` on the run selected in the list or in the run opened, confirmed with
`y`, stops that run alone at its next
step, the agent in a call finishing that call first: its branch is kept, its reservation is
released, it is passed over for the rest of the drive, and the drive goes on to its next
issue (dcn-2612080855587672).

A stop now is said first, the stop waiting on its notice for a second at most so the
end it brings stands below it, one line before the first move, or two naming the step
the drive finishes first, and two short ones after it (`driveStopLines`,
iss-2612071556025819, iss-2612131550010961). A start the person stops ends stopped, never
refused: a refusal once the stop now is asked (`StopAsked`, read before the stop's notice
is said), or a git of the start's that died of an interrupt, a termination or a hang-up
with a stop recorded behind it within two seconds, or a signal the drive's own handling
received in that window (`SignalHeard`, which covers the Ctrl-C that only opens the stop
question where keys are read), is the stop (`startStopped`), short of a refusal kept over
the stop (`KeptOverStop`: a fast-forward left part-way, a held setting changed just before
it), which a resuming drive also says as the refusal, neither trying the start again nor
going back, a signal its handling heard counting as the stop there too, and naming how to
go back only where an update moved it; the end names a fast-forward the start had made.
The drive's end waits for the stop's notice (a second at most), so the notice stands
above it. A signal no stop stands behind is refused. It leaves the drive's context live, so the agent in a call finishes that call
and its receipt is recorded; the run then takes the stop in its order, saving the lane's
uncommitted work aside and releasing its reservation and claims so a peer may take the
issue up, leaves the lane on its branch, and names the run, the lane and the command that
resumes it.
Where the stop cannot be applied to a run, such as one whose file states another version and that the drive could not claim, the drive releases nothing of it: its reservation is kept, and left to lapse at its lease unless a live driver renews it (where only some of the run's holds could be left, a renewal of the run keeps every one), the drive's end says when it lapses, and a later start reads a run its drain lists as reserved until then (itd-2611141610197753 criterion 10).
The kill ends the context, which kills the process group, and names when the
reservation lapses. Nothing is handed back for a stop. A later drive on the same copy
takes the run over, reserving it again before the signal's mark goes, and lands it; one
that finds the issue held hands its lane back as stuck, and one at the person's own cap
waits on the outage schedule for a reservation to end, is set aside once the wait passes
`pace.stuck_minutes` and tried again once an hour, and hands nothing back. A drive claims
its run with its own process, so the driver a listing names ends with it.

The person's stop reaches a drive at its next move and through any
wait: each wait looks for it every minute, under a bound as without one, and the drive ends
saying what holds it. A preflight queued at the load gate or running ends at the next look too,
and a probe does not start.
While that stop stands, a new drive names the run it halted and ends saying what holds it; once the person lifts the stop, a drive's next start takes the run over where it may, reserving it again before the mark goes, with no take-over typed (itd-2611141610197753 decision 1), and a lane parked on its pull request that a signal halted is taken over at the start the same way, the drive's end naming the command that starts the next drive for it.
A drain's move does nothing for such a lane until the take-over, a merged lane's last step,
its sync and its queue watch included; the land fence refuses a run a stop
halted that has not been taken over, and a run with no mark that let its reservation go until it is
reserved again or its lane discarded. A run a drive stopped on is left as it stands and
named. A drive's stop on a run whose state changed is another thing, and a
run can have both. While both stand the run is not settled, since what it says is not known
to be the driver's: its work is not saved aside and its reservation lapses with its lease.
Lifting the stop leaves the drive's stop, and a take-over is refused until it is removed;
removing that leaves the stop, which the run then takes in its order.

In a checkout with a remote named `origin`, the ledger a move reads is origin's
default branch, never the checkout's own, which may be behind it
(spc-2610161044461448 step 1, dcn-2610161040350256): under the drain's lock,
before any judgement or reservation, the move fetches the reservations and that
branch, and reads one snapshot of the ledger out of the commit it fetched. The
plan, the lane's start check, the judgement's remedy digest and the
reservation's footprint all read that snapshot, so an issue another account
finished on origin is neither reserved, judged nor opened, and one filed there
and not yet in this checkout is judged and opened from origin's record. A move
that cannot read origin (the fetch fails, the fetch cannot read the default
branch, or no default branch of origin can be named: no `origin/HEAD`, and no
`origin/main`, `master`, `trunk` or `develop`) plans nothing: it records the failure in
the drain's state as an origin probe and waits as the outage gate waits, on the
shared schedule (one minute, five, ten, then hourly), a move before the next
probe reading nothing. Beyond taking any skip or pace it was given, a move waiting
on origin does nothing else of the run: it takes no answer, drops no lapsed
request, publishes no pending hand-back, lists no disposition or flag, finishes no
merged lane and renews no reservation, so a lease runs on through the wait unless
a step of the lane renews it. It gives up as that gate does: a probe failing eight
hours into the hourly stage ends the drain with the stop reason `origin`,
saying what failed, since when, and that the next invocation begins a new
drain, which waits again if origin still cannot be read. It never plans from what the checkout last saw. The dry
run fetches nothing: it plans from origin's default branch as last fetched, or,
with no view of it to read, from the checkout's own ledger, saying so, and
names the view's age, the commits the checkout is behind it, and the issues open
in the checkout that branch has finished. Any reservation of a record finished
on origin's default branch backs off, with a tip or without one
([`37-reserve.md`](37-reserve.md)).

1. When the implement loop's run has given up on a lost connection (the
   shared outage's eight hours of hourly probes have failed), it opens nothing
   and ends with the stop reason `outage`, naming the services down, since when,
   the probes made and the lanes it opened; once the outage is cleared, the next
   invocation begins a new drain.
2. Before the drain's `next_eligible_at`, it opens nothing and names the time.
3. When the drain's window has run its working minutes, it writes
   `next_eligible_at` (now plus the pause) into the drain's state and opens
   nothing; the next invocation after that time opens the next window and
   continues.
4. When its lanes in work stand at the drain's limit (`drain.in_work_max`, one
   by default), it names the run of each to drive with the implement loop's
   step verb and opens nothing; below the limit it goes on to the next lane.
   A lane that cannot finish is handed back as stuck instead
   (spc-2610161044461448 step 5, dcn-2610161040382067). Each refused step of
   an issue run, until its pull request is armed or left open, is logged on its lane with its stage, its check, its reason
   and a count of the same refusal in a row, and the drain reads the lane as
   stuck once the step has been refused the same way three times, or has kept
   being refused at one stage for sixty minutes, counted from its first
   refusal to its last, a quiet of more than fifteen minutes starting the time
   afresh (dcn-2610170118506273); both bounds are read from the
   pace's layers (`pace.stuck_refusals`, `pace.stuck_minutes`) at every move that
   reads a lane in progress.
   At a lane's preflight every refusal counts as the same way, whatever it
   says: a preflight that failed, one that was not run, and a check after one
   that passed.
   A refusal that cannot change makes the lane stuck at once: the issue
   finished at the lane's base, or on origin's default branch as the land
   fence reads it, the reservation now another person's, its sync's merge
   conflicting in a file not declared generated, or a preflight ended for
   running past its bound. A wait by design
   is no refusal and is never counted: The landing's wait for its preflight
   receipt, every outage wait, a drive's wait for free disk space,
   a land fence that cannot read origin, a merge
   gate that cannot read what it asks at the arming (asked again for thirty
   minutes, then the lane is left open), and a release being cut that holds
   merges (dcn-2610170116582725). A lane whose
   hold the loop could not widen to a path its branch changes because another
   copy holds that path live waits before its validators or at the fence until
   the hold ends (iss-2611110638266241); that wait is never counted toward the
   bound of identical refusals, but is counted toward the bound of minutes, so
   two lanes each waiting on a path the other holds are handed back as stuck,
   the reason naming the path and the record whose hold it is. The drain hands a stuck lane back as
   `stuck`, naming the refusal, releases its reservation with the hand-back's
   tombstone, and goes on to the next issue in the same move. The lane keeps
   its worktree and branch until the person discards it through the step verb,
   which ends the run. The run ended so still reads as handed back, never as a
   run whose landing settles the issue, so once the record changes on origin
   the issue is re-admitted as any hand-back is. A drive says a lane handed
   back as stuck, or as closed, in its own words, since the hand-back's home
   names the step verb's discard, a host session's command: its line names
   what stopped the lane from the lane's own record (a lane stopped at its
   preflight the bound's count of times in a row at land, with the last
   refusal in its own words, the head, and that any output of the preflight's
   is in the drive's log, where the drive kept one; a preflight
   that cannot pass, its fix rounds spent or its records commit failed or
   left to a person, or another refusal that cannot change; a hold
   waited on past the minutes
   bound, with its minutes; refusals of changing kinds at one stage past the
   minutes bound, with their minutes and the last refusal; a pull request
   closed unmerged). The lane's last refusal is read only where the
   hand-back was made from it, so a lane handed back for another cause, a
   peer's reservation among them, is said by its own reason. Its ask, in one
   of the drive's own wordings, says how the lane stopped and then the acts
   the person has, since a handed-back lane is never resumed: finish its work
   by hand in the worktree and branch its run keeps, change the issue's record
   on origin's default branch so a drain judges it afresh and opens a new
   lane (above), or discard the run. Where the issue is finished or with
   someone else, those two acts are not the person's, and the ask offers the
   discard alone: a hand-back whose home names no person (the peer who holds
   the issue, no one once it has finished, another copy) and a refusal that
   cannot change because the issue finished at the lane's base or on origin's
   default branch, its reservation became another's, or another drive took
   it up. The route whole, with its discard
   command, stays in the run's record
   (iss-2612092210544262; dcn-2612092250406197).
5. It reads what that lane has come to: its pull request opened (armed, or left
   open while the merge gate does not arm it), the run complete, or the lane
   handed back, which it routes (below). A pull request the forge reports
   conflicting, where this checkout's merge names a file not declared generated or cannot be tried, is refused before it is armed, so its lane stays in progress
   and the drain names its run to drive, whose step names the conflict; one
   that turns conflicting in such a file after it was armed is refused by the run's own step,
   and a later move reads it among the parked lanes (below). A conflict in
   declared generated files alone, or in no file when this checkout merges, goes
   to the lane's sync instead, and a head already holding the default branch
   waits (below).
6. When the drain has opened as many lanes as its cap, it opens nothing more:
   With a lane still in work it names the lanes to drive and neither stops nor
   waits, and with none in work it ends and says so.
7. For the next eligible issue in the drain order that the drain has not taken
   or handed back and this checkout has no run for that was not handed back
   (in progress or complete), it asks the host judgement
   over the issue's remedy (below) and opens nothing, unless the host has
   already answered no over the remedy as it stands. With that no, it starts
   the implement loop for the issue and names the run. An issue the loop's own
   checks refuse (a peer holds it) is passed over, named with the check. When
   none is left, held or not, and no lane is in work, the drain ends and says
   so; with a lane in work it names the lanes to drive instead. At its holder's
   cap of live reservations, counted in the move's view before any reservation
   or judgement, or when every eligible issue left is held by another, a move
   with a lane in work names the lanes to drive and writes no wait, and one
   with none neither refuses nor ends (spc-2610161044461448 step 6,
   dcn-2610161040364312): it
   reserves and asks nothing, writes `waiting_until` fifteen minutes on, kept
   apart from `next_eligible_at` so the pace window is not reset, names what it
   waits on (the reservations and the pull requests waiting to merge, with the
   advice to wait for a merge rather than release one, or the holds), and keeps
   its judgements. A move before that time still looks, since passing over held
   work fetches and pushes nothing, and one that still waits keeps the time
   first written; a wait on holds moves up to a lapsed request's cool-down when
   that ends sooner. In a checkout with a remote named
   `origin`, the issue is first reserved there before its judgement is asked,
   with the path its `found_at` names as the footprint (itd-2609091034175565,
   C37; spc-2610161044461448 step 2), so the reservation push is the
   compare-and-swap between accounts: while the drain's reservation holds, no
   other account's drain reserves, judges or opens the issue, and a lane a no
   opens while it holds starts on it with no second push. The judgement awaited records the
   commit that reservation made (`judging.hold`), and the drain releases that
   commit alone, by a tombstone, on every path the process lives through that
   leaves it unused, a panic included: a yes; an
   answer over an issue that has left the eligible set; a judgement superseded (the order
   now asking another issue, nothing eligible left, the drain stopping at its
   cap, an outage or an origin give-up, or a no answered once the window has
   elapsed); a lane's start refused or failing; and a request that lapsed.
   Each is a fetch and one push, made only while that commit is still the tip,
   so a reservation this person made or renewed by hand since is left as it
   stands. An interrupt or a termination lets the move run to its end, stopping
   a judge that is running, so it releases as any move does. The drain's handler
   takes the first signal alone and is released as the move's context ends, so a
   second interrupt or termination stops the process at once by the signal's
   default action, a move waiting on a network act included, and runs no
   release; a process killed
   outright (SIGKILL) runs no
   release, so its hold lapses after one lease. Every push the drain makes for a judgement
   is its hold, a renewal of this person's reservation that had lapsed
   included; one this person still held live when the drain reached the issue
   is theirs and never released. When the move can read origin's
   reservations, a recorded hold is asked on only while the view still shows
   its commit at the tip; otherwise the drain reserves again, and records that,
   before it asks, unless the tip is now this person's own live reservation from
   this copy, renewed or made by hand, whose footprint covers the issue's: it
   asks on that, recording no hold, and the reservation stays theirs. When it cannot read them, the move says so and asks on the
   recorded hold, and every later release or lane start is still checked
   against the tip.
   A yes's tombstone publishes the hand-back on origin
   (spc-2610161044461448 step 3, dcn-2610161040365515): it names the yes's
   kind (`Abcd-Handed-Back`) and the blob id of the issue's record on origin's
   default branch (`Abcd-Record`), the closed form
   [`37-reserve.md`](37-reserve.md) states, so no account's drain reserves,
   judges or opens the issue again until a person changes that record there:
   a person who reserves the issue over it and releases it again without
   changing the record, by hand or through a `build` start that fails, leaves
   the hand-back standing, since that release's tombstone keeps it.
   A user-visible yes over an issue this checkout does not hold as origin's
   default branch does (absent here, or held here as another record, judged
   by git's object name for this checkout's file) writes nothing here: the
   route is a flag whose home is a checkout that holds the record, and the
   hand-back is published all the same, so its `handed_back:` line is left to
   a person whose checkout holds the record. A yes whose hold the move cannot release with
   the hand-back on it (renewed or reserved again by hand, taken over,
   released by a person, or never taken because this person held the issue
   live from this copy), or whose release did not reach origin, says in its
   route that the hand-back is not yet published, and why; the drain keeps it
   pending in its state, carries it into the next drain, and publishes it over
   the issue's next release on origin, a tombstone marking no hand-back, as
   that tombstone's child, fenced on it and on the blob the yes was judged
   over, or, when the sweep has deleted that release first, as the first
   commit of a branch origin no longer holds, which the plain push lands only
   while it is still absent, and dropped there when it names no judged blob
   (adr-2610161940004937); a tip already marking a hand-back, a record finished or changed on
   origin's default branch since, one origin holds in no one file, or a
   tombstone the hand-back would take past its cap ends it with nothing
   published, and the move says it was dropped and why; a default branch that
   could not be read keeps it pending (dcn-2610161826443524, refined by
   dcn-2610161931130911). The
   hold is taken once per request and never renewed by a poll: a request whose
   reservation lapses unanswered is dropped, and its reservation released at
   once, before anything else in that move. The issue is not asked again in
   that move, nor before a cool-down of the take-over margin (five minutes)
   from it, so another account has a window to take it: it is passed over
   meanwhile with the check `lapsed`, and a drain left with no other work
   waits rather than ending. It is then asked again, on a new reservation,
   only after the drain's other eligible work, and the lapse is forgotten once
   it is asked again or answered (dcn-2610161315385888, refined by
   dcn-2610161420314313). An issue whose `found_at` names no repository-relative path (a lone
   name such as `Makefile` counts when that file is at the checkout's root,
   iss-2611190625535337) is
   handed back before any judgement over it, `from` `reservation`, with the
   reason "`<iss-N>` has no found_at path to reserve it with; handed back", and
   the drain moves on. An issue another copy holds in the move's view, or whose
   footprint shares a path with another copy's live reservation, or with one
   this copy made under a holder id the reader no longer owns (which the
   reservation act backs off over as over another's, iss-2611190011141331),
   is passed over
   with the check `reservation`, naming the holder, before anything is pushed
   or asked, so passing over held work adds no fetch to the move's one; one
   the reservation push itself finds held (a race since the fetch) is passed
   over the same way. One the person's own other copy holds live says so and
   names the drain's take-over; a move asked to take over lets that copy's
   reservation of the issue through the view, and its reservation takes it over
   for this copy, as a build's take-over does, so a hosted session that
   restarted with its local tier lost takes its own reservations back as the
   drain reaches them (spc-2610161044461448 step 15, dcn-2610161040398791). The
   take-over is the move's alone, never kept in the drain's state, and never
   moves another person's reservation. An issue whose tip in the move's view is a hand-back
   that stands, from any copy on any account, is passed over the same way,
   naming its kind, who handed it back and when, and every reservation the
   drain pushes backs off a hand-back that stands, so one the view missed is
   passed over by the push. A drain's push that would take over or renew a
   reservation a person made over a hand-back that stands backs off it too,
   lapsed or not: the push reads that reservation's line down to the
   tombstone it was made over (dcn-2610161931122606). A reservation refused for this checkout's own reason (no
   GitHub username, `origin` not answering, `origin` a fork the repository does
   not allow) refuses the move; the fork check is made by the reservation taken
   before the judgement, and one it could not make, or waived for the allowed
   fork, is named in the run record and start result of the lane a no opens on
   that reservation, in whichever move it opens, from the judgement that keeps
   the hold it was asked on; a lane whose start renews a judgement's hold that
   lapsed before the no, and a judgement's reservation that renews this copy's
   own lapsed one, ask again, the push making the hold the drain's afresh
   ([`37-reserve.md`](37-reserve.md), dcn-2610161827036320). A move of a drain already begun that is refused
   once it has done anything (the judgement block onward: the outage read, the
   merged lanes, a lane's routing, the run listing, the origin check, a
   judgement's reservation or request, a lane's start) writes what it did
   first, and its refusal says whether the answer given was taken; the hold
   the written state no longer records is released (dcn-2610161826557910). A peer this checkout
   cannot read refuses the move once, where per-issue contention begins, after
   the move's housekeeping, which is written first, and before any issue is
   judged or reserved, naming each peer with the repair its reason calls for and
   never a removal (spc-2610161044461448 step 9, dcn-2610161040378713): what
   such a peer holds is unknown, so left to the peers check it would read as
   holding every issue. The worktree of one of this checkout's own lanes that has
   ended (done, handed back or discarded) is no peer, and one that cannot be
   read is named once in the move's answer; a handed-back lane stays one while
   its pull request or pushed branch can still merge, or while it is stuck or
   closed for a person to finish and the drain has not split its bundle. The run records the reservation, which its steps renew, fence
   and tombstone ([`27-implement.md`](27-implement.md)); every drain move that neither waits on origin nor stops at a given-up outage
   renews, at half its lease, the reservation of each issue lane parked at
   land, so a pull request waiting on a person stays held while the drain
   moves, and the reservation of each lane in progress, before its window gate,
   so a move that waits on the pace or a judgement renews too, whether or not a
   step of the lane ran
   (spc-2610161044461448 step 7, dcn-2610161040374343). Once an issue lane's
   validators have passed and it is at its landing, its first renewal due at half its lease (a fence's renewal keeps the footprint) narrows
   its footprint to the files it changed within it, measured from its merge
   base with origin's default branch, a renewal that only ever narrows, so a
   lane that reserved a directory frees the rest of it for other accounts
   (step 12, dcn-2610161040385152, dcn-2610170919040486); a lane its
   landing's sync sends back to a fresh round reserves its whole `found_at`
   again before it goes on, judged for overlap, a refusal of that refusing the
   step for a person, and a renewal that could not narrow says so in its
   record line (dcn-2610170947246937). A move that finds a
   lane parked at land reads every such lane from its pull request, in one
   listing of the person's latest pull requests (spc-2610161044461448 step 8,
   dcn-2610161040380948): a lane whose pull request was closed unmerged is
   handed back as `closed`, its reservation released with a tombstone marking
   it so, and routed home to a person; a conflicting one is no longer renewed
   and is named in `next`; an open one is renewed and named as waiting, unless its landing armed it and the listing shows it `CLEAN` or disarmed, when the move takes the lane's own step, whose merge-queue watch runs where a queue gates the default branch: one left outside the queue is queued, and one that left it disarmed is armed again where the merge queue itself removed it ([`34-build.md`](34-build.md)), and otherwise read as `dropped`, naming the failed check, and still renewed; one
   merged by a squash or rebase, its head not on the default branch, is named
   and not renewed; one the listing does not show stays held. A lane's sync
   fetches `origin`'s default branch and merges it whenever it has moved, before
   its records and its push, a fresh round judging the merge head; a conflict
   confined to files `origin`'s default branch declares `linguist-generated`
   goes to an implementer to regenerate them, abcd running no command the
   repository declares, and any other conflict refuses the step in a way that
   cannot change, naming the files, so the lane is handed back with nothing
   pushed. A pull request that starts to conflict at its arming or while it
   waits, on declared generated files alone or in no file when this checkout
   merges, enters the sync again, an armed merge withdrawn first in a step of its
   own, the move reading a parked one as `syncing` and driving it again; one
   whose head already holds the default branch waits at exit 3 for the forge's
   stale verdict, its arming untouched
   (spc-2610161044461448 step 13, dcn-2610161040384068). Every renewal the loop
   pushes for a lane, the drain's and the lane's own steps' alike, names the
   stage the lane is in, one of the loop's own `worktree`, `brief`,
   `implement`, `validate` and `land`, and a lane with nothing left to perform
   names none (step 18, dcn-2610161040394970), so every account reads where
   another's lane stands as of its last renewal. The landing checks the
   reservation before its push as the land fence does before arming, and a
   lane whose hold is now another person's pushes nothing, opens no pull
   request and is handed back at once as stuck; a lane handed back has its reservation tombstoned by the step that
   hands it back, or by the drain's route when that step's push failed, the
   tombstone publishing the hand-back with the lane's kind (`unachievable` for
   a lane stopped after its fix rounds), and the route the drain writes names
   the outcome. A run `abcd build <iss-N>` started publishes its lane's
   hand-back the same way. Without `origin`
   nothing is reserved.

Every move that step 1 above does not stop, and that is not waiting on origin, finishes the lanes that have merged
(spc-2609212015054359 step 3, iss-2610090936460789), before the window clock of
steps 2 and 3, since the cleanup does no new work and the pace has nothing to
hold. For each issue lane in this checkout parked at land whose
pushed head is on origin's default branch, whichever run opened it, the move
takes the landing's last step ([`34-build.md`](34-build.md)): the lane's worktree
and branch are removed, the lane is done, and with the run's last lane its
reservation is released. The summary names each in `finished`, and a lane of
this drain's takes the outcome done. A lane the landing refuses to finish (a
branch moved past what landed, a worktree with changes), or a default branch the
move cannot fetch, is named there with the reason and stops nothing; the next
move looks again. The landing's step saves the run's whole state, as do a parked lane's
sync, its merge-queue watch and a closed pull request's hand-back, so a run whose state
file states another version than this binary's is saved only by its driver, the live
session its control record names. The drain claims such a run first, as a step claims a
run, whether it is a lane of this drain's, an ended drain's or a build's, so a drain run by a
newer binary finishes the merged lanes a gone driver left; a run another live session
drives, or that the claim cannot take, is left as its file stands and named with why. A
parked run that is not one of this drain's lanes is claimed for that save alone, as it is
for the check that takes up a lifted stop's mark on it where its control record names a
driver, and the claim that save made is let go once the
save is made, with a line in the run's record where the claim named a driver it replaced,
so the person's own step from another
session claims the run after the move. A let-go that fails leaves the claim standing until
the drain's session ends. After a let-go the run's control record names no driver, so a
lifted stop's mark on it is not taken up by a drain, which reads it as a run that
names none (iss-2611120545484783). A
lane in progress the move admits, takes a new pace into or hands back as stuck is claimed
the same way, and one another live session drives is named as left to that session, once
each move, without refusing the move.

Unless the move is waiting on origin, the host's answer is taken once the ledger is read, before the window clock and the
lane's routing: an invocation given the answer's path validates it and records
it, routes a yes, and then moves as above. A move waiting on origin takes none,
and says to give it again once origin answers.

The drain's state is one file beside the runs,
`.abcd/.work.local/run/drain.json`: when it began, the rule's record, its cap
and its pace, the window clock, every lane it opened with its outcome, and
every hand-back it routed with the record change it made. It is written under
its own lock, so two drains never open two lanes. A drain state of a later
schema version is a newer abcd's: it is refused as that before it is strictly parsed,
and the person is told to run the newer abcd and not to remove the file, which
holds that drain. A drain state git tracks came with a commit, not from this
checkout, and is refused before it is read, naming the file and saying to
untrack it. The state is at its fifth schema version (the fourth added the bundling fields and the fifth the in-work limit, both above); the second added the
pins, the local flag and the override field a routed judge's route record
shares with the run state's (no drain flag sets an override);
the third added a judge fallback receipt's `spent`, and an earlier version's state carrying it is refused, naming it; a state of the fourth version or lower is read as the fifth's strict subset and written back at
the fifth, and a first-version one that carries any of the second's fields is refused naming the
field, which the first version never wrote. Only a state that waits on a
connected review is written at the sixth (above). A drain that has ended is
kept for reading, and the next invocation begins a new one. With no cap named,
a drain's lanes are uncapped. The cap is set when a drain begins, and a different
cap named to the bare verb while it runs is refused rather than ignored. A drive's
lane cap is its own, counted across every drain it works and none by default, and
never becomes a drain's cap (above). The pace is the implement loop's, resolved through the same layers when
the drain begins, and every lane the drain opens starts on the drain's pace, not
on what the layers resolve when it opens (spc-2610161044461448 step 16,
dcn-2610161040399117). A running drain given a new pace, sub-agent ceiling or
fix-round cap takes it: each number named replaces the one stored, the rest
kept, the drain's state records them with the invocation as their origin, the next
lane opens on them, and each lane in progress takes them into its run's pace,
which its next stage reads, its run record saying so, once the move has written
the drain's state: a move refused takes none of them, in the drain or in a lane. Each lane's run is then
paced as a run is.

A route keeps the blob id of the issue's record on `origin`'s default branch as
it was routed, and an issue the drain handed back is passed over only while that
record stands: once a person changes it there, the issue is the drain's to
consider again, judged afresh, an answer taken before the hand-back deciding
nothing, as the tombstone lets every other account's drain consider it. The
issue run a handed-back lane leaves no longer passes its issue over, and the lane
the drain opens for it again is a new run, never that run resumed; once it is
open, it is the issue's run for every verb: `abcd build <iss-N>` resumes it, and
a step or a record read with no run named addresses it, the handed-back run it
followed no longer counting as one in progress. Every other run of the issue here passes it over, on `origin` or not,
whether in progress or complete: a complete run landed its pull request, which
may still be open, and a second run would open a second. Without a remote named
`origin` nothing says whether a record has changed, so a handed-back issue stays
passed over for the drain's life, as does an issue whose run here was handed
back, naming it.

### The judgement before a lane opens

The field rule decides what a machine may consider; one question is left that
no field answers, and it is the host's (adr-25): does this remedy, carried out
as written, change what a user sees, or a trust boundary? The drain asks it the
host-pass way. It writes a request into the local tier,
`.abcd/.work.local/run/drain-judgement.request.md`, carrying the question, what
each answer does, the issue's id, record path, severity and category, its
remedy and its record's body, each quoted between begin and end markers with
any comment marker inside escaped, as a lane's brief quotes them, and the
answer's exact shape; it records in its state the
issue, the request and the answer's path, and the sha256 of the remedy the
request shows, and opens nothing. One judgement is awaited at a time. A move
made while it is awaited asks again over the same issue and keeps any answer
already written; a move that asks about another issue, or about a remedy since
rewritten, first removes the earlier answer, so it can never be taken for this
one.

The host writes its answer to `.abcd/.work.local/run/drain-judgement.json` and
hands it back to the run, naming the answer's path. The answer is strict JSON:
`schema_version` 1, the `issue` and the `remedy_sha256` the request names,
`answer` `yes` or `no`, a `kind` with a yes (`user-visible`, or `trust-rule`,
which a remedy that changes both takes) and none with a no, and a `reason`. A
yes may also carry `wordings`: up to three candidate wordings, each one line of
at most 200 bytes, for what the hand-back needs a person to word. A no that
carries any is refused. The drain keeps them beside its state, in
`.abcd/.work.local/run/drain-wordings.json`, and never with the judgement. Any
other field refuses the answer. The request tells the host to answer yes when the
remedy does not let it tell, since the failure the judgement guards runs one
way.

- A **no** changes nothing: the issue's lane opens as its fields already allow, in that same move when the window is open and the order still reaches the issue first.
  Otherwise the answer is kept and a later move of the drain opens the lane with
  no second question, the reservation taken to ask it released meanwhile (above).
  The issue is not asked about again in this drain while its remedy stands, unless
  it was handed back and its record has changed since (above).
- A **yes** hands the issue back before any lane opens, routed exactly as a
  lane's hand-back of the same kind (the table below): a user-visible change is
  routed home with what to look at written as its `handed_back:` line, and a
  trust rule is flagged as needing a
  decision record with the host's reason as its question, which is written
  onto the open issue as its `decision_needed:` marker. The route is in the
  summary with `from` `judgement`, and the drain asks about the next issue, in
  that move unless its window gate or its cap stops it first.
- **It never lets an issue through.** The question is asked only of an issue
  the field rule found eligible in the same move. An answer over an issue that
  has left the eligible set since the request (its severity raised, a blocker
  filed, the record resolved) is recorded with a note saying why and decides
  nothing, whatever it says. An answer over a remedy rewritten since the
  request is refused, since it judges a remedy the lane would not work from,
  and the next move asks again.

Every answer taken is kept in the drain's state with whether it decided the issue's
disposition, and is in the summary in text and in the machine-readable payload.
The answer itself is written nowhere on the issue (decision 8); a yes's route
makes only the record change the table below names. A move handed the host's
answer also adds one line to the answers log, `.abcd/.work.local/answers.jsonl`
in the main checkout: the verb, the issue, the facilitator's role and the
outcome (handed back, not handed back, or decided nothing), never the reason. A
routed judge's answer is not logged there. A log that cannot be written is
named on stderr and fails nothing.

The judge is a role, `drain-judge`, on the runner routing the build roles take
(spc-2610161044461448 step 14, dcn-2610161040390001). With no route, the
default, the request above is the host's. A decision adapter turned on for this
judgement (`eligibility-residual`,
[`../05-internals/02-adapters.md`](../05-internals/02-adapters.md)) is asked
first, once per request, and an answer from it is taken in that move with no
runner started. A Vertex block (`"api": "vertex"`, Gemini on Vertex AI with a
Vertex API key, set up as [`01-ahoy.md`](01-ahoy.md) describes) serves the
drain's judgements, not its builder or its reviewers: the person's own
`~/.abcd.noindex/config.json` may route this judgement to it
(`oracle.judgements.eligibility-residual`), and the answer is taken as any
provider's is, its receipt naming the model Vertex reports and its tokens with
cost not reported. The builder and the reviewers run as runner agents, which
carry their own harness configuration and cannot honour a Vertex block's key
header and pinned address, so a runner's model route or a review class whose
model is a Vertex provider's is refused before any runner is launched, naming
the provider's kind
([adr-2612081302311943](../../decisions/adrs/2612081302311943-a-provider-block-names-its-api-kind-and.md)).
When the person's own layer routes
`roles.drain-judge.runner` to the claude runner, the move that writes the host's
request also writes the runner a brief of its own, the same question over the
same quoted record with an answer shape that carries no digest, and starts the
runner on it through the dispatch every routed role takes, bounded at fifteen
minutes. The judge runs in a directory of its own: a new one private to the
account, outside every working tree, holding its brief and its answer alone and
removed once the answer is read. The drain judge may read and write only its
own directory: its grants are built from that directory's real path, reading
that directory (`Read(//<dir>/**)`) and writing its answer file there
(`Edit(//<dir>/drain-judgement.json)`, the rule a write is judged by), and it is
refused reading and writing anywhere in the checkout (`Read(//<checkout>/**)`
and `Edit(//<checkout>/**)` as deny rules, which the harness judges before any
grant). The runner's `dontAsk` mode refuses whatever no grant names, so no
tool is granted on every path, and the checkout is otherwise named to the
runner only as the place whose programs are never run. It can read nothing
outside its directory and write nothing the drain, the lane or a peer relies on. A routed judge's
answer steers an unattended lane, so its no is a judgement on text a stranger
may have written. A route of the judge to opencode is skipped with a diagnostic
and the judge stays on the host, since opencode runs under its own
configuration's permissions rather than the tools a role is granted. Its answer
is read as strictly as the host's, abcd filling in the digest of the remedy the brief showed, and taken in
that same move as the host's answer handed back would be: a no opens the lane on the
reservation the drain took to ask it, and a yes is routed and the drain asks
about the next issue, so a drain started in a plain terminal needs no person's
answer. The judgement records the route that ran it. A runner that does not
answer, refuses, fails, or writes an answer out of shape is a fallback: its
receipt is kept in the drain's state, the latest thirty-two of them, and the
host's request stands, as with no route. The runner is started once per
request, which the awaited judgement records, so a move made while the host's
request stands starts no runner and records no further fallback; a rate limit leaves it standing too. A judge that was never started, its directory not made or its request refused before any launch, is not marked as asked, and the next move starts it. The runner runs under the drain's
lock and stops with the drain: an interrupt or a termination while it judges
kills the runner's process group before the move ends, records no fallback, and
refuses the move saying so, so the next move asks the judge again. Whatever
the runner reaches over the network is its own, not a network act of abcd's.

### The lane

Each lane is the run `abcd build <iss-N>` starts (decision 10 on
itd-2609201916151817). Its checks are the budget check every start runs, the rule above, read the same way, and the
peers check; the key is an issue id by shape before any path is built from it.
Its brief is the issue's record, read at the lane's base, with its remedy as the
work and the repository's definition of done: a detector watched to fail before
the fix and pass after, its tests gated as an intent lane's brief spells. Its validators run without the fidelity audit, since an
issue has no criteria. Its implementer's receipt must name the issue in
`resolves`, unless an earlier verified receipt of the lane did, and the landing resolves the issue with the commit named there in
the lane's own change, opens one pull request and pushes nothing while it is armed, its sync withdrawing an armed merge first.
A lane that carries members (above) has one brief, one branch and one pull
request for all of them: its brief renders each member's record and remedy in
the drain order and asks for one commit per member; its receipt names each
issue in `resolves` or hands it back alone in `handbacks`; and its landing
resolves each issue with the commit named for it, one `Resolves:` line each,
and releases each issue's own reservation.
Once the landing's records commit is made, an issue whose fix is on record is
not handed back alone: the receipt is refused, naming the two ways out, the fix
on top of the branch or a hand-back of every issue the run still holds
(dcn-2612231146398095).
Its records commit carries `Admitted-by: drain <adr-N>`, the rule record the
drain loaded for the move that opened the lane, which the lane's state records
with its path at the start (itd-2610301850454860).

### The hand-back, by kind

A lane without members that finds a decision in its issue writes `handback` (a
kind, a reason and, where the kind needs one, a home) in its receipt instead of
resolving it. The loop reads it before the validators. It refuses while the
lane's worktree holds anything uncommitted, naming it, and saves the lane's
commits to a bundle in the run's directory, as a discard does, before it
removes the worktree and branch, records the discarded head, and ends the lane.
A worktree git will not remove although nothing in it is uncommitted is kept
with its branch, and the result and the record say so. A lane with
members is refused a `handback`: it hands each issue back alone in `handbacks`,
and the loop ends it so only when every issue it still holds is handed back.
The drain then routes each hand-back. No route mints an intent or an issue
(dcn-2612161143490004, dcn-2612161203110730): a hand-back returns the issue to the product thinker
or the technical facilitator, who decides what becomes of it, the facilitator
while `facilitator.mode` is auto, never the drain.

| Kind | Route | What is written |
| --- | --- | --- |
| `user-visible` | flagged home, the issue staying open for a person, or the technical facilitator on auto, to look at | `handed_back:` on the open issue, holding what to look at; nothing else; no draft is minted |
| `trust-rule` | flagged as needing a decision record, the lane's reason as the question | `decision_needed:` on the open issue, holding the question; nothing else; no record is minted |
| `design-finding`, `second-package` | flagged with the home the lane names | nothing |
| a lane stopped after its fix rounds (a security, major or critical finding left; one leaving only minor or nitpick findings lands and files each as an open issue, by the ruling of 2 December 2026) | flagged, the issue staying open with the last findings | nothing |
| a lane handed back as stuck (`stuck`) | flagged, the issue staying open, naming the discard of its run | nothing |
| a lane whose pull request closed unmerged (`closed`) | flagged, the issue staying open, naming the discard of its run | nothing |

Whatever the route, a reservation the issue holds on origin is released by a tombstone that
publishes the hand-back on origin, naming its kind (a lane stopped after its
fix rounds as `unachievable`, a stuck one as `stuck`, a closed one as `closed`) and the record's blob, which every drain passes
over until a person changes the record (above).

The decision-record marker (itd-82 decision 10) is the one write a trust-rule
hand-back makes, a lane's or the judgement's: `decision_needed:` holding the
question, added to the open issue's frontmatter with every other line of the
record left as it was, so a person finds the decision it owes without the
summary. It is the hand-back's flag, not the classification, which stays
re-derived every run (decision 8). It is written in the checkout, uncommitted,
as a user moment's `handed_back:` line is, and only where the checkout holds the record as origin's
default branch does; a marker a killed move already wrote is found, not
written twice. The field rule hands an issue carrying it back under
`decision-needed`, after the severity rule and before `waits-on-ruling`, with
the question as its reason, so the dry run and every later drain, once the ledger
they read carries the marker, pass it over until a person writes the decision
record and takes the field out; on origin the hand-back's tombstone holds the
issue until then. The drain
that wrote it counts it once, as its own decision-record hand-back, not again
as the rule's flag.

A user moment's `handed_back:` line is the one write its hand-back makes, a
lane's or the judgement's, written the same way: one line holding what to look
at, the rest of the record kept. No rule of the drain reads it, so the
hand-back's tombstone on origin is what keeps every drain off the issue; once
the line lands, the record has changed, and the next drain judges the issue
afresh. Earlier releases promoted a user moment into a seed-only intent
draft; the rule `promoted` still reads such an issue through the intent its
`related_intents` names.

A drive keeps every write out of the checkout (spc-2611251808377435 step 3;
itd-2611141610201875 decision 2), where the checkout has a remote named
origin; with none, no later move could judge a note, so it writes them as
above. Its front door sets the drain's
`RecordsOutside`, and each user-moment, trust-rule, stuck or closed hand-back
is written as one note under `~/.abcd.noindex/handbacks/<root-sha>/`, the
account's alone, carrying the issue, the kind, the reason and question, where
it came from, the record's judged blob and origin's commit, and routed home
(dcn-2612100722567241). A stuck or closed lane's note also carries the stage
the lane stopped at and its run, and its reason is the drive's own words for
the stop, the ones its end summary says (iss-2612092210544262). A move of
`abcd drain` made without a drive reads the store once it has its plan and
before it judges or opens anything, and takes in each note whose record the
checkout holds as origin's default branch does at the judged blob, folding it
into the issue's record and removing the note: a trust rule's question as the
marker above; a user moment's what to look at written as the issue's
`handed_back:` line, as above, never a marker and never a draft; a stuck or closed lane's
stage, refusal and the command that shows its run's log written as
`handed_back:`. That line is a record of what is needed, one line added to the
open issue with every other line kept, and no rule of the drain reads it
(iss-2612100701545475). The records commit a lane makes files a lane's own
findings and never takes a note in, so a person's drain is the one fold. Every
move that plans clears a note the ledger no longer needs, in one line. A note
is read as untrusted: a real directory of this account, a regular file within
a bound, named for an issue id of the right shape, of a kind a drive writes, a
stopped lane's naming its run, its texts masked; any other is left and named on
stderr. No note ever stops a move.

Every issue the rule itself hands back (by an intent it names, category,
severity, security, a decision-record marker, a ruling or a deferral) is flagged in the summary naming the rule. Every route is
in the summary, in text and in the machine-readable payload, with the record
change it made, so nothing is dropped silently.

### Held back for now

A person holds one issue, or every issue whose `found_at` path lies in a path
or contains it, back from the drain in progress, with a reason
(iss-2610090642385898): a peer's fix in flight in one package, or an issue a
person means to take themselves. The move adds the entry to the drain's skip
list in its state, beginning a drain when none is in progress (over an ended drain
whose list a drive keeps it changes that list and begins nothing), and every move
that takes up the eligible issues passes a held-back issue over before anything is pushed or asked over it,
naming it among the passed issues with the check `skipped`, the entry and its
reason. Several targets may be held back at once, all with the one reason; a
target already on the list takes the new reason; an entry can be taken off
again. The list is the drain's, not the ledger's: nothing is written onto the
issue, and the list clears when the drain ends, so a hold for now outlives the
drain it was given to only where a drive carries it on. A drain left with only held-back issues has
nothing eligible to take and ends, clearing the list, unless a drive goes on past
it, at the drain's own cap or, under an end time, on the empty ledger, when the next
drain the drive begins takes the list (`drainGoesOn`). The drive clears a list it
carries as it ends where its drain has ended; a drain still in progress at the
drive's end keeps the list until it ends (`clearKeptSkips`). A target that is neither
an issue id nor a clean repository-relative path, a hold without a reason or a
reason without a hold, and a list past sixty-four entries are refused with
nothing written.

### The summary's counts

Every move's summary totals the drain as it stands, in text and in the
machine-readable payload's `counts`: the lanes opened, by outcome (in progress,
handed back), and the pull requests they opened; the hand-backs routed, by
route (flagged for a decision record, flagged with a home, and an earlier
release's promotions); the
issues the rule flags; the host judgements taken; the eligible issues the move
passed over; and the spend. The spend is counted in agent runs, the unit the
budget check estimates a run in: each implementer's receipt the loop verified
across the drain's lanes (the implement stage's, each fix round's, a
hand-back's) and each validator's return it read a verdict from. It totals
neither tokens nor money, which only a routed runner's run can report. A lane whose run state cannot
be read is named in the spend, which is then a floor, rather than refusing the
summary. Whether a pull request merges is outside the drain's part, so it counts
the pull requests its lanes opened, not the ones merged; a drain that ends with every lane ended and
none in a pull request says so as a normal ending and exits 0, and one that
stops with a lane still in progress (an outage give-up) claims no such ending.

The summary also states the hand-backs per pull request the drain's lanes
opened (itd-2610301750162657), the measure of the load the agents hand back to
people: one line for each pull request, one with no hand-back included, with
its lane's issue, how many hand-backs that lane routed and their kinds, then
the hand-backs no pull request carries (the judgement's, a reservation's, a
field hand-back's, and a lane's that opened none). A hand-back belongs to the
lane on its issue that opened latest before it was routed, so an issue taken
up again is counted against each of its lanes in turn; a lane whose pull
request number is zero or below has no line, and two lanes that name one pull
request share its line. The drain's state file is unchanged by it: the count
is read from the lanes and hand-backs the state already keeps.

### The spot-check's record

Each move keeps the spot-check's record of what the drain decided with no
person involved (itd-2610301750162657): every hand-back the drain has routed,
and every judgement a routed model answered, each as a file of its own on this
checkout's local copy of the spot-check's branch, all of one move's records in
one commit. A judgement a person answered is not the automated facilitator's
and is not recorded. The write touches no working tree, index or HEAD and
reaches no network, and every worktree of the checkout shares the copy, so a
lane's worktree removed after its landing takes no record with it. A
hand-back's record names its issue, where it came from, its kind and route,
the rule it names, the drain's rule record, the reason, the lane's pull
request and run when it had them, the blob of the issue's record, and the
writer by holder id; a judgement's names the issue, the question, the answer,
the model, the rule record and the reason. Each file's name ends in a short
hash of its content, so two records that differ in anything are two files, and
a record counts as kept only when the local copy holds a file of its name with
that content. Each commit of the copy names abcd's fixed identity as its
author and committer, with its dates in UTC. The local copy is a ref of the
repository outside its branches and tags, so a push of branches or tags leaves
it behind, and a mirror push, which sends every ref, carries the records with
it.

Free text is cleaned before it is kept, by one rule that reads nothing of the
machine or the account. The text holds no backslash and no tilde, and a word
that holds a slash is kept only when all three hold: it begins with an ASCII
letter or digit; every slash has an ASCII letter or digit right before it;
and every character of it is an ASCII letter, a digit, a dot, an underscore,
a dash or a slash. Any other word holding a slash is replaced whole by one
fixed placeholder. So a bare repository-relative path made only of letters,
digits, dots, underscores, dashes and slashes stays, and every other word
holding a slash goes: an absolute or home-relative path, an address such as
a file or web address, an option or a name written straight against a path,
a path in quotes, brackets or backticks, a path with a line number or
punctuation written against it, and a path that begins with a dot. A path
under a top-level folder whose name begins with a dot (a workflow file under
`.github`, a record under `.abcd`) reads as the placeholder in every text a
record keeps, a hand-back's reason and a merge-gate reason included; the
gate's mode is kept in a field of its own. Control and invisible characters
separate words and are removed. A text over its bound is cut between words:
the word the cut falls in goes whole and the cut is marked by a word of its
own, so a text cleaned twice reads the same as one cleaned once, and a text
whose first word does not fit (one very long word, or a script written without
spaces) is kept as the mark alone. A record read back is checked with the same rule, so two readers agree on what the copy
holds.

The records are rebuilt from the drain's state at every move, and only those
the copy does not yet hold are written, so a record one move could not write
is tried again by a later one. A write that fails never fails, holds or changes
the move: the move goes on as it would, and its `next` says how many records
it tried to write and could not, and why. A record the store cannot keep at all
(a hand-back with no time, an id outside the store's form) is counted apart, in
a number that stays the same from move to move while the state holds it. Each
write is bounded in time; a git command its deadline cuts off is told to stop
in a way that lets git remove its lock, and is killed shortly after. A write
whose git was cut off is counted as written when the copy, read back within a
short bound, points at the commit the write made; when that read fails, runs
out, or finds the copy moved on, the write is counted as failed. A record such
a write did keep stays on the copy and the next write finds it kept, so it is
neither lost nor written twice. A lock git leaves behind is named in the
failure and never removed.

A lane's landing whose merge gate decides in auto mode over a pull request
whose author can write to the repository, with no person's approval counted,
records that decision on the same copy, made from the gate's answer alone: the
site, the pull request and its head, whether it armed, the method, the reason,
whether it rests on an answer the gate could not read, and the three facts the
gate set as it decided, by which the record is chosen: the mode, whether the
author can write, and whether an approval counted. It is kept once for each
head and answer however often the gate is asked again, since whether this
checkout holds a record is read from what this checkout wrote alone. A
decision that waits for a person, or that a person's approval decided, is not
recorded. A record of the gate that cannot be written is not written: the
decision stands as the gate gave it, its reason says the record was not
written, and nothing asks an armed gate again to write it. A checkout with no
remote named origin keeps no record.

## The trust boundary

The eligibility record is a file the drained repository authors, and it decides
what an unattended agent may change there. The threat is a contributor's pull
request that loosens it, for instance adding `major` or `drain_security: take`,
so that a later drain takes issues a person would have decided. What guards it:

- The record is committed history in the decision store, reviewed like code, and
  a change to it is a change to a decision record, which a reviewer reads as a
  trust change.
- A loosening is loud: the dry run, its stderr and the start name every floor
  the record loosens, so a loosened rule is never applied unseen.
- abcd's own repository keeps the strict baseline, and a test fails when its
  record loosens anything or stops being the record the invariant cites.
- The reader never falls back: a missing, partial, ambiguous or malformed record
  refuses. A record stating any frontmatter key twice is malformed, because the
  line scanner keeps the first value and a YAML reader the last, so
  `status: accepted` then `status: superseded` would read as two decisions; so
  is a record whose frontmatter `id` disagrees with the id its file name gives
  it, which would put another record's name on its rule.
- The store is read inside the checkout and each record through the capped
  trust-boundary reader, so a store that is a symlink or sits below one,
  wherever it points, a record that is a symlink at all, and a record past the
  ledger's size cap are refused rather than followed or read whole. The store
  and its records are held to one rule: the decision record is the one
  committed at its own path, and one reached through a link, even a link inside
  the checkout, is not it.
- The host's judgement is read as untrusted input: only from the answer's
  path the drain named, as a regular file within 64 KiB through the capped
  trust-boundary reader, strictly decoded (no unknown or repeated field), and
  bound to the issue and the digest of the remedy the request showed; a
  refused value is described, never echoed, and the reason it carries is
  capped and sanitised. Whatever it says, it can only hand an issue back.
- A lane's hand-back is the implementer's word, read as untrusted input: its
  kind is one of the four the loop routes, its reason, and its home where the kind needs one, are present,
  capped and sanitised, and a hand-back beside a resolution is refused. The
  loop discards only the worktree it made at the lane's path on the lane's own
  branch, and deletes the branch only at the tip it saved.
- The three person-owed hand-backs, a decision-record marker, a remedy waiting on a ruling and a live
  deferral, hold whatever the record says, and so does a deferral whose
  liveness the checkout cannot read: no release tag, a tag newer than the
  checkout's own, or a value that is not a release tag.

## Approval prompts while it runs

A drain is unattended, as a build is, so while one has not stopped and its
state was written within the reservation lease, the host's approval prompts
for shell commands in its checkout and in the lanes the host runs are refused rather than shown,
on the terms [`34-build.md`](34-build.md#approval-prompts-while-it-runs) sets
out (iss-2610171110154902). A lane handed back does not end it, since the
drain routes the hand-back and goes on unattended; refusal stops when the
drain stops or after two hours with no activity. The move that begins a drain
says so once, on stderr.

## A session off a profile

A drive's moves print no such line: it starts from a plain terminal, not from a session
of the person's (dcn-2611050931219213). Otherwise:

While the away mode holds, every move of a drain warns off a profile after the
move, on the terms [`26-mode.md`](26-mode.md#a-session-off-a-profile) sets out
(dcn-2611041550129278): its summary in one short line with the command that
starts a session on a profile beneath, and the full text and the
machine-readable payload with the whole line on stderr. A safety notice is
shortened in the summary, never dropped. Every move, rather than the first as with the approval
prompts' notice, because a later move may be another session's. In the managed
mode and on a dry run nothing prints.

## What it refuses

The dry run and the bare verb both refuse, exit 2 with nothing written, when
the repository holds no accepted record of the rule, naming how to add one
(the setup verb's offer, or the four fields on an accepted record); when a record
names the fields but is proposed or superseded, the refusal names it. They
refuse a malformed record, naming the record and the field, two accepted
records, naming both, and a store or record that cannot be read safely. The run
also refuses a checkout without the local tier, a cap that is not a whole
number, a cap other than the one a drain in progress began with, and a
drain state it cannot read as its own; another drain moving in the checkout is
a contention (exit 3). A bare move run by an agent's session in a repository's
main checkout, or by anyone in one two or more live sessions started in, backs
off with exit 3 before it reads or writes anything, since the notes it takes in
become handed_back: lines and marked issues there (iss-2612111035265445); a drive,
which a person types, is not judged by it. Where git ignores the open or the
resolved issues, both are refused at their start instead, with exit 2, whoever
runs them and wherever they stand, since no lane's record would reach a commit:
nothing is started or reserved, and the only way out named is the release of a
reservation ([`06-capture.md`](06-capture.md)). A drain already going is refused
the same way, and a practice run is not. It refuses a judgement's answer when
the drain awaits none, when it is given at another path than the one the request
names, when it cannot be read or is not exactly the request's shape, and when
the remedy it judges has been rewritten since; each refusal writes nothing. It
refuses a skip target that is neither an issue id nor a clean
repository-relative path, a hold without its reason, a reason without a hold,
and a skip list past its cap, each writing nothing. The dry run refuses the
run's own flags. A run that opens nothing or merges nothing exits 0 and says
why. A checkout that cannot be resolved, or a ledger holding one id in two
status folders, is refused as every capture verb refuses it.

## Where this sits

- The intent and its decisions: itd-82; the design record:
  spc-2609212015054359, closed having delivered the decision-record marker and
  the issues its plan names.
- The lane it hands issues to: itd-2609201916151817 decision 10,
  [`34-build.md`](34-build.md) and [`27-implement.md`](27-implement.md).
- The field it reads is written by capture: [`06-capture.md`](06-capture.md).
- The plugin surface: `commands/drain.md`.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd drain`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--accessible` | string |
| `--after-update` (hidden) | string |
| `--drain-number` (hidden) | int |
| `--drive` | bool |
| `--drive-counts` (hidden) | string |
| `--drive-review-set` (hidden) | string |
| `--dry-run` | bool |
| `--fix-rounds` | string |
| `--full` | bool |
| `--in-work` | int |
| `--judgement` | string |
| `--list` | bool |
| `--max` | int |
| `--no-self-update` | bool |
| `--opened` (hidden) | int |
| `--pace` | string |
| `--profile` | string |
| `--reason` | string |
| `--show` | string |
| `--skip` | stringArray |
| `--sub-agents` | string |
| `--take-over` | bool |
| `--unskip` | stringArray |
| `--until` | string |
| `--update-refused` (hidden) | stringArray |
| `--yes` | bool |

<!-- surface-appendix:end -->
