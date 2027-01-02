# `/abcd:build` — Take One Intent From READY Towards Delivered

`/abcd:build` is the verb a person types to have abcd build one intent with
nobody holding the run in their head (itd-2609201916151817,
spc-2609202134338445). It starts the implement loop: a loop over a state file,
not a model, where every invocation reads the state, does at most one stage,
writes the state and exits. `build` is the person's word and `implement` is the
machinery's (decision 8): the stages after the start are driven through the
[`/abcd:implement`](27-implement.md) family.

This chapter describes the part of the loop that ships: the checks, the pace
(itd-2609201925079472, spc-2609202134341288), the state file, the step
interface a host session drives with its window clock, the lane's five stages
(its worktree, its brief, the implementer's receipt, the validators and the
landing), the run record read back at the end with the run's transcripts, and
the auto-plan, a draft's planning run with nobody present (step 11).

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
| `next` | — | shipped |

The status cell records that the sub-verb is in the command tree, not that its
intent is delivered: the pick is made once per invocation by default, and a
series (a run count above one, or a run until no candidate is left) continues under the pace rule
(criterion 5); a lane handed back names the pick falsified in the run record
(criterion 6) ([The pick](#the-pick)).

## The checks

No run is created until every check passes, and each is a read (criteria 1 and 2):

- **key** — the record is an intent, or an issue id by shape (the issue key,
  decision 10). An issue takes two of these checks and no others, beside the budget check every start runs last: the repository's own
  drain rule takes it (`eligible`), read as the drain reads it ([`35-drain.md`](35-drain.md)),
  and no peer holds it out of `open/` or claims it (`peers`). One hand-back is let
  through: an issue the drain hands back as `promoted`, linked to an intent, that no other rule would hand back is
  taken by a person's own build, the row naming the intent. Its run has one lane, whose
  brief is the issue with its remedy as the work.
- **ready** — the implement-readiness gate the intent verb reports: planned,
  criteria written, the spec linked both ways and written past its stub. Its
  advisory rows stay advisory. A spec is held by its own `blocked_by` or by
  an open item under its `## Open Questions` or a sub-heading of it (named by
  its text) (iss-2611101318042398). A spec that says it is not ready in prose
  fails this check too, as a filter for that mistake, on exactly these forms:
  "Not READY" or "NOT READY", READY in capitals, at a line's or a table cell's
  start (after any blockquote, heading `#`, list marker, task box `[ ]`,
  emphasis or opening bracket), after a ".", "!", "?", ":" or ";" and a
  space, after a dash with a space on each side, after an opening bracket, or
  with a line break between the two words; a bold "Open:" label
  (`**Open:**`, `**Open**:`, `__Open:__`, or the same with "question(s)",
  "point(s)" or "design question(s)" after the word, in any letter case) on
  any line but the one an open question's item opens on, a paragraph or a
  table row under `## Open Questions` included; a fence or HTML comment that
  never closes; and fences or comments whose extent turns on the layout around
  them, such as a fence indented four columns or more, or a line inside a list
  item's fence nearer the margin than the item's text (each named by its line,
  and the text from there on is read). Lower-case "not READY", "Not ready",
  and the phrase elsewhere in a sentence are not matched. The frontmatter,
  inline code spans that open and close on one line, fenced blocks (one at
  up to three columns under a list item included) and HTML comments are not
  read; an indented code block is read. A comment opener inside a one-line
  code span opens no comment, and a backtick behind an odd run of backslashes
  opens no span. A line that leaves a backtick run with no closer of its
  length later on that line may pair it, on the page, with a backtick on a
  line below, so on the lines below it, to the next blank line (a line of
  nothing but spaces and tabs), inside a fence or comment as well as outside,
  the reader blanks no span, and it reads a span over a line break as prose;
  the run's own line keeps its spans. On those lines a comment opener that is
  the first thing on its line, at up to three columns, opens a comment
  whatever the lines above leave open. Any other opener there, or after the
  run on its own line, has its comment read as text when it closes on its
  line, and when it does not, the line is named and the text from there on is
  read; on the lines below the run, a comment opener quoted in a one-line code
  span with no closer after it on its line has its line named the same way. So
  a phrase quoted rather than said goes in an inline code span that opens and
  closes on one line. The reader pairs a backtick inside an HTML tag, an autolink, an inline
  link's destination or title, or a processing instruction, declaration or
  CDATA section in the middle of a line, as if it stood in text; opens a
  comment at an opener inside a tag's attribute; reads a one-line comment
  whose text holds two hyphens as a comment; blanks a one-line span or comment
  inside an indented code block or an HTML block and a span over a table
  cell's `|`; takes a backslash before a backtick inside an indented code
  block, an HTML block or a tag, where the page shows the backslash, as making
  the backtick literal; and does not end a line at a carriage return alone. A closed spec, and a record in `shipped/`,
  `superseded/` or `disciplines/`, is not judged.
- **open questions** — no open question under the record's `## Open Questions`
  or a sub-heading of it. The reader fails closed and knows the record's two settled markers: a section
  that opens with an italic `_All resolved …_` line (or `_All four resolved …_`)
  is settled whole, and an item explicitly marked resolved or deferred — a bold
  span opening with the word (`**Resolved — …**`, `**Deferred**`, `**explicitly
  deferred**`, `**explicit deferral**`) or the word as a label (`resolved:`,
  `Deferred:`) opening a line of the item (a nested sub-bullet included),
  after a closing bold (with or without a colon after it) or after a dash — is
  not a question; the same word and colon mid-sentence are prose.
  Every other list item is a question whatever it says: one led `**Open`, one
  that only points to another record, and one that merely mentions deferral
  all count (the 2026-09-25 decision [dcn-2609250000000028](../../../work/decisions/dcn-2609250000000028-the-build-s-open-question-check-reads.md), and its
  2026-09-28 correction [dcn-2609280000000008](../../../work/decisions/dcn-2609280000000008-correction-to-the-2026-09-25-entry-on.md)).
  The record's text must read whole: a fence or HTML comment that never
  closes, or fences or comments whose extent turns on the layout around them,
  fails this check too (named by its line); record-lint's `intent_layout`
  rule names the same lines in a draft or planned intent, at warn, where they
  are written (an intent over the intent store's size cap is refused for its
  size before its layout is read, and the rule still names its lines, up to record-lint's own file cap). Only an ATX heading (`#`) opens
  or ends the section; a setext or HTML heading does not. The reader reads
  ATX headings, fences, HTML comments and inline code spans that open and
  close on one line, below a backtick run a line leaves open as the spec
  body check does; any other raw HTML block is read as ordinary text, line
  by line.
- **claim sections** — the mechanism prompt is answered or the section absent,
  and the scope conditions are recorded. The readiness gate reports both as
  advisory; a run is where they bind, because an autonomous lane has nobody to
  ask what the record meant.
- **hold** — the record carries no `held:`, well formed or not
  (iss-2609200830076665).
- **reported_in** — the record's `reported_in:` is not one the address rule
  refuses; the row is listed only where it fails (dcn-2612251330480581).
- **blocked** — nothing the record, or its open spec, names in `blocked_by`
  is unsettled (an edge the spec names is reported with the spec's id): an
  intent in `shipped/` or `disciplines/` is settled (ruling CF2 of 2026-09-30:
  a discipline is a standing rule, not work that ships), and an intent anywhere
  else, or one this checkout's store does not hold, blocks it
  (itd-2609211116005482). A blocker in `superseded/` is followed along its
  `superseded_by` to the record that replaced it, transitively, and the record
  waits on that replacement: it blocks exactly when the last record of the
  chain is unsettled (ruling BZ2 of 2026-09-29). A chain ending at a decision
  (`adr-N`) is settled when that ADR's status is `accepted` (ruling CF1 of
  2026-09-30), read through the record-id resolver both ADR id vintages route
  by; a decision in any other status, or one this checkout does not hold,
  blocks. A chain that loops, names an intent this checkout does not hold, or
  stops at a superseded record naming no successor blocks too. A refusal names
  the chain; a settled chain is named in the passing row.
- **steps** — the open spec's `## Steps`, read through the spec store's own
  reader, parses and leaves at least one step unlanded. A spec listing no steps
  is one step, the whole spec.
- **kept decisions** (`kept_decisions`) — neither the intent's body nor its
  open spec's cites, as in force, a decision the person's review answered keep
  (iss-2612162232239900): the plan leaned on a change the person declined, so
  it owes rework first. A mention is reconciled when it is written
  `<dcn-id> (kept)`; the refusal names each kept decision, the criteria that
  cite it by number and any other section by its heading. The readiness gate
  reports the same row, so the record is NOT READY until it is reworked.
- **peers** — no peer holds the intent: no sibling worktree or local branch
  holds it in a bucket other than this checkout's (a lane that shipped or
  re-drafted it), read through the peer listing, and no session other than the
  one the build is started for holds a live claim on it in the shared run
  state. A copy in the same bucket is not a
  holding: every branch cut from the default branch carries one. Nor is a copy
  the peer has not changed since its merge-base with this checkout, the same
  file with the same contents as in that merge-base's tree (in every one, when
  a criss-cross history gives several): a branch cut before the intent left
  drafts/ holds this checkout's older copy, not the intent
  (iss-2610222008081888). The peer is measured against this checkout's HEAD,
  not the default branch, so a branch cut after the default branch shipped an
  intent this checkout, being behind, still holds as planned is a holding. A
  worktree is compared off its disk, against the merge-bases of its HEAD, so an
  uncommitted move or edit is a change. A local branch no worktree has checked
  out, a backup or a paused branch, is no holding (iss-2611090125008163): no
  checkout has work in progress on it, so the check passes and its row names
  the branch and the bucket it holds the intent in. Checked out is as git
  counts it: the branch of a worktree that is gone or that git will not answer
  for is still a holding, and so is the branch a rebase or a bisect stopped in
  a worktree started from, though git lists that worktree detached. The peer listing
  still shows such a branch. A copy that cannot be compared (an
  unborn HEAD here, no merge-base, an unreadable file) counts as a holding. The
  check
  fails closed on what it cannot see into, on both sides: a peer the listing
  names and cannot read (git or the filesystem will not answer for it, or its
  ledger holds one id in two folders) and an unreadable claim file each count
  as a holding, naming why. A peer of another repository, or one holding no
  records at the committed layout, holds nothing of this checkout's and does
  not count. For an intent, a reservation on `origin` another copy holds is a
  holding too (itd-2609091034175565): another person's live one, or an
  unreadable one within its hold, named with its holder, its expiry and the
  view's age, and this person's own from another computer, named as theirs.
  The reservations are read as this checkout last fetched them
  (`claim.View`), from disk alone, so the check makes no network act; this
  copy's own reservation is never a holding, and a view that cannot be read
  fails closed. The pick excludes such an intent at `peers` with that
  reason, and the board's next-up head passes over it, through the same check.
  An issue key's peers row does not read them: its run's reservation, fetched
  afresh at the start, judges it.

A build started for a named session, one joined to the shared run, claims its intent in the shared run state when it creates the run, with
the run id as the lane and the longest lease a claim takes, so a build of the
same intent from any other checkout of the repository — another worktree or a
second clone on the machine — meets the claim at its peers check before this
run's lane has moved or claimed anything (iss-2609252050506863). The session's
own claim on the intent is its own, not a peer's. A session the shared run does
not hold is refused at the `claim` stage before anything is created; a claim
refused under the lock leaves no run behind; a run whose state cannot be written
releases the claim it took. A build started without a session holds no claim
and says so, in the text and as a null `claim` in the JSON: until its lane
shows, another checkout cannot see it.

A refusal names the check, the reason and the remedy, carries every check's row,
and writes nothing. A peer's holding is contention rather than a fault in the
record.

**The reservation across people** (itd-2609091034175565, spc-2610031753359849
step 13). The claim above keeps one person's sessions in one copy apart; the
reservation keeps people, and one person's computers, apart. In a checkout
with a remote named `origin`, a run reserves its key there once its checks and
its budget check pass and before the run is created, through
`internal/core/claim`, as `abcd reserve` does: for an intent, with the
packages of the step it opens next alone, the `- packages:` line of the first
step with no `- landed:` line (iss-2611201418535169), or, for a resume, of the
steps still to build its lanes are open on, so a package only a landed step
touched (iss-2611181755106054), or only a later step touches, holds no one
off, and with the spec's `## Footprint` `- packages:` line when the steps
cannot say: the spec lists no steps, its steps section cannot be read, that
step names no packages, or an entry on its line names no path; each entry read as written when that names
something in the tree and otherwise as its path alone (a trailing
parenthetical note set off by a space dropped, a comma inside one not
splitting the entry), and cleaned of a trailing slash; for an issue, with the
path its `found_at` names. The reservation names exactly
those paths, so a file named there is reserved as
that file, and one reservation holds them for every step the run builds. The
reservation widens as each later step's lane opens: before the lane's
worktree is made, the loop reserves that step's own packages (the
`## Footprint` line when the step cannot say) beside what the reservation
holds, keeping its term, judged for overlap and against the cap like any
reservation, and another's live hold on one of them holds that step back
alone, a wait until that hold ends, with no worktree made for it: the step
moves the run's other lanes, or opens a later step's lane in its place, and
is contention only when nothing else moved. Once a step lands, the run's next
renewal narrows the reservation to what the steps still in flight need, their
packages, the paths their lanes widened to, the files their lanes' branches
changed and the spec each landing marks (dcn-2611201503122480), so a package
only a landed step touched holds no one off and two runs whose step orders
cross never each hold what the other waits for. Narrowing waits only while a
lane has been handed an implementer or a fix round and has not reached its
landing with nothing pending, since its branch shows its edits only once its
receipt commits them; a lane still at its worktree or brief holds nothing
back. A resume never takes back a path the narrowing gave up, and while a lane
is mid-edit it keeps what the reservation still names. A resumed run whose every step has since landed reserves the
packages of the steps it built, never wider than its start. A path naming a directory git tracks is
reserved as it stands, and the start warns of it as the reserve verb does,
naming the directory and its tracked files (`reservation_warnings`, a warning
on stderr in the text form; iss-2610230016544142). A spec whose
steps cannot say and whose `## Footprint` names no packages, or an issue with
no such path, is refused at the `reservation` stage, starting nothing (C35),
and so is a spec whose `## Footprint` packages entry, read because the steps
cannot say, is still prose once its note is dropped, holding a space and
naming nothing in the tree, the refusal naming the spec and the entry
(iss-2610241549334990);
another's hold, a person's or this person's other copy's, is contention at the
same stage; a take-over asked for passes
through, moving this person's own live reservation from another copy and never
another person's, and the peers check then does not count that copy as a holder. The
run's state records the reservation (`reserved_at`) and its record names it;
a run that is then not created releases a reservation it made fresh. A
resumed start reserves too, with its record's footprint: it renews this
copy's own while the reservation's footprint covers every path the spec names, and
reserves it again, judged for overlap, once the spec has widened it; either
way it keeps the reservation's term, so a resume never cuts the day the land
fence gave a waiting pull request. It reserves anew one a release released
or a run started before reservations never took, recording it in the run's
state; a run handed back reserves nothing. A run's reservation follows
what its lanes change, an intent run's as an issue run's (iss-2611110638266241,
iss-2611101316537446): once the implementer hands its receipt back, the loop
reserves every path the lane's branch changes beyond the footprint it holds,
the `found_at` or the spec's packages, before it judges the receipt, the run's
own records each by its own name, and again before each step at the
lane's validators and before its landing's push, judged for overlap and
against the cap, and another copy's live hold on one is a wait until that hold
ends (the implement verb's page). A release asked of the
verb pushes the tombstone over this copy's reservation on the key and changes
nothing in the run's state (C36); the run's next step meets it at the land fence. A run whose
issue lane is handed back releases its reservation as the step hands it back,
whoever started the run (iss-2610142247197128). In a checkout with no remote
named `origin` nothing is reserved. The pick starts the same run, so the
picked intent is reserved the same way.

## The pick

The pick sub-verb chooses the intent instead of taking one named
(itd-2609211116005482, spc-2609212015048113). Its candidates are the planned
intents that pass every check above, judged by the same function, less one
this checkout already has a run in progress for, and, in a checkout with a
remote named `origin`, less one whose spec's `## Footprint` names no packages
to reserve it with, or names one by prose (the check `footprint`), and less
one whose footprint shares a path with another copy's live reservation of
another record as this checkout last fetched them (the check `overlap`,
iss-2611182334466021), since its start would be refused
at the reservation. The footprint is the one the start reserves with, that
of the step it opens next or the packages line, and the overlap is the
reservation act's own rule (`claim.Snapshot.Contention`), so an expired or
released hold, and this copy's own, exclude nothing. This copy's own is one
it made under a holder the reader owns, the test the act's own judgement
makes: one this copy made under a holder id the reader no longer holds (a home
emptied, so the id was minted again) excludes like another copy's, since the
start backs off over it (iss-2611190011141331). The reason names the
path the hold shares (or the intent itself, where the hold is on it), the
record holding it, its holder and the hold's expiry, and the pick
moves to the next candidate. The board's next-up head passes over such an
intent too, and over one excluded at `footprint`. A hold that reached `origin` after the last fetch still refuses
the picked intent's start, which fetches, and that refusal names the intent
picked. A planned intent a check excludes is named with the first
check that excluded it. Each candidate is
scored from its record, three parts of 0 to 100 at equal weight (decision 7,
the bundled default): criteria clarity (the share of its acceptance criteria
with all three Given-When-Then clauses), a test path (its spec's `## Footprint`
section names tests) and the expected footprint (100 divided by the packages
that section names). In a checkout without `origin`, a spec with no footprint
scores zero on both and the reason says so (with `origin` it is excluded at
`footprint` before it is scored); the planning verb mints every spec with the section empty. The
readiest is taken and the oldest among equals (decision 2); `intent.PickLess`
is the order's one statement.

The pick starts the run `abcd build <itd-N>` starts for that intent, with the
pick in the state file (schema version 3 added it). The reason is computed, never
composed (decision 5): one `pursued:` grounds entry whose text opens `picked by
run <run-id> on <date>`, then every candidate with its score, the rule, the
runner-up and why it lost, and the falsifier. The first lane's worktree stage
appends it to the intent in the lane's own worktree, through the intent store's
grounds writer and lock, and commits that one file as the lane branch's first
commit (decision 6), under the configured git identity, in the isolated
environment less the global-config neutralisers, with the repository's hooks
and commit signing run as on the person's own commit, so a hook that refuses
the commit refuses the stage. Its message is
computed too, so it ends with the abcd label, `Assisted-by: abcd:<version>`,
naming the binary's release version or `dev` for a build with none: abcd
composed the text from record facts, so neither a model's trailer nor the
human-only `None` would be true of it. A worktree stage run
again adopts a commit already on the branch only when it is that commit byte
for byte: the pick's subject, the picked intent's record the one path changed,
and that record the base's with the one entry appended. The lane records the
commit as `pick_sha`, and the receipt verifier refuses a receipt naming it (it
is not the implementer's work) and a receipt over a branch that no longer
carries it, since a rebase or an amend that drops it drops the reason. The
readiness gate's grounds row skips a run-marked entry when it names the most
recent conjecture, so the person's entry stays the one it reports.

One pick per invocation by default. A run count above one, and a run until no
candidate is left, begin a series kept beside the run state, in
`.abcd/.work.local/run/next.json`, that continues under the pace rule
(criterion 5), one move per invocation. Refused by name are a count below one
(an explicit count of zero included, which names no run count), both flags
together, a count or pace other than the one a series began with, and a pick
whose intent already has a run in progress. A lane handed back after
its fix rounds names the pick falsified in the run record (criterion 6), and the
intent's grounds entry is left as written.

## The pace

A run is paced without being told: a working window, a pause after it, a
ceiling on the run's lanes and validators alive at once, and the fix rounds a
lane may take before its cap is judged (ruling DR1, 2026-09-29: a per-run value
set beside the pace, default 3, raised to 5 by the product thinker's ruling of 2 December
2026). The four numbers are
resolved once, when a new run is created, through the one layered configuration
reader (`internal/core/layered`), each key on its own, highest layer first:
the build's own pace, sub-agent and fix-round flags, the pace written as
`<work-minutes>/<pause-minutes>`; `pace.work_minutes`, `pace.pause_minutes`, `pace.sub_agents` and
`pace.fix_rounds` in the
repository's `.abcd/config.json`; the same keys in `~/.abcd.noindex/config.json`; and
the bundled default, 120 minutes of work, no pause, 2 sub-agents and 5 fix
rounds (decision 5, the pause removed by the ruling of 2026-10-10, and ruling DR1 as the ruling of 2 December 2026 raised it), held in one set of constants. The files are read through the
reader's guards (a regular file inside the checkout; on the machine, one the
caller owns and nobody else can write), and the reader claims the `pace`
namespace, so a key under it the loop does not read is refused rather than
ignored.

The resolved pace is written into the run's state with each number's layer
(`flag`, `repo`, `machine` or `bundled`) and origin (the flag as typed, or the
file), the build's result carries it, and the run record's `pace` line names
it. A later invocation honours the pace the run started on, whatever the files
say by then; starting again with a flag naming another pace is refused, and one
naming the same pace resumes.

A malformed pace or ceiling is refused at the `pace` stage naming the value and
the accepted form, and nothing is written (criterion 9): the pace flag is two
runs of digits around one slash, the work window 1 to 10080 minutes and the pause 0
to 10080, the ceiling a whole number from 1 to 64, and the fix rounds a whole
number from 0 to 64 (0 hands a lane back on its first round that does not
pass); a configured value is
held to the same ranges, and one that does not decode as a whole number (a
string, a fraction, a null) is refused naming its file. A week bounds the
minutes so the window arithmetic stays far inside the clock's range and a typed
extra digit is refused rather than run. A pause of 0 minutes is a run that does
not pause.

The ceiling binds (criterion 6, ruling DR6): the loop counts the agents out
from the state, implementers and validators together, and starts nothing above
the ceiling. The budget check (criterion 7) runs last of the start's checks:
each runner a role is routed to is asked its remaining quota and the run's
estimate is compared with it, an estimate over the quota is refused at the
`budget` check, and a runner that reports none (the host included) is named and
the check skipped out loud. The rate-limit checkpoint (criterion 8) ends the
window early on a runner's rate-limit response: `next_eligible_at` is written,
the lane's uncommitted work and partial receipt are saved aside and never built
on, every other lane is checkpointed at its head, and the first call after the
pause hands the same work to a fresh agent.

## The state file

A run lives in the checkout's local tier, one directory per run:

```text
.abcd/.work.local/run/<run-id>/state.json   the run
.abcd/.work.local/run/.lock                 the advisory lock every mutation takes
```

The run id is minted through the record-id seam, so two checkouts starting runs
in one second draw distinct ids. The tier itself is never created: only a
repository abcd manages has one, so a run is managed-only by construction. Each
run directory is created one level at a time and proved real, the state file is
replaced atomically inside an `os.Root`, and the reader decodes strictly,
refusing an unknown field, a schema version it does not know, or a file stored
under a run id it does not name. The state is schema version 38. Version 38
let a reviewer's place be Codex's (itd-2612090324132384): the `codex` mark on a
validator's `connected`, `not_before`, the time Codex is started on a waiting
place again, the `profile` that wait is for and `waiting_since`, when it began;
`stale_at`, when a sent one with no answer goes to the host;
and a fallback receipt's `place`, the return path of the one review Codex did
not make. A file of version 37 reads as a run that gave no place to Codex and is
written back at version 38; one of version 37 or lower carrying any of them is
refused, naming it. A Codex place's `status` is `waiting` (not sent:
due, or held back until `not_before` by a used-up allowance or a failed
sign-in), `sent` (marked before Codex is started; a later step records the answer
kept beside the return, and with none, once no launch could still answer, gives
the place to the host), `filed` (the verdict is recorded on the place) or `host`
(the host's reviewer has it, with `why` and, for an answer that was no review,
`kept`); `held` is the connected model's alone. A step's result carries
`waiting_until`, the time to look again, while a connected review of the run
waits, or a Codex review waits and nothing else in the run can be done; a held
review gives none. That time is never further off than a quarter of the
reservation's lease, so a session that follows it keeps the lane's hold; a
Codex place keeps its own time in `not_before`, and the step's text names it
where it is later. Version 37
let a reviewer's place be the connected model's (itd-2612241131523235): a
validator's `connected`, its provider, model, status and reason, when its
request was marked as out, the public key that request's reply is signed under,
where the reply is kept and that file's digest, and where an answer that was no
review is kept; a file of version 36 reads as a run that gave no place to a
connected model, and one of version 36 or lower carrying it is refused. Version 36
let a landing keep the merge-queue watch's mark of an `UNMERGEABLE` entry
(iss-2612250957397912): a landing's `queue_stuck`; a file of version 35 reads
as a run whose landings marked nothing, and one of version 35 or lower carrying
it is refused. Version 35
let a landing be a pull request opened outside the loop and adopted as the
lane's (iss-2610261739363732): a landing's `adopted_from`, the adopted pull request's head branch; a file of version 34
reads as a run whose landings adopted nothing, and one of version 34 or lower
carrying it is refused. Version 34
let a landing open a fix round over a preflight that failed at its head
(iss-2612090850190295): a landing's `preflight_failed` and a sync's
`preflight_log`; a file of version 33 reads as a run whose landings noted no
preflight failure, and one of version 33 or lower carrying either is refused.
Version 33
kept what an audit judged unmeetable as written (itd-50, criterion 2): an
audit's and a hand-back's `unmeetable`; a file of version 32 reads as a run
whose audits judged nothing unmeetable, and one of version 32 or lower carrying
either is refused. Version 32
let the merge queue's watch arm again a pull request the queue removed
(itd-2611141610201875): a landing's `rearms`, `rearmed_removal`, and
`armed_at`; a file of version 31 reads as a run that re-armed nothing, and one
of version 31 or lower carrying any of them is refused. Version 31
kept the digest of each validator's return as the loop read it when it recorded
the verdict, and every return the landing reads again (the audit's verdict at
the close, the reviewers' returns its review receipts record) is held to that
digest: a file of version 30 reads as the current version, its verdicts'
returns read as they stand, and one of version 30 or lower carrying a digest is
refused. Version 30 let an issue run carry member issues beside its lead: a file
of version 29 reads as a run with no members, and one of version 29 or lower
carrying a member is refused. Version 29
kept each location a round's judge struck, with its reason, on the judge
(iss-2611182238519860), so a finished run keeps a strike's reason once the
next round drops the struck round's findings: a file of version 28 reads as
the current version, each ruled judge taking its strikes from its round's
findings where those are still kept and keeping its count alone where they
were dropped, and one of version 28 or lower carrying a judge's strikes is
refused. Version 28
added the review judge's ruling (itd-2610240922461281): a round's judge, with
the roles it ruled on, its brief and return, whether it ruled and why it was
not launched, and a finding's `struck` status with the judge's reason. A file
of version 27 reads as a run no judge ruled on, and one of version 27 or lower
carrying a judge, a strike or a reason is refused. Version 27
added the models that wrote and reviewed each lane (itd-2610301750162657): a
reviewer's writers' models, the model it was asked for and the one its return
named, and a mark for a reviewer an earlier version handed out with none of
them; the review set's whole class map and the classes the runners could not
launch; the model a receipt named before the landing replaced it; and each
model a runner was started on for a role that writes into a lane. A file of
version 26 reads as a run whose reviewers were dispatched before the
comparison, and one of version 26 or lower carrying any of them is refused.
Version 26 added the run's `admitted`, the rule its lanes were admitted under, which each
records commit carries as its `Admitted-by:` trailer (itd-2610301850454860): a
file of version 25 or lower reads as a run that recorded none, and one carrying
it is refused. Version 25
renamed the stored model classes for what each is for (itd-2611101419006280):
a stored class label is one of `research`, `top`, `default` and `small`, where
earlier versions stored `top`, `middle`, `below` and `smallest` for the same
classes; a stored judge carries its `status`, `waiting` or `active`, fixed when
the run starts; and each class, await and validator carries its `effort`. A
file of version 24 or lower is migrated on read, each label taking its new name
and each reviewer keeping its model, and one carrying a label outside the old
four, a judge's status or an effort is refused. Version 24 kept each
reviewer's located findings (itd-2610240922461281): a validator's `located`
count and its `findings`, each a file and line with the fix report's `status`
and the round's reviewers citing it (`cited_by`). Version 23 added a landing's
`spec_settled`, set when the first step took an uncommitted change to the lane's
own spec record, which its records commit carries; version 22 the run's
`profile`, the profile a drive runs the run on; and version 21 a round's
`resolves_shown` and a landing's `gate_unread_since`, what the round was shown
and how long a gate went unread. Version 20 keyed a validation round by reviewer (a validator's `reviewer`, `class`, `model` and `model_status`, an await's `reviewer`, `class` and `model`, and a round's `comparisons`), version 19 added a fallback receipt's `spent`, version 18 an await's `paused` and `running`, and version 17 a lane's `auto_plan`; each version before them reads as the next one's strict subset, and a file of an earlier version carrying what only a later one writes is refused. Version 16
added a route's pins: a pinned opencode run's `route` carries its pin and the
SHA-256 of the sealed configuration that held it (`provider_pin`,
`pin_config_sha256`, iss-2610161734413178), and a route to a model on this
machine its local pin, what its server reported and that it is local
(`local_pin`, `local_served`, `local`, iss-2610161734428291). Version 15 is
its strict subset, read as a run whose routes were pointed at no pin; a file
of version 15 or lower carrying any of them is refused, and an abcd that
writes version 15 refuses a version-16 file as a newer abcd's. A route
record's `override` (iss-2610161801358637), the step verb's per-invocation
route override verbatim on the verified receipt or validator return a runner
ran under it, is version 16's too: a file of version 15 or lower carrying it
is refused. So is a validation round's `routes` (spc-2609251028149555): the
tier each role of the round ran at, the tier a failed round moved it up from,
and the failing gate output behind the switch. Version 15
added the run's review set (itd-2610240922461281): the run's `review`, each
role's reviewers at their model classes, the judge and the ceiling, with the
layer of each. Version 14 is its strict subset, read as a run started before
review sets; a file of version 14 or lower carrying `review` is refused, and
an abcd that writes version 14 refuses a version-15 file as a newer abcd's.
Version 14 added both sides of a run (itd-166): a runner's `route` on a verified receipt or
a validator's return carries, beside the route asked, the route that ran and the
served model, the model the runner asked for (`model_asked`), the SHA-256 of
the prompt it handed the harness, the served models, provider, finish reason
and harness version the harness's events name, the token counts and the cost,
and `unpinned`, each field of the fixed asked and served lists the run could
not pin with its reason. Version 13 is its strict subset, read as a run whose
routes recorded neither side; a file of version 13 or lower carrying either is
refused, and an abcd that writes version 13 refuses a version-14 file as a
newer abcd's. Version 13
added a lane's `refused` (spc-2610161044461448 step 5): an issue run's lane
logs its run of refused steps, the stage, the check, the reason, a count of the
same refusal in a row and since when it has refused at that stage, which a
drain reads to hand a stuck lane back ([`35-drain.md`](35-drain.md)). Version
12 is its strict subset, read as a run whose lanes have refused nothing; a file
of version 12 or lower carrying `refused` is refused, and an abcd that writes
version 12 refuses a version-13 file as a newer abcd's. Version 12
added an await's `answered` (itd-6): the reviewer route and the SHA-256 of the
answer its step placed at the review's return path, written under the run's
lock with the answer, so a hand-back of that answer is recorded as the route's.
Version 11 is its strict subset, read as a run no route placed an answer for,
its `reserved_at` kept; a file of version 11 or lower carrying `answered` is
refused. An abcd that writes version 10 (v0.14.0 and v0.14.1), or a build that
writes version 11, decodes a newer file strictly before it checks the version,
so a version-12 file carrying `answered` or `reserved_at` reaches it as a file
that does not parse, with a remedy to restore it or remove the run directory.
That remedy would throw the run away: the run is intact, so run the newer abcd
that wrote it instead (`abcd update`), and do not remove the run directory. A
version-12 file carrying neither reaches it as a version it does not know. From
version 12 on, the reader refuses a version above its own before any strict
decode, naming it as a newer abcd's file, whatever that version added. Version 11
added the run's reservation on the shared remote (itd-2609091034175565): the
run's `reserved_at`, the reservation each step of the run renews at half its
lease, fences before the landing arms a merge, and tombstones once the run's
last lane has landed. Version 10 is its strict subset, read as a run that holds
no reservation; a file of version 10 or lower carrying `reserved_at` is
refused. Version 10
added an await's `kept` (iss-2610100913086397): why a rate-limit checkpoint
kept the await when it could not save the gone agent's return aside, which a
restart of the lane re-tells. Version 9 is its strict subset, read as a run no rate
limit kept an await of; a file of version 9 or lower carrying `kept` is
refused. An abcd that writes version 9 (up to v0.13.4) meets a version-10
file carrying `kept` the same way, as a file that does not parse, and one
without it as a version it does not know. Version 9
made a run work in parallel up to its ceiling (ruling DR6): a lane's `awaits`,
a list replacing the one `awaiting`, the run's `waiting` (the work the ceiling
holds back, each item with the time first held), a lane's `syncs` (each merge of
the default branch after a sibling landed) and `hold` (a lane held after a
sibling's hand-back, ruling DR6c), a pending step's `needs`, and the lane
stages `held` and `discarded`. A file of version 8 or lower reads as a run
whose lanes await zero or one agent, its `awaiting` carried over to a one-entry
`awaits`; one carrying what only version 9 writes is refused, and so is a
file of version 9 or later carrying `awaiting`. Version 8
added the runner's record (itd-2609201916056194): the run's `fallbacks`, one
receipt per role a routed runner did not run, and the `route` a verified receipt
or a validator's recorded return names when a runner ran its agent. A review the
reviewer route (itd-6) did not return is one more receipt in the same
`fallbacks`, asked `rp`, and a review it ran names `rp` as its `route`;
neither changes the file's shape, and the answer it placed is version 12's
`answered`. Version 7
added the landing (a lane's `landing`, the implementers' `receipts` it verified
with the model each runner reported, and the captures its receipts declared
fixed, `resolves`) and the run's captured `transcripts`. Version 6
added the fix-round cap (ruling DR1): the pace's `fix_rounds` and a lane's
`hand_back`. Version 5 added the validate stage's record (a lane's
`validation`). Each earlier version is the next one's strict subset, read as a
run that predates the addition (a version-5 run runs on the bundled cap, a
version-7 run is one the host ran every agent of) and
written back at the current version, 35, by its next mutation; an earlier version carrying what
only a later one writes is refused. Version 4
renamed the lane's stage (BU1, iss-2609291313276243): a lane's and a record
line's `step` became `stage`, so "step" names only the spec's steps (`spec_step`,
`step_title`, `pending`). Versions 1 to 3 wrote `step`, and are migrated on
read: the read carries each `step` over to `stage` and writes nothing, and the
run's next mutation writes the file back at the current version; one of them that already
says `stage` is not one its version wrote, and is refused. Version 3 added the
pick and version 2 the pace. Version 1 is version 2's strict subset, so a version-1 file is read as a run
started before the loop paced a run: it carries no pace, runs unpaced, and is
written back at the current version by its next mutation. A version-1 file carrying a
pace is not one version 1 wrote, and is refused. A state file or run directory that is a symlink, or that
the filesystem will not hand over, is refused in the same shape (exit 2, naming
the file and the remedy), never followed.

The state holds the run's key, intent, spec and driver (the host session, by
default); the run's pace; the window clock (`window_started_at`,
`next_eligible_at`); the lanes opened so far; the spec steps still pending; and
the run record, one line per completed stage and one per lane opened, each
naming its `stage`, the lane-opening line naming the spec step the lane builds
(the start's line names the first). A lane carries its spec step and title
(`spec_step`, `step_title`), its next `stage`, what it awaits when a stage has
handed work to an agent, and the footprint its stages fill in: branch, base and head, worktree, brief,
receipt and pull request. The status render names the worktree home-relative,
or by its directory name outside HOME (iss-2609281329007423); the brief and the
receipt stay whole paths, home-redacted, because the agent reads the one and
writes the other.

Starting creates one lane, for the first unlanded spec step, and records the
rest as pending. Starting again while that run is in progress creates nothing
and names the run. The live run for the key is looked up first, under the lock,
and the checks run only when a run is created: they judged the record at the
start, and the run's own lanes then change what they read (a lane's worktree
moves the intent to `shipped/`, a lane claims it), so judging again would refuse
the run as its own peer. Only the key's shape is checked before the lookup.

A build that finds the live run closes each of its lanes whose pull request has
merged before it resumes the run (iss-2611101317510356), so the work goes on in
a new lane on a new branch cut from origin's default branch tip, never on the
merged lane's worktree, branch and range. It does so only once the resume's own
checks have passed (a pick that chose a run already in progress, a pace that
differs from the run's, a reservation another holds): a resume they refuse
removes nothing. The one exception is the record already finished: a resume
whose reservation is refused because the record is finished on origin's default
branch still closes its merged lanes when that finishes the run. It is told by
the reservation's own refusal, never by a read of the checkout; any other
refusal of the reservation (another holder, origin unreachable, a lock error, an
unreadable record) stands and removes nothing. A lane is a candidate when it is
parked at its landing with no agent awaited and no hold, its pull request opened
and its head pushed. The build fetches the default branch from origin, as the
land step does, and resolves it to a commit straight after the fetch; it reads
the lane as merged only when what it pushed is on that commit and the status
board reads it as landed (its branch is gone, or its branch's tip is on the
default branch). A remote-tracking ref as it stands in the checkout may be out
of date, so it is never the proof. A fetch that fails or does not finish in time
is a merge not seen: nothing is closed, and a line on stderr says why. The forge
is not asked, so a squash or rebase merge, which leaves the pushed head off the
default branch, is not read as merged here (iss-2610150827113191), and a lane
that has left its landing is not closed either. A lane whose branch holds a
commit past the default branch is not read as merged and resumes as before.

A resumed run whose state file states another version than this binary's is
claimed before anything of it is saved, as a step claims a run: one whose driver
is gone, or that names none, becomes this session's, and one another live session
drives refuses the build with nothing changed. A claim that takes nothing (the
process table unread, or the session the build runs under not found) leaves the
save that records the reservation refused, and that save is judged before the
reservation is pushed, so such a build reserves nothing on origin. Under the run's lock, immediately
before anything is removed, the run is left as it stands, with a line saying why,
when its state file states another version than this binary's and this session is
not the driver its control record names, a drive stopped on it, its control record holds a stop, or
the stop read for the shared folder the run started under finds a stop or
cannot be trusted; and what each lane pushed is checked on the fetched commit
again. Each merged lane's worktree is then read for files its removal would
lose: an uncommitted or untracked file, or an ignored one that is neither in
the worktree's own local tier nor one of abcd's own artefacts. Those artefacts are
matched by their exact paths from the worktree's root, as this repository's
`.gitignore` names them: the issue ledger's allocator lock
(`.abcd/work/issues/.iss-alloc.lock`, which a landing that resolves an issue
leaves behind), and the plugin bootstrap's `abcd`, `.binary-meta`,
`.bootstrap.lock/`, `.bootstrap.attempt` and `.bootstrap.tmp.<pid>/`. A
worktree that holds any other is refused at the `resume` stage, naming the lane,
its worktree, the count and the first files, and nothing is closed. The
worktree's local tier and abcd's artefacts go with it, as they always have with
the land step's cleanup. The closing is the land stage's own cleanup, against
the fetched commit: the branch's tip must be on it, the worktree is removed, the
branch deleted, the landing records that commit as merged, the lane is done and
the run's next lane opens; a refusal on this route names the `resume` stage and
the build to run again, and a refusal met after an earlier lane closed keeps
that lane's closing. One deadline bounds the closing's own git: the fetch, the
ref reads and ancestry checks it makes, the worktree listing, the derivation of
each lane's worktree and the reads of each worktree. A closing already out of
time when it takes the run's lock is refused with nothing removed; one that runs
out later keeps the lanes it has closed, its refusal says it ran out of time,
and the next build closes the rest. Once a lane's worktree removal has begun,
nothing of that lane is cut off: the removal is not bound, since git stopped
part-way through it leaves a half-removed worktree, and the branch's deletion
after it is not cut off by the deadline. Neither is the reservation's release,
which keeps the release's own network bound. When the closing leaves the run
with no step to build, the run's state is written first and its reservation
released after, the result says the run finished and names the lanes closed,
the text says the lane was closed and the run finished, no late admission is
recorded, and the invocation starts nothing more. A drain's start and a trial's
close nothing here: the drain finishes its merged lanes on its own move.

A resumed run of an intent then reads its spec again (iss-2612111527169883): a
step marked landed since the run planned it is built no further by the run. A
step's landed line counts only when it is verified: it names one or more commits
by id, and each resolves, as stored, to a commit on origin's default branch as
the checkout last fetched it; nothing is fetched for the check. A line that
names a pull request, a branch or anything else, a commit off that branch, or
that is read in a checkout with no fetched default branch changes nothing: the
lane on that step is kept, a pending step stays pending, the run is not
finished and no reservation is released, and a line names the step and why. A
lane open on a verified landed step is dropped when it holds no work: it is
still at its worktree, brief or implement stage, holds no receipt the run took,
no review, no pull request or landing, no hand-back, hold, sync, pick commit or
resolution, awaits no role but its implementer, has no implementer's receipt
standing that names a commit or cannot be read (one naming none, from an
implementer that found the step already built, is no work), and its branch's tip
and its worktree's HEAD are its base with no uncommitted, untracked or ignored
file in the worktree outside its local tier and abcd's artefacts. The dropped
lane is done and its implementer no longer awaited, and the worktree and branch
the run made for it go as the land stage retires a lane, against the lane's
base: only the branch the run names for the lane from its run and lane ids,
whether or not its worktree still stands, only the worktree the run derived for
the lane, only as its dry run showed it, and never a branch checked out
elsewhere; what cannot go is left where it stands and the result says what was
left and why. The drop does not stop an implementer still running for the lane,
which loses its worktree if it has written nothing yet. A pending step verified
landed is taken off the run's list. The run then opens the next unlanded step
whose needs are met, as a fresh build plans it; the result names each lane
dropped, with its step and its landed line, and each step taken off. A run left
with no step to build is finished, the reservation released when this copy
still holds it and left as it stands otherwise, and its next move says every
step is marked landed rather than opening nothing. A lane on a landed step that
holds work is kept, with a line naming the work. Under the run's lock the checks
are made again immediately before anything is removed, and a run another driver
or a stop has the say over is left as it stands.

## The step interface

A spec's steps and a lane's stages are two words for two things (BU1,
iss-2609291313276243): each spec step lands as one lane, and the loop takes the
lane through its stages. The step verb performs one move of the run.

A host session drives the loop one move per call (decision 5's default). A
lane's stages run in a fixed sequence: the worktree, the brief, the implementer,
the validators, the landing. Each invocation takes the lock, reads the state,
performs one move and writes the state once, after the move succeeds. A stage that fails, or a process killed inside one, leaves the
state as it was, so the next invocation performs that stage again; a stage the
state records as done is never performed twice (criterion 7). A stage's body is
therefore written to find what it made last time. The result names the stage
the call completed as `performed_stage` and the lane's next as `stage`.

A stage that hands work to an agent does not complete by itself: the lane then
awaits, naming the agent's role, the brief it is handed and the path its receipt
goes to (criterion 8), and the lane advances only when that receipt is handed
back at that path and its verifier accepts it.

A run works in parallel up to its ceiling (ruling DR6, spc-2609202134341288). A
slot is one outstanding await on any lane; the count is the awaits in the state
file. Each move first performs a stage the binary owns on any lane (the
worktree, the brief, a round's close, a landing step, a sync, a hold), which
takes no slot and is never held by the ceiling; when the move needs an agent it
takes the first waiting item: an
open lane's validators or fix and sync implementers before a new lane, the lower
spec step first, a round's validators in the order the round lists them, then
the implementer of a new lane. A move that finds the ceiling reached hands out
nothing, names every lane alive with what it awaits, and records the held work
under `waiting`; the move that later serves it records the whole minutes it
waited. A lane opens for a spec step once every step it needs has landed (its
`- needs:` line, or by default every step before it, ruling DR6b), so a spec
that declares no needs lands its steps one lane at a time. It opens only when a
helper is free to take it (ruling DR6d-1): a slot is left for its implementer
beside every lane opened whose implementer is not out yet, and fewer step
worktrees than the ceiling are on disk, so its worktree is made just before its
implementer takes the slot, and a step waiting for a helper has no worktree. A
landing waiting on the forge's merge, or on the preflight receipt its push needs
(ruling DR6d-2), holds only that lane: the move goes to another and names the
wait under `blocked` and in its next move. The lane waiting for its receipt
shows "waiting for its full check (since HH:MM)", the time the wait began kept
on its landing across moves. Any other refusal of a stage the binary performs is
the move's answer, and no other lane moves.

Landing is one lane at a time, the lower spec step first; a lane away at its
records round still holds a sibling that has not begun landing. A lane whose sibling
landed since its base is synced before its landing begins: the default branch is
merged into its branch with a merge commit, never a rebase, whose computed
message carries the same abcd label as the pick's commit, and a fresh round
judges the merge head. A conflicting merge is aborted with the branch unchanged
and goes to a fresh implementer with a sync brief; its receipt must carry the
merged sha as an ancestor of its head, read by the parents the commits store
(no replace ref, graft file or commit-graph in force), as every ancestry check
of the sync and the receipt is. A sync counts no fix round. A preflight that
fails at the landing head, the landing's own records commit, opens a preflight
fix round on the lane (iss-2612090850190295): a fresh implementer is handed the
failure's output and the head, the fix is committed on top of the records
commit, which is kept, and a round judges it as a sync's round does, counting
none of the run's fix rounds and taking no audit. A landing opens at most two
such rounds; a failure past them is refused for good, and the lane goes to a
person. The closing
lane reaches its landing with no step pending, no other lane open and none handed
back; its audit reads each of the run's lanes' own diff. After a hand-back the
siblings finish, no new lane opens, no lane closes the spec, and a lane whose
round passes is held before its push or its arming (an armed one is disarmed;
where the forge refuses the withdrawal the move refuses naming the pull request,
and one the forge reports merged, or whose pushed head the tip origin reports for
its default branch holds, is recorded as landed), until the person
releases or discards it (ruling DR6c). A discard removes the lane's worktree and
branch before it closes the pull request, so a refused removal leaves nothing
half done.

The loop keeps the run's window clock (criteria 4 and 5). A new run's first
window opens at its start. Once the window's working minutes have elapsed, the
step verb starts nothing: it writes `next_eligible_at`, now plus the run's pause,
records the pause, and exits 0 naming the time. The pause runs from the moment
the loop closes the window, not from the window's nominal end, so an invocation
that comes late never shortens it. An agent the lane already started may still
hand its receipt back during the pause, so the running lane finishes its stage
and checkpoints to its branch; the receipt is not gated by the clock. Before
`next_eligible_at` the step verb is refused as a pause, naming the time, and
nothing moves (decision 1: no process sleeps through it); at or after it the
next stage opens a new window, which the record names, and proceeds. A complete run is
reported complete and closes no window.

A stage whose body this build does not carry is refused naming the stage, the
lane and the spec piece that delivers it, and the run is unchanged, ready to
resume in a build that carries it. This build carries every stage of the
sequence.

**The runner** (piece 3, the process driver's loop half, and itd-2609201916056194).
A role's route is `roles.<role>.runner` in the layered configuration: `host`,
the default, or a runner the machine enables under `runner.<name>` (`claude`,
`opencode`), with an optional model route admitted against its provider's
allowlist. A role is an agent in the roster, the implementer, or the drain's
judge, `drain-judge` ([`35-drain.md`](35-drain.md#the-judgement-before-a-lane-opens));
a route naming any other is skipped with a diagnostic, and so is a route of the
drain's judge to opencode, which runs under its own configuration's permissions
rather than the tools a role is granted. Only the machine's file may hand a
role to a runner, because a runner spends the person's key (rulings RN2 and
OC2, 2026-10-02): the repository's file may keep a role on
the host, and a route there to a runner is skipped with a diagnostic naming the
file, the key and the machine's file, so the next layer's route, or the host,
runs the role. A repository route to the host stands over the machine's route to
a runner, since it spends nothing of the person's, and is reported with a
diagnostic naming the repository's file, the role and the machine route it
displaced, so a checkout never cancels the person's choice without a word. The
step verb's per-invocation route override, whose runner rung is
`<role>=runner:<name>[@<provider>/<model>]` (iss-2610161801358637), runs the
role it names on the runner it names for that step alone, over every configured
route, asking for the model after `@` in place of the runner's own
`runner.<name>.model`, which every other role keeps. A command line can be typed
by an agent in the person's session as well as by the person, so the override
chooses only among what the machine's file assigns: the runner must be the one
its `roles.<role>.runner` assigns that role, even where the repository keeps
the role on the host, and enabled there, and the model one its provider's
allowlist admits (adr-2609221009491186), or the step is refused at exit 2 before
anything is written, naming the fix; a route to a runner the file does not
assign the role names that key in the machine's file
(dcn-2612100830190800). A tier route in the step verb's override
is refused too, as a runner route is on a verb that sends its agent to the
harness or a provider. A runner or class route to a provider whose kind is not
`openai` is refused before any runner launches, naming the provider and its
kind, since a runner agent carries its own harness configuration and cannot
honour that block's key header and pinned address (adr-2612081302311943). The
model is held to the pins the machine sets for it, as the machine's own model
is: opencode is held to its provider pin or, after a probe, its local pin. The
claude runner holds neither, so the route override naming it for a model the machine
pins (its own model included) is refused at exit 2 before anything is written,
naming `runner.opencode.model`, as every other route the configuration shows
cannot run is; a machine route to claude for a pinned model, which nobody asked
for on this step, is refused by claude before launch and the role falls back. A value missing the `runner:` rung is refused naming
the runner grammar, never read as a tier. So is a route beside a release, a
discard or a restart, which hand no role out, and beside an acceptance of a
configuration change, which is written before the step is judged and would
otherwise be left behind by a route the step then refused. A step hands at most
one role out, so
a route for a role the step will not hand out (it performs a stage the binary
runs, hands out another role, or re-tells an agent already out) is refused
before anything is written, naming the role the step hands out or that it hands
none; the step's move is read from the state. The one move the state cannot
settle is a lane's landing ahead of the role, which moves unless the forge or
the network holds it: the route is then judged after the move, and one the move
did not use is warned of on stderr, named in the result's `route_unused` and
recorded in the run record. The setup diagnostic about a role's configured
route is not said for a role the override replaces, since it would contradict
what then runs. The role's receipt carries the override verbatim
(`route.override`, state schema version 16), in the state and in the record's
line. A runner that does not start the role leaves no route on the receipt: the
fallback receipt names the runner it asked, not the override. The claude runner stays bare, on an API key alone, and a person
whose account is a subscription runs the role in their own session by leaving
it on the host. A runner that fails to start a role routed to it pauses the
lane rather than handing the role to the host session
(dcn-2611012113432054, iss-2611012047534449): the pause names the runner's
reason and the first line it wrote to stderr, each later step that hands no
agent out retries one held role once on its runner (a paused one, or one
already with the host whose receipt nothing has written), an override naming
its role retries it at once, and a restart with a route in force starts the
fresh agent on its runner. The exception is an implementer whose runner the
run's state shows was started and whose receipt stands: a step reads that
receipt (iss-2611031337115764) and takes it if it verifies, even if the runner
then exited badly. One from a runner that exited badly and that does not verify
is set aside as the role is retried. One the verifier refused after its runner
ended starts no second runner over the work: the step says what the receipt
lacks and how to correct it or restart, and counts the stop so a drain hands the
lane back as stuck at its bounds. That stop is a host-stepped run's. A drive, which
steps the run itself, consumes a receipt refused for the work it reports, one that
names this run, lane and branch in the schema this abcd reads (iss-2611071242184002).
Under the run's lock it first checks that the file still holds the bytes it judged
and that no runner has claimed the role since; if either fails, the file is left
standing for the next step to read and nothing is counted. Otherwise, in the same
write as the refusal, the receipt is set aside into a new directory under the lane's
aside directory, kept and never deleted. The receipt's text never chooses what else
moves, and the run's state decides whether anything does. At the implement stage's own
receipt, only the report and the definition of done's output at the names the loop
assigned that attempt, directly in the lane's directory, each a regular file and no
link, go with it, moved through that directory opened as its own root. A path the
receipt names for either that is anything else, the brief, a validate, sync or land
round's file, or anything under the aside directory in any letter case, is left in
place, and the record's line says so beside the refusal and the digest of the bytes
judged. At a fix or sync round's receipt nothing else moves: the round's report and
output, and the lane's own report and output, which later rounds read, are left where
they are, and the record's line says only the receipt was set aside at that round. Below the
bound the next step starts the implementer again on its runner. Each consumed receipt
counts as a refused step under one check, whatever it lacked, so at the stuck bound of
identical refusals, three by default, the lane is handed back as stuck, with a bound or
without, and a fresh drive on the same state carries the count on; the time between
them does not matter. The receipt that brings the lane to that bound is followed by no
further launch, whether the runner handed it in or a step found it standing: the drive
gives the lane back on its next turn. The count is kept on the drain's issue runs, the
only runs a drive steps this way; an intent's run keeps the stop. A step of the lane
that succeeds clears the count, and a refusal of another kind restarts it, so such a
lane is ended instead by three failed launches in a row under a bound, and by the
outage limit without one. The runner's own hand-in is also a failed launch, so under a
bound the third such launch in a row hands the lane back too; a receipt found standing
and consumed is a refused step and no launch. A set-aside that fails is the record's line and leaves the receipt
standing, the step counted and the pause written all the same. A receipt refused for
anything else stays and stops the lane in a drive too. What stands at an agent's path when it is handed out, or when a
runner is claimed for it, is set aside unread. A paused role whose route the person has since
moved to the host is handed to the host by the next step, its pause cleared
and the person's route, not a fallback, recorded. The
opencode runner is sealed against the repository it runs in (ruling OC1): no
external plugins, and its project configuration, its compatibility reading of
the other harness's instruction files and skills, and its external skills
switched off, so the repository's instruction files, settings, agents, skills
and plugins do not reach it; the person's own global configuration, which names
the model and the server, still applies. The build verb reads the
configuration before it creates a run, and the step verb before each stage; a
fault, a model route off the allowlist included, is refused at the `runner`
stage before anything is created or launched, and its diagnostics (a role no
agent answers to, a repository route to a runner) go to stderr. When a stage hands the lane to a role that is
routed to a runner, the step verb starts the runner itself, outside the run's
lock, in the lane's worktree, with the brief and the receipt path the host would
be handed, the claude runner with the role's tools granted without a prompt,
any tool the role is refused outright in its deny list, and everything else
refused rather than asked, and
opencode under the permissions its own configuration sets, with access to the folders
its brief and receipt sit in unless that configuration denies them; the runner's
transcript lands in abcd's history store, keyed on the repository's root
commit, and its receipt is handed back through the same receipt verb and
verified by the stage's own verifier, so a verified one completes the stage in
the same call. The verified receipt, or the validator's recorded return, names
the route that ran it (asked, ran, the model the runner reported, and both
sides of the run: the model it asked for, the token counts, the cost and the
fields it could not pin), which, with the `model_status` it sets, is all a runner-run review's record differs in from a host-run one's; the
record's receipt or verdict line names the runner that ran it, with the model
it asked for and the cost when the route carries them. A runner that is absent, refuses, fails, runs past
its time, answers unparsably or writes a receipt the verifier refuses pauses the
lane: the call records one fallback receipt (the role, the runner asked
for, the reason, and `none` as the route that ran it) in the state and the
record, and the result names the role as `paused`, never as an await the host
would start. A
role left unset is the host's, and the call is the host-driven step byte for
byte. A step that re-tells an await starts nothing. The claude runner runs in
print mode with the bare flag, so the repository's hooks, plugins and
configured servers do not run; opencode runs in run mode with `--pure`. A
claude launch whose role's contract grants the shell carries the guard
(iss-2610161612203555, dcn-2610161624025493): the launch names the harness's
permission prompt tool, served by the guard's approve sub-verb as the one MCP server it
starts (`--mcp-config` inline, `--strict-mcp-config`), under the default
permission mode, and the shell is no longer granted without a prompt, so every
shell command the harness would ask a person about is put to the guard, which
approves a command it reads whole and clears, which then runs from the working
tree under /bin/bash with its profile, rc and environment start-up files
ignored (-p), and refuses everything else, and every other tool's prompt,
with its reason
([`17-guard.md`](17-guard.md#answering-a-headless-agents-prompts)). It is
set per launch on the command line: the person's host settings are not
touched, a session the person drives is unchanged, and it adds no sandbox;
sandboxing autonomous runs is a separate later step (dcn-2610161619296615).
Bare mode skips every hook, a `--settings` file's included, which is why the
guard reaches the launch as a prompt tool rather than a hook. A launch whose
contract grants no shell refuses every prompt unasked, as before, and opencode
has no per-launch prompt answerer, so it keeps the permissions its own
configuration sets, beside access to the folders its brief and receipt sit in
(dcn-2612160133564383), and a refused path outside them reaches the agent as an
error rather than ending its session. An
interrupt or a termination kills the runner's process group. The status and
record verbs count the fallbacks per runner and per role. A host session
always drives this: the no-host path, where a host-routed role goes to the
machine's `runner.fallback_host`, is the reversal of the host-delegated
boundary that adr-2610222222326104 records; `abcd drain` builds it first
(itd-2610222215485265), and `abcd build` adopts it after that, in step 12 of
spc-2609202134338445.

**The reviewer route** (itd-6, spc-2609211950427074). A build lane's ruthless
and security reviews can go to RepoPrompt over MCP instead of the host's own
agents: `oracle.review` in the layered configuration names `host`, the bundled
default, or `rp`, from the repository's `.abcd/config.json` or the machine's
`~/.abcd.noindex/config.json`, the repository's file winning a key both set,
and the MCP server's address, `oracle.rp.url` (with an optional
`oracle.rp.tool`), sits in the machine's file alone, admitted only to this
machine, and read only when the route is `rp`. A fault in `oracle.review`, and
on the `rp` route a repository declaring the server or any fault in it, is
refused at the `review` stage before anything moves. When the validate stage hands a ruthless
or security review to the host, and no runner took it, the step verb renders
the review's request beside its brief (`request.md`: the reviewer's agent
definition, the lane's brief, the implementer's report and each fix round's,
and the lane's own changes as git's own diff, from the default-branch commit
its last sync merged in, or its base), sends it over MCP outside the run's
lock, writes the answer to the review's return path, under the lock and only
while the review still awaits it and no return stands there, and hands it back
through the same receipt, so the loop records its verdict as it records any
validator's and the result's and the return's `route` name `rp`. A return the
host's agent wrote while the route worked stands: the route's answer is kept
aside beside it (`rp-return.md`) and recorded nowhere. A review the route does
not return (no server named on this machine, a refused connection, a bound run
out, the server's error, an answer that is not the protocol's, a return with no
verdict or larger than a return may be, a request that could not be composed,
or a step interrupted while the route worked) leaves the lane awaiting: the
call records one fallback receipt (the role, `asked: rp`, the reason, abcd's
detail, `ran: host`) in the state and the record, retrying while another
invocation holds the run's lock, and hands the host the same brief and return
path, naming the fallback; the status and record verbs count it with the
runner's. The intent-auditor stays
on the host, a reviewer routed to a runner keeps its runner, and with
`oracle.review` unset or `host` the call is the host-driven step byte for
byte. abcd never starts, installs or configures RepoPrompt
([`02-adapters.md`](../05-internals/02-adapters.md)).

**The connected review** (itd-2612241131523235, spc-2612281014127771). One
reviewer's place of one review role can go to a model the person connected,
which abcd asks itself. The setting is `oracle.connected_review`, read from the
person's own file alone
([`03-configuration.md`](../05-internals/03-configuration.md)) by a run's start,
by the plain step of a host-driven run, and by the unattended drive and a drain
for a lane that waits on the review. The drive sends none of it: a lane a session
opened, whose review waits, is held or first falls due under the drive, it passes
over to a session ([`35-drain.md`](35-drain.md)), and the lanes it opened it
reviews as with no setting. abcd sends it to a `vertex` block alone, one that
names a key, has a weekly spending figure and is listed in
`oracle.bundled_context_providers`. For a block of another kind the step says the
setting is not yet in use, marks no place, and every review runs as it does with
no setting. One call lasts up to thirty minutes and any plain step may be the one
that makes it, so a session runs its steps where its host's command time limit
does not end them.

**What refuses a run at its start.** Where the setting is in use, a run that
would send under it is refused before anything of it is written, saying why and
what to change: the setting names no one place the role runs; the model's name
cannot be compared with a writer's, or matches the model the implementer's
runner is set to, which is the one writer known before anything is written; no
reviewer of either role could open files, the connected model, RepoPrompt and
Codex each reading only what they are sent, counted over every reviewer of both
roles, a review already made judged by who made it and a route to Codex counted
even where Codex cannot be used, with only a change that removes the cause by
itself named; the provider's block takes no key where it
is a `vertex` block or elsewhere, takes one under a kind abcd holds no spending
limit for, or is elsewhere and not listed in
`oracle.bundled_context_providers`, a `vertex` block counting as elsewhere; or
the block has no weekly figure, or a figure below what the request's output
limit alone would cost. A start refuses as well every other cause that would keep
each review waiting for a person and can be known without calling the provider: a
setting of the person's that is there and cannot be read; a block that is not
configured; a model with no current price, not on the block's list or on the
denylist; a newer price table that has priced on this computer; a key that is
not held, or cannot be asked for; a spending ledger that cannot be judged by;
and, for a provider elsewhere, a list of parts that cannot be read, or that names
another first commit of this history and not this project's own. The start asks
whether the key is held and keeps no value: the keychain is asked for the item
without its secret, and a key in the owner-only file or behind a pointer is read
and dropped at once. What only the key's value or the change itself would show is
left to the step. A figure with less left than one request costs refuses nothing,
since the turn of its period or the end of the calls still open clears it: the
start warns with when there is room, and a drain's move that opens the lane says
the same. A writer not yet known stops nothing. The unattended drive, a planning run and a repository whose
own file keeps the role's review with the host start as they do with no setting,
save that a setting that cannot be read is refused in such a repository too.
A drain's move asks these before it reserves anything or asks a judgement, once
a move, and stops there; the start asks them again.

Each of these is asked again before each request: the review waits on it and
nothing is sent, and a model found to match a writer holds it. The rule on files
is asked before each Codex start too, while the setting is in use or a place of
the round is the connected model's, and a start that would break it gives Codex's place to the host with its receipt. A step
that names a lane to ask its held review again starts no Codex review. Just before the
request is handed to the send, the setting, the provider's block, the list of
providers, the person's `oracle.bundles` list and cap and the rule that keeps
reviews with the host are read once more: one changed or gone since the step
read it sends nothing, and the place goes the way it goes where it changed
before the step. The send still opens its record of the call and reads the key,
so a change in that moment goes unseen. A hold that went out or was charged is sent
again only by a step that names it or a setting that moves it.

A provider elsewhere, a `vertex` block wherever it points among them, takes only
the parts on the person's list for the project, within their cap
([`oracle.bundles`](../05-internals/03-configuration.md)). A changed file the
list or the cap would leave out is a cause in the change, so it holds the
review; anything else left out is named to the model. The run's record names the
list and cap applied.

What a provider wrote is never part of a line that says what to do next, a
step's or a drain's. Where a reason shows it, it stands last, marked as the
provider's words, quoted on one line and bounded; a reported model that is no
name is described rather than repeated. A failed call's report counts as such a
reason unless abcd knows the whole of it to be its own text, whether the call
failed after it left or was refused by a check before it that may quote a
server.

Where the setting is in use, the place it names is marked as the connected
model's as that reviewer falls due, under the run's lock, and is handed to no
agent, runner or route. Where the setting does not say which place it names,
each reviewer of the role not yet handed out is marked and waits there, and none
goes to the host over it; one already handed to the model stays the model's. The
model takes one place of a role in a round, never both. From the mark on, only
abcd's own call fills the place:
a return offered for it is refused, and a file standing at its path is set aside
unread. The step sends at most one request in a call, after its own move, and
also beside a wait for a landing or an opening and beside the refusal of a run
with a lane handed back; a pause or a stop sends nothing. The request is the one
assembly and screening the hand-run provider review runs
([`38-land.md`](38-land.md)), with the role's definition, the lane's brief and
reports, and files sent in part where the whole is over the limit; the diff is
never cut. The reply is written to disk, signed, as it arrives and before the
run's lock or the spending ledger's is asked for, so a busy lock or a stopped
step loses nothing and a later step files it without asking again.

**What a request may cost.** Before a request leaves, the step sets the most it
can cost aside on the spending ledger under `~/.abcd.noindex/spend/`: the text
as sent, a token a byte, and the output limit the request states, at the model's
price in the table built into abcd, under the key the provider's block names.
The sum is held against the block's `spending` figures
([`03-configuration.md`](../05-internals/03-configuration.md)), and a block that
holds a key needs a weekly one. A `vertex` block needs a key as well: with none
it refuses a run's start, and mid-run its review waits until the block names
one, whatever its figures. With no weekly figure, a sum over what a figure
leaves, no current price for the model or a ledger that cannot be read, nothing
is sent and the place waits. A block of another kind with no key and no figure
has nothing set aside. The sum is settled as the call ends: at the
answer's own counts where it arrived whole and names the model asked; at
nothing where the call was refused before any request, its name lookup or
connection failed, or a whole 4xx or 5xx reply reported no usage; and otherwise
whole. A step cut short leaves the ledger to settle it. The run record says what
was charged.

The place stands at one of five statuses, and the step's result names it:

| Status | Meaning | How it moves on |
|---|---|---|
| `waiting` | Nothing was sent or charged, and the reason says what is in the way: a rule that would refuse a start, a check that cannot run, a provider not configured or not listing the model, a key that cannot be read, a server not reached, a spending figure or a price that does not let the request's cost be set aside, a setting that does not say which of two places. | A later step sends once that is gone. |
| `sent` | The request is out with no answer recorded. | A later step files a kept reply; with none after 35 minutes it is held. |
| `held` | The request went out and brought back no usable review (a failed or cut answer, no verdict, another head, another or an unreported model), a try was charged though nothing reached the model, or the cause lies in the change: a file that cannot travel as text, a change too large even in parts, a model that counts as having written it. | No ordinary step sends again what went out or was charged: only the step that names the lane asks the model once more, a new paid call. A setting that takes the place away or names another model is followed at the next step, as is the removed cause of a hold nothing was sent for. The person's discard of the lane ends it. |
| `filed` | The verdict is recorded on the place's ordinary return, at its class. | The round goes on as any. |
| `host` | A rule keeps the change from being sent, or the setting does not name the place. | The next step hands the place to the host's reviewer. |

The rules that keep a change at home are a private key or part of one, scan
settings that differ from the base commit's, a private name, embargoed text, a
file named like one that holds a secret, a secret that cannot be masked or
stands in a part not sent, and the repository's own setting keeping its reviews
with the host (`oracle.review`, or the role's `roles.<role>.runner`, set to
`host`), read in the running checkout and at the default branch's commit. Where
one change gives several causes, the host comes first, then the hold, then the
wait.

The run record carries a line when the place comes to wait, is given back, is
held or is filed, naming the provider and model, and when a file standing at its
path is set aside, naming the file and where it was put. The line of a filing,
and of the hold of an answer that was no review, also names the model reported,
the tokens, the spans masked and where, the files sent in part and what was
charged; a filing's line, and every hold of a request that went out, says the
reviewer saw only what it was sent. The filed return carries the same facts, the
charge apart, above the model's answer, and the verdict's route names
`connected` with the model reported.

**The lost connection** (iss-2610080620372731). The step verb reads the shared
run's outage before every move ([`27-implement.md`](27-implement.md) states the
record, the probe and its schedule): while the network is down a lane whose move
reaches the remote or the forge waits on the one shared probe, as a landing
waits on its merge, and the other lanes move; while the model service is down
no agent is handed work. Once the run gives up, every step is refused at the
stage `outage`, naming what was done and what is left. The restart flag starts a
lane whose implementer died, or yielded with a `NETWORK: <cmd>` line, afresh from
its last commit, its uncommitted edits saved aside for review and never named in
a brief; the implementer's brief tells it to yield so on a lost connection,
neither retrying nor committing. The host's half (the canary that proves the
model service back, the standing wake-up, the one notification on the give-up)
is the build command page's protocol.

## The lane

A lane lands one step of the spec, and its files live in its own directory of
the run, `.abcd/.work.local/run/<run-id>/<lane-id>/`.

**The worktree** (piece 6). The lane's checkout is made in abcd's form: in the
machine-scoped worktree store, `~/.abcd.noindex/worktrees/<root-sha>/<run-id>-<lane-id>`,
keyed on the repository's root commit in the full form the sibling stores use,
on a branch `build/<run-id>-<lane-id>` cut from the default branch (origin's
`HEAD` as last fetched, else the first of `main`, `master`, `trunk` and
`develop`), never from whatever the checkout has checked out. The lane enters
the store through the same package as the store's own add, list and prune
verbs (itd-2609091014076309). The path is derived, never
taken: the run id and the lane id are each held to their own shape, and the name they
compose must be one path segment of letters, digits, `.`, `_` and `-`, not led
by `-` or `.` and holding no `..`, so no component can leave the store. Every
level of the store is made one at a time and proved a real directory that is
the caller's alone (owned by the caller, writable by neither its group nor
anyone else), and a level the stage makes is made `0700`, so a symlink anywhere
in the chain, or a level another account owns or can write, refuses the stage
before anything is made inside it; nothing beside the checkout, and nothing outside
`~/.abcd.noindex/worktrees/<root-sha>/`, is created. Git runs in the isolated
environment, with `--` before the path. Run again after a kill, the stage finds
the worktree git lists at the lane's path on the lane's branch and adopts it;
anything else at that path is refused and left as it is.

**The brief** (piece 5; criterion 3). The brief is rendered from the lane's
base commit, read out of git's objects rather than the worktree's files, so the
implementer reads the record its branch builds on, and a brief rendered again
after the implementer edited, committed or removed a file in the worktree is
still the base's: the intent and the spec whole, the conventions of `AGENTS.md` (its
section between `<!-- working-conventions … -->` and
`<!-- /working-conventions -->` when it marks one, the whole file when it does
not), and the decisions the intent cites (each ADR id in the intent, with its
title, its path, its status and the record that replaced it; where several files are
named with one number, in the store or one folder down, up to five of their paths,
how many more, and none as its text; every decision record in `.abcd/work/decisions/` whose text
names the intent or its spec, in id order, with any such file the record reader
refuses named rather than quoted; and, in a managed repository that kept its
frozen single log, every entry of it naming either). Under each decision record
it quotes, the brief names every later decision whose text names it, by id and
by its path where the brief does not quote that one too, and a decision a review
withdrew is marked withdrawn. Beside each cited ADR and under each quoted decision
it names every ADR whose frontmatter says it supersedes, reverses or refines
that one, with that ADR's own status. A file either search matches that is refused as a
record, and one there that cannot be read, its content missing from the checkout
included, is named with the reason. The brief never judges which of two
decisions holds, and sends the implementer to the later record
(iss-2612222313424910). An issue lane's brief
quotes the decisions naming the issue the same way. It opens by naming each source and the base it was read
at, then gives the lane (the spec step it builds, the worktree, the branch), the
spec's steps before the lane's (itd-2609212103565953, criterion 4), each with
what landed it — the `landed:` line the spec at the base records, and the lane
of this run that built it, with its branch, head and pull request — or that no
step comes before it, and
what the implementer hands back: its report, the definition of done's output,
and the receipt with its exact shape, each at an absolute path in the lane's
directory. The definition of done it asks for is scoped to the packages the lane
changed, and the brief spells out the load gate's narrow form for a Go package's
tests, so a lane's test waits behind other narrow runs and stands aside for a
whole preflight for five minutes at most; its race tests run in the repository's
pre-push gate, or, where that gate has none and the conventions ask for them,
as a gated run of their own.
It also says when an intent's lane hands the work back instead
(iss-2612222313445941): only where the record cannot be built as written,
because it contradicts itself, the code at the base, a decision in force or a
rule the conventions state. The receipt then carries a `handback` of kind
`design-finding`, whose `home` names the record that has to change, or
`trust-rule`; at a first round or a later one, the loop discards the lane's work
with no validator run on it, holds the lanes beside it, and the intent is the
person's to replan. The reason and the home are quoted as the implementer's
words wherever the hand-back is told. What the record only leaves open stays the
implementer's to settle and report.
The brief has the implementer keep a file for its lane's own work, such as a
commit message, in the lane worktree's `.abcd/.work.local/`, and put a copy of
the tree it tests on, or anything else it writes to read back, in a directory of
its own under `~/.abcd.noindex/`, outside every working tree and never in the
host's shared scratchpad, not even for one turn, since every agent of a session
shares that scratchpad; remove its own copy by its exact path when it is done,
except in a lane of a drive, whose home is emptied between stages; and read each
commit's message back before anything is pushed.
Before the record it carries, the brief states the outbound policy
in its own right, quoted from `scanner.OutboundPolicy`, the value the lint
rules and the commit gates quote (itd-152): no live session URL and no tool
attribution footer in a pull request, an issue, a comment, a commit message or
a release note, and a re-read-and-strip of every pull request, issue and
comment the implementer creates, whatever the repository's own conventions
say. An intent the default branch does not carry as planned, a spec not
open there, or no `AGENTS.md` is refused rather than briefed from elsewhere, and
so is a source the base holds as a link or past its size cap, and a spec whose
steps the base cannot read, or lists the lane's step under another title than
the run opened it for: a run does not follow steps reordered mid-run, so a brief
naming the wrong predecessors is never written.
The brief is written atomically, mode `0600`.

**The receipt** (piece 7; criterion 4). The implement stage hands the lane to a
fresh implementer and awaits its receipt at
`.abcd/.work.local/run/<run-id>/<lane-id>/receipt.json`. The receipt is the
implementer's word, read as untrusted input: through the guarded reader inside
the checkout's `os.Root` (no symlinked leaf, a regular file of at most 64 KiB),
decoded strictly (one JSON object, no field the schema does not name), with
every path it names held inside the lane's directory. Its fields are
`schema_version`, `run_id`, `lane`, `branch`, `commits` (full object names),
`definition_of_done` (`command`, `exit_code`, `output`), `report`, an
optional `model`, the model the implementer's harness reported, and
`resolves`, optional on an intent run: each capture the lane fixed, with the
`commit` that fixed it, the `note`, the `impact` and the `grounds` its
resolution records. On an issue-keyed lane of a run without members, `resolves`
must name the lane's issue unless an earlier verified receipt of the lane did,
and an optional `handback` (`kind`, `reason`, `home`) stands in for it: it ends
the lane, discards its worktree and branch and hands the issue back by kind
([`35-drain.md`](35-drain.md)). A run with members names each issue it still
holds once, in `resolves` or in `handbacks` (a sync round's receipt may leave
out one an earlier receipt resolved), and refuses a `handback`; its lane
ends when every issue it still holds is in `handbacks`. It verifies
only when every commit it names is on the lane's branch and not already on the
default branch at the lane's base, the definition of done's output exists
non-empty with exit code 0, the report exists non-empty, and each fixed capture
is an issue id named once, with one of the receipt's own commits, an impact from
the changelog's enum and a note and grounds within their cap. A verified
receipt is recorded on the lane with its model, and its fixes with it, a later
fix round's declaration of an issue replacing an earlier one's. A receipt short of
any of these is refused naming every gap at once, and the lane is not advanced.
A receipt carrying a verdict is refused by the same strict decode: a verdict is
the loop's to record (decision 9). A verified receipt moves the lane's head to
its branch's tip and the lane to its validators.

**The validators** (piece 8; criteria 5 and 12). The validate stage hands the
lane's head to validators that did not implement it, fresh agents side by side
up to the run's ceiling, each with a brief the loop renders into
`.abcd/.work.local/run/<run-id>/<lane-id>/validate/round-<n>/<role>/` (`<role>.<i>/`
for a role's later reviewer): the reviewers the run's review set names (below)
for the `ruthless-reviewer` and then the `security-reviewer`, each over the
lane's diff from its base to its head, read as the objects store it (a file's
text whatever its attributes say and every nested checkout; a file with a NUL
byte is escaped under a bound, and past it one that git itself would call binary
is named in one line of its path, modes, size and blob id, and is unread), and,
on the lane whose landing closes the spec, an `intent-auditor`. The fidelity audit runs once, on that lane, over the whole
delivery (ruling AI, 2026-09-29): its request carries the range from the base of
the run's first lane to the closing lane's head, each lane's own range, and
every spec step landed before the run by what landed it. A lane that does not
close the spec takes no audit step, and neither does a closing lane whose close
leaves the intent planned because another open spec names it: the criteria are
the intent's, audited once, whole. The request is composed as the close's own
emit composes it, keyed on the receipt the close parks and written against the
path the close moves the intent to, so the auditor's verdict is the one the
landing's close consumes; the delivered range sits after its Provenance block,
outside the prompt hash. Only the loop writes a verdict (decision 9): each
validator writes its return, and the loop parses the verdict out of it — a
reviewer's one `### Verdict` section stating one verdict of its role (`SHIP` or
`FIX FIRST`; `APPROVE`, `BLOCK` or `NEEDS-INPUT`) and naming the head it judges by its
full object name, by the one rule the landing reads a return by, with a plan review's
naming its draft's digest instead, the auditor's fidelity
verdict checked against the request (its receipt, both provenance hashes, every
criterion and scope condition) — and records it into the state file; a return
the loop cannot read one verdict from is refused and the lane still awaits it. So is a
validator's return whose launch reports a stop for length, a provider's filter or
refusal, or an error, whatever it says: it is set aside, the role pauses, and the next
step starts a fresh validator.
A round whose validators all pass completes the stage, unless a report the
lane's receipts name states a verdict (`Verdict: SHIP`, or a Verdict heading
over one), which is refused at the advance naming the report. A round one of
them did not pass (`FIX FIRST`, `BLOCK`, `NEEDS-INPUT`, a criterion `NOT_MET`)
goes to a fresh implementer, who applies each finding with a commit or rejects
it in writing in its report, and hands back a receipt verified as the
implementer's is; the next round then hands the lane's head to every validator
again, so no verdict stands over a head it did not read and a rejection is
judged by the validator it answers. The one exception is the round that reads the
landing's records commit where the mode is `auto`: it takes the two reviewers alone,
and one that does not pass takes no fix round, the lane going on to its pull request
to park, named for a person. The state records every round with the head
it judged, each verdict, and the audit's receipt and range.

**The review set** (itd-2610240922461281, spc-2610240951109420;
itd-2611101419006280, spc-2611101423523725). A new run reads once, through the
layered reader, how many reviewers each code-review role runs, at which model
class and at which effort, and keeps what it read whatever the files say later.
The four classes are `research`, `top`, `default` and `small`, strongest first.
`review.reviewers` is one or two classes for both roles or a list per role,
each role taking the highest layer that sets it, else one reviewer by default,
at the bundled `research` class (iss-2612021707229946); a second reviewer is
the list's to ask for; `review.max_reviewers` is the machine's ceiling, 1 or 2
and 2 when unset, which clamps a longer list, with one line on stderr naming
both files where the list is a repository's;
`models.classes` is the class map and `models.effort` each class's effort (one
of `low`, `medium`, `high`, `xhigh` and `max` for every class, or one per class,
`high` unless named), both read from the machine's file over the bundled
default, a repository's value being skipped with a warning. `review.judge`
names one class, else the bundled `top`, which is stored `waiting` until a
judge's agent has cleared itd-81's calibration gate and `active` from then on,
fixed at the run's start; a waiting judge is never launched, awaited or
counted. Where a role's two reviewers disagree, an active judge is handed both
returns and the head once every validator has returned, the gate asked again as
it launches; it may strike only a failing finding of that role, each strike
with its reason, and passes nothing: a struck finding leaves the fix brief, and
a round whose failing findings are all struck still opens a fix round. The
round's judge keeps each location it struck and its reason, which outlive the
round's findings, so the run record, in its JSON and its text, shows each
strike's reason once the run is finished. Two cases keep only the count
struck: a state trimmed to its size limit, which drops the oldest judge's
strikes once no round carries findings, and a version-28 run whose struck
round's findings were already dropped; the text record then says that judge's
strikes were not kept. A judge a configuration file names is refused at the `review` stage
until an agent has cleared the gate, as is any fault in the others, before
anything is written. A file naming an old class (`middle`, `below`,
`smallest`) is refused with the mapping, and a machine class map that sets
`top` without `research` is refused. The effort rides with each class into the
request a runner is handed, which the claude runner passes as its effort flag
and the opencode runner records as not passed; a role launched with no class
keeps the harness's own effort. Every surface shows a class with its model and
its effort. The `intent-auditor` keeps its single run. A round hands a role's
reviewers out in consecutive steps on its one head, each taking a slot, and
once they have all returned its `comparisons` records whether they disagree,
one verdict passing and another failing. The comparison decides nothing: any
reviewer that fails fails the round. A run started before review sets runs one
reviewer per role.

The audit passes a round only when it judges every criterion met: a criterion
it could not decide (`INCONCLUSIVE`) fails the round exactly as a `NOT_MET` one
does, and the fix brief names it as undecided, so the lane never lands on an
audit that decided nothing (ruling DQ1a, 2026-09-29: an undecided audit reopens
the work, never closes like a pass). A return the loop reads but cannot take as
a verdict its request issued is refused, records no verdict, starts no fix round
and counts against nothing (itd-50, criterion 5). Handed
in finished, it writes
one line in the run record at the `audit-inconclusive` stage, naming the lane,
the round, the return's path and the sha256 of its bytes with at most 200 bytes
of the reason, once per lane and round whatever return is handed in. A return
the loop takes up itself, whose agent may still be writing it, and one refused
at the read (past its cap, or not a regular file) write no line; the refusal
names the file.

**An unmeetable criterion** (itd-50, criterion 2). The auditor may judge a
`NOT_MET` criterion unmeetable as written, giving the reason no delivery can
meet it in the criterion's `unmeetable` field; the ingest refuses the field on
any other verdict and refuses it blank. The intent's own audit ingest, run
after the merge, keeps the reason in the audit notes, under the criterion; a
build writes no audit notes for it, since the loop ingests only a passing
round's audit, at the landing. A round whose audit judges a criterion so starts
no fix round, whatever the cap leaves: the lane stops at the `handed-back`
stage as below, and the reason is kept in the run alone, in its `hand_back`
record, which names each such criterion with the auditor's reason, made safe
to show and bounded, and in the run record; the step's result and every later
refusal say it.

**The fix-round bound** (ruling DR1; itd-50, criterion 2; the product thinker's
ruling of 2 December 2026). A round that does not pass once the lane
has taken the run's cap of fix rounds starts no further fix round. When every
finding it leaves is minor or nitpick, the lane goes to its landing, and the
landing's records commit files each finding as an open issue through the
ledger's capture: found at the finding's location, with its severity and the
remedy the reviewer named (or the ledger's machine remedy), and found during a
line naming the lane, the run, the round and the head it judged, by which a
killed landing finds what it already filed. A finding carries no severity of its
own, so the cap reads the narrowest sound one (dcn-2612021257543635): a failing
security reviewer is a security finding, a failing intent-auditor a major one,
and a ruthless reviewer's finding carries the tag its bullet gives it after its
location (`[critical]`, `[major]`, `[minor]` or `[nitpick]`, which its brief
asks for), an untagged finding, a failing return that locates none, and any
bullet under Findings that does not lead with its `file:line` reading as major,
and two findings at one location keeping the worse tag; a ruthless finding
tagged `[security]` or worded on security holds the lane as a security finding
does and is never filed in public; a finding naming no file the lane's worktree
holds, or a reviewer whose model the records commit cannot disclose, holds the
lane too. A round a landing's sync opens that passes withdraws nothing the cap
round left, and one that fails hands the lane back. The records commit that
files the findings goes to a review round of its own in every facilitator mode
and is pushed only once that round passes; a round of it that does not pass
hands the lane back with nothing pushed. A capture refusal that would recur
hands the lane back at its landing with nothing committed. Otherwise the
lane stops at the `handed-back` stage with a `hand_back` record (the
verdict `unachievable`, the round, the fix rounds it took, the last round's verdicts, the
returns of the validators that did not pass, and the criteria the audit judged
not met or could not decide). The step's result carries it and says so first;
the run record gains a `handed-back` line, and, for a run the pick
started, a `pick` line naming the pick falsified (itd-2609211116005482), the
intent's grounds entry left as written. The run starts nothing further for the
lane: every later step is refused at the `handed-back` stage naming the
hand-back, and building the intent again resumes the run and says the same.
Moving the intent to `drafts/` with its replan reason (itd-50's criterion 3) is
not made by this build: it is still promised and not delivered, and
itd-2612090409554137 holds the work (dcn-2701011734478773).

**The tier each round asks for** (itd-2609170822093401, Decision 1 and
criterion 10; spc-2609251028149555). Each validator a round hands out is asked
for the model tier its routing row names (the tables the delegating verbs
resolve), and the round records every role it hands out, its validators and the
fresh implementer its findings go to, in the state as the round's `routes`, one
record per role, with its `tier` where its route names one; the implementer has
no routing row, so its record carries none (Decision 6). A round that does not pass moves each role's tier for the next
round one step up the ladder `local`, `economy`, `frontier`, from the tier the
role ran at in that round, never two steps at once; `frontier` and
`host-decides` do not move. The record names the tier the role moved from
(`escalated_from`) and the failed round's gate output (`gate_output`: its
verdicts, the returns that did not pass and the criteria the audit judged not
met or undecided, held to 2 KiB and masked as the state's other free text is).
The run record says the switch, the step's result names the tier as `tier` and
in the line saying what to do next, and the role's brief carries the request block's routing section,
naming the escalated tier as the tier asked. A round that passes moves nothing,
up or down: a fresh round after it (a sync) keeps the tier the lane reached,
and a role new to the lane (the auditor on the closing lane) starts at its own
row's tier. A route that names no tier does not move: a role the step hands to
a runner (a machine route, or the per-invocation override naming a runner and
its model), a
review the reviewer route takes, a role whose `oracle.roles.<role>` points at a
provider, a row at `host-decides`, and the implementer, which has no routing
row. Each is recorded with the failed round's gate output and a note saying
why it does not move, and none is swapped for another route. An escalated tier
is resolved through the same legs and the same allowlist as any other, so it
refuses the step at the `validate` stage, naming the provider, only where a
connection serves the escalated tier and its allowlist does not admit the
route. No connection serves a tier today (a provider is reached only by a role
pointed at it), so an escalated tier goes to the host, named in the brief.
A routing table or provider configuration `step` cannot read is refused at the
`routing` stage before anything moves, and their non-fatal reports are said on
stderr, as a delegating verb says them. A round's `routes` is state schema
version 16's, so a file of version 15 or lower carrying it is refused.

**The landing** (piece 9; criterion 6). The land stage takes the lane to the
default branch one step per invocation, each recorded in the lane's `landing`
as it completes, so a killed invocation repeats the step that did not complete
and finds what it made rather than making it twice. The lane stays at `land`
until the last step, but for the review round its records commit takes where the
mode is `auto`, back at `validate`, and a sync.

1. It checks the lane's worktree is clean, an uncommitted edit to the lane's own
   spec record aside, which its commit carries, and its branch is at the head the
   validators judged, and decides whether the landing closes the spec: the
   lane that took the fidelity audit does.
2. In the lane's worktree it runs the spec's close (which ships the intent
   and parks the fidelity receipt) and ingests the verdict of the audit
   the lane took into that receipt, rather than asking for a second audit, read
   as the bytes the validate stage recorded it from, so a verdict whose digest
   is not the one recorded with it is refused before anything moves; and
   for every capture the lane's receipts declared fixed it runs the capture
   store's resolve with the lane's commit that fixed it. The close and each
   resolve stand on a dry run the loop draws itself (iss-2611281623098395, as
   [`06-capture.md`](06-capture.md) states it): the close and each resolve are
   drawn before the close is made, the ingest draws its own moves once the close
   is made, all of them before the first of those, and every move is drawn again
   immediately before it is made. So a close or a resolve whose first draw cannot
   be read whole leaves no record moved, while a refusal at the ingest, or at a
   second draw after the close, can leave the close made. A move already made
   stays, and the next step takes it from there. What a close ships and what holds it stay as the judged head has them, so an
   uncommitted change to them is refused, and what that head itself holds against
   the close (a hold, a drifted `spec_id`, a bundle member another open spec keeps)
   hands the lane back as `stuck`, naming it and the way out: save the lane's
   branch if its commits are wanted, since the discard deletes it, settle it on the
   default branch, put back anything uncommitted in the lane's worktree, discard the
   lane, and once the run's other lanes are finished or decided remove the run's
   directory and build the intent again. An issue's landing moves no intent or spec.
   Outside the records a store reads, in what the worktree holds, what it stages and
   any commit it finds on the judged head, the landing commits a file only if it is
   exactly what the repoint of its own records' moves writes over the head's, whether
   this landing moved them or the head already holds them moved: a file holding anything
   else stops it until that file is put back. A repoint that fails stops the call before
   its commit, and the next call repoints again. A commit found on the judged head counts
   as the landing's records only if that head is its one parent and it holds the lane's
   own moves, its step's mark, the audit on the intent's record and the trailers the
   landing writes; any other is refused until the branch is restored to that head. Inside
   a store the landing still carries an edit to a record, which the reader judges, and
   a record keeps the mode its writes give it: an ordinary file's, or the executable bit
   the judged head already had. An issue record the lane does not resolve is the
   exception: the landing commits a change to it only when the change is exactly what
   the repoint of the landing's own moves writes over the head's record, and it commits
   such a record added, removed or moved only when it is resolved from `open/` to
   `resolved/` and an intent the close ships names it in `related_issues` at the judged
   head, as the close's check on what it ships lets a person settle it. Such a resolved
   record must be what a resolve writes over the record it took out of `open/`: the same
   frontmatter but for the fields a resolve sets (`resolution`, `impact`, `shipped_in`,
   `resolved_by`, `production_mode`), and the same body after the repoint, with at most
   the one grounds entry a resolve appends; any other text is refused. The landing reads what it judges as the objects store it.
   It commits them on the lane's branch with a computed message carrying `Delivers:` (when the
   close ships the intent) and one `Resolves:` per capture, so RS005 and RS001
   find the records in the change. Unlike the pick's commit, whose text abcd
   computes, the records carry prose a model composed (the receipt's
   resolution note and grounds, the audit's verdict), so the message ends with
   an `Assisted-by:` per distinct model the lane's receipts reported, a bare
   `claude-*` id taking the `Claude:` vendor prefix; a lane whose receipts
   report none, or one in no form the trailer takes, is refused before any
   record is written. The commit is made with the repository's hooks running,
   so the commit-msg outbound gate judges it; a hook that refuses stops the
   landing with the records staged, and the step resumes once what the hook
   names is settled. On an intent lane whose spec lists its steps, the
   records first mark the lane's step landed on the open spec, a `- landed:`
   line naming the judged head, before any close moves the spec, so a later
   `abcd build` of the spec or a remainder close reads the step as landed
   (iss-2610110918418459); a step the branch already marks keeps its mark,
   and an issue lane marks nothing. A branch whose spec is not open, or lists
   the lane's step under another title, is refused at the landing's first
   step, before anything is written. A records commit that only marks the step
   carries abcd's text alone, so it declares `Assisted-by: abcd:<version>`
   rather than the lane's models. Every records commit also carries
   `Admitted-by:`, the rule the run's state says its lanes were admitted under
   (itd-2610301850454860), after `Delivers:` and `Resolves:` and before
   `Assisted-by:`: `build <spc-N>` for an intent's run, `build <iss-N>` for an
   issue's, and `drain <adr-N>`, the drain's rule record, for a lane the drain
   opened; an issue it names that no `Resolves:` line declares takes a `Refs:`
   line. The run's state records that admission at its start (`admitted`, with
   the rule record's path for a drain's lane), and a records step over a state
   without it is refused naming the field, before anything is written. A lane
   that marks no step, neither closes the spec nor fixed a capture still makes
   the commit, changing no file, as the record of its admission alone, under
   abcd's label; so does one whose resolutions the branch already holds, under
   the lane's models.
3. It pushes the lane's branch to `origin` only once the repository's
   preflight receipt (`.abcd/.work.local/preflight-receipts/<head>`, in any
   worktree git lists) names the lane's head, the gate the pre-push hook
   checks, read before any connection opens. Until it exists the lane waits
   for its full check, as a landing waits on the forge's merge, and every other
   lane carries on (ruling DR6d-2). The push is a plain `git push` from the
   checkout the run lives in, so the hook runs; nothing is skipped or forced.
4. It opens the pull request through the forge client the repository already
   uses (`gh`), with a title and a body written from the run's records (the
   step, the spec, the intent, the passing round's verdicts, the close, each
   resolved capture, and the `Delivers:`, `Resolves:` and `Admitted-by:` lines)
   and passed through the outbound scrub. The body ends with `Assisted-by: abcd:<version>`,
   abcd having composed it from record facts (the version as the pick commit
   names it), then one `Assisted-by:` per distinct model the lane's receipts
   reported, in the order first reported, since the change it describes carries
   those models' work and a squash merge may adopt it as the commit message; a
   lane whose receipts report no model, or name abcd as one, is refused before
   the forge is called, as the records commit is. After creating it, the loop re-reads the body the
   forge holds, and a session URL or tool footer the harness appended is
   stripped and the body read again; one that survives is refused. A pull
   request a killed invocation opened is found by the forge's listing of the
   branch, never opened twice.
5. It asks the merge gate, the one decision `abcd land` asks too
   ([`38-land.md`](38-land.md)): the facilitator
   mode as the default branch's tip just fetched and
   `~/.abcd.noindex/config.json` declare it, and the merge rule of the ruleset
   mirror (`.abcd/work/rulesets/`) at that same tip, never the lane's checkout,
   so the lane's own commits cannot change either (decision 3) and the method
   it arms by is the default branch's now; the
   pull request author's permission on the repository; the approvals of the
   pushed head; and in `auto` a review receipt naming it. An unverified author
   arms nothing; a contributor's pull request arms nothing until an approval
   of its head by someone with write access counts; `human` arms the pull
   request of an author with write access only once an approval of its head
   counts (a review by someone else with write access, or the technical
   facilitator's approval recorded through `abcd land`); `auto` arms one only
   when a review receipt names its head. In `auto` the loop records a
   review receipt itself only from a pair that read the pushed head: its full
   round judges each resolution the lane declares, and its records commit takes a
   review round of its own before anything is pushed, scoped to that commit,
   unless the commit moves an issue's record that round was not told of or holds
   more than plain markdown of mode 100644, when the lane parks before any round,
   naming which. A round that does not pass takes no fix round: the lane goes on
   to its pull request and is left open, naming the finding, for a person. A gate
   that could not read what it asks leaves the lane at its arming for 30 minutes,
   asking again, then leaves it open saying why. An armed pull request goes into the merge
   queue by its method, or, where no queue gates the default branch, is armed
   as the forge's auto-merge with a merge commit; a forge that refuses
   auto-merge is refused at exit 2, saying so. A pull request the gate does
   not arm is left open, and the step's note, the run record and the run's
   status say "left open:" with the gate's reason; the lane is parked, and
   each later step asks the gate again, so an approval or a review receipt
   given since arms it, and otherwise the wait names the reason as it
   stands. A mirror file that cannot be read or parsed is refused, which
   arms nothing, and so is a `facilitator.mode` that cannot be read. Before arming, the loop asks the
   forge whether the pull request merges (`gh pr view` for its `mergeable`
   and `mergeStateStatus` fields), and one the forge reports `CONFLICTING` is
   refused at exit 2, unarmed, since the merge queue never takes it, unless an issue lane's conflict lies in declared generated files alone, or in no file when this checkout merges, when the lane enters its sync again, or, its head already holding the default branch, waits at exit 3 for the forge's verdict
   (iss-2610110908443341). Nothing is pushed to the lane while it is armed: an issue lane's sync withdraws the arming first.
6. It fetches the default branch and waits, exiting 3, until the pushed head
   is an ancestor of it, read by the parents the commits store; only then does it remove the lane's worktree (never
   forced) and delete the lane's branch at a tip the same check proves landed,
   and the lane is done. The removal is held to a dry run the loop draws itself,
   since an unattended drive has nobody to run one (iss-2611281623098395): the
   worktree git lists at the lane's path, its branch and HEAD, and each path in
   it no commit holds with what stands there, drawn before anything of the lane
   is removed and again immediately before git removes it. Only an unchanged row
   is removed, and the paths it listed are named in the run's record; a changed
   or unreadable one keeps the worktree and branch, the lane done all the same,
   and the record says why. The discard of a handed-back or a held lane is held
   to the same row: where it differs, a hand-back is still taken, its worktree
   and branch kept and the lane's discard named, unless the worktree now holds
   something uncommitted, or git cannot say whether it does, which refuses the
   hand-back, and a person's discard is refused. A removal git may have stopped
   partway refuses, saying that files may be gone and naming what the dry run
   listed. The wait names the forge's verdict, and `UNKNOWN`, a
   verdict the forge computes lazily and has not computed yet, keeps it
   waiting. A pull request closed without merging, or merged in a way that
   rewrote the head, is refused and nothing is cleaned up, and so is an open
   one the forge reports `CONFLICTING`, at exit 2: it needs a person, so it is
   not the merge's contention wait. An issue lane whose conflict lies in declared generated files alone, or in no file when this checkout merges, enters its sync again instead, an armed merge withdrawn first. One whose head already holds the default branch keeps the exit-3 wait. Either sync is refused for a person when the lane failed or parked over its records commit, since a fresh round would not hear of why.

   Each wait of an armed lane whose default branch a merge queue gates also
   reads the pull request's place in the queue, since the forge can leave one
   there unseen (spc-2609212015054359 step 5, iss-2610090642376032). In the
   queue, the wait names its place. A stuck entry, one the loop's account queued
   at the pushed head that is still `UNMERGEABLE` 30 minutes after a step first
   saw it, goes past the same fence and merge gate and only then is dequeued and
   queued anew. Once three tries are counted at one head, the step is
   refused, saying what to do, its entry left in the queue; no hand-back is
   recorded, and a drain reads the lane as waiting. Only a step that ends in a recorded line
   counts its try, so one cut off by a lost network, say, does not, and a head
   can see more than three. Armed and `CLEAN` outside it, the land fence
   is asked as at the arming and the pull request is queued, pinned to the
   pushed head; where the forge refuses that, auto-merge is toggled once the
   arming is thirty minutes old, since the forge may queue it by itself
   meanwhile, and an arming the forge will not make again is refused, naming
   the command that re-arms it. Open, outside the queue and no longer armed is
   armed again where the merge queue itself removed it (itd-2611141610201875,
   spc-2611251808377435 step 1): the removal's actor is the queue's own
   application and its reason is not `manual`, and the removal is later than
   the loop's own last arming of the pushed head (`armed_at`), than the removal
   it last armed again for (`rearmed_removal`), and than the last arming or
   withdrawal the forge records on the pull request's timeline. The fence and
   the merge gate are asked again, so the reservation must still be the
   person's and no release hold may stand, and the arming is the queue's method pinned
   to the pushed head, at most three times at one head (`rearms`, cleared by a
   resync to a new head). The step exits 0 at land with a one-sentence note
   naming the removal, its reason and `armed again, N of 3 at this head`. The
   reason chooses nothing else: the forge's data cannot tell the change's own
   failure from another's. A person's removal, and a person's withdrawal or
   arming after the removal, are never armed over, nor is a fourth removal at
   one head. Each is refused at exit 2,
   naming the forge's reason, the checks that failed on its last merge group
   (quoted as the forge names them), why the loop did not arm it again and how
   many times it did, that the failed run's log is to be read first, since a
   check that judges the tree ends the same at the same head, the
   `gh run rerun <id> --failed` of the failed run and
   the `gh pr merge` command that arms it again. A gate refusing the head
   leaves it open with the gate's reason instead, asked again on each step,
   and a gate, mode or holds that cannot be read arm nothing. While a release
   being cut holds merges the lane waits on the hold instead, at exit 3, since
   the hold withdraws armed merges and re-arms them after. A head on the forge other than the one pushed, outside the queue,
   is refused and neither queued nor re-armed. A place that cannot be read leaves
   the ordinary wait, saying so. A drain's move takes this step for an armed lane the
   forge lists outside the queue ([`35-drain.md`](35-drain.md)).

   The forge computes mergeability without the merge drivers `.gitattributes`
   names, so a lane that appended to a `merge=union` file the default branch
   also appended to merges cleanly here and conflicts there. A conflict
   refusal names what the checkout can say: the files a merge of the default
   branch and the pushed head conflicts in with every merge driver switched to
   git's built-in text merge (`merge-tree`, which writes no ref, index or
   worktree, from the merge base the commits' stored parents give, with no
   replace ref, graft file or commit-graph in force, since the forge sees
   none of them), and the driver each carries at the pushed head ("GitHub reports a
   conflict; locally these files carry merge drivers the forge ignores, and
   conflict without them: …"), or
   that no local merge reproduces it ("GitHub reports a conflict this checkout
   cannot reproduce", a stale verdict that pushing a merge of the default
   branch makes the forge compute again). It writes nothing, and the loop
   neither pushes to the lane nor merges: the remedy is a person's hand merge
   in the lane's worktree (disarm, merge the default branch in, preflight,
   push, re-arm with the queue's method), or closing the pull request and
   handing the lane back.

**The run record and the transcripts** (piece 10; criterion 10). The record
verb reads a run's state back as its record: every lane with its spec step,
branch and heads, the implementers' receipts the loop verified with the model
each runner reported (as reported; the binary cannot verify it), every verdict
the loop recorded, round by round, the route that ran a receipt's or a return's
agent when a runner or the reviewer route ran it, the captures the lane fixed,
its pull request and what its landing did, the run's pending steps, every
fallback with the count per runner or route and per role, the transcripts
captured and
the record's lines, in text and JSON. On a complete run, the record verb
captures each transcript it is named into the history store as the history
verb's capture of one path does, one capture per path, and records it in the
state with the session it was stored under; a run in progress is refused, since
the record's transcripts are the run's, captured at its end. A capture that
fails stops the call, with the transcripts before it recorded.

## The auto-plan

The auto-plan is a build run that takes the planning path on a draft with
nobody present (decision 6, step 11). Planning by hand is the product
thinker's sign-off and stays the human's act; the auto-plan is the one other
door, and
adr-2610310235000654 records what stands in for the sign-off: recorded
decisions, grounds present, criteria provenance, and two review receipts.
Each part is a field the record carries, or a verdict the loop recorded
itself, so nothing is inferred. The record-only parts show that the record is
complete, not who wrote it: the grounds row reads the last ground no run's
pick wrote, and the provenance row that `origin` and `production_mode` are
stated in the vocabulary. For a draft an agent wrote end to end, the two
reviews are the only gate on what it says.

- **The start** checks the record-only parts in place of the readiness gate:
  the draft carries its criteria, asks no open question, answers its claim
  sections (a scope condition not yet stamped passes, since the plan stamps
  it), is one the plan takes (a kebab-case slug, no `spec_id` set), carries
  `pursued:` as its last ground no run's pick wrote, states its `origin` and
  `production_mode`, is not held, names no unsettled blocker and cites no
  decision the person's review kept as in force (`kept_decisions`, the
  build's row); the peers check is the build's. A draft short of any is refused, writing nothing. An
  intent already planned has nothing to plan, so the build runs as without
  the flag.
- **The lane** takes two stages instead of five. `plan-review` hands the
  draft to two fresh adversarial reviewers in turn, one for design and
  feasibility and one for record discipline (the proven pair the
  adversarial-review principle names), always on the host's agents, and the
  loop records each verdict from the reviewer's own return, as it does a
  validator's. `plan` checks the substitute again on the record as it stands,
  marks the lane as planning, and on its next step runs the plan in the run's
  checkout, as a person's plan does. A record it finds already planned is
  never counted as the run's plan: before the mark another act planned it,
  and after it the run cannot tell its own stopped step from another act, so
  the lane is handed back and the planned record left as it is.
- **Bound to the bytes reviewed.** The start records the draft's digest, and
  either stage hands the lane back with the draft unplanned when the bytes
  changed or the draft moved: otherwise the reviews would vouch for a text
  they never read. The plan itself compares the digest under the intent
  store's lock. The start records a digest of the checkout too, over its
  HEAD, its index and every file the ignore rules admit outside the local
  tier, so a change anyone makes there during the reviews or before the plan
  hands the lane back. For the index it covers the tree the index writes and
  every entry with its flags (intent-to-add, skip-worktree and
  assume-unchanged included, the cached file stats not); an index path that
  is not a regular file, or an index past 1 GiB, is not read, and the lane is
  handed back. Ignored files and the git directory are not covered,
  and the local tier is left out by design: the run's state and the
  reviewers' returns are written there, as they are for the build's
  validators.
- **A finding goes back to the person.** The build's validators send findings
  to a fresh implementer; a plan review's would rewrite the person's record,
  which is the judgement the sign-off stands for, so a review that does not
  pass hands the draft back for the planning interview.
- **It stops at the plan.** A planned intent still needs its spec's steps
  before the build takes it, so the run ends complete with the plan written,
  and says so; the spec author is not built here.

## A session off a profile

While the away mode holds, a build that starts or resumes a run, whether the person
named it or abcd picked it, prints the off-profile line after the move, on the terms
[`26-mode.md`](26-mode.md#a-session-off-a-profile) sets out (dcn-2611041550129278). A
resume prints it too, because the session resuming may not be the one that started
the run. In the managed mode nothing prints. The line reads one setting and proves
no wall.

## Approval prompts while it runs

A run is unattended: nobody is at the terminal to answer the host's approval
prompt for a shell command, so a prompt would stall the run until someone came
back (iss-2610171110154902). The plugin's `PermissionRequest` hook, matched to
the shell tool, refuses the prompt while a build runs for the session's checkout or the session is one of a
running build's lanes. A build counts while its run is unfinished and its state
was written within the reservation lease, two hours: a run idle past it is one
the reservation already treats as abandoned, so a checkout holding old
unfinished runs does not count as running one. A run with a lane handed back
or held does not count either: it waits on the person, who is then at the
terminal taking the work over. So refusal stops when the run finishes, hands a
lane back or holds one, or after two hours with no activity; no verb ends a
run early, so a person who interrupts a build and carries on by hand sees the
prompts again two hours after the run last moved. The refusal tells the agent to
rewrite the command so it needs no approval, each step its own plain command
and a script's steps on the command line rather than in a file, a heredoc or a
`bash -c` string, or to skip the step and say why in its report. It is the
same every time the prompt comes back, and the hook never grants a prompt: an
approval given to a retry would let any command past every check by being sent
twice. A lane started through the claude runner runs with the host's hooks off
(`--bare`), so the hook never sees its prompts; the guard answers them as that
runner's permission prompt answerer. In every other session the hook says nothing and the host's prompt
shows as usual, unless the person is away (the autonomous mode), when the
prompt is refused the same way whatever runs. A new run, and a pick as it starts one or begins a series,
says once on stderr that the prompts are refused while it runs; a
resume says nothing.

## Exit codes

`0` done, including a resumed start, a stage that re-tells an await, a call
that closes an elapsed window, and a complete run; `2` refused, naming the stage, the reason and the remedy, with
nothing written but, on an issue run, the refusal logged on its lane; `3`
contention: a peer holds the intent, another copy its reservation, the run is
paused, the run state is locked by another invocation, a landing waits for its
pull request to merge, for the preflight receipt its push needs, for the
forge's verdict on a head already holding the default branch, or on a release
being cut, or a lane waits on the shared outage
probe with nothing else to move. A refusal in the JSON form is its
own document before the error envelope, with the stage (`refusal.stage`), the check, the reason and
the remedy as fields.

## Where this sits

- The intent and its decisions: itd-2609201916151817; the design record:
  spc-2609202134338445, whose Progress section says which pieces have landed.
- The pace and the window clock: itd-2609201925079472 and its design record,
  spc-2609202134341288; the layered reader it resolves through is the model
  tier's (itd-2609170822093401).
- The worktree store the lane's checkout lives in: itd-2609091014076309
  (shipped), the rule it enacts, adr-2609091248200336, and the
  location that rule's successor sets, adr-2610031751065746.
- The shared run state and the claim the peers check reads:
  [`27-implement.md`](27-implement.md).
- The pick: itd-2609211116005482 and its design record, spc-2609212015048113.
- The runner a routed role goes through: itd-2609201916056194 and its design
  record, spc-2609221533057881 (`internal/core/runner`).
- The plugin surface: `commands/build.md`.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd build`

Sub-verbs: `abcd build next`.

| Flag | Type |
|---|---|
| `--auto-plan` | bool |
| `--fix-rounds` | string |
| `--pace` | string |
| `--release` | bool |
| `--session` | string |
| `--sub-agents` | string |
| `--take-over` | bool |

### `abcd build next`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--fix-rounds` | string |
| `--max` | int |
| `--pace` | string |
| `--session` | string |
| `--sub-agents` | string |
| `--until-empty` | bool |

<!-- surface-appendix:end -->
