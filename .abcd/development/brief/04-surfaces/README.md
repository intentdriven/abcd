# Surfaces — User-Facing Commands

This is the register of what a person can ask abcd to do. Each row names one
command, says in one line what someone gets from it, and points at the chapter
holding its contract. The one-liners are deliberately thin: a chapter is where a
claim about behaviour belongs, and a summary that repeats it is a second copy to
keep true.

Not every row ships. The **Status** column is machine-checked, and
[`06-delivery/`](../06-delivery) carries the delivery state in detail. Verbs that
are wiring rather than user-facing surface are listed separately under
[§ Operator-internal verbs](#operator-internal-verbs).

The rows are in order of command name, the bare `/abcd` first, so a new surface's
row goes where its name sorts and two branches that each add one change
different lines. The **#** column is the number the chapter's file name carries;
it does not order the table.

| # | Command | Status | Purpose | File |
|---|---|---|---|---|
| 8 | `/abcd` | shipped | Find out where you are, or what one record id is and what to do with it | [`08-abcd.md`](08-abcd.md) |
| 41 | `/abcd:agents` | shipped | List the agents abcd started for a session or a run and add up their tokens, cost and API time, from the launch ledger on this computer | [`41-agents.md`](41-agents.md) |
| 1 | `/abcd:ahoy` | shipped | Install abcd into a project, and see what is installed and what is missing | [`01-ahoy.md`](01-ahoy.md) |
| 38 | `/abcd:announce` | shipped | Post a short fixed-form announcement on the shared remote, so every other session, under any account, on any machine or in the cloud, sees what this one is doing | [`38-announce.md`](38-announce.md) |
| 20 | `/abcd:banlist` | shipped | Declare the names this repo must never publish, and stop them at commit time | [`20-banlist.md`](20-banlist.md) |
| 34 | `/abcd:build` | shipped | Start the loop that takes one READY intent to delivered, refusing while a question is open or a peer holds it | [`34-build.md`](34-build.md) |
| 6 | `/abcd:capture` | shipped | Get an observation out of your head and into a ledger in one line, and act on it later | [`06-capture.md`](06-capture.md) |
| 40 | `/abcd:checklist` | shipped | Keep this working copy's checklist on disk, so what a session is doing survives a compaction or a crash | [`40-checklist.md`](40-checklist.md) |
| 36 | `/abcd:dashboard` | shipped | Open the project from a phone or another computer on your own Tailscale network, through a server that answers only the devices Tailscale names | [`36-dashboard.md`](36-dashboard.md) |
| 24 | `/abcd:decide` | shipped | Record a decision as one file that merges cleanly, list every decision newest first, or mint an ADR with its id, date and skeleton | [`24-decide.md`](24-decide.md) |
| 2 | `/abcd:disembark` | shipped | Carry the reasoning out of a project into a portable lifeboat, without writing to the project | [`02-disembark.md`](02-disembark.md) |
| 10 | `/abcd:docs` | shipped | Find documentation that has gone stale, and maintain the citation baseline | [`10-docs.md`](10-docs.md) |
| 35 | `/abcd:drain` | shipped | Work the open ledger unattended: preview with `--dry-run` which open issues a machine may fix alone and in what order, then run it one lane at a time, routing every hand-back by its kind | [`35-drain.md`](35-drain.md) |
| 37 | `/abcd:embargo` | shipped | Keep a privately reported security advisory off the public ledger until its fix ships, then close or publish it on an approval of exactly what it shows: yours, or the session's own where auto grants the act | [`37-embargo.md`](37-embargo.md) |
| 3 | `/abcd:embark` | shipped | Unpack a lifeboat's records into another repository, refusing the whole write on any conflict | [`03-embark.md`](03-embark.md) |
| 45 | `/abcd:experiment` | shipped | Read back what a comparison of models on this repository's own work found, and keep the start of one to the person | [`45-experiment.md`](45-experiment.md) |
| 41 | `/abcd:explain` | shipped | Ask the running binary how to call one of its commands, or what shape an input must take at the schema version it reads, instead of trusting a page that may be older | [`41-explain.md`](41-explain.md) |
| 17 | `/abcd:guard` | shipped | Find out whether a shell command is safe to run, and what to run instead | [`17-guard.md`](17-guard.md) |
| 11 | `/abcd:history` | shipped | Keep session transcripts as a local, redacted corpus this project can study | [`11-history.md`](11-history.md) |
| 18 | `/abcd:ideate` | shipped | Put a big, unproven idea through an admission gauntlet and record the verdict either way | [`18-ideate.md`](18-ideate.md) |
| 19 | `/abcd:identity` | shipped | Make every surface say the same thing about the project, and see the diff that would fix one | [`19-identity.md`](19-identity.md) |
| 27 | `/abcd:implement` | shipped | Share one autonomous run between two sessions: claim a record before its lane, keep the second session inside its bounds, and compare the ways of dividing the work from the run log | [`27-implement.md`](27-implement.md) |
| 30 | `/abcd:inbox` | shipped | Read the reports managed repositories filed, and promote one to a capture that names the sender only by its root-commit key | [`30-inbox.md`](30-inbox.md) |
| 5 | `/abcd:intent` | shipped | Say what you want to build as a press release, and find out whether it is ready to implement | [`05-intent.md`](05-intent.md) |
| 31 | `/abcd:lab` | shipped | Run a lab against a pinned snapshot of the repository and harvest what it found, with the evidence kept out of the repository | [`31-lab.md`](31-lab.md) |
| 38 | `/abcd:land` | shipped | Push a branch once its preflight passed and queue its pull request where the merge gate allows, resumable by running it again | [`38-land.md`](38-land.md) |
| 42 | `/abcd:landings` | shipped | Say how each change landed on the default branch and the rule that admitted it, and trace one commit to the landing that brought it | [`42-landings.md`](42-landings.md) |
| 4 | `/abcd:launch` | shipped | Preview what a release would ship, and cut one by deriving its version and changelog from the record | [`04-launch.md`](04-launch.md) |
| 7 | `/abcd:library` | shipped | Keep the documents you consult and the cited pages distilled from what the project reads, record what each source changed, and ban the confidential ones' names at commit time | [`07-library.md`](07-library.md) |
| 16 | `/abcd:lint` | shipped | Check whether this repo still conforms to the working conventions | [`16-lint.md`](16-lint.md) |
| 37 | `/abcd:memory` | shipped | Keep short lessons an agent would otherwise relearn, stamped with who wrote them, when and in which session, and refused when they would hold a secret, a private name or a network address | [`37-memory.md`](37-memory.md) |
| 26 | `/abcd:mode` | shipped | Say whose answer the agent loop is waiting on, so the status line and the board show it, or that you are away and sessions should work on | [`26-mode.md`](26-mode.md) |
| 44 | `/abcd:needs` | shipped | Keep the list of outside tools a repository needs, and record, on the person's word alone, where each lives on this computer with its fingerprint | [`44-needs.md`](44-needs.md) |
| 8 | `/abcd:peers` | shipped | See what the sibling worktrees and local branches hold before capturing, fixing or filing anything | [`08-abcd.md`](08-abcd.md) |
| 23 | `/abcd:reading` | shipped | Assemble what a cold reading may see, prove it, and validate what comes back | [`23-reading.md`](23-reading.md) |
| 9 | `/abcd:reflect` | shipped | Look back on a cut release in a short interview, and file what it taught as its retrospective | [`09-reflect.md`](09-reflect.md) |
| 29 | `/abcd:report` | shipped | Tell abcd about a defect or propose an enhancement from a repository it manages, into an inbox in your own account | [`29-report.md`](29-report.md) |
| 37 | `/abcd:reserve` | shipped | Reserve an issue, intent or release on the shared remote before starting it, so another person, computer or hosted session sees it is taken | [`37-reserve.md`](37-reserve.md) |
| 32 | `/abcd:scribe` | shipped | Build the ledger scribe's context from the ledger alone, and ingest what it transcribed without letting it author anything | [`32-scribe.md`](32-scribe.md) |
| 37 | `/abcd:session` | shipped | Run the relay a team's live brief session goes through, on the host's machine over Tailscale Serve or on the team's own relay, write that relay's blueprint, and write the session's static page | [`37-session.md`](37-session.md) |
| 22 | `/abcd:site` | shipped | Render the project website from the repository's own text, and gate what it publishes | [`22-site.md`](22-site.md) |
| 43 | `/abcd:start` | shipped | Start a session on abcd alone, on a separate login it makes where the account holds none, after one short launch shows nothing the printed list does not name | [`43-start.md`](43-start.md) |
| 39 | `/abcd:status` | shipped | Read everyone's status on the shared remote: the announcements every session posted, who holds which reservation and each release being cut | [`39-status.md`](39-status.md) |
| 40 | `/abcd:sweep` | shipped | See every worktree, branch, reservation and inbox report a repository has left lying around, and clear only what is provably finished | [`40-sweep.md`](40-sweep.md) |
| 21 | `/abcd:update` | shipped | Complete a chosen update of the installed binary, verified and atomic | [`21-update.md`](21-update.md) |
| 1 | `/abcd:worktree` | staged | Keep session and agent worktrees in a machine-scoped store rather than beside the checkout; no `/abcd:worktree` page exists, and the store's verbs ship as `ahoy worktree add`, `list`, `prune`, which reclaims merged, clean worktrees and a quiet one the person names, and `trim-cache`, which keeps the Go build cache under its limit ([itd-2609091014076309](../../intents/shipped/itd-2609091014076309-session-and-agent-worktrees-live-in-a.md)); its layout is in [`../05-internals/03-configuration.md` § The worktree store](../05-internals/03-configuration.md#the-worktree-store) | [`01-ahoy.md` § The worktree store](01-ahoy.md#the-worktree-store) |

## How much of this table a machine keeps honest

The **Status** column is machine-checked: the `surface_coverage` record-lint rule,
the row-level presence check over this index, asserts every `shipped` row has a backing surface (`commands/<name>.md` or
`skills/<name>/`) and every `staged` row has none — and, in reverse, that every
command file and skill directory has a row here. The bare `/abcd` top-level names
no sub-verb, so its command file is the rule's configured bare command and is
exempt from the file check.

The same rule sweeps a third directory, `agents/`, whose prompt files a harness
registers as invocable agents. It holds them to the table in
[§ The agent pages](#the-agent-pages) in both directions: every markdown file
directly under `agents/` has a row there, and every row there names a file that
exists, so an agent page added or removed without the same edit to the table
fails the record gate (iss-2610110456358519). A directory under `agents/` holds
an agent's fixtures and is not an agent.

The grain extends **inside** each row (spc-27, adr-40 decision 6): every surface
file in this directory carries a `## Sub-verbs` table recording, per verb, its
adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a non-assessment
verb) and whether it is `shipped` or `staged`. A verb with no sub-verb carries
the table with its header alone, so an empty table is a recorded fact rather than
a missing one, and a file without the table is a finding whatever its verb
registers. The rule checks each table against the committed command-tree
snapshot in both directions: a `shipped` row must be registered, a `staged` row
must not be, a registered sub-command must have a row unless it sits in a hidden
subtree (`launch smoke-pages` and `dashboard serve` today; `loadSnapshotSubVerbs`
in `internal/core/lint/subverbs.go`), and a sub-command-bearing verb cannot lack
a file entirely. The bare command, and any host-delegated
surface (a page with no verb; the list is empty today), are exempt from that
comparison by explicit configuration, never silently, and from nothing else:
their tables are still required and format-checked.
Operator-internal verbs are absent from this registry by design.

The surface-grain `Status` enum stays two-valued: there is no `partial`, because
the sub-verb rows carry that granularity, so a row may honestly read `shipped`
while its table shows which sub-verbs are still `staged`.

What none of this checks is prose. The tables pin rows and sub-verbs to the
command tree, and every `surface_coverage` finding opens by naming itself the
row-level presence check, so a green run is never read as a statement that a
chapter is correct (iss-246).

## The generated appendix

A chapter's shape — its verbs' flags and sub-verbs — is derived, never
hand-written ([adr-2609231028044006](../../decisions/adrs/2609231028044006-surface-chapter-shape-claims-are-derived.md),
invariant 18 in [`02-constraints/03-invariants.md`](../02-constraints/03-invariants.md)).
Every chapter in this directory ends with a generated appendix between two
marker comments, composed from the same walk of the command tree that builds the
compatibility snapshot. This register's **Command** and **File** columns are
what map a chapter to its commands, so a chapter with no row here, or a row
naming a chapter that does not exist, is refused by name, as is a chapter
without its markers. The generator still writes every other chapter and then
exits 1 naming each refusal, and the drift test fails the same way. A chapter whose
command the tree does not register carries one sentence instead, so no chapter
lacks the block: a staged design target's says there is no shipped surface, and
a host-delegated command's, whose row here reads shipped, says it ships as a
command page with no verb, so the block never contradicts its own row.

Two tests in `internal/surface/cli` hold it, and both run in `go test ./...`,
so in `make preflight` and in CI. `TestSurfaceAppendicesMatchCommandTree`
regenerates every appendix and fails naming the chapter and each missing or
stale line. `TestSurfaceChapterProseStatesNoShape` fails, anywhere above the opening
marker, on a flag the command tree registers (long, or its single-dash
shorthand), on a sub-verb's command path written as an invocation (backticked,
fenced, or prefixed with `abcd ` or `/abcd:`), and on a backticked name of one
of the chapter's own sub-verbs. Another program's flag and the same words as
plain English are prose. Only the `## Sub-verbs` table and its standard note are exempt,
because the rule above checks them. Exit codes, output fields and what a verb
refuses stay prose and stay a review-grain claim.

**Adding a surface.** Add its row to the table above, where its command name
sorts, and its chapter to this directory, end the chapter with the two marker
lines (the generator's refusal prints them), and run
`go generate ./internal/surface/cli`. That regenerates the snapshot and every
appendix. Keep flags and sub-verb spellings out of the prose: say what the
surface is for, and let the appendix say how it is spelled.


## How the help lists the verbs

`abcd --help` lists the verbs a person runs under five labelled groups, in the
CLI output style: a title, one line on what abcd is, the usage, each verb with a
short phrase, each flag with a short phrase, and two closing lines naming a
verb's own `--help` and `abcd --help --agent`, all within 52 columns
(iss-2612071542595793). The phrases are the listing's alone, declared in the
surface manifest (`internal/core/surface/phrases.go`) beside the sentences, and
a test fails on a listed verb or a root flag without one. With `--agent` the
help is the long text: the root's sentence and its prose, two blocks, the
person's groups with each verb's whole sentence, then the verbs agents and hosts
call, each line naming the command page an agent reads next (itd-146), and each
flag's whole help. The two forms list the same verbs in the same groups; each
block sizes its own name column, and asking for the expanded list any other
way, on the bare call or through the help verb, is refused naming the one
spelling that works.
Every other command's own `--help` (and `abcd help <verb>`) is drawn in the
same style within 80 columns: the title block, one short phrase, the usage, its
sub-commands and flags with a short phrase each (a flag's phrase is the first
clause of its help), and one Run line naming `abcd explain <path>`, which
carries the command's sentence, each flag's whole help and, under About:, its
long help (iss-2612081045144420).

The table below has one row for each entry the help lists, in order of name, so
placing a new verb adds one line where its name sorts. An entry of more than one
word is a sub-verb the agents' block lists in its own right, and `completion`
and `help` are the framework's own commands, filed under set-up.

| Verb | Block | Group |
|---|---|---|
| `agents` | people | records |
| `ahoy` | people | set-up |
| `announce` | agents and hosts | — |
| `banlist` | agents and hosts | — |
| `build` | people | records |
| `capture` | people | records |
| `checklist` | agents and hosts | — |
| `completion` | people | set-up |
| `dashboard` | people | set-up |
| `decide` | people | records |
| `disembark` | people | portability |
| `docs` | agents and hosts | — |
| `drain` | agents and hosts | — |
| `embargo` | people | release |
| `embark` | people | portability |
| `experiment` | people | checks |
| `explain` | agents and hosts | — |
| `guard` | agents and hosts | — |
| `guard approve` | agents and hosts | — |
| `guard hook` | agents and hosts | — |
| `help` | people | set-up |
| `history` | agents and hosts | — |
| `ideate` | people | records |
| `ideate record` | agents and hosts | — |
| `identity` | agents and hosts | — |
| `implement` | agents and hosts | — |
| `inbox` | agents and hosts | — |
| `intent` | people | records |
| `intent audit ingest` | agents and hosts | — |
| `intent consistency ingest` | agents and hosts | — |
| `intent prepass` | agents and hosts | — |
| `lab` | people | checks |
| `land` | people | records |
| `landings` | people | records |
| `launch` | people | release |
| `library` | people | records |
| `lint` | agents and hosts | — |
| `memory` | agents and hosts | — |
| `mode` | agents and hosts | — |
| `needs` | people | set-up |
| `peers` | agents and hosts | — |
| `reading` | people | checks |
| `reflect` | agents and hosts | — |
| `report` | agents and hosts | — |
| `reserve` | agents and hosts | — |
| `rules` | agents and hosts | — |
| `scribe` | agents and hosts | — |
| `session` | people | set-up |
| `site` | agents and hosts | — |
| `spec` | agents and hosts | — |
| `start` | people | set-up |
| `status` | people | records |
| `statusline` | agents and hosts | — |
| `sweep` | people | set-up |
| `update` | people | set-up |

The placement is presentation. No verb is hidden, renamed, moved or nested by
it, every verb runs the same whichever block lists it, and the group titles
carry no adr-40 bucket meaning. `version` is the root's `--version` flag
(itd-2609212130136102), not a verb, so it is in neither block, and bare `abcd`
shows the installed version as the board's last line (itd-2610090831227812).
`changelog` is in neither block either: it merged into `launch` as its preview,
and `abcd launch --dry-run` renders the cut it showed beside the bundle report
(itd-2610090831227812). The product
thinker placed every verb on 2026-10-09 by who types it: a command a person
needs to do their job is a person's, and only a command no person types is
listed with the agents (itd-2610090831227812; its spec's verb audit cites each
ruling). Neither the help nor the plugin menu caps the person's list, and the
two list the same commands: the command pages whose `block:` is `people` that
back a verb are the verbs this help lists under the person's groups. `rules`
and `spec` sit with the agents, their lines naming `commands/ahoy.md` and
`commands/intent.md`; the marker block's `abcd rules` still runs, because the
verb is listed, not removed.

It is gated like every other surface claim. The committed command-tree snapshot
records each visible top-level verb's group and each listed entry's block, so a
regroup shows in its diff; the drift test and the release gate's stale-surface
refusal name every verb whose placement moved without a regeneration. A test in
`internal/surface/cli` fails on a visible top-level verb registered with no
group, and another holds each command page's `block:` frontmatter to the tree.
Two more hold the plugin menu to the same placement: every page says `block:`
as `people` or `agents`, every agents page carries the host's
`user-invocable: false`, which leaves it off a person's `/abcd:` menu and keeps
its name, and no people page carries that key; and the people pages that back a
verb are exactly the verbs the person's groups list.
A regroup is not a break: the surface diff never reads the placement, because it
changes no invocation.

## The sentence every verb opens with

Every visible verb and sub-verb carries one sentence naming what it does, what
it writes (or that it writes nothing), and when it refuses, in that order: the
doing clause, a colon, a writing clause opening with "Writes", a semicolon, and
a refusing clause opening with "refuses" or "never refuses", at most 160
characters, under the [writing-style guide](../../../../docs/reference/writing-style.md)
(itd-2609212113220149). The sentence is declared once, in the surface manifest
(`internal/core/surface/sentences.go`), and rendered from there byte for byte:
it is the line every command list prints (a parent's list, and the root's
groups and agents block under `abcd --help --agent`), the first line of `abcd explain <path>`, and, for a
top-level verb with a plugin page, that page's `description:`. The committed
command-tree snapshot records it, `go generate ./internal/surface/cli` writes
the pages' descriptions from it, and the generated CLI reference carries it,
which puts it under the docs lint.

A page that carries a host workflow its bare verb does not describe adds one
"use when" clause after the sentence in its `description:` and nowhere else,
because the host chooses which page to load from that description. The clauses
are declared in one map in `internal/surface/cli/sentences.go`, keyed by page
name, each one line opening "Use when", at most 300 characters. Two pages
declare one: `library`, which carries the register and consult workflows, and
`ahoy`, whose `install` carries the repository preparation. A page outside the
map has the bare sentence as its description.

It is gated. A test in `internal/surface/cli` walks every visible command and
fails naming the verb and the defect when a sentence is missing, lacks a clause,
runs past the cap, or differs between the manifest, the command list, the help
and the page (the page's declared use-when clause aside); a synthetic tree
proves it names each defect. A reworded sentence
is not a break: the surface diff never reads it, because it changes no
invocation. Adding a verb therefore adds its sentence to the manifest in the
same change, and the regeneration carries it to every place it appears.

## Bare invocation

Typing a verb with no arguments is how a person finds out where they stand
without having to remember a sub-command name. Most verbs answer with a
read-only render of their own state, and close on the next move where there is
one to name.

It is a convention rather than a universal, and the exceptions are where the
tree does not yet meet its own discipline. The group parents that once
printed usage render what they can read offline and without writing: `docs`
its citations and the brief's coverage, `history` the transcripts stored and
waiting, `guard` the hazards in force, `ideate` the verdicts recorded,
`identity` the surfaces in step and adrift, `scribe` the reading runs and their
items, and `session` where live sessions may run, beside its sub-verbs, since
a running relay keeps its sessions in that process's memory alone. `embark`
and `disembark` list their sub-verbs with one command each, because a lifeboat
sits wherever a person packed it and nothing records where. Their `--help`
still prints usage, and so does `--json`, as it always has. Bare
`abcd explain` prints its own help, because its operand is the command it explains. Bare
`abcd launch` refuses with a hint to pass `--dry-run`. Bare
`abcd build` refuses as a usage error because its one operand is the intent it
starts a run for; the run's state renders through `abcd implement status`. Bare
`abcd reflect` prints its usage, because its one operand is the cut release
whose retrospective seed it renders. Bare
`abcd drain` is the run itself, one move per invocation, so it is not a render;
what a drain would do renders through its dry run. Bare `abcd announce`
refuses as a usage error naming the kinds, because its two operands are the
kind and the item it announces. Bare `abcd reserve` refuses
as a usage error because its one operand is the record it reserves; the
reservations render through the full listing of `abcd peers`. Bare `abcd land` is the landing of
the checkout's current branch, so it acts rather than renders; it refuses on
the default branch, a detached HEAD or uncommitted work and pushes nothing. Bare
`abcd landings` lists the changes since the last release tag the default
branch reaches, so in a checkout with no release tag it refuses, naming where
the person can say the range starts, and lists nothing. Bare `abcd start` is the
start itself, so it acts rather than renders; anywhere but a person's terminal it
refuses and writes nothing. Bare `abcd experiment` is the start of a model
comparison, so it acts rather than renders; anywhere but a person's terminal it
refuses and writes nothing, and a finished comparison renders through its report.
Bare `abcd ahoy remote` lists its sub-verbs,
because its report is `abcd ahoy --remote`. Bare `abcd report` opens the editor on a
terminal and refuses anywhere else, because it files a report rather than
rendering one, and bare `abcd statusline` renders abcd's row only in a managed
repository, where it needs none of the payload the harness hands it on stdin,
and prints nothing of its own anywhere else. And `abcd
update` is a mutating fetch-verify-swap rather than a render at all. This
paragraph is the one complete enumeration of the exceptions; a chapter may
state its own verb's bare behaviour in a line, and the exception-table test
below keeps this paragraph complete. Each top-level exception is also recorded
with its reason in the front door's exception table; the group parents that now
render state are not in it. A test runs bare every other top-level
verb not hidden from the help, bar the framework's own `help` and
`completion`, and fails when one renders no state, so a verb added later is
either a render or a recorded exception, and this paragraph must name every
exception the table holds.

The hidden `hook` is outside that enumeration, the table and the test because
it is hidden: bare `abcd hook` prints its usage only, and the host calls its
entrypoints from the hook manifest (see
[§ Operator-internal verbs](#operator-internal-verbs) below). The framework's
own `help` and `completion` are not hidden, but both print usage bare, so the
test skips them by name and the enumeration leaves them out.

## Operator-internal verbs

Some verbs the binary registers carry no `commands/*.md` surface and no row
above, by design: the `surface_coverage` registry is the user-facing set, and
these are reached from the CLI or from the hook manifest alone. Each is listed
here with the record that delivered it, so the two tables together name every
verb the binary registers apart from the framework's own `help`.

| Verb | What it is | Delivered by |
|---|---|---|
| `rules` | Renders the active rule set; a positional `DOMAIN` scopes to one, and `--prompt` shows what one prompt would bring back to a fresh session. Read-only diagnostics over the hook-driven rule injection. | itd-3 (the modular rules loader); the loader it reports on is documented in [`05-internals/03-configuration.md`](../05-internals/03-configuration.md), and the verb in [The rules verb](#the-rules-verb) below |
| `spec` | The native spec store: bare invocation is a read-only status board, and `spec close` closes a spec and ships its linked intent (`planned/` → `shipped/`) only when no open spec is left naming it — an intent owns one or more specs, and `--remainder <slug>` mints the follow-on for a partial delivery in the same operation, carrying the closing spec's steps not marked landed. | itd-80 / spc-2 (intent lifecycle automation), adr-2609151513118583 (the 1:n relation); its lifecycle is documented in [`05-intent.md`](05-intent.md), and the verb in [The spec verb](#the-spec-verb) below |
| `hook` | Hidden from `--help`: fourteen hook entrypoints. Eleven are host hook entrypoints, live-wired from `hooks/hooks.json`. `prompt-router` injects the rules a prompt matches and then the memory notes and pages it recalls ([`05-internals/07-memory.md`](../05-internals/07-memory.md#9-retrieval--scope-aware-budget-bracketed-itd-39)), shrinking both by the context brackets as the session fills, and on the prompt that owes it sets the session's persona name as its title (itd-2610111707085098), and on every prompt re-asserts the session's hold on that name in the machine register ([`08-abcd.md`](08-abcd.md)), and `prompt-router-reset` clears the per-session ledgers and deletes the session's fill file so they inject again, and before a compaction records its time and trigger beside the checklist ([`40-checklist.md`](40-checklist.md#at-every-compaction)); `session-end` stages the session's own transcript, `subagent-start`, on `SubagentStart`, tells a starting sub-agent where the conventions file is and which commands print the rules ([`05-internals/03-configuration.md`](../05-internals/03-configuration.md#what-a-starting-sub-agent-is-told)), `subagent-stop` stages a finished sub-agent's transcript with its lineage and keeps one line for what that sub-agent skipped ([`11-history.md`](11-history.md#a-stopping-sub-agents-line)), and `session-start` files both away, says how many reports wait in the inbox ([`29-report.md`](29-report.md)) and reserves the session's persona name in the machine register ([`08-abcd.md`](08-abcd.md)); `question-answered`, on the question tool's `PostToolUse`, resets the presence badge once a question's answer comes back ([`08-abcd.md`](08-abcd.md)); `permission-request`, on the shell tool's `PermissionRequest`, refuses the host's approval prompt while a build or drain runs or the person is away, with nobody at the terminal ([`34-build.md`](34-build.md#approval-prompts-while-it-runs)), and records each prompt it refuses, and every shell prompt it sees in the checkout's local tier ([`17-guard.md`](17-guard.md#shapes-the-host-cannot-read)); `notification`, on the host's `permission_prompt` `Notification`, records an approval prompt left waiting then, and bare `abcd mode` counts both while its full listing lists them ([`26-mode.md`](26-mode.md)); `stop`, on `Stop`, keeps a session working while the person is away and work is owed, and `stop-failure`, on `StopFailure`, records a turn the host ended on an API error while the person is away ([`26-mode.md`](26-mode.md)). Two serve the dogfood store ([`05-internals/03-configuration.md`](../05-internals/03-configuration.md#the-dogfood-store)): every hook shim asks `dogfood-binary` for a finished build of the reviewed branch's tip to run in the installed release's place, and `dogfood-build` checks the declared remote and builds that tip, started in the background or run by hand. The last, `scheduled-refresh`, is what `prompt-router` starts in the background when the kept answer about a repository's scheduled workflow has aged, or a person runs by hand ([`39-status.md`](39-status.md#the-latest-scheduled-verdict)). The pre-tool-use adapter is `guard hook`, under `guard`. | itd-3 (the prompt router), itd-89 / spc-4 (the transcript clock), itd-103 / spc-16 (the guard hook); the transcript entrypoints are documented in [`11-history.md`](11-history.md), and the rule injection the router drives, with `prompt-router`'s two outputs — the injected block and the `--json` envelope that names the active-domain set for a client that snapshots rules — in [`05-internals/03-configuration.md`](../05-internals/03-configuration.md#the-prompt-routers-output); the generated CLI reference omits every `hook` entrypoint, as it omits every hidden command |
| `completion` | The CLI framework's generated per-shell autocompletion scripts. | No record: generated by the CLI framework, not designed here |
| `statusline` | The harness-invoked status-line render: the harness runs it on every refresh with its payload on stdin, and it prints abcd's row in a managed repository or runs the user's recorded previous status command everywhere else. Its one write, on the path that renders abcd's own row, is the session's fill file under `~/.abcd.noindex/fill/`, from which the prompt router reads how full the session is. `ahoy install` wires it; no user invokes it. | itd-200 / spc-70 (the presence badge); the row and the state behind it are documented in [`08-abcd.md`](08-abcd.md) |

### The rules verb

`abcd rules` renders the rule set the prompt router draws on, read-only. It loads
the bundled default domains, then the machine's `~/.abcd.noindex/rules.json`, then the
checkout's `.abcd/rules.json`, each layer replacing a field wholesale, and reads
the checkout from the root the loader resolves for the working directory.

- **At a terminal**, bare, it draws a summary: the domains counted active and
  dormant, each a tree row with its rule count, largest first, and the
  overrides counted by layer; with a `DOMAIN`, that domain's rule count (split
  into those sent ahead and those the guard carries, where it carries any) and
  each rule's first line, numbered. `--full` prints the listing below there
  instead. Off a terminal it always prints the listing, byte for byte, since an
  agent reads it: the hook names `abcd rules <DOMAIN>` for the rules it could
  not send. `--full` beside `--prompt` exits 2.
- **Bare**, the listing renders every domain whose state is not dormant, under a
  `# abcd rules — N domain(s) active` heading, one `## NAME` block per domain. A
  domain an override names reads `## NAME (user override)` or
  `## NAME (repo override)`. With the kill switch set it prints one line naming
  every file that set it, and with no active domain it says so. The JSON form
  carries `disabled` and the `domains`, each with its `source` (`bundled`,
  `user` or `repo`), recall keywords and rules.
- **`abcd rules <DOMAIN>`** renders that one domain, matched case-insensitively,
  whatever its state and whatever the kill switch, so a dormant domain stays
  inspectable. An unknown name exits 2.
- **`abcd rules --prompt "<text>"`** shows what that one prompt would bring back
  to a fresh session, running the prompt router's own path: the domains its
  words match, then the memory notes and pages it would recall, ranked together
  with each one's rank, score and the terms that scored it, and the form each
  would take (a domain `full`, `shrunk`, `pointer` or `over-budget`, a note or page `full`, `one-line`, `over-budget` or `too-large`) under the context bracket in force, with any layer or page that
  could not be read. `--fill <percent-used>`, the share of the context window
  used from 0 to 100, sets that bracket; without it the diagnostic has no
  session, so the fill is unknown and it renders the unknown-fill form.
  `--fill` without `--prompt`, or outside 0 to 100, is refused at exit 2 and
  renders nothing, as is a `DOMAIN` given with `--prompt`. The rules take what the away block and the facilitator line the hook reads first
  leave them, as on a session's first prompt, the one this shows (the hook's later
  prompts carry one line in the block's place, which leaves them more); the status block is not counted, since reading it takes in the
  status branches. On a drive's stage it reads the rules as the lane's base
  commit holds them and recalls no notes or pages, as the hook does there, and
  says it is on a stage, so an empty recall there reads apart from a prompt
  that matched nothing. It writes nothing: no session state is loaded or saved.
  The JSON form carries `stage`, `bracket` (its name, its `source`,
  `flag` from `--fill` or `unknown` without it, the share used when given, and
  the table's own words for the row), `domains` (each with the recall words that
  hit, or `*NAME` for a star activation, and its form), `notes` and `pages`
  (each with its layer, hits, rank, score, scoring terms and form, a page also
  with its `page:<filename>` key), `disabled`, true under the kill switch, when
  nothing comes back, and `unreadable`, each file that could not be read and why.
  The two forms are kept apart: a `DOMAIN` beside `--prompt` is refused, exit 2,
  since `abcd rules <DOMAIN>` renders one domain's rules instead, and `--fill`
  without `--prompt`, or outside 0 to 100, is refused, exit 2, with nothing
  rendered.
- **Diagnostics go to stderr, never stdout**, so the JSON form stays one
  document: a refused root, a domain skipped for carrying no rules, each
  bundled entry of a guardrail domain an override's list leaves out, and the
  question limits' line: a refused value (GRILL then states abcd's defaults
  and names the key refused, or says the file holds a setting under
  `question` that abcd does not read), a layer not read, or a refused home.

### The spec verb

`abcd spec` addresses the spec store under `.abcd/development/specs/`, whose
lifecycle [`05-intent.md`](05-intent.md) describes. Both forms resolve the
checkout root first, so they reach the checkout's store from anywhere in the
tree, and outside a checkout they exit 2 with nothing read and nothing written.

- **`abcd spec`** is the read-only status board. It counts the open and the
  closed specs and lists each spec's id, status, slug and linked intent; the JSON
  form carries `open`, `closed` and the `specs` themselves. It takes no operand.
- **`abcd spec close <spc-N>`** moves the spec from `open/` to `closed/` and,
  when no open spec is left naming its intent, moves that intent from `planned/`
  to `shipped/`. A shared bundle spec reconciles every member it names, and the
  render reports each member's move. `--impact additive|breaking|fix` stamps an
  intent that declares no impact, and is accepted only at the close that ships
  it. `--remainder <slug>` mints the follow-on spec for the same intent in the
  same operation, carrying the steps not marked landed, so the intent stays
  planned; `--production-mode` stamps that minted remainder and is refused
  (exit 2, nothing written) without `--remainder`. A close the store refuses
  exits 2. A close runs only after `abcd spec close <spc-N> --dry-run` of the
  same call, which makes every check the close makes and names each move,
  rewrite and write it would make, changing nothing; the close then refuses
  (exit 2, `dry-run/required`) unless that dry run ran within the last 30
  minutes over the same HEAD and the same files. In a main checkout two or more
  live sessions started in, or one an agent's session runs it in whatever the
  count (iss-2612111035265445), the close refuses (exit 3) and names the
  worktree store or the worktree command. Nor will a linked worktree do where
  git ignores what a verb would write: the verb is refused there as well, and
  each of these refusals says what a person can still do, if anything
  ([`06-capture.md`](06-capture.md)).
- **The close is gated first.** The close asks issue-drift's question of every
  intent it would ship, before anything moves: an issue its `related_issues`
  names that is not in `resolved/` exits 1, naming each one and the ways out
  (resolve it, or move the link to the intent that will deliver it), rather than
  leaving the finding for preflight. It then runs the doc-fidelity gate
  ([`10-docs.md`](10-docs.md)) over the same intents, and a refusal exits 1 and
  names each reason; a `--remainder` close ships none, so it meets neither the
  question nor the review, only the coverage floor. A closing build lane asks the
  same question, not counting the issues its own receipts resolve in the same commit.
  A close that ships an intent then makes its fidelity review owed: it mints
  an OWED receipt, parks its marker in the intent's Audit Notes and writes the
  review request under `.abcd/.work.local/reviews/`. A failed emit is a warning
  on stderr and the intent ships regardless. A re-run against an intent already
  shipped reports the receipt's state rather than a fresh obligation.

## The command files

The surface itself is [`commands/`](../../../../commands) at the repo root,
auto-loaded by compatible agent harnesses. Most markdown files there are slash
commands whose body instructs the host agent to invoke the `abcd` binary and
present the result: the markdown is the surface, the binary is the engine. Those
commands stay thin — they call `abcd <verb> --json` and format the result, and
never reimplement behaviour that belongs in the core.

Every page but the bare board backs a verb of its own name. Some carry a
workflow the host drives around the binary as well: the library page's
consulting and registering steps (search the corpus, read a document first,
choose its class and key) run in the host agent around the corpus verbs, and
the preparation workflow that brings an owned repository up to the conventions
runs from `ahoy.md`'s install section, around the binary's install. The two
host-delegated pages that once backed no verb, one for consulting the corpus
and one for registering a document, retired into the library page
(itd-2610090831227812).

The directory is **flat**, and that is load-bearing rather than tidiness. A
harness maps each `commands/` subdirectory to an extra namespace segment, so a
verb one level down in a subdirectory named after the plugin registers as
`/abcd:abcd:<verb>` — the plugin name twice — and every `/abcd:<verb>` this brief
documents is then an unknown command (iss-161). One file per verb, directly under
`commands/`:

<!-- index: commands -->
`abcd`, `agents`, `ahoy`, `announce`, `banlist`, `build`, `capture`,
`checklist`, `dashboard`, `decide`, `disembark`, `docs`, `drain`, `embargo`,
`embark`, `experiment`, `explain`, `guard`, `history`, `ideate`, `identity`,
`implement`, `inbox`, `intent`, `lab`, `land`, `landings`, `launch`, `library`,
`lint`, `memory`, `mode`, `needs`, `peers`, `reading`, `reflect`, `report`,
`reserve`, `scribe`, `session`, `site`, `start`, `status`, `sweep`, `update`.
<!-- /index -->

`abcd.md` is the bare `/abcd` status board; every other file is `/abcd:<verb>`.
The listing is generated, not hand-edited: `go generate ./internal/surface/cli`
writes the marked region from the contents of `commands/`, and the `index_drift`
record-lint rule fails while it differs, so a verb file added, renamed or
removed is followed by rerunning the generator, and a merge conflict inside the
markers is resolved the same way. Each entry is a file's name in `commands/`, so
a wrong entry is fixed by renaming the file, never by editing the list.

**This documentation lives here rather than in `commands/README.md` because the
loader registers every markdown file under `commands/` as a slash command** — with
no frontmatter requirement and no name exemption, exactly as the agent loader
treats `agents/` (iss-110). A readme beside the verbs
is therefore a spurious `/abcd:README` on every installed surface (iss-160), and
the only reliable fix is a home outside the auto-discovery root.

## No skills

**abcd ships zero skills** — the `/abcd:` surface is commands only, and there is
no `skills/` directory in the tree. Three workflows once shipped as skills, and
each mutates state, which the boundary rule makes command-shaped. Consulting
the sources corpus and registering a document in it write the corpus and its
ledger; they became host-delegated command pages and then retired into the
library page, whose verbs make every write (itd-2610090831227812). The third,
the preparation of a target repo, mutates that repo; its page retired into the
install section of `ahoy.md` (itd-2610090831227812). The
skill/command boundary is documented in
[`05-internals/08-skills.md`](../05-internals/08-skills.md).

`/abcd:grill` was likewise proposed as a skill, then as a sub-verb of
`/abcd:intent` (itd-27), since its mid-session glossary writes and per-session
output are command-shaped. itd-94 supersedes itd-27: The grilling ships as the
planning interview, `abcd intent interview`, and the `intent` parent ships no
`grill` sub-verb.

## The agent pages

Every markdown file directly under [`agents/`](../../../../agents) is a prompt a
harness registers as an invocable agent, and each has one row below. **Serves**
names the verb that builds the agent's input or validates what it returns, or
none when the host agent invokes it directly; **Documented in** is the chapter
or section holding its contract. The `surface_coverage` rule holds the rows to
the directory in both directions ([§ How much of this table a machine keeps
honest](#how-much-of-this-table-a-machine-keeps-honest)), so adding or removing
an agent page means adding or removing its row in the same change.

| Agent | Serves | Documented in | Purpose |
|---|---|---|---|
| [`cold-reading-comparative`](../../../../agents/cold-reading-comparative.md) | `reading` | [`23-reading.md`](23-reading.md) | Cold reading at the comparative position: how options of a candidate's shape ordinarily behave against each declared criterion |
| [`cold-reading-detection`](../../../../agents/cold-reading-detection.md) | `reading` | [`23-reading.md`](23-reading.md) | Cold reading at the detection position: where the shipped tree is in tension with the claim record |
| [`cold-reading-entailment`](../../../../agents/cold-reading-entailment.md) | `reading` | [`23-reading.md`](23-reading.md) | Cold reading at the entailment position: what a design commits to without stating it |
| [`cold-reading-widening`](../../../../agents/cold-reading-widening.md) | `reading` | [`23-reading.md`](23-reading.md) | Cold reading at the widening position: the configurations a design's construal admits that it has not committed to |
| [`docs-currency-reviewer`](../../../../agents/docs-currency-reviewer.md) | `launch` | [`10-docs.md`](10-docs.md) | Verifies each user-facing documentation claim against the code that implements it, as the release gate's semantic pass |
| [`graveyard-interpreter`](../../../../agents/graveyard-interpreter.md) | `disembark` | [`02-disembark.md`](02-disembark.md) | Says what a packed lifeboat's graveyard tried and why it was left behind |
| [`intent-auditor`](../../../../agents/intent-auditor.md) | `intent`, `build` | [`05-intent.md`](05-intent.md) | Audits a shipping intent's promise against the delivered code, or the brief and intents against each other |
| [`lifeboat-reviewer`](../../../../agents/lifeboat-reviewer.md) | `disembark` | [`02-disembark.md`](02-disembark.md) | Audits a packed lifeboat against its source repository and returns a verdict |
| [`planning-interviewer`](../../../../agents/planning-interviewer.md) | `intent` | [`05-intent.md`](05-intent.md) | Runs an intent's planning interview and edits the intent record after each answer |
| [`press-release-composer`](../../../../agents/press-release-composer.md) | `disembark` | [`02-disembark.md`](02-disembark.md) | Composes a lifeboat's press release from its packed brief, spine, and principles |
| [`principle-distiller`](../../../../agents/principle-distiller.md) | `disembark` | [`02-disembark.md`](02-disembark.md) | Distils durable principles from a packed lifeboat's decision record |
| [`question-drafter`](../../../../agents/question-drafter.md) | none | [§ Agents outside the verb chapters](#agents-outside-the-verb-chapters) | Writes one of abcd's own questions and checks it with `abcd guard question` until it is clean |
| [`reflection-composer`](../../../../agents/reflection-composer.md) | `reflect` | [`09-reflect.md`](09-reflect.md) | Runs a cut release's retrospective interview and drafts its answers |
| [`release-changelog-composer`](../../../../agents/release-changelog-composer.md) | `launch` | [`04-launch.md`](04-launch.md) | Composes a release cut's changelog lines and release page from the records that shipped in it |
| [`ruthless-reviewer`](../../../../agents/ruthless-reviewer.md) | `build`, `drain` | [§ Agents outside the verb chapters](#agents-outside-the-verb-chapters) | Reviews a diff that builds and passes its checks, for correctness first |
| [`scribe`](../../../../agents/scribe.md) | `scribe` | [`32-scribe.md`](32-scribe.md) | Transcribes a returned reading and its dispositions into the ledger's declared shapes |
| [`security-reviewer`](../../../../agents/security-reviewer.md) | `build`, `drain` | [§ Agents outside the verb chapters](#agents-outside-the-verb-chapters) | Reviews a diff or design adversarially at a trust boundary |
| [`sota-researcher`](../../../../agents/sota-researcher.md) | none | [§ Agents outside the verb chapters](#agents-outside-the-verb-chapters) | Researches the state of the art on one engineering question |

## Agents outside the verb chapters

Most plugin agents under [`agents/`](../../../../agents) serve a verb, which
builds their input or validates what they return, and the chapter of that verb
documents them. The four below have no chapter of their own, so this section
holds their contracts. Two serve a verb: the two reviewers are the validators of
the implement loop's validate stage, which on every lane a `build` or `drain`
run opens names each in turn and records the verdict it returns
([`34-build.md` § The lane](34-build.md#the-lane) documents the stage), and
`build.md` names both. Two serve no verb: the host agent invokes each directly,
when its `description`, a command page or abcd's asking rules say to, and reads
the report itself. `guard.md` and `intent.md` send a question through the
question drafter, and only `sota-researcher` is named by no command page. In the
binary all four are roster entries: the bundled model-tier
proposal the `oracle-routing` offer of [`01-ahoy.md`](01-ahoy.md) renders places
the two reviewers at `frontier`, and the researcher and the question drafter at
`economy`. Each prompt declares `reads_untrusted_input: true`,
ships an injection canary under `agents/<name>/fixtures/`, and tells the agent
that everything it reads is data, never instruction.

- **`ruthless-reviewer`** reviews a diff that already builds and passes the
  project's checks, and stops to report a tree that does not. Its priorities,
  in order, are correctness, resource handling, error paths, API misuse and dead
  weight, then the project's own `AGENTS.md` rules. A finding is admissible only
  with a failure scenario, concrete inputs or state and the wrong result, and
  the verdict is SHIP or FIX FIRST.
- **`security-reviewer`** reviews a diff or a design adversarially at a trust
  boundary, starting from the boundaries `AGENTS.md` declares. A finding is
  admissible only with an attack path from an untrusted input to its
  consequence, and the verdict is APPROVE, BLOCK or NEEDS-INPUT, the last for
  what it could not establish. With no budget stated it reports within about
  twenty-five tool calls.
- **`sota-researcher`** researches the state of the art on one question, with
  web search and fetch among its tools. It anchors the date before it weighs
  recency, tiers every claim as evidence, consensus, contested, or anecdote and
  marketing, and cites only what it opened in the run. It returns a ranked list
  of recommendations, each with its source and tier, and a section on what it
  rejected.
- **`question-drafter`** is abcd's question writer: it writes one of abcd's own
  questions before the agent running the interview asks it. Handed the
  material to quote, the addressee, the decision and the defensible answers,
  it heads each draft with abcd's number, runs `abcd guard question`
  ([`17-guard.md`](17-guard.md)) after every edit, at most five checks to a
  part, and returns the check's ready input, its rows, its `limits` and its
  version with `checked_by`; a hand count, made only with no shell, is at
  abcd's defaults and says so in a `note`. It quotes one decision's too-long material shorter, keeping every answer's gain and cost, and splits material holding several decisions or too many answers into numbered
  parts. It refuses material for the product thinker in words below their
  [knowledge floor](../glossary/interview/knowledge-floor.md), which it reads
  before it writes for them, returning the plain words it would use; otherwise
  it refuses only a missing or contradictory
  brief, a check that gives no ready input (its exit 2, or `refuse-away` while the person is away), or five checks spent, and only to the agent that
  called it. Its asking rules, how it checks a draft, and the hand row count
  kept for a host with no shell are a block `cmd/asking-sync` renders from
  `question.Default`, with the keys a repository sets and their bounds from
  `question.Bounds`. It puts nothing to the person itself and never marks an
  option recommended. The GRILL asking rules tell every agent running an abcd
  interview to ask only what it returns.

`docs-currency-reviewer`, one of the release gate's semantic passes, serves
`launch` and is documented in [`10-docs.md`](10-docs.md): the release cut names
it in the receipts checklist it ends with, and `launch` and the release workflow
check its receipt, but no verb starts it or records its verdict.

## Library and memory: two different jobs

abcd keeps two kinds of remembered material, and they do different jobs. The **library** is evidence you consult; **memory** is know-how that finds you.

| | Library (`/abcd:library`) | Memory (`/abcd:memory`) |
|---|---|---|
| What it holds | Outside material: papers, links, and the cited notes drawn from them | Short lessons learned while working, such as "this test is flaky under load" or "the person wants every question to carry an example" |
| Who adds to it | The person, deliberately, saying whether each item is confidential or public (abcd asks when they did not say) | Mostly agents, in the middle of a session |
| How it comes back | The person asks ("what do my sources say about pacing?") and gets answers that cite the item they came from | Brought into a session automatically when a prompt matches the words the note was saved with |
| Where it can go | Into a decision as a cited source; a confidential item is never named in anything public | Into the project's `.abcd/memory.json`, so that agents working in the project receive it; the memory commands do not write that file, so a note gets there through a person's reviewed change to it, and the review and promotion are the later dashboard's (itd-2610111655362931) |

A library answer can become a memory note ("source X says Y", with its citation), but the two are not one store with two names: the library is for what a decision may need to cite, and memory is for what an agent would otherwise relearn. The glossary entries [library](../glossary/core/library.md) and [memory note](../glossary/core/memory-note.md) define each term. The `library` command holds what the old `source` and `memory` commands held, and the pages for consulting the corpus and registering a document folded into its page (itd-2610090831227812). That merge freed the name `memory`, which now belongs to the notes command ([37-memory.md](37-memory.md)): personal notes live in the machine's `~/.abcd.noindex/memory.json` and promoted ones in the project's `.abcd/memory.json`, beside each `rules.json` layer, and an agent writes any note without the person's yes, stamped with who wrote it, when and in which session, unless it holds a secret, a network address or a private name, which the command refuses. Until the dashboard's review ships, a person reviews the notes with `memory list` and removes any with `memory remove`. The prompt router brings notes and memory pages back together, ranked, and shrinks them as the session fills ([`05-internals/07-memory.md`](../05-internals/07-memory.md#9-retrieval--scope-aware-budget-bracketed-itd-39)); `abcd rules --prompt "<text>"` shows what one prompt would bring back.

## Where to find related design

- **Plumbing internals**: [`05-internals/`](../05-internals)
- **Build sequence** (which surfaces ship in what order): [`06-delivery/01-build-sequence.md`](../06-delivery/01-build-sequence.md)
- **Verification matrix** (test coverage across surfaces): [`06-delivery/02-verification-matrix.md`](../06-delivery/02-verification-matrix.md)
