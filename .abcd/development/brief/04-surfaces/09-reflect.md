# `/abcd:reflect` — Release Retrospective

Close a release with a retrospective somebody will actually read a year later,
without starting from a blank page. The command takes a cut release, reads what
it shipped and how each shipped intent's audit went, and opens a short interview
from that: four asked sections, one clarifying follow-up where an answer is thin,
and a computed fifth. What lands is a five-section README that links out to the
changelog section and to each intent's audit notes rather than copying them, so
the retrospective stays a judgement and never becomes a second copy of the
record.

The grain is the release, deliberately
([adr-2609212115255771](../../decisions/adrs/2609212115255771-phases-and-milestones-are-retired.md)
retired the phase; itd-24 decisions 4 and 5). Per-intent reflection is the
`intent-auditor`'s job, and a retrospective per intent would be a chore nobody
finishes.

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
| `write` | — | shipped |
| `interview` | — | shipped |

## Argument

`abcd reflect <release-tag>` takes exactly one positional argument, a **release
tag** the repository holds, in the strict `vMAJOR.MINOR.PATCH` shape
(`v0.11.0`). It is not an intent id: an intent id is refused, naming the intent
audit as the per-intent surface. Bare `/abcd:reflect`
renders help and writes nothing. The verb is an agent's: the help lists it in
the agents-and-hosts block, naming `commands/reflect.md`, and the page is
hidden from a person's `/abcd:` menu (the product thinker's placement of
2026-10-09, itd-2610090831227812).

## The seed

`abcd reflect <release-tag>` renders the seed and writes nothing:

- **The intents the tag shipped**: those that reached `shipped/` between the
  previous release tag and this one, less any whose `shipped_in` names another
  release, plus any in `shipped/` now whose `shipped_in` names this one. A cut
  written the ordinary way stamps no `shipped_in`, so the stamp alone would find
  nothing; it moves a record between releases, the way a hygiene sweep uses it.
- For each, its `impact` and its **audit notes** as counts: the acceptance
  rollup an ingested review writes, and the honoured / diverged / missing gap
  counts. A placeholder, an owed review and an absent section are not audit
  notes. A section with no reviewer's marker is a hand-written audit, with no
  counts, only when it names the acceptance criteria and gives a verdict on
  them: one of its paragraphs or list items names a criterion (`ac-2`,
  `criterion 2`, or an item of a numbered list) and gives one of the auditor's
  verdicts in capitals (`MET`, `MET_WITH_CONCERNS`, `NOT_MET`,
  `INCONCLUSIVE`). Any other note, a ruling's amendment line among them, is
  not an audit. The intent store's list of reviews owed reads the section
  by the same rule, so an intent the seed counts as audited is never
  one that list says owes a review.
- The shipped intents with **no audit notes**, each with the command that
  audits it: an offer, never a gate.
- The planned intents targeted at the release which **did not ship**, from two
  sources: those whose `target_release` names the release now, and those the
  release's own changelog section names in the cut's target-move note and which
  are still planned, whatever their `target_release` says. The cut moves each
  target it passes to `next` in the commit that rolls the changelog, before the
  tag exists, so by the time the seed is read the note is the only record left
  that names the release. The note is history and the list is what is still
  unshipped, so a noted intent that has shipped since, or that the store no
  longer holds, is not named.
- The **changelog section** the cut composed, found by the heading predicate
  the cut and the tagger use.
- The **metrics**: intents shipped, audited and not, the verdict and gap
  distributions, and the dates of this tag and the previous one.
- The **cut timing** (iss-2612170911480630): this release's cut beside the
  previous release's, read from the cut-timing log `abcd launch` appends to in
  the main checkout's local tier. Each cut shows its first start, its span to
  its last timed phase, and each phase's runs, refusals and time. A cut is
  named by its base tag, so this release's cut is the one measured from the
  previous tag. A cut the log does not hold is not timed, and an unreadable log
  is named. Neither stops the seed.
- The four questions the interview asks.

## The interview

`commands/reflect.md` runs it on the host. It offers the audit for each
unaudited intent first and continues either way; it warns about, lists and asks
about the unshipped targeted intents; then the `reflection-composer` agent asks
the four asked sections one question at a time under the GRILL rules. The
metrics section is computed, never asked.

**The thin-answer floor.** An answer is thin when it is empty, restates its
section's heading, or holds fewer than two clauses of at least three words
each. A thin answer is met with that section's one follow-up question before
anything is written, and the reply is filed as the section's follow-up. The
floor is a heuristic, and a cheap one to be wrong about: it costs one question,
never the refusal of the answer that question brings.

## In a plain Terminal

The interview sub-verb runs the same interview with no host session
(spc-2610030911534855). The `reflection-composer` runs on the runner the person
routed it to in their own machine's configuration, once per turn: each turn's
brief carries the seed, the asking rules and the answers so far, and the role
returns the next question as a receipt of the shared question type, or `done`
with the answers object, or that it could not read a file it was given, which
ends the interview, exit 1, naming the file and keeping the answers given; a
name the seed does not give is never repeated, only said to be none of the files
the role was given. abcd
checks each question before it is drawn (sanitised first, then the structural check and the asking limits), draws it
when stdin, stdout and stderr are all terminals, and records each answer, marked
as answered in the Terminal, in the answers record in the local tier. A question
or a `done` that fails the check goes back to the role to write again, as many
times in a row as the repository's redraft bound allows
([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md));
at the bound a question is shown as it stands, repaired where abcd can repair
it, and a `done`, or a question abcd cannot draw, ends the interview, exit 1. A
receipt of none of the shapes is the runner's invalid answer: its fallback
receipt goes into the record and, with no configured host to fall back to, the
interview stops, exit 1, keeping the answers given. `done` is filed through the write
below, with every floor and refusal unchanged; a thin answer the write refuses
goes back to the role, at most twice, to ask the section's follow-up. A
fault of the write that is not one of its refusals exits 1, since the answers
record stands by then.

The role is granted Read, for its turn's brief, and Write, for its receipt,
and changes no file of the repository: abcd reads the working tree's state
(git's listing of what differs from HEAD, each path's content hashed; every
path git ignores, the local tier among them, by its mode, size and
modification time; git's own hooks, info files but `info/refs`, which no local
git command reads, configuration, `HEAD` and the branch it names (followed
through every symbolic ref it leads to), an operation in progress in this checkout's own git directory (`rebase-merge/`, `rebase-apply/`, `sequencer/`, `MERGE_HEAD`, `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `ORIG_HEAD` and the rest of what a merge, a squash or a bisect keeps there, another worktree's being its own), each
submodule's hooks, configuration, `HEAD` and refs, this checkout's own entry
under `worktrees/` (its `HEAD`, `commondir`, `gitdir`, `config.worktree` and
`locked`), and of another worktree's entry its `commondir`, `gitdir` and
`config.worktree` while that entry stands, read in the repository's common git
directory and where a link there leads, any hooks directory `core.hooksPath`
names outside the tree, read where its links lead, and the push receipts in
this checkout's own local tier, read where a link there leads, each hashed;
whether the pre-push gate lets a push of this checkout's HEAD through with no
new preflight (a receipt for it in the local tier of any worktree the gate
reads, or a remote-tracking ref outside the gate's receipt-less prefixes
holding it), which stops the interview when a dispatch opens it, saying in
plain words what opened it, judged as the hook judges it (history as stored,
whatever a replacement ref says, and a receipt counted only where the hook
counts one), and a worktree whose path holds a newline stops the interview,
since the hook reads git's worktree listing a line at a time and would take
that path for more than one worktree; every symbolic ref under the common git
directory's `refs/`, by its name and the ref it names, read from the files
themselves, since git's listings skip one whose target does not exist: the gate
asks git which remote-tracking refs hold a commit, and git follows a symbolic
ref there when the gate asks, so one made, changed or removed during a dispatch
stops the interview whatever the gate reads, saying so in plain words, unless
it is a remote-tracking ref naming another ref of its own remote that the gate counts, outside its receipt-less prefixes, as
`git remote set-head`, a clone or a fetch writes `refs/remotes/<remote>/HEAD`; a
link under `refs/` is never one, a link there leading to a directory is
refused, and a repository keeping its refs in a reftable is refused; the packed
refs hold no symbolic ref; another worktree's `HEAD` and lock, its
push receipts for its own commits, and a worktree added or removed beside this
one as `git worktree add` makes it, are that worktree's own work and are not
read, but an entry that appears carrying its own `config.worktree`, a
`commondir` leading to another common directory or no `commondir` at all is,
as is a worktree added where per-worktree configuration is on
(`extensions.worktreeConfig`), whose entry git gives a copy of the
`config.worktree` of the worktree it was added from, and a worktree added with
upstream tracking writes the shared configuration, which is read; left out are
only the run's own turn directory, where the role writes its receipt, a
checkout's local transcript store, a file named `.DS_Store` anywhere and
`.claude/scheduled_tasks.lock` at the root, which execute nothing, every other
`.claude/` path watched) before and after each dispatch, and any path that
changes during a dispatch stops the interview, whatever changed it (abcd
cannot tell the role's writes from another program's, so two interviews run in
one checkout stop each other), exit 1, naming each and keeping the answers
given. What the links one reading follows lead to, a hooks directory
`core.hooksPath` names outside the tree, and this checkout's push receipts are
read within 1,024 entries and 64 MiB in all, and a reading past that stops the
interview, exit 1, naming the link, the `core.hooksPath` value or the receipts
directory. git's own directory and common directory are the ones the
interview's first reading found: a linked worktree's `.git` file or a
`commondir` file changed during a turn stops the interview, naming the file,
and neither git nor abcd reads where it leads; a working tree git names other
than the first reading's (a `core.worktree` set since) stops the interview
before git reads it. What one reading hashes (the paths git lists, git's own
directory) is held to 2 GiB, and the files git reads whole on every command
(`HEAD`, the configuration, the packed refs, `info/exclude`, in git's own
directory and in each submodule's) are sized against the same 2 GiB before git
runs; a reading past it stops the interview, exit 1, naming the file (the
largest, when the paths git lists hold more), and a large untracked file of
the person's own belongs in `.gitignore`, where only its size and modification
time are read, while a large tracked one is restored or committed.

A drawn question takes a choice, not typed prose, so the role offers drafts of
a section's answer, and the retrospective carries the drafts the person chose.

It refuses before anything runs, exit 2, writing nothing:

- when no route of the person's reaches a runner: the role's route is the host,
  no fallback host is set, and the refusal names the role's key, the machine's
  file, and the setup interview, which needs no route;
- off a terminal with no answers file. With one, each question is written as
  plain text and answered by ordinal (`Q1`, `Q2`, ...); the file running out
  refuses, exit 2, naming the question, and records nothing. An entry's place
  is its own `answered_in`, else the answered-in flag's, `Terminal` by default.

Unshipped targeted intents refuse as the write does, before any runner starts,
until the proceed flag confirms them. Ctrl-C at a question, or while the runner
writes one, exits 130 and keeps the answers given.

## The write

The write sub-verb, handed the interview's answers as a JSON file, is the only
write. It rebuilds the seed, so every refusal the seed makes holds at the write
too, and then refuses, writing nothing:

- while an answer is under the floor with no follow-up, naming each section and
  its question (`thin_answers`);
- while unshipped targeted intents are unconfirmed; a proceed flag is the
  person's confirmation (`unshipped_targets`);
- when the release shipped no intent: "no intent shipped in `<release-tag>` —
  nothing shipped to reflect on" (`nothing_shipped`);
- when the retrospective already exists: it is written once and not edited
  after (`exists`).

The answers file is read strictly: an unknown or repeated key is refused rather
than an answer dropped. Every answer passes the canonical secret scanner before
it is written, and a degraded or unavailable scanner refuses the write; after
the redaction every control and bidi byte in an answer is masked with `?`, line
by line, so the record reads as its bytes say. The file is created exclusively
inside the retrospective store, every level of which must be a real directory,
so neither a second run nor a symlinked store can overwrite or escape, and under
the intent store's lock, the lock a lifeboat embark writes under, so an embark
carrying a retrospective for the same release is serialised with it.

## The output

`.abcd/development/retrospectives/<release-tag>/README.md`, in the durable
record tier beside the intent store, committed as part of the permanent record:

- frontmatter naming the release, the previous release, the date, the intents,
  which were audited and which not, and the audit receipts that fed the seed;
- a line linking the release's changelog section, and a table linking each
  intent and its audit notes;
- the five sections in order: what went well, what could improve, lessons
  learned, decisions made, and metrics (simple counts, never velocity
  telemetry).

## The nudge

When the release cut writes a cut, its last line says that a retrospective
for the release is owed, names `/abcd:reflect <release-tag>`, the interview a
plain Terminal runs instead and the write that files it, and says the board
names it until it is written (`retrospective_owed` in its
JSON). The retrospective is the cut's closing step, after the release
publishes (`commands/launch.md`, step 8). Nothing waits on it, but it is not
said once and lost: the board, in both views, names the releases that shipped
an intent and have no retrospective, newest first: the newest three and a count
of the rest, with `abcd reflect <tag>` for the newest (iss-2612130843545293).
The store starts at its oldest retrospective, so a release cut before the
repository kept them is not owed, and a store that holds none yet owes the
newest release's alone.

## The lifeboat

A lifeboat pack carries every retrospective the repository produced, verbatim, as
`retrospectives/<release-tag>/README.md`, sealed by the record manifest hash with
the other record families. The embark write puts them back into the target
repository's store, admitting only a strict release-tag directory holding
`README.md`, and the embark lessons view ranks their lessons against the target
repository's brief for the press-release interview: the three most like it,
then the rest as a list
([`03-embark.md`](03-embark.md)).

## Related documentation

- Intent: [`itd-24`](../../intents/shipped/itd-24-reflect-command.md); spec
  `spc-2609211751376504`
- Command page: `commands/reflect.md`; agent: `agents/reflection-composer.md`
- The plain-Terminal interviews: spec `spc-2610030911534855`
- Naming registration: [`../02-constraints/04-naming.md`](../02-constraints/04-naming.md)
- The agent catalogue: [`../05-internals/01-agents.md`](../05-internals/01-agents.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd reflect`

Sub-verbs: `abcd reflect interview`, `abcd reflect write`.

Flags: none.

### `abcd reflect interview`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--answered-in` | string |
| `--answers` | string |
| `--proceed` | bool |

### `abcd reflect write`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--answers` | string |
| `--proceed` | bool |

<!-- surface-appendix:end -->
