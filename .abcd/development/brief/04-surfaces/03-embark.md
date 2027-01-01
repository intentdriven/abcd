# `/abcd:embark` — Unpack a Lifeboat

Start a repository from someone else's record rather than from nothing. Point
embark at a packed lifeboat and it writes that project's ADRs, issues, intents,
specs, decision records, frozen decision log, principles and release
retrospectives into
their canonical places in your repo, verbatim, and opens
with the coverage blanks a human still owes the record. What you get is a
working store on the first day; what you are told, before any of it, is exactly
what the pack could not ground.

It is safe to aim at a repository that already has content. A file the lifeboat
would write and the target already holds with different bytes is a conflict, and
so is an intent, spec, issue or decision record whose id is already held under
another path (another folder or file name). A shared ADR number is reported and
unpacks.
**Any** conflict refuses the whole write: nothing is written, and one bulk
report names every conflicting path so you can resolve them and re-run. A file
whose bytes already match is an idempotent skip, so a re-run is a clean no-op
while no embarked record has changed its folder or name.

> **What ships is the unpack, the probe and the lessons ranking, and the unpack
> takes no modifiers of its own.** The richer surface this chapter designs — a `scan` discovery
> sub-verb, and force, archive and refresh-audit modifiers on the unpack — is
> **not built yet**; [§ The design-target
> surface](#the-design-target-surface) holds it, and nothing outside that
> section describes it as present.

> **Recovery humility.** The lifeboat is the highest-fidelity floor the originating session could leave behind; it is not the activity that produced it. **When something here does not make sense, hunt the originating session before trusting the lifeboat blindly**: ask the prior author, surface the conversation where the decision happened, look at the rejected alternatives. See [`01-product/03-mental-model.md § The Naurian gap`](../01-product/03-mental-model.md#the-naurian-gap--modification-axis).

> **Ownership** ([adr-33](../../decisions/adrs/0033-launch-phase-ownership-tiered.md)): the lifeboat round-trip belongs to the lifeboat pipeline, whose original plan the retired [Phase 6](../../roadmap/phases/phase-6-lifeboat.md) document holds. [adr-35](../../decisions/adrs/0035-lifeboat-as-coverage-experiment.md) is the model of record, and it settled four things against this chapter's earlier design: the voyage log is operator-level rather than in-tree, there is no in-tree lifeboat home and no shorthand for one, writes go through `os.Root` containment plus independent path validation rather than ordinary file writes, and a refusal path never writes (the core returns the conflicts and a string render of them, and the surface prints it). One more, and it is the load-bearing one: **lifeboat text is never injected verbatim into the target's conventions file.** The current marker block is re-injected instead. That is the difference between a data leak and a persistent instruction implant.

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
| `from` | — | shipped |
| `lessons` | — | shipped |
| `probe` | — | shipped |


Bare `/abcd:embark` lists its sub-verbs, each with one command, and mutates nothing.

- **The unpack** takes the lifeboat directory and an optional target, which
  defaults to the working directory. The lifeboat path is required and is always
  an explicit path to a destination a disembark wrote: there is no in-tree
  lifeboat home to expand a shorthand to. The round-trip and self-test case is
  ordinary, not special-cased: a disembark that packs to a destination, followed by
  an unpack from that destination.
- **The probe** takes the same two paths and answers the same question
  read-only: what would land where, does the lifeboat verify against its
  manifest, is its schema version one this build understands. It writes nothing
  and runs no lifeboat review.
- **The lessons** take the same two paths and answer what the previous voyage
  learned (itd-24): every lesson the lifeboat's release retrospectives carry,
  ranked against the new voyage's brief (the target's framing chapter, read
  inside the target so no directory on its path leads out of it, or the
  text of a brief file the caller names), the three most like it first and the
  rest as a list, for the press-release interview to ask which apply. The
  manifest is verified first, a lesson is attributed to its directory's
  validated release tag rather than to anything the file says of itself, and
  each lesson is cleaned to one inert line of at most 600 bytes. It writes
  nothing in the repository.

  How far a lesson applies is a judgement, `embark-lesson-ranking`, which the
  host makes by default (dcn-2610300523005947). With a brief, the result asks
  one score question per lesson, from 0 (does not apply) to 4 (applies
  directly), over a state made of the brief's framing, cut to fit the decision
  model's window, and the one lesson, quoted as data. Each question carries the
  lesson's number and the hash of its state. The agent running the embark page
  scores them and hands the scores back in a scores file, or on standard input
  when the file is named as a dash: one document, at most 128 KiB, read as
  every other untrusted input is (a file must be a regular file, never reached
  through a link, and standard input is held to the same cap), in which every
  lesson asked is scored exactly once, over the
  state its question named, with a whole number on the scale. Anything else is
  refused and nothing is ranked. The lessons are then ranked by the host's
  scores, highest first, term overlap breaking ties. Until the scores come
  back, the lessons keep the term-overlap order, which the result names as a
  heuristic, so a caller that never scores sees what it always saw. With no
  brief, the lessons stay listed unranked and nothing is asked.

  The judgement routes as every typed judgement does
  ([`05-internals/02-adapters.md`](../05-internals/02-adapters.md)). On the
  host, as above. In shadow, once the host's scores are given, the decision
  adapter scores each lesson beside them and each pair is recorded in the
  newest lab home; the host's scores rank. The target repository's own
  configuration may set shadow too, to a keyless provider the person
  configured on the machine, so the lessons and the framing can leave the
  machine on a repository's word, but only to a provider the person chose. The
  shadow pass has two minutes in all and stops at the first lesson the adapter
  fails to answer; the lessons not asked keep no pair, and the result names
  them and says why. Turned on, which only the person's own machine
  configuration can do, the adapter's scores rank the lessons and the host is
  asked nothing. An adapter that cannot answer, or that has not scored every
  lesson within five minutes, leaves the host's questions standing, with a
  fallback receipt in the result saying why. A
  route in the configuration naming a judgement type that does not exist is
  reported, never left silently on the host.

## 1. Source lookup

Lifeboats are *output*, and they land out-of-tree at a destination the operator
chose ([`02-constraints/01-platform.md § Lifeboat path`](../02-constraints/01-platform.md#lifeboat-path)).
There is no in-tree lifeboat home and no repo-local registry of inbound
lifeboats, so embark always reads from an external source: the destination some
disembark wrote to. Path resolution is therefore one step: validate the given
path and use it.

## 2. Conflict-based refusal

There is no emptiness gate. A target that merely carries unrelated files is not
a conflict. Embark refuses only when a planned target path already holds
differing bytes, is a non-regular target, is a duplicate target, or sits under a
non-directory parent, or when a record it would create carries an id already
held that stops the write (below). On any such conflict the core **writes nothing**: it
returns the conflict set it found with a string render of it, and the surface
prints that render or emits the set as JSON. A refusal that
writes a file would be a transport-agnostic-core violation.

**Two records under one id.** A record to be created under an id that stands in
the target under another path (another folder or file name), in any status folder
of the family, or that the lifeboat carries twice, is judged by family:

| Family | What the unpack does |
|---|---|
| intents, specs, issues, decision records | stops: a `duplicate-id` conflict |
| ADRs whose id abcd minted (the long timestamp form) | stops: a `duplicate-id` conflict |
| any other ADR number | reports it (`shared_ids`) and goes on |

A hand-given ADR number is shared as a matter of course: nearly every project has
a `0001`, and two ADRs of one day's date read as one number
(iss-2612230855436029). A minted id carries the moment and four random digits, so
two records under one are the same decision twice. Every id a family's readers
take from a file counts: the file name's, and for ADRs, intents and specs the
frontmatter `id`. A retrospective is named by its release tag, a principle by
its file name and the decision log by its one file name, so for those the path
rule is enough. A record the
target already holds byte for byte creates nothing and is judged by neither. The
report names the first five files under one id, each quoted, and how many more.

A shared ADR number does not stop the unpacking, but abcd refuses to look the
number up or to accept a decision under it, and the record lint
can refuse it (`adr_id_unique`), until one of the two is renumbered: rename the
file to a free number, change the `id` in its frontmatter to match, and follow
what cites it. A build's lane brief names the files numbered alike by name, in
the store or one folder down, and takes none as the decision's text.

An incoming ADR that carries the drain's rule fields is named in one line by the
probe and the unpack (`drain_rules`), first in the text, and the line says
whether the record arrives accepted; those that do are named first. A drain in
the target uses an accepted one from now on, reads any other from the file as
soon as its status is accepted, committed or not, and refuses to run while two
accepted records carry the fields. The text names the first five and counts the
rest. It is a notice, not a refusal.

The way out of a `duplicate-id`: in the target, renumber or remove the record
that gives way, or do not unpack into that target; in the lifeboat, renumber or
remove one of the two in the source project and pack again, since a lifeboat
edited by hand fails verification.

A record of the target that cannot be read may carry any id, so a folder of a
family that cannot be listed, or an ADR, intent or spec that cannot be read,
stops the probe and the unpack with an error naming it.

The write runs under the target's issue-ledger lock (when it writes an issue),
then its intent store's lock, then its spec store's lock (each only when that
store exists), the order every writer holding more than one takes, and every
planned write is judged again under them. A record created at a planned target
between the plan and the write — a capture, an intent or a spec minted in the
target meanwhile — is a conflict like any other, so it refuses the whole
write rather than being replaced. A lock is taken only for a store the target
has, so two unpacks at once into a target without one are not guarded against
each other. A retrospective the reflect verb writes
takes the intent store's lock too, so it cannot land inside that window, and
every planned write is an exclusive create: a file that lands at its target
after the rejudge from a writer holding none of the locks fails the embark
loudly, never replaced.

**Embark is exempt from the record writers' agent rule.** Every other record
writer refuses an agent's session in a repository's main checkout
(iss-2612111035265445); the write does not, because unpacking a lifeboat into a
target repository is the adoption act the person asks for, often through an
agent, and the target is by its nature that repository's main checkout
(dcn-2612111810228277). The conflict refusal above still holds the whole
write.

## 3. Scaffold steps

Embark is a deterministic Go run: it reads the lifeboat, plans, refuses on any
conflict, then writes the record families plus the marker block. No interactive
scaffolder and no model sit in the write path.

0. **Read the lifeboat.** The record families — ADRs, issues, intents,
   specs, decision records, the frozen decision log, principles, release retrospectives — plus the report-only files that inform the run. The lifeboat is
   untrusted input: embark verifies its `manifest_sha256` against the on-disk
   tree, over every hashed file, and refuses a symlink or an oversize file
   anywhere inside. Both operands, the lifeboat and the target, are refused
   when they are reached through a symlink at any level inside a checkout, the
   one place a commit can plant one; outside every checkout the path is the
   operator's own and is taken as given. A tampered hashed record or an added stray file is refused.
   One name is passed over: a regular file called `.DS_Store`, which a macOS
   file manager leaves in a folder it has shown and no pack writes. It is
   neither hashed, reported nor embarked.
   The post-pack synthesis layer sits outside the manifest seal deliberately,
   because it is written after the hash: those files carry their own per-entry
   integrity (cite-or-be-dropped, the registered-verdict gate) rather than the
   hash.
1. **Plan.** Map each record file to its target path and classify it as a
   create, as unchanged (byte-identical), or as a conflict. On any conflict,
   embark writes nothing and refuses.
2. **Write the record families verbatim** to their canonical locations, through
   two-layer containment (an `os.Root` boundary plus independent lexical path
   validation), skipping the unchanged. Bucketed families keep their source
   bucket: issues by state, intents by lifecycle stage, specs by open or closed,
   and a retrospective by its release tag, where only a strict
   `vMAJOR.MINOR.PATCH` directory holding `README.md` maps and anything else in
   the family is reported unmapped and never written. An issue, intent or spec
   lands only under a name its family's readers take for a record (`iss-N`,
   `itd-N`, `spc-N` Markdown names, the one pattern the release cut and the
   record lint read), and an ADR under any Markdown name a record can have; any
   other file is reported unmapped. A decision record lands
   only under a `dcn-N` Markdown name, and the log only as
   `.abcd/work/DECISIONS.md`, the frozen log. A principle lands only under a
   lowercase hyphenated `<slug>.md` name that is neither the folder's README
   nor a name an agent host reads as instructions. A lifeboat packed without
   principles unpacks as before. An embarked record stands in the target as an
   ADR does, so read the probe's list before unpacking a lifeboat from someone
   else.
   Terminology, docs and the memory store are **not** embark families; they do
   not travel.
3. **Re-inject the current abcd marker block** into the target `AGENTS.md`
   between its markers, idempotently, and never a verbatim copy of lifeboat
   prose. The file follows the target's own setup choice (`docs.target` in its
   `.abcd/config.json`, read with setup's reader): `agents_md` or no choice
   saved gives `AGENTS.md`; `skip` gives no file; a retired `claude_md` or
   `both` gives no file and the note setup itself shows for it
   ([adr-2610030814023326](../../decisions/adrs/2610030814023326-agents-md-is-the-one-conventions-file.md)).
   A skipped block, or a chosen file that is a link or not a regular file,
   never stops the records landing. The block is the modular-rules-loader block (itd-3);
   principles surface through the loader's domain rules on demand.
4. **Report**, blanks first, after any drain notice: any pass the lifeboat
   declares exempt, then the coverage blanks a human must answer, then what was
   embarked into where, the written and unchanged counts with the per-family
   breakdown, and the marker action. The first five unmapped files are named and the rest counted, and the
   JSON form lists every one. The report-only files that informed the
   run are tallied by the probe alone. They ride on the unpack's result and are reachable through its JSON form, but
   the rendered report omits them, because a human reading the outcome of a
   write wants what landed, and the probe is where a human asks what a lifeboat
   holds.

## 4. Conflict UX

The core returns the conflict set and renders it, as a string it never prints,
into a **single bulk report**: one line per conflicting target path with its
conflict kind, and under a `duplicate-id` line the id and the other file, never
a per-file barrage and never a file written by the core. Shared ADR numbers are
listed after it, and after a successful unpack, and do not change the exit.
The surface prints that report, or emits the set as JSON. The shipped unpack writes
nothing on any conflict and exits non-zero.

```
2 conflict(s) (nothing was written):
  • .abcd/work/issues/open/iss-7.md  (exists-differs)
  • .abcd/development/specs/open/spc-12.md  (exists-differs)

nothing was written — resolve the conflicts and re-run
```

The order is the lifeboat's, not the target repo's: the planner walks the
lifeboat in sorted order and the report keeps that order, so the same lifeboat
always reports the same conflicts in the same sequence.

The conflict list is a value the core hands back. If the operator wants it on
disk, the surface writes it; the core does not.

## 5. The coverage handoff

Both the probe and the unpack open on what a human still owes the record, before any
write summary. Two things print there, in this order.

**A declared pass exemption.** The lifeboat's provenance carries an optional
exemption for pass B, the pass that mines chat transcripts for the rationale
nobody wrote down. No source tier this build packs reads a transcript store, so
disembark writes the declaration into every pack it produces, and embark carries
it through before the blanks in both reports: after the probe's heading line, and
as the first line of the unpack's.

The declaration outlives the blanks below it, and that is the point of it being
a declaration rather than a silent gap: a brief section pass B would have
grounded reads as a pass that never ran, not as work a human has been left. The
field is an omitted pointer rather than a boolean, so a package that predates it
marshals exactly as it always did, and the branch that stops the declaration is
exercised before any transcript adapter exists. An exemption that could not stop
would become a false claim in a durable artefact the day pass B ships.

**The coverage blanks.** Past the exemption, an absent coverage report prints
nothing, a degraded one prints a one-line note, and a present one prints each
unanswered brief section with the question that grounds it, human-owned sections
marked as yours to write. A present coverage with no blanks prints nothing:
there is nothing to answer.

## 6. Acceptance

- **Given** any abcd-aware terminal, **when** the user runs bare
  `/abcd:embark`, **then** the dispatcher prints the three sub-verbs, each with
  one example command, and the command to run next, and mutates nothing.
- **Given** a lifeboat and a conflict-free target, **when** the unpack runs
  (the target defaulting to the working directory), **then** the record
  families land at their canonical locations under the target, the current abcd
  marker block is re-injected into the target `AGENTS.md` (or nowhere, when
  the target's setup chose no conventions file), and everything else in the
  lifeboat informs the report but is never written.
- **Given** a repo disembarked to a destination, **when** the unpack runs on
  it in an empty target, **then** the round-trip completes with no shorthand and
  no special case: the destination is an ordinary explicit path.
- **Given** a target holding a file that conflicts with a planned write,
  **when** the unpack runs, **then** the command refuses, the core returns
  the conflict list **without writing any file**, and the surface prints the
  core's render of it as one bulk report. A target that merely holds unrelated files is not a conflict.
- **Given** an intent, spec, issue, decision record or minted-id ADR the unpack
  would create whose id the target holds under another path (another folder or
  file name), or that the lifeboat carries twice, **when** the probe or the unpack runs, **then** the
  conflict names the id and both files, and the unpack writes nothing.
- **Given** an ADR with a hand-given number that another file already has,
  **when** the unpack runs, **then** it lands, and the report names the number
  and both files.
- **Given** a file under a record family whose name no reader takes for a record,
  **when** the probe or the unpack runs, **then** it is reported as unmapped (the
  text names the first five, the JSON form lists every one) and not written.
- **Given** the user runs the probe, **when** it completes, **then** the
  lifeboat is inspected against the target (file tree, schema validation,
  would-be writes), no target mutation occurs, and the user sees a report ready
  to inform the decision to run the unpack.

## The design-target surface

None of the following is built. Each is described here as the intended design,
and the acceptance criteria that name it are gated on it shipping.

- **`embark scan`** would list lifeboat destinations: directories carrying a
  parseable `_provenance.json`, the same marker the destination safety gate keys
  on — ranked by modification time and presented as candidates, with no
  unpacking, and a deep mode for a wider walk. It is what a user reaches for before
  the unpack when they are not sure where lifeboats live.

  > **Open question (adr-35):** where `scan` searches. Walking the parent
  > directory made sense when a lifeboat lived inside its producing repo, so
  > siblings of the working directory *were* the candidate set. Destinations are
  > now operator-chosen and need not sit beside the repo being embarked into.
  > Either the sibling walk is kept as a cheap heuristic, or scan is given
  > explicit roots (an argument, a configured search path, or the voyage
  > records). adr-35 does not settle this, and it must be decided before `scan`
  > is specified; the semantics of the deep mode fall out of whatever that
  > decides. The same note is carried in
  > [`02-constraints/01-platform.md § Embark sources`](../02-constraints/01-platform.md#embark-sources).

- **A force modifier on the unpack** would turn the bulk conflict report into a single
  resolution prompt (keep target, replace target, merge where possible, or
  abort) and apply the chosen resolution uniformly: one decision, shown its full
  scope before it is asked.
- **An archive modifier on the unpack** would copy the input lifeboat verbatim into the voyage
  store before unpacking, for the case where the source repo will disappear. Off
  by default, because the source path and hash are enough while the source
  repo persists.
- **A refresh-audit modifier on the unpack** would re-run the lifeboat review against the
  current lifeboat content and report the drift against the review verdict
  recorded at pack time (itd-125).
- **Voyage provenance on embark**: an `embark/provenance.json` under the voyage
  store recording the source path, the source manifest hash, the timestamp and
  the files written (see [§ 7](#7-voyage-layout--embarkdisembark-provenance-and-history)).
- **`embark from-spec-kit`**, ingesting a GitHub Spec Kit project directory as
  starter draft intents (itd-23).
- **Workspace registration**: a lifeboat carrying an external tool's workspace
  file would prompt to register it where that tool is installed, and warn
  gracefully and continue where it is not.

## 7. Voyage layout — embark/disembark provenance and history

Lifeboat *operations* write provenance and history to
**`~/.abcd.noindex/voyage/<source-root-sha>/`**: the operator level, keyed on the
root-commit SHA exactly as the history store is, and therefore never committed
(adr-35, superseding adr-4's in-tree location). The lifeboat itself is written
out-of-tree to the operator-chosen destination
([`02-disembark.md § 5`](02-disembark.md#5-output-shape)) and holds only the
latest snapshot; it does not accumulate.

```
~/.abcd.noindex/voyage/<source-root-sha>/            ← operator level, keyed like the history store; never committed
├── embark/                                  ← not built yet
│   ├── provenance.json                      ← source path, manifest hash, timestamp, files written
│   └── from/<timestamp>/                    ← archive modifier: verbatim copy of input lifeboat (opt-in)
└── disembark/
    └── history.jsonl                        ← append-only manifest log of every disembark
```

Keying on the source repo's root-commit SHA is what lets voyage survive a
rename, a remote move, or the source repo being deleted entirely, and it is why
voyage may hold absolute source paths without ever putting them in a committed
file.

`disembark/history.jsonl` is append-only, one JSON object per run:

```json
{
  "schema_version": 2,
  "event": "disembark",
  "at": "2026-05-04T14:30:00Z",
  "manifest_sha256": "abc123...",
  "source_name": "abcd-cli",
  "source_root_sha": "def456...",
  "dest": "/srv/lifeboats/abcd-lifeboat",
  "files": 214,
  "bytes": 1048576
}
```

> **The entry is deliberately minimal** (adr-35): it carries the manifest
> identity, the source name and root SHA, the destination, and the file and byte
> counts. Not a verdict, a label, or a recipient list. An empty field is a lie in
> a schema; add any of these when something actually populates it. `dest` holds
> the destination resolved to an absolute path: a disembark given a relative
> destination records where it resolved, never the spelling it was given.

Manifests are small (a file list and hashes, not contents), so the log answers
"what did this repo's lifeboat look like at point T?" without keeping stale
snapshots around. Acceptance for the disembark-side write lives in
[`02-disembark.md § 7`](02-disembark.md#7-acceptance).

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd embark`

Sub-verbs: `abcd embark from`, `abcd embark lessons`, `abcd embark probe`.

Flags: none.

### `abcd embark from`

Sub-verbs: none.

Flags: none.

### `abcd embark lessons`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--brief` | string |
| `--scores` | string |

### `abcd embark probe`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
