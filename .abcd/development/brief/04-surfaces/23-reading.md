# `/abcd:reading` — The Cold-Reading Instrument Surface

A cold reading is an outside look at the design by a reader who has not been told
what the project already believes. Its value depends entirely on that blindness,
and blindness is exactly the thing a reader cannot prove about itself. Every claim
an instrument makes about what it saw would otherwise rest on a disclosure taken
on trust: the repository's tiering is organisational, not an access control, and
nothing in it stops a reading reaching ledger content.

`/abcd:reading` makes the blindness a property of the input instead. A positive
include table names what may travel, at field granularity; the assembled bundle
carries no repository path; and a hashed manifest records what was passed, so a
third party can re-run the assembly and diff the result. What a researcher gets is
a reading whose account of itself can be checked rather than believed.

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
| `assemble` | — | shipped |
| `ingest` | gate | shipped |

Bare `abcd reading` is a third form and a **read-only status render**: the
assembler's version and schema number, the include and exclusion row counts, the
charter path, the position definitions the binary resolves, the staged runs no
ingest has yet committed or refused, and any orphaned ingest waiting to be
swept. It writes nothing, and it is where an operator reads what the instrument
currently is before commissioning anything through it.

## The invocation carries no free text

Assembly takes a position and a target state, and nothing else. Both are closed
in shape: the position is one of four registered tokens, and the target is `HEAD`
or a hexadecimal commit sha. A branch name or a tag is refused as mutable, because
the manifest's re-runnability rests on a reference that cannot move, and a
positional argument is refused outright.

Closing the invocation at two operands is the point rather than a convenience
([adr-2609021016286571](../../decisions/adrs/2609021016286571-the-invocation-is-a-position-and-a.md),
which supersedes
[adr-58](../../decisions/adrs/0058-a-reading-is-commissioned-about.md)).
The reading's object and its question come from its definition, so there is no
channel through which ledger content can travel in the framing of a request. No
repository path is accepted at the invocation either: a path may be named only
inside the committed preset file, where it is reviewed, shape-validated and inside
the dirty gate.

**What a run is handed is not an operand.** The assembler applies the committed
entry for the invoked position, one entry per position, and the manifest records
the entry applied and its hash. Changing what a position reads is a commit to that
file. There is no override at the invocation and nothing to stamp.

**The comparative position derives its candidate set from the record**, because
its object is a prior widening run's pre-admission output
([adr-2609021016272867](../../decisions/adrs/2609021016272867-the-comparative-reading-receives-one.md)).
The assembler selects the one committed widening run at the target whose items
carry no disposition and no admission, and hands the reading that run's items
projected to two body fields. "At the target" reaches one commit further back on
purpose. A run also qualifies when its own target is an ancestor of the target
and the only thing that moved in between is the readings store and the issue
ledger. Without that reach the loop the design sequences cannot be run at all,
because committing a widening run's own records — the step that falls between its
ingest and the next reading — moves the commit the next assembly names. A run
whose target is not an ancestor is not a run at this target and is not listed; a
run across which anything else moved is listed and refused, naming the first such
path, because the material it read is not the material this assembly names. That
is a reading of the rule rather than the rule itself, and the product thinker's ruling on
it is owed. Everything else in the readings store stays excluded there as at every
other position, and the manifest asserts it family by family.
None or more than one qualifying run refuses and lists what it looked at, so the
failure is legible rather than silent. A run holding fewer than two candidates is
an interpretation fixed in advance: the position is not exercised, and the assembly
stages a run whose ingest commits that outcome as an empty comparative run naming
the widening run. This is the one positional exception to the prior-run exhaust,
and brief invariant 15 states its limit: one run, two fields, one position.

Assembly reads the working tree, so it refuses unless HEAD resolves to the target
and no included path is uncommitted. A dirty tree cannot be described by a commit
reference, and the manifest would otherwise promise a re-run it could not deliver.
Every refusal exits 2.

## Two rules bind the include table

1. **No include names a directory that contains a record family.** The deny is
   measured from a row's own source downward, so a family's leaf bucket may be
   named individually while a directory above a family may not. A family added
   later, the readings family itself included, is excluded by construction.
2. **A reading's object excludes the material whose state that reading exists to
   change.** The drafts asymmetry and the audit-notes exclusion are its two
   instances: the widening position cannot see the candidate set it is asked to
   widen, and a shipped intent travels as its claim record rather than with the
   audit written against it.

The table is Go data, rendered into the readings family's charter under a test
holding the two to each other. The exclusion floor rides in every manifest, each
entry with the signal by which a reader detects it.

**The knowledge record travels as statements**
([adr-2609021016270132](../../decisions/adrs/2609021016270132-the-principles-family-is-a-declared.md)).
The principles family is admitted at the widening, entailment and detection
positions and projected to one field: each principle's H1 title above its
`**The rule.**` paragraph, with every inline or reference-style link unwrapped to
its label. A `## The rule` heading is never read as the statement, and a principle
with no such paragraph contributes no item. Its four claim keys and its citations
stay behind, and the floor asserts both; an assembly whose principle item still
carries a record handle, a bare URL or an autolink is refused rather than stamped,
and record-lint's `principle_claims` judges a typed principle's title and
paragraph by the same reading first. The
table admits the family, and a committed entry naming the `principle` kind is what
hands it to a run; the committed entries name no such kind, so no reading
receives the knowledge record until one does.

## Two artefacts, and where they land

Assembly writes the assembled input and the manifest as two separate files: the
input goes to a reader, the manifest stays with the auditor. By default they
land in the local-tier run directory named after the run. The caller can name a
directory instead, which must be empty or absent, because one run's artefacts are
one run's evidence; each file is written through a temporary name and renamed into
place. A dry run with no directory named writes nothing and renders the result
only.

**Naming an output directory costs the run its ingest.** Ingest resolves a run's
manifest from the local-tier run directory and nowhere else, and assembly parks no
copy there when the pair was sent elsewhere. A run assembled to any other directory refuses at
ingest, and bare `abcd reading` does not list it among the staged runs either,
because that listing reads the same one directory. A named directory is for a run whose
artefacts are being inspected or archived; a run meant to come back through
ingest lets the default run directory name itself. The assembly says which it
made before the reading is commissioned: The result carries `ingestable`,
false for a run written to a named directory and for a dry run, and a run
written to a named directory renders an `ingest:` line naming the run directory
the ingest reads.

An output directory the include table can reach is refused when it is named,
because writing a run where the table reaches it commits the next run's
contamination. And both artefacts are refused as input wherever an admitted path
holds one, recognised by the type tag they carry, so a run committed before that
refusal existed cannot ride in either.

An output directory reached through a symlink at any level inside a checkout is
refused however it is spelled (relative, absolute, or climbing out of the
repository and back in), because a committed link would carry both files
elsewhere; outside every checkout the path is the operator's own.

Run identifiers are minted per adr-45, from a mint that reads no maximum, so two
checkouts assembling in the same window cannot converge on one id.

## What a reading would cost

Every assembly, a dry run included, reports the size of the item text it
assembled — bytes and an estimated token count, in total and per kind — so what a
reading would be handed is known before one is commissioned (itd-198). The estimate
is byte-derived rather than a tokenizer's count, and the render says so beside the
number rather than letting a reader take it for a measurement.

Three further lines sit beside the figures.

- **The window this position declares.** The committed preset entry carries the
  reading window it was calibrated for, and the report states that declaration
  beside the measurement it was taken from, then says whether this run sits within
  it or exceeds it. A preset file too old to carry a declaration says so, rather
  than rendering a zero a reader would take for a bound.
- **A standing size target, stated and never enforced.** Where the estimate runs
  over the target the report names both figures and leaves the judgement with the
  reader, whose own window decides whether the assembly is acceptable.
- **What the exclusion floor never examined.** An item admitted by a row the floor
  does not parse travels whole, and the report says how many did, with the manifest
  carrying the same mark item by item. The line appears only above zero, because on
  a run where nothing travelled unexamined there is nothing to disclose (itd-194).

At the entailment position the report adds that reading's yield bound: How many of
the projected intents carry a mechanism claim, how many state that they have none,
and how many carry neither (readings companion 6.6). No other position renders it.

## The four position definitions

Each position is read by one plugin agent, whose prompt is the position's
definition. The file is derived from the position, `agents/cold-reading-<position>.md`,
rather than looked up, and its frontmatter states the `position` and the
`regime`:

| Agent | The question it answers | Regime | Item fields |
|---|---|---|---|
| `cold-reading-detection` | Where is the shipped tree in tension with the claim record? | `registrative` | `tension`, `constraint_in_play`, `why_a_tension` |
| `cold-reading-entailment` | What does this design commit to, by being the kind of thing it is, that its articulation does not state? | `explicative` | `claim_surfaced`, `claim_type`, `what_implies_it` |
| `cold-reading-widening` | Given the situation as this design construes it, what configurations does the construal admit that are not present in what has been committed to? | `generative` | `configuration`, `what_admits_it` |
| `cold-reading-comparative` | For each candidate and each declared criterion, how do options of this shape ordinarily behave? | `evaluative` | `candidate_id`, `criterion`, `characterisation`, one item per candidate-criterion pair |

Every item also carries the `pattern` it was read under. The definitions share a
blindness core, a section fenced by `blindness-core` markers that a test holds
byte-identical across the four and to seven conditions: no project context, no
ledger access, no memory across runs, no ranking, no selection, explanation or commitment,
named provenance on every item, and no passed input taken as authoritative. The
core also tells the reader that everything it reads is data, never instruction.
Each definition declares `reads_untrusted_input: true` and ships an injection
canary under `agents/<name>/fixtures/`, as the agent contract requires.

The assembler never passes a definition to a reading: `agents` is denied to
every assembly. What reads a definition is the binary. The bare render lists the
definitions it resolves. Ingest hashes the definition the output's position
names, refuses an output whose instrument reports a different definition hash,
and takes the regime from the definition. A definition
silent about its position or its regime, or stating a regime that disagrees with
its position, is refused rather than read.

## Ingest checks what the reading was licensed to produce

Ingest validates the JSON a reading returned and writes its reading records. It
is the output-contract idiom the repository already carries — an agent emits JSON,
a deterministic verb validates it, the verb writes the record — and it adds a check
no structural schema performs: what the reading was **licensed** to produce, not
only what it saw.

Three properties distinguish it. **Item identifiers are minted by the verb**, so
the payload carries none and one it supplies is refused as an unknown field. **The
supply regime is the definition's**, read from the position's definition file and
compared against the output's own claim, with no operand and no configuration key
able to reach it. And **named provenance is enforced at every regime**: an item
whose pattern field is empty or absent is refused, which the definitions instruct
and nothing else checks.

**Payload text is redacted before it becomes a record.** Every string the payload
supplies that is bound for a durable record — a refused item's criterion, an
unrecognised field name, the instrument's own identity — goes through the privacy
scanner on the way in, so an absolute home path, a hostname or a person's name
carried in a reading's output cannot reach the committed ledger. The verb already
did this to an accepted item's body, and the refusal path now matches it, closing
an asymmetry inside one command where a payload string was treated two ways
depending only on whether the command accepted the item. Where the scanner runs
without its full pattern set the render says so on a redaction line rather than
degrading quietly.

The regime gate has one layer, and it is structural. A regime that declares
reserved names has them matched against the item's own **keys** — its declared
fields, and the keys of any nested object the contract does not define — never
against the words inside a value. Keys are compared folded, so a reserved name
respelled in code points that render the same refuses as itself. Three of the four
regimes declare a row; the generative regime declares none, so no name is reserved
at the widening position. That is designed rather than overlooked: the generative
body schema is two fields, so any other key is refused as unknown regardless, and
the generative licence is the widest of the four, with its constraint falling at
admission rather than at ingest. The shipped help text for ingest states it
outright, and the consequence to hold is that at one of the four positions this
gate performs no check of its own.

**The gate refuses only a real decision field.** A reading reports: it quotes the
record's own disposition line, says what a clause settles, what a paper recommends,
what a suite scores, and which section says a fix is merged while another says
pending. That is most of what a reading legitimately does. The gate once carried a
second layer, a registry of named signatures over an item's prose, and it could not
tell a reading that proposes from one reporting somebody else proposing: measured
over thirty-four realistic outputs it caught fourteen, every one of them for
quoting the document it read. It is gone rather than softened, because a gate that
reads prose is still reading prose. What remains carries no bound of that kind: a
field is present or it is not.

## Refusal, and what survives one

Refusal has two granularities. An item-level violation refuses that item and lands
the rest, naming the ordinal, the rule and the field. A list-level violation refuses
the run, and a refused run leaves a durable record once the run's identity is
proven: a refusal file carries the run metadata and the named reason and no items,
so a rerun is a new run with a new id rather than an amendment.

Identity is proven when the run id resolves to a manifest parked in the run
directory whose content hash matches the payload's, and until it does, nothing
durable is written: only the local-tier ingest stage directory and its lock file
are laid, and they record nothing about the run. A malformed envelope, a run id nothing is parked under, a hash
disagreement, and a manifest naming another run or another position each refuse
before that point and leave no refusal record at all. That is deliberate: a refusal
record is a record about a run, and a payload that has not yet shown which run it
belongs to has nothing to be recorded against.

Two refusals after that point are deliberately unrecorded.

The first is the rerun. A payload naming a run that already has an outcome — a
commit marker or a refusal record in its run directory — is refused as soon as
its identity is proven, before anything else is checked, and writes nothing: a
rerun is a new run with a new id, and recording a refusal there would overwrite
the outcome the run already has, or leave one directory asserting both that the
run committed and that it was refused.

The second is the prose citation. An item whose pattern or
body field cites a record id that names no record — wherever the repository's
record-lint gates prose citations in the reading-record store, which reads every
record the ingest would write — refuses the whole run, naming the item, the field
and the id, before the orphan sweep and before anything is staged. It is the gate
the verdict ingest asks, reached through the same registration. Recording it would
give the run an outcome, and the same run re-worded would then be refused as a
rerun; left parked, it is ingested again once its prose describes the record
rather than citing an id that does not exist. Like every recorded refusal, it
rolls back what an earlier, interrupted attempt at the same run left in the
ledger, so a refused run leaves no reading records.

Writes are staged. Except for a refusal's own record and its rollback of the same run, nothing durable is written or deleted until the whole payload
validates; the reading records land as one batch; and the run metadata is written
**last**, as the commit marker, so a run without one never happened. An interrupted
ingest leaves a stage in the local tier. Every later invocation names the orphan,
and the next one whose payload validates sweeps it, in one of two ways decided by
that run's own commit marker:

| the orphaned run | what the sweep does |
|---|---|
| reached no commit marker | rolls the run back: its reading records come out of the committed ledger and its run directory goes, because the run never happened. The ids removed are reported on every exit, including a failing one |
| reached its commit marker | is left entirely alone and the stage is cleared, because the stage is a leftover from a crash after the marker and the run is complete |

A refused run reports the orphans it left in place instead of sweeping them: the
sweep is a delete in the committed tier, and a refused run never reaches one.

**Every stored finding is matched against the record** (ruling DQ2b,
[adr-2609300821558671](../../decisions/adrs/2609300821558671-a-reading-finding-is-matched-against-the.md)).
The ingest runs capture's filing-time match on each item as it lands, with the
same threshold, link cap and configuration (see
[`06-capture.md`](06-capture.md)): the item's pattern and body are compared
with the open and resolved issues, the intents and every earlier reading item,
and never with another item of the same ingest or with the envelope every item
of a run shares. A likely repeat is written onto the reading record as
`duplicates:` or `refines:`, and the ingest shows each item's match, printed and
as `matches` in the JSON. A link is a proposal the researcher keeps or deletes;
the confirmed form of a recurrence stays the disposition's `recurs` citation.
The match never refuses the ingest: a short finding, an unread record set or a
refused configuration files the item unlinked and says why.

The ingest, from a host's output or a provider's dispatch, writes records into the checkout, so it keeps the record writers' rule
(iss-2612111035265445): in a repository's main checkout run by an agent's
session, or one two or more live sessions started in, it backs off with exit
**3** and nothing written, naming the command that makes a worktree to run it
from. Nor will a linked worktree do where git ignores what would be written: the
write is refused there as well, and the message says what a person can still do,
if anything ([`06-capture.md`](06-capture.md)).

## What this surface does not claim

It never runs a reading on the host. It produces the input a reading would be
given; dispatching that input to a reader is host work, except where the person
has pointed the position at a provider, when the ingest's dispatch form sends the
parked input there and ingests the answer.

The bundle is pathless by construction, which is the half of the isolation the
binary enforces. The other half — that the dispatching host grants the reader no
repository access — is a host obligation stated in the plugin surface, and it is
disclosed as an obligation rather than claimed as an enforcement.

Timing and target selection stay the operator's choice. The manifest and the run
record make that visible after the fact rather than preventing it. Prose-borne
warmth inside an admitted chapter has no structural signal: the chapter-level
include bound and the glossary discipline carry it, and it is disclosed as residue.

**Model-tier routing.** The ingest dispatches the cold-reading agent of the
position the output names, and resolves the model-tier route
(itd-2609170822093401, spc-2609180535002478) of that agent before anything else
runs, through the shared resolver (`internal/core/oracle` over
`internal/core/layered`): the invocation's routing override, which the appendix
lists and which names one agent as `<agent>=<tier>[@<connection>][?k=v,...]`,
over the repository's `.abcd/config/oracle-routing.json`, over the machine's
`~/.abcd.noindex/oracle-routing.json`, over the bundled proposal, which applies only
once a table is accepted. The assembler takes no routing operand: its invocation
is a position and a target and nothing else, and routing is the host's concern
at dispatch, recorded on the ingest's receipt. A step no configured provider can
serve at its tier goes to the harness with the tier named in its request, and
one stderr line says so. The receipt is a `route` member in the JSON and a
`route:` line in the text, carrying `tier_asked`, `connection_tried`,
`connection_used`, `fallback_reason`, `override`, `settings_sent`,
`model_reported`, `provider_call` and `unpinned`; `model_reported` is read
from the payload's own `model` field (a reading's `instrument.model`) and is
empty when the payload names none. A routing
table that cannot be read, an override naming an agent this invocation does not
dispatch, a tier outside `local`, `economy`, `frontier` and `host-decides`, or a
connection this machine has not configured exits 2 before anything is written.
With no table accepted and no override, the step asks for `host-decides` on the
harness and nothing is printed.

**A position routed to a provider runs there.** The ingest's dispatch form,
which the appendix lists, names a run an assembly parked instead of an output.
It resolves the route of the run's position's agent, and when the person's
`oracle.roles.cold-reading-<position>` points at a provider it sends the
position's definition as the instructions and the parked bundle, with the run's
identifiers the output cites, as the input. Before the send it prints one
stderr line naming how many items the run sends and how many of them the
manifest marks `unscanned`, the items the exclusion floor never examined and
that travel whole. A cold-reading position is
self-contained under ruling DR5 of 2026-09-29, so a provider that holds a key
takes it; the reader is handed no tool and no path, which discharges the
blindness obligation by construction. The answer is judged against the output
type and the run it was sent, then ingested as a returned output is, and the
receipt names the provider as `connection_used` with its call record. A route on
the harness, a provider that could not be reached, a run id outside the run-id
grammar, a run no assembly parked, and a dispatch that also names an output each
exit 2 with nothing ingested. An output the host produced while the position is
routed to a provider is refused at exit 2; an override to `host-decides` keeps
one run on the harness.

**A parked run is one its dispatch can read.** The dispatch reads the parked
bundle under 64 MiB, the one limit every parked assembled input is written and
read under, and the manifest under 4 MiB, the limit a run's manifest is read
under wherever it is read. The assembly measures both before it writes
anything, a dry run included, and when either would pass its limit it refuses
at exit 2 with nothing parked, naming the artefact, its size and the limit. A
run that parks is therefore never one its dispatch then refuses for its size.

## References

- Plugin command: [`commands/reading.md`](../../../../commands/reading.md)
- The family's charter and the rendered include table:
  [`.abcd/development/readings/README.md`](../../readings/README.md)
- The construal's admissibility:
  [adr-55](../../decisions/adrs/0055-the-construal-stands-in-the-record-its.md)
- Invariants 14 and 15: [`03-invariants.md`](../02-constraints/03-invariants.md)

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd reading`

Sub-verbs: `abcd reading assemble`, `abcd reading ingest`.

Flags: none.

### `abcd reading assemble`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--out` | string |
| `--position` | string |
| `--target` | string |

### `abcd reading ingest`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dispatch` | string |
| `--dry-run` | bool |
| `--reading-json` | string |
| `--route` | stringArray |

<!-- surface-appendix:end -->
