# `/abcd:intent` — Press-Release Intent Capture

> **Delivery state**: the `intent` binary verb ships — bare invocation is read-only status, plus the sub-verbs this chapter's generated appendix lists, and the quoted-text create path `abcd intent "<text>"` (itd-46, itd-80, itd-94). The implement-readiness gate runs ten checks on one intent (bucket, acceptance criteria, mechanism claim, scope conditions, spec link, spec body, the spec’s steps, recorded grounds, and the build’s open-questions and kept-decisions checks); exit 0 ready / 1 not / 2 fault — and recorded grounds are the one thing it writes: the conjecture behind the gate decision, appended to the intent's `## Grounds` section. The `/abcd:intent` plugin command surface exists (`commands/intent.md`, resolving iss-105) and carries the planning interview an unready intent is routed to. The audit loop (itd-50) has shipped; the remaining backing intents sit in `intents/drafts/` (itd-16, itd-35 — the `/abcd:audit` sub-verbs; itd-44, the fourth capture verdict); delivery state is the intent lifecycle's, not this page's (see the [brief README's provenance note](../README.md)).

abcd uses **intents** in press-release format (Amazon working-backwards) as the unit of forward-looking *user-facing* planning. Intents capture *what user-facing capability exists once shipped*, written in present tense as if already delivered. This is engineered to discipline product clarity before scope creep — a reader of an intent thinks like a product person first, an engineer second.

Plumbing work (adapters, agents, harness, scaffolding) lives in this brief, not in intents — see [`01-product/03-mental-model.md`](../01-product/03-mental-model.md) for the rationale.

Intents live at `.abcd/development/intents/{drafts,planned,shipped,disciplines,superseded}/`. Five directories encode lifecycle position. Three are for press-release-shaped intents (the standalone + bundle-member kinds); one is for disciplines (no press release, no spec); one is for intents killed by reclassification.

- **`drafts/`** — press-release-shaped intent captured but no native spec yet. Bench of ideas / forward-looking work. Cheap to draft and discard.
- **`planned/`** — a committed capability awaiting its Go build. Planning mints its spec and writes both sides of the link, so its `spec_id` names a `spc-N`; a legacy planned record with `spec_id: null` is given one in place by planning it again. The native spec store ([adr-26](../../decisions/adrs/0026-native-spec-layer-ccpm-backend.md)) is the scheduling home. Bundle-member intents in `planned/` share a `spec_id` with their bundle-mates.
- **`shipped/`** — a capability built in Go, moved here on the close after which no open spec names it. An intent owns one or more specs, so the transition is the LAST close, not any close: while a remainder spec is open the intent stays in `planned/`, and a partial delivery is announced by nothing. The intent's "Audit Notes" section holds drift findings (per-criterion verdicts: `MET`, `MET_WITH_CONCERNS`, `NOT_MET`, `INCONCLUSIVE`) once `intent-auditor`'s Role 1 has run on it: through the audit sub-verb, or on the build lane whose landing ships it; that review is owed once per intent and its request names every spec that realised it. The owed reviews are listed by the audit sub-verb with no argument, counted on the bare status board, and named as the next move by `abcd <itd-N>`; nothing refuses on them.
- **`disciplines/`** — discipline-kind intents (cross-cutting rules with no user moment). They never get a native spec of their own; instead they impose acceptance gates that every *other* spec inherits and is checked against. Disciplines have no `status` frontmatter — presence in this directory IS the active state. Superseded disciplines move to `superseded/`.
- **`superseded/`** — intents killed by reclassification or absorption (e.g., when a smaller intent is folded into a larger one, or a discipline is replaced by a stricter successor). The file records `superseded_by: <handle>` (the record that formally supersedes this intent — an intent, `itd-N`, or an ADR, `adr-N`, when a decision redecided the question) AND `kind_at_supersession: <original-kind>` (what shape the intent had when retired — standalone vs bundle-member vs discipline). Preserved as historical record; never deleted.

There is no `active/` state — "active" is implicit (a planned intent's linked spec is currently in flight in the native spec store; an active discipline is any intent in `disciplines/`).

**The store every verb addresses is the checkout's, from anywhere in the tree.**
The front door resolves the checkout root before it reads or writes, through
[`gitutil.CheckoutRoot`](../../../../internal/gitutil/repo.go) — the same
resolution `capture` addresses its ledger through and `decide` its decision
store. It is git's toplevel where git will name one, and a refusal in the two
remaining states rather than a guess: a repo-shaped tree git will not answer for,
and no repository above at all. Outside a checkout every `intent` verb therefore
exits **2** and does nothing, because there is no intent store to address and
laying one where the caller stood produces a draft no gate, no release cut and no
reader ever sees — and one whose spec can never be closed against it, because the
reconcile step looks in the checkout. It deliberately does not fall through to a
marker walk, which would accept any directory carrying the name
(iss-2609090947359464). Resolving is a question and not a write, so bare
invocation stays read-only.

An intent store found **below** the checkout root, on the chain between the
caller and it, is named on stderr and left untouched — the deposit an unresolved
front door leaves behind, reported to the person standing over it rather than
stepped over in silence. The note states what is there; moving a record is a
judgement no verb makes.

**A write in a shared main checkout, or an agent's in any main checkout, backs
off.** Every `intent` verb that writes a record (the create, plan, link, edge,
hold, unhold, target and reclassify verbs, the readiness gate with grounds, a
condition disposition, the audit's emit and its owed drain, audit ingest,
consistency ingest and the interview) exits **3**, writing nothing and naming
the command, when the checkout is a main working tree two or more live sessions
started in, or a main working tree an agent's session runs the verb in (an
agent host's session marker or a stage of a run set), whatever the count
(iss-2612111035265445); the caller works from a worktree of its own in the
machine-scoped store instead, made with the worktree command it names. A
person's own hand use in a checkout one session or none works in, and every
read, are never refused. A linked worktree is refused over git's answer on what
the verb writes: that it is ignored, or that git cannot say (the one other case
is a fault in abcd, a verb missing from its table of what each writes, exit 1).
The refusal for an ignored file tells what a person can still do (a bare
repository has no checkout to send them to), and the other carries git's reason
([`06-capture.md`](06-capture.md)); a consistency pass a provider answers is
held to both rules before anything is sent.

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
| `edge` | — | shipped |
| `hold` | — | shipped |
| `link` | — | shipped |
| `plan` | — | shipped |
| `reclassify` | — | shipped |
| `target` | — | shipped |
| `unhold` | — | shipped |
| `ready` | gate | shipped |
| `audit` | audit | shipped |
| `audit ingest` | audit | shipped |
| `consistency` | audit | shipped |
| `consistency ingest` | audit | shipped |
| `condition` | — | shipped |
| `prepass` | — | shipped |
| `interview` | — | shipped |


## 1. Intent IDs, kinds, and lifecycle

### Intent IDs

- **ID format:** `itd-N` (unpadded — e.g., `itd-1`, `itd-15`). Mirrors the spec store's `spc-N` format. Filenames: `itd-N-<slug>.md`. Lexical-vs-numeric sort handled at the tool layer (`internal/core/lint`, registries) rather than via filename padding.
- **The low IDs (itd-1..itd-7) reflect an early one-time rebase to ordering signal.** Intents created since are capture-stable, picking up at itd-27+. ID number is *not* an execution-order guarantee — the order is the dependency edges (`blocked_by`, `builds_on`) and the lifecycle shelves, rendered as the Now / Next / Later status block; the phase plan at [`roadmap/phases/`](../../roadmap/phases/README.md) is retired history ([adr-2609212115255771](../../decisions/adrs/2609212115255771-phases-and-milestones-are-retired.md)).
- **An intent carries one release field, and only while planned: `target_release`.** A planned intent may name the release it must land by, `vX.Y.Z` or `next`, written by the target sub-verb or by planning with a target ([adr-2609212115255771](../../decisions/adrs/2609212115255771-phases-and-milestones-are-retired.md) decision 3, itd-2609212103572513). The launch preview and the cut list every targeted intent still in `planned/`, in their human and machine-readable output and in the pre-flight report, and neither refuses on one. The cut moves every target it passes — `next`, or a tag at or below the release it cuts — to `next`, whatever the following release is numbered (the product thinker's ruling BS1 of 2026-09-29), in the same write as the dated changelog section, which names the move in one line under its notice. Every move out of `planned/` drops the line — the spec close, the bundle close and the supersession — and record-lint's `record_schema` rule refuses it on a shipped or superseded intent, and refuses a value that is neither shape.

### Intent kinds (per [`01-product/03-mental-model.md`](../01-product/03-mental-model.md))

Every intent has a `kind` declared in frontmatter, set at planning time. Three kinds:

| `kind` | Has press release? | Lives in | Maps to | Examples |
|---|---|---|---|---|
| `standalone` | Yes | `drafts/` → `planned/` → `shipped/` | One spec (1:1) | itd-3, itd-4, itd-7, most of the corpus |
| `bundle-member` | Yes | Same as standalone, with `bundle: <id>` linking members | Shared spec with bundle-mates (N:1) | itd-201 and itd-2610030810350727 (bundle `asking-and-layout`, one shared spec, both in `shipped/`); see [`intents/README.md`](../../intents/README.md#bundles) |
| `discipline` | **No** — uses `## Rule` instead | `disciplines/` | No spec; imposes acceptance gates on every other spec | itd-1 (AC gate), itd-5 (prompt-quality) |

**`kind` is binding once set at plan time.** Late changes go through the reclassify verb (§ 2), which rewrites the kind — and, for a supersession, moves the shelf and writes both directions of the link — in one write, and records the change in the intent's frontmatter `reclassification_history`. **A shipped intent never changes kind:** a rule found after the fact is filed as a discipline that supersedes it.

**Two distinct history fields, two distinct concerns:** `reclassification_history` records *kind* transitions (standalone ↔ bundle-member ↔ discipline ↔ superseded). `surface_history` records *surface-shape* transitions where the kind is unchanged but the user-facing surface form changes (e.g., skill → sub-verb, top-level command → sub-verb of another command, command → flag). Both are append-only; both have the same `{ date, from, to, reason }` shape, where a `reclassification_history` entry carries `reason` only when one was given, which the reclassify verb requires for a supersession alone. Worked example: itd-27 carries both for 2026-05-07. Its `reclassification_history` entry records it leaving its bundle (`bundle-member` → `standalone`); its `surface_history` entry records its surface shifting from a top-level skill (`/abcd:grill`) to a sub-verb of `/abcd:intent` — a `surface_history` entry, not a `reclassification_history` entry, because that change leaves the kind as it is. The two fields together preserve a complete audit trail of an intent's evolution without overloading either.

**`suggested_kind` is advisory.** The quoted-text create seeds `suggested_kind: null`; the field is an optional soft hint a human may set later, informational only — the binding decision is at plan time.

**A fourth capture verdict, `decision`, routes to the ADR store (itd-44 — a later phase).** A later-phase capture-time classifier can also emit `decision` — a *standing infrastructure choice* (no user moment, not a per-artefact rule, e.g. "we use Postgres"). `decision` is a **capture verdict only, never a persisted `kind`**: the `kind` / `kind_at_supersession` enums stay three-valued (`standalone` / `bundle-member` / `discipline`). A confirmed `decision` DIVERTS capture to the existing ADR store (`.abcd/development/decisions/adrs/`, where every new ADR takes the timestamp form `<yymmddHHMMSS><rrrr>-<slug>.md` and `0001`–`0058` keep the zero-padded `NNNN-<slug>.md`) instead of writing an intent draft — no spec, no lifecycle directory, no `intents/decisions/`. The verdict is advisory: capture confirms "capture as an ADR?" or overrides to a normal draft carrying a *plannable* `suggested_kind` (`null`/`standalone`, never `decision`). In that design `suggested_kind: decision` is a legal value that the plan and reclassify paths refuse ("decisions are not plannable"). Nothing enforces it today, and there is nothing yet to enforce it against: the tree holds no intent schema file, the create seed writes `suggested_kind: null`, and no shipped code reads the field at all. Planning never consults it, defaulting a null `kind` to `standalone`. See [itd-44](../../intents/drafts/itd-44-fourth-intent-kind-decision.md) and the [ADR store README](../../decisions/adrs/README.md).

**Bundle invariant: a bundle cannot contain its own blocker.** A bundle ships as one shared spec, so its members ship at one moment: planning several intents as a bundle refuses a member that names another member in `blocked_by`, naming the edge, and moves nothing. Phases are retired, and this check is what replaces the same-phase rule a bundle once carried ([adr-2609212115255771](../../decisions/adrs/2609212115255771-phases-and-milestones-are-retired.md)). The resolutions are to plan the blocker first, or to drop the edge.

### Discipline format

Discipline-kind intents skip the press release entirely (no user moment to describe; no customer quote to attribute). They also have no `status` field — the directory IS the state (`disciplines/` = active; `superseded/` = retired). The format is:

```markdown
---
id: itd-N
slug: <kebab-case>
kind: discipline
kind_notes: "<free-text describing what kind of discipline this is — e.g.,
              'cross-cutting acceptance-criteria gate, applied via lint and auditor'>"
suggested_kind: <null, or the advisory hint a human set>
spec_id: null          # required: a discipline never gets a spec
reclassification_history: []
severity: <minor|major|critical>
---

# <Headline — what rule this imposes on every spec>

## Rule

<One-paragraph statement of the rule, in present tense.>

## Why

<2-3 paragraphs: the failure mode this prevents; the cost of not having the rule;
the prior art (other projects' versions of this discipline).>

## What's In Scope

<Bullets — what every other spec must do/include because of this rule.>

## What's Out of Scope

<Bullets — what this discipline does NOT cover.>

## Acceptance Criteria

> _Asked of disciplines too (per the itd-1 discipline itself): at least one
> Given-When-Then bullet describing how the rule is checked. Nothing checks it
> here — a discipline never passes the plan step, which is where the acceptance
> refusal lives, so this section is held by hand and several disciplines carry
> none (§ 6)._

- **Given** <preconditions>, **when** <spec event>, **then** <gate behaviour>.

## Audit Notes

<Empty until first spec ships under this discipline. The shape-classification
role of intent-auditor populates findings here.>

## References

<Citations to brief sections, related intents, prior art.>
```

**Two body idioms are in the tree.** The template above is what the first seven
disciplines follow. The ten written since (itd-190 onwards) head the rule
`## The rule` and carry `## The gate`, `## Fit` and `## Staging` in place of the
scope, acceptance and reference sections: a shorter shape that says what the rule
is, what holds it, where it fits and how far it is armed. Nine of the ten carry
all three; itd-190 has no `## Fit`, only `## The gate` and `## Staging`. Nothing arbitrates
between them, because no gate reads a discipline's body at all. Settling on one
is open work.

**Discipline subtypes come later.** The `kind_notes` field is free-text deliberately. This is a **deferred** capability — Discipline subtype taxonomy is NOT a live Role 3 `suggestion_type` (the three live types are `kind_change`, `bundle`, `supersession`). The subtype taxonomy (e.g., a closed enum of methodology, documentation, audit and convention) moves from free-text to formal enum when ANY of the following:

1. **Three or more disciplines exist** with `kind_notes` describing similar shapes.
2. **A user is confused** about which existing discipline a finding belongs to.
3. **`intent-auditor`'s shape-classification role cannot describe a proposed discipline** without more constraint than `kind_notes` provides.
4. **Cross-project usage** — once abcd is in three or more projects, comparing disciplines across them needs a shared subtype vocabulary.

Until then, `kind_notes` is the free-text descriptor.

**The first trigger has fired, and the enum has not been drawn.** Seventeen
disciplines are in the tree and every one of them carries a `kind_notes` value,
against a threshold of three. What is outstanding is the judgement the trigger
asks for: whether those descriptors fall into shapes a closed enum could name.
Drawing it is open work, so this section describes a deferral that has outlived
its own condition rather than one still waiting on it.

### Lifecycle

- **The low IDs (itd-1..itd-7) reflect an early one-time rebase to ordering signal.** Intents created since are capture-stable, picking up at itd-27+. ID number is *not* an execution-order guarantee — the order is the dependency edges (`blocked_by`, `builds_on`) and the lifecycle shelves, rendered as the Now / Next / Later status block; the phase plan at [`roadmap/phases/`](../../roadmap/phases/README.md) is retired history ([adr-2609212115255771](../../decisions/adrs/2609212115255771-phases-and-milestones-are-retired.md)).
- **An intent carries one release field, and only while planned: `target_release`.** A planned intent may name the release it must land by, `vX.Y.Z` or `next`, written by the target sub-verb or by planning with a target ([adr-2609212115255771](../../decisions/adrs/2609212115255771-phases-and-milestones-are-retired.md) decision 3, itd-2609212103572513). The launch preview and the cut list every targeted intent still in `planned/`, in their human and machine-readable output and in the pre-flight report, and neither refuses on one. The cut moves every target it passes — `next`, or a tag at or below the release it cuts — to `next`, whatever the following release is numbered (the product thinker's ruling BS1 of 2026-09-29), in the same write as the dated changelog section, which names the move in one line under its notice. Every move out of `planned/` drops the line — the spec close, the bundle close and the supersession — and record-lint's `record_schema` rule refuses it on a shipped or superseded intent, and refuses a value that is neither shape.
- **Lifecycle (automated, not user-managed):**

```
1. Create: the quoted free text is the whole operand   (canonical bare quoted create)
   ├─ Mints a timestamp-numeric itd-N id through the shared record-id seam
   │   (adr-45: no maximum consulted, capture-stable once assigned)
   ├─ Seeds the draft skeleton: frontmatter (kind: null, suggested_kind: null,
   │   spec_id: null, reclassification_history: [], builds_on: [], severity: minor)
   │   and a body whose `## Press Release` IS the quoted text, as prose, under an
   │   H1 that is the text's first sentence (or a title the caller gives), with
   │   `## Why This Matters` and `## Acceptance Criteria` (per itd-1) seeded as
   │   prompts for the human to fill before planning
   └─ Writes intents/drafts/itd-N-<slug>.md (no spec created yet)

2. Plan: one intent id, optionally with its impact judgement    (when ready to commit to work)
   ├─ Refuses a HELD record before anything moves, naming the reason and
   │  the unhold that lifts it (the identity-only re-run on a held planned record refuses too)
   ├─ Refuses to promote if `## Acceptance Criteria` is missing/malformed (the intent package's own hasAcceptanceCriteria check, not internal/core/lint)
   ├─ Settles the `impact` judgement when the caller gives one — validated at the create path's bar, refused
   │  when it disagrees with a judgement the record already holds, a no-op when it agrees — before any write
   ├─ Mints (or reuses) the intent's native spec — a stub whose sections come from one list: a `## Summary`
   │  placeholder, an empty `## Footprint` section (packages, tests; the pick's score reads it, itd-2609211116005482)
   │  and an empty `## Steps` section (a spec listing no step is built as one step); kind defaults to standalone
   ├─ Stamps kind (and the impact and the target release, when supplied) onto the draft, then injects the bidirectional link (spec.intent: itd-N; intent.spec_id: spc-N)
   └─ Moves intents/drafts/itd-N-*.md → intents/planned/itd-N-*.md

   A hold is the one state a draft or planned record carries beside its bucket:
   holding a record with a one-line reason writes `held: "<reason>"`
   (required, single-line, redacted through the store's scanner) and
   unholding it removes the line; a record already held is
   refused naming the standing reason, a record not held is refused by unhold,
   and both refuse shipped/, superseded/ and disciplines/. A hold blocks every
   lifecycle move until unhold: closing a spec realising a held
   planned record refuses too, before anything moves, and never strips the
   key. `abcd <itd-N>` reports the hold as the first next move. The verb writes the value; a hand-typed legal
   line is byte-identical to that write and stops plan the same way, and the
   record_provenance lint rule reports only a `held` value in a shape no verb
   writes (blank, null, a list, a map, a block scalar, or a legal value in a
   bucket the verbs refuse), which plan refuses too — fail closed.

   Later phase — plan grows a PRD-freeze front end and multi-kind dispatch:
     a prd_path read + provenance freeze sequence (§ 5); a suggested_kind-driven
     kind proposal the user confirms or overrides (binding); a plan-review of the
     stub; and a discipline branch (no spec — registers the rule in a
     disciplines gate store, moves drafts/ → disciplines/). None of these ship
     today.

   Several intent ids with a bundle name   (the bundle command)
   ├─ The bundle name is required (the plugin page asks the human for it; the CLI
   │  refuses its absence), kebab-case, and carried by no other record
   ├─ Refuses a member naming another member in blocked_by, naming the edge, and a
   │  member that is not a plannable draft — every refusal before the mint, nothing moved
   ├─ Mints ONE shared spec: intent: itd-A, intents: [itd-A, itd-B, …], bundle: <name>
   ├─ Stamps kind: bundle-member, bundle: <name>, the scope-condition identities and
   │  (when given) the impact onto each member, links each spec_id to the shared spec
   └─ Moves every member drafts/ → planned/ together; a failure after the mint puts
      every member back and takes the spec back

3. Spec marked done in the native spec store   (standalone + bundle: work complete)
   ├─ run in the same change that lands the work: By hand, closing the spec with the `spec` verb after a dry run of
   │  the same call (the close's own dry run) within the last 30 minutes, over an unchanged HEAD and the
   │  same files, without which the close refuses under `dry-run/required`; or by the landing of the `abcd build`
   │  lane that built it, which closes the spec in the lane's worktree (the `spec` verb is CLI-only; no hook
   │  runs it; a change that declares `Delivers: itd-N` is refused at merge by RS005 in
   │  scripts/check-issue-resolution.sh until the intent enters shipped/ in that change, naming every open
   │  spec that names it; a change declaring nothing is refused nothing, and a planned intent whose code is
   │  on main is invisible to the launch cut, which composes
   │  only from terminal folders — the cut exits 0 without it; the intent's `impact` is required, supplied by the
   │  record or by the caller on the close, and a close with neither is refused; the verb
   │  resolves the checkout root before it reads the store, so it addresses the checkout's spec store from any
   │  directory in the tree and exits 2 outside a repository, where there is no spec store to address)
   ├─ a remainder slug on the close mints the follow-on spec first, carrying the closing spec's `## Steps` not
   │  marked landed (renumbered from one); a section that cannot be read as steps refuses the close with nothing written
   ├─ native spec-store close-hook (spc-36, predecessor store) → intent lifecycle reconcile (spc-28, predecessor store)
   └─ Moves intents/planned/itd-N-*.md → intents/shipped/itd-N-*.md (+ makes its audit owed)
       (For bundles, every member whose bundle: matches the shared spec's moves
        together when it closes, each under the same impact rule — all or none;
        a member superseded out of the bundle is passed over and named, and a
        remainder slug is refused, since a remainder belongs to one intent.)

   Then the audit on the intent, a separate step (no close sends it to a provider):
   └─ intent-auditor agent (single-document role / Role 1 itd-1 pass)
       └─ Compares as-shipped reality against original press release + acceptance criteria
           └─ Per-criterion verdicts (MET / MET_WITH_CONCERNS / NOT_MET / INCONCLUSIVE)
               written to the intent file's "Audit Notes" section (verdict of record),
               with the review request staged under .abcd/.work.local/reviews/.
               For bundles, review runs per-intent (each member's acceptance criteria
               checked separately against the same delivered reality).
   (spc-12 (predecessor store) ships the manual review surface. spc-28 (predecessor store) ships the on-close hook
    that moves the intent planned → shipped and makes its audit owed on that transition:
    an OWED receipt, a marker in the intent's `## Audit Notes` and a review request.
    A hand-run close sends that request to no provider: when the auditor's route
    (oracle.roles.intent-auditor) reaches one, the close warns, the audit stays owed and the
    close stands. A verdict keyed to its receipt that fails validation is dead-lettered. An
    owed audit is paid on demand by the bounded
    drain (the drain form of the audit sub-verb, itd-53): the owed reviews oldest shipped
    first, up to a cap, each run through this same request/ingest pair one at a time.
    A build run audits on the lane whose landing closes the intent's last open spec,
    before that lane lands; a run of the top-level drain verb never does, since its lanes are
    issues and an issue has no criteria. No hook, gate or schedule starts an audit
    otherwise, so the `## Audit Notes` of an intent a hand-run close ships
    stays empty until an audit or a drain reaches it.)

4. Reclassify: one intent id and its new kind     (late reclassification, the reclassify verb)
   ├─ A kind change (standalone ↔ bundle-member, the latter naming a bundle another
   │   record already carries) on a draft or planned record: the shelf stays; the kind
   │   and bundle are rewritten
   ├─ For supersession: the new kind superseded, naming its successor (an intent,
   │   itd-M, or an ADR, adr-M, when a decision redecided the question) and a reason,
   │   moves the file to superseded/, writes superseded_by: <handle>, captures the
   │   original kind in kind_at_supersession: <original-kind> (standalone vs
   │   bundle-member vs discipline change the meaning of "superseded"), puts the
   │   supersession note under the title, and appends the record to the successor's
   │   supersedes IN THE SAME WRITE, so the link is never one-way
   ├─ A superseded bundle-member keeps its bundle as bundle_at_supersession (bundle:
   │   null); the member it leaves alone in a bundle of two stays bundle-member, and its
   │   own history line states that the bundle now has one member
   ├─ Every change appends to intent.reclassification_history (date + from-kind +
   │   to-kind, and the reason where one is given: it is required only for a
   │   supersession); every refusal comes before the first write, and a failure
   │   part way through puts back every file written
   └─ Refuses a shipped intent's kind change: a discipline is filed that supersedes it
      (no reclassify writes a discipline, on any shelf); refuses a planned member leaving
      its bundle's shared spec (dissolving a bundle is not a reclassify)

Later phase — intent-auditor (shape-classification role) scans the corpus
              when the user runs /abcd:intent shape (spc-29, predecessor store; an on-demand surface, not
              yet a binary sub-verb). The user accepts a suggestion via
              the reclassify step; declined suggestions become entries in the
              intent's Audit Notes for future review. (Deferred follow-up: scheduled /
              pre-commit shape scanning — the shape(...) function's mode="pre_commit"
              parameter is a preserved seam that no hook invokes.)
```

## 2. Subcommands

| Subcommand | Purpose | File movement |
|---|---|---|
| `/abcd:intent` (no args) | Read-only status. The machine-readable form carries the bucket counts (drafts / planned / shipped / disciplines / superseded), the count of owed intent audits (the owed listing's total, from the same reader), open/closed spec counts, the itd↔spc links, and a per-intent listing (id, title, bucket, `ac_state` `real` or `seeded`, and the filing date a timestamp id encodes, null for an ordinal id; iss-242). The plain form is a summary (Design labs, CLI output): ready to build and parked, each with its share of the intents not yet shipped, by the board's readiness read, parked broken into drafts and planned intents not ready, any a lane is building, shipped with the reviews owed, and the build of the next intent up as the command to run. The ledger-routing hint (`abcd capture "…"` for an observation, `abcd intent "…"` for a user-facing change) and the ideate-routing line (a big, unproven idea? `abcd ideate` runs the optional admission gauntlet and records the verdict either way) are in its long help, which `/abcd:explain` prints | — |
| `/abcd:intent "<free-text>"` | **Canonical create** (spc-30 (predecessor store)/itd-46): a leading quoted seed is the canonical create entry. Seeds a draft skeleton whose `## Press Release` is the quoted text as prose, under an H1 derived from the text's first sentence (cut on a word boundary at 60 characters) or given as a title — one line, non-empty, redacted like the text — with Why This Matters and Acceptance Criteria seeded as prompts for the human to fill; assigns `itd-N` and derives the slug from the text; writes `suggested_kind: null`. An optional impact (additive, breaking or fix) stamps the draft's product impact at create time, and an optional production mode (hand-written, dictated-and-formatted or scribe-transcribed) stamps how its text was produced (itd-178); the draft's `origin` carries no flag and is derived from the verb that ran. Before the draft is written, under the store's mint lock, its title and press release are matched against every open and resolved issue and every intent by the term-overlap heuristic `/abcd:capture` uses (itd-2609212137116617): a record at or above `match.threshold` is written onto the draft as `duplicates:` or `refines:`, at most three links, and the JSON's `match` object lists the near misses below it with their scores (the text output counts them when nothing matched); the match never refuses the create. Quoted prose (several words, or one quoted argument carrying a space) creates and never falls through to bare render; a lone whitespace-free word or an empty text is refused at exit 2 with nothing created, since a lone token reads as a mistyped sub-verb, and so are a near miss of a sub-verb and a word followed by a record id | writes to `drafts/itd-N-<slug>.md` (no spec created) |
| The grill step, on one intent id | Socratic adversarial interview that stress-tests an intent for vagueness, missing acceptance, hidden assumptions before planning. A brief-section mode would stress-test a brief section instead. (per itd-27, `intents/superseded/`, superseded by itd-94; no grill sub-verb ships) | (stays in current state) |
| Pre-pass (one draft id) | **The input of the pre-pass before the planning interview** (itd-42, spc-2609211918551301; itd-84's next rung). Assembles the four inputs and nothing else, which is the budget: the draft, the brief's numbered invariants (`02-constraints/03-invariants.md`), each principle's rule paragraph, and a one-line index of every other intent (id, title, shelf) on every shelf. It hands the host the four answers an overlap is asked with (keep both, bundle, supersede, refine), the rules its findings are held to, and a digest over all of it. It refuses, on exit 2 with its remedy, an id that is malformed, absent, or not on `drafts/`; a missing invariants register or principles directory degrades the pass with a warning. The judgement is the host's (adr-25): the plugin page's interview runs it before its first question. | (writes nothing) |
| Pre-pass brief (one draft id, a findings JSON path) | Validates the host's findings fail-closed against the input as it stands (the type, the intent, the digest recomputed, the shape and its caps; a symlinked or oversized file is refused) and writes the planning brief to `.abcd/.work.local/scratch/planning-briefs/<itd-N>.md`: the summary back, the decomposition as an ungraded proposal, and numbered questions, each saying where its answer lands. A conflict is written as one only when the invariant or principle it names exists and both quotes occur in the anchor and the draft verbatim; an overlap names a sibling from the index and is asked with the four answers, with any recommendation and its reason in prose beside the question, never as a marked option; a concern the binary cannot anchor is written as a question marked unanchored, with the reason. A brief at that path without the pre-pass's marker line was written by hand and is never replaced. Every refusal exits 2 with nothing written. | (writes the brief only) |
| Planning interview in a plain Terminal (one intent id) | **The planning interview with no host session** (spc-2610030911534855). The `planning-interviewer` runs on the runner the person routed it to in their own machine's configuration, once per turn: each turn's brief carries the seed (the intent, its record's path, its folder, and, when there is a planning brief, the copy of it abcd made for that turn), the asking rules and the answers so far, and the role returns the next question as a receipt of the shared question type, or `done` with a summary of what it changed, or that it could not read a file it was given. A planning brief that cannot be read is never skipped: abcd reads it before each turn to make the copy, in the run's own turn directory, and only a brief that is not there when the interview starts counts as none; one gone or unreadable before a later turn ends the interview with no runner started for that turn, and so does a receipt saying a file was not read, whatever question or outcome stands beside it, exit 1, naming the file and keeping the answers given. After each answer it edits the intent record with its contract's tools (Read, Edit, Grep, Glob), as the host agent does, and never performs the plan act. abcd checks each question before it is drawn (sanitised, then the structural check and the asking limits), draws it when stdin, stdout and stderr are all terminals, records each answer in the answers record in the local tier, and ends by reporting the readiness gate on the record. Refused before anything runs, exit 2 and nothing written: an id that is not a draft or a planned intent, a planning brief that cannot be read (a permission, a link, a folder in its place, a file over 4 MiB or one git tracks), a question limit the repository's or the person's configuration sets that the resolver refuses, no route of the person's to a runner (naming the role's key, the machine's file and the setup interview), and a run off a terminal with no answers file; with one, questions are answered by ordinal (`Q1`, `Q2`, ...), each answer recorded with where it was given (an entry that names no place takes Terminal, or the host whose question tool asked it, as its plugin page passes), and the file running out refuses, exit 2, recording nothing. A question or a `done` that fails the check goes back to the role to write again, as many times in a row as the repository's redraft bound allows ([`../05-internals/03-configuration.md`](../05-internals/03-configuration.md)); at the bound a question is shown as it stands, repaired where abcd can repair it, and a `done`, or a question abcd cannot draw, ends the interview, exit 1. A receipt of none of the shapes is the runner's invalid answer, recorded as a fallback, and with no configured host the interview stops, exit 1, keeping the answers given. The role may change the intent's record and nothing else: abcd reads the working tree's state (git's listing of what differs from HEAD, each path's content hashed; every path git ignores, the local tier among them, by its mode, size and modification time; git's own hooks, info files but `info/refs`, which no local git command reads, configuration, `HEAD` and the branch it names (followed through every symbolic ref it leads to), an operation in progress in this checkout's own git directory (`rebase-merge/`, `rebase-apply/`, `sequencer/`, `MERGE_HEAD`, `CHERRY_PICK_HEAD`, `REVERT_HEAD`, `ORIG_HEAD` and the rest of what a merge, a squash or a bisect keeps there, another worktree's being its own), each submodule's hooks, configuration, `HEAD` and refs, this checkout's own entry under `worktrees/` (its `HEAD`, `commondir`, `gitdir`, `config.worktree` and `locked`), and of another worktree's entry its `commondir`, `gitdir` and `config.worktree` while that entry stands, read in the repository's common git directory and where a link there leads, any hooks directory `core.hooksPath` names outside the tree, read where its links lead, and the push receipts in this checkout's own local tier, read where a link there leads, each hashed; whether the pre-push gate lets a push of this checkout's HEAD through with no new preflight (a receipt for it in the local tier of any worktree the gate reads, or a remote-tracking ref outside the gate's receipt-less prefixes holding it), which stops the interview when a dispatch opens it, saying in plain words what opened it, judged as the hook judges it (history as stored, whatever a replacement ref says, and a receipt counted only where the hook counts one), and a worktree whose path holds a newline stops the interview, since the hook reads git's worktree listing a line at a time and would take that path for more than one worktree; every symbolic ref under the common git directory's `refs/`, by its name and the ref it names, read from the files themselves, since git's listings skip one whose target does not exist: the gate asks git which remote-tracking refs hold a commit, and git follows a symbolic ref there when the gate asks, so one made, changed or removed during a dispatch stops the interview whatever the gate reads, saying so in plain words, unless it is a remote-tracking ref naming another ref of its own remote that the gate counts, outside its receipt-less prefixes, as `git remote set-head`, a clone or a fetch writes `refs/remotes/<remote>/HEAD`; a link under `refs/` is never one, a link there leading to a directory is refused, and a repository keeping its refs in a reftable is refused; the packed refs hold no symbolic ref; another worktree's `HEAD` and lock, its push receipts for its own commits, and a worktree added or removed beside this one as `git worktree add` makes it, are that worktree's own work and are not read, but an entry that appears carrying its own `config.worktree`, a `commondir` leading to another common directory or no `commondir` at all is, as is a worktree added where per-worktree configuration is on (`extensions.worktreeConfig`), whose entry git gives a copy of the `config.worktree` of the worktree it was added from, and a worktree added with upstream tracking writes the shared configuration, which is read; left out are only the run's own turn directory, where the role writes its receipt, a checkout's local transcript store, a file named `.DS_Store` anywhere and `.claude/scheduled_tasks.lock` at the root, which execute nothing, every other `.claude/` path watched) before and after each dispatch, and any other path that changes during a dispatch stops the interview, whatever changed it (abcd cannot tell the role's writes from another program's, so two interviews run in one checkout stop each other), exit 1, naming each, keeping the answers given and reporting no readiness; what the links one reading follows lead to, a hooks directory `core.hooksPath` names outside the tree, and this checkout's push receipts are read within 1,024 entries and 64 MiB in all, and a reading past that stops the interview, exit 1, naming the link, the `core.hooksPath` value or the receipts directory; git's own directory and common directory are the ones the first reading found, so a linked worktree's `.git` file or a `commondir` file changed during a turn stops the interview, naming the file, unfollowed, and a working tree git names other than the first reading's (a `core.worktree` set since) stops it before git reads it; what one reading hashes (the paths git lists, git's own directory) is held to 2 GiB, and the files git reads whole on every command (`HEAD`, the configuration, the packed refs, `info/exclude`, in git's own directory and in each submodule's) are sized against it before git runs, a reading past it stopping the interview, exit 1, naming the file (the largest, when the listed paths hold more, with `.gitignore` advised only for an untracked one); the structured refusal names every path the role changed, and the readiness report lists the paths it changed | edits the record in place (the role's edits); writes the answers record and the turns under `.abcd/.work.local/` |
| Plan (one intent id) | Plans a draft: mints its native spec, injects the bidirectional link (intent `spec_id` ↔ spec `intent`), stamps an identity onto every unmarked scope condition, and moves the file `drafts/` → `planned/`. An impact given at planning stamps the INTENT's product-impact judgement, because the planning interview is where that judgement is made: validated at the create path's bar (never `internal`), written as the bare scalar the create path writes, refused before anything moves when it disagrees with a judgement the record already carries, and a no-op when it agrees; without one the field is left as found and the judgement stays owed to the close (iss-2609170726457256). A production mode given at planning stamps the MINTED SPEC's disclosure pair; the intent's own stamp was written at create time and is never rewritten. On an intent already in `planned/` it does the identity step alone (no spec, no move), takes an impact under the same rules, and refuses when nothing is unmarked and no judgement is added — except where the planned record's `spec_id` is null, when it mints (or reuses the spec already naming the intent) and links the spec in place on the draft's Acceptance Criteria bar, still with no move, and the readiness gate's remedy for the missing spec names this call (iss-2609211738504433). | `drafts/` → `planned/` (stamp step: no move) |
| Plan a bundle (several intent ids, a bundle name) | **The bundle command** (itd-34): plans two or more drafts as ONE shared spec. The name is the human's (the plugin page asks for it; the CLI refuses several ids without one, and a name with one id), kebab-case, and carried by no other record. It refuses a member naming another in `blocked_by`, naming the edge, and any member that is not a plannable draft — held, without criteria, already specced or naming another bundle — before the mint. It mints one spec whose frontmatter lists every member (`intents:` beside `intent:`, and `bundle:`), stamps `kind: bundle-member`, `bundle: <name>`, the scope-condition identities and an impact given at planning onto each member, links each `spec_id` to the shared spec, and moves all of them together; a failure after the mint puts every member back and takes the spec back. The shared spec's close ships every member together. | every member `drafts/` → `planned/` |
| Readiness gate (one intent id, optionally with grounds) | **Implement-readiness gate**: reports whether an intent is ready to implement — ten checks, six of which gate: in `planned/`, with acceptance criteria, a bidirectional spec link, a written spec body, no open question, and no decision the person kept cited as in force by the intent or its open spec (the open-questions and kept-decisions checks the build runs before it starts, reported ninth and tenth, so READY means the build will not refuse the record for a question it still asks or a kept decision it still relies on; neither applies to a shipped, superseded or discipline record, iss-2610101610446956, iss-2612162232239900). The two claim rows (mechanism prompted-and-nullable, scope conditions with each condition identified) and the grounds row (a discipline record is exempt: it carries no conjecture of its own) are reported as advisory and never withhold readiness, their refusals parked by iss-2609091009111294 until the rethink of the reading work. The steps row is advisory by design: it reports the linked spec's `## Steps` shape — the steps listed and how many have landed, or none and so one step — and names a section that is not a numbered list with the shape it expects (itd-2609212103565953). It warns on a spec with two or more steps still to build where none after the first declares what it needs: such steps run fully serial, each waiting for every earlier step, and the warning names the fix, declaring each step's needs, or none for a step that waits on nothing (dcn-2610230857411093). The warning never withholds readiness. Exit 0 ready / 1 not ready / 2 fault. Recording grounds, in the form `<pursued\|deferred\|declined>: <conjecture>`, is the gate's one write: it appends the conjecture behind this decision — what is expected, and what would show it wrong — to the intent's `## Grounds` section, append-only ([adr-57](../../decisions/adrs/0057-grounds-accumulate-as-an-append-only.md)), and then reports; a shipped or superseded record is never backfilled. | (no move; recorded grounds append to `## Grounds`) |
| Audit (one intent id) | **Role 1 — single-document fidelity.** Takes a **shipped** intent and nothing else: a record still in `drafts/`, `planned/`, `disciplines/` or `superseded/` is refused by name, because only a shipped intent has a delivered reality to be judged against. Compares the intent's press release + acceptance criteria against delivered reality (code, configs, docs, tests). Per-criterion verdicts (`MET` / `MET_WITH_CONCERNS` / `NOT_MET` / `INCONCLUSIVE`) appended to the intent's `## Audit Notes`. The request it writes for the host states the criteria count, lists every scope condition under the identity the verdict disposes it by, and carries the verdict shape rendered from the structure the ingest decodes, so the request alone is enough to write a verdict against. Its result names the receipt's state and, separately, whether it wrote the request: a re-emit of an owed receipt rewrites it, a re-emit of a receipt whose ingested verdict left a check owed rewrites it for the re-run (`check_owed`), and a re-emit of any other ingested or dead-lettered one writes none and names no request path. Aligns with the spec store's `plan-review` / `impl-review` / `completion-review` vocabulary — same operation shape (adversarial second opinion), different opponent (press release vs engineering spec). spc-12 (predecessor store) ships this **manual** verb; spc-28 (predecessor store) ships the on-close hook (move `planned → shipped` + make the audit owed). A hand-run close leaves the audit owed and sends it to no provider; it is paid by this verb or by the drain row below, on demand. A build run audits on the lane whose landing closes the intent's last open spec and ingests that verdict as it lands, and a run of the top-level drain verb ([`35-drain.md`](35-drain.md)), whose lanes are issues, never audits. | (stays) |
| Owed reviews (the audit sub-verb with no argument) | **The fidelity-review debt, listed** (itd-2609150819445595). Every close that ships an intent parks an OWED marker, so a review is owed by construction; this reads the first review marker of every intent in `shipped/` — the marker the re-emit also reuses — and lists the debt. The owed set is OWED plus no marker at all (shipped before markers, or a ship whose receipt failed to mint), each named with its receipt, or with none and the note that the re-emit mints one, and the re-emit command. A record with no marker is left out of the owed set when its Audit Notes read as a hand-written audit: one of its paragraphs or list items names an acceptance criterion (`ac-2`, `criterion 2`, or an item of a numbered list) and gives one of the auditor's verdicts in capitals (`MET`, `MET_WITH_CONCERNS`, `NOT_MET`, `INCONCLUSIVE`). Its state is `hand-audited`, counted apart as `hand_audited`, with no receipt and no re-emit; any other note, a ruling's amendment line among them, leaves the record owed. The retrospective seed reads the section by the same rule ([09-reflect.md](09-reflect.md)), so the two never disagree about a record. A dead-lettered review is listed under its own heading as unreviewed, with the reason its quarantine block recorded, and is not counted. An ingested review whose verdict left a check owed (ruling DQ1c) is listed under its own heading as reviewed and flagged, with the issue carrying the check and the re-emit that rewrites its request for the re-run, counted apart and not as owed; any other ingested review is not listed. The machine-readable form carries one entry per shipped intent — id, state, receipt, whether a check is owed and its issue, and the re-emit where the review or a re-run is owed — and never a path into the local tier: it names the re-emit, not the request file, which is gitignored and may have been swept. Writes nothing, exits 0, and no gate reads it: the close mints the debt in the same change, so a refusal on it would block by construction. The same reader supplies the owed count on the bare status board and the record dispatcher's next move for a shipped intent. | (no move; read-only) |
| Drain (the audit sub-verb's owed form, optionally capped) | **The bounded command that pays the review debt** (itd-53). The owed set is the owed listing's, from the same reader; the ordering and the cap are the intent store's: oldest shipped first — the day the intent entered `shipped/`, read from the site's one history walk, with an intent not yet committed last and ties in the order the ids were minted; a history that cannot be read leaves every day unknown, reported as unknown rather than as not yet committed, and the queue in mint order — at most the cap's count of entries (zero or absent: no cap; negative: refused, naming the value), and the summary names how many remain beyond the cap. It emits the oldest entry's request through the single audit's own emit, minting the receipt if there was none, with the single audit's routing: the route is resolved before anything is written, a route override for the auditor applies as it does to one audit, and the request carries its routing section and the result its routing member. An entry whose request cannot be emitted (a malformed spec id, an unreadable file, a local tier that cannot be written) is listed with its error, the home in any path it names shown as `~` (as the single audit's refusal shows it), and the next entry is emitted instead, so one bad record never blocks the drain; the request is written before the intent file, so a failed emit parks no OWED stub and the entry keeps the receipt state it had. It prints the ordered list and that request's path, so a host without the plugin page drives the drain by hand: audit, ingest, run again. It runs no reviewer, and an auditor routed to a provider is refused before anything is written, as for a single audit; the plugin page runs the loop one audit at a time through the request/ingest pair; with no auditor available every entry stays owed and the summary says why nothing ran; a verdict lands exactly as a single audit's does, and a NOT_MET on an intent the drain reaches — every one of them already shipped — is captured through `capture` naming the receipt, never fixed. A cap without the owed form, and the owed form with an intent id or with the drift check, are refused. Nothing starts the drain on its own: no hook, gate or schedule, and a hand-run close makes the audit owed and runs no auditor. | (no move; writes the head's OWED stub and request, as the one-intent audit does) |
| Issue drift (the whole corpus, optionally strict) | **The promote join's drift check** (itd-4 AC3, in the predecessor store's spc-23 shape): walks the intent store and the issue ledger, readings included, and reports every join that does not read the same from both ends — an intent naming a record in `related_issues` that does not name it back in `related_intents` (from an issue's end a one-way `related_intents` is a loose relation and stays silent; a reading item carries none, so from its end it is reported), either end naming a record the tree does not hold, a shipped intent naming an issue that is not in `resolved/`, and a record still carrying a retired back-link key. Each finding is a warning on stderr and the run exits 0; the strict form exits 1 on any finding, for a CI gate. It names the checkout and branch whose ledger it read, as every capture verb does. Findings land in `.abcd/.work.local/logs/audit/issue-drift-<ts>/report.json`. | (no move; writes only its receipt) |
| Audit ingest (a verdict JSON path) | Ingests a host-delegated intent-fidelity verdict JSON, validated fail-closed against the schema and the parked review request, and writes its per-criterion verdict and its disposition of each scope condition the intent carries into the shipped intent's `## Audit Notes`, making it the first writer into the scope-condition disposition surface (or quarantines a bad payload, which records every condition `untested`). The machine-readable result says what the ingest recorded — the verdict, a quarantine, or nothing — and carries the acceptance rollup and the disposition split only beside a recorded verdict; a quarantine states the conditions it recorded untested under a name of its own, so its result never reads as a rollup. A second ingest for the same receipt is a no-op when its payload renders to the block on the record, replaces that block in place when it renders differently, and is refused with nothing written when it does not validate. A verdict whose rendered prose cites a record id that names no record is refused, naming the id, with nothing written, wherever the repository's record-lint gates prose citations in the intent store. Each block closes on its own closing line, so prose written below it survives a replacement, and only a marker on a live line of `## Audit Notes` is review state: one in a fenced block or an HTML comment is an example. A verdict that judges any criterion `NOT_MET` or `INCONCLUSIVE` never reads as a pass and never un-ships the intent (ruling DQ1c): the intent stays in `shipped/`, its changelog entry stands, and the block carries an audit-owed flag naming each unmet or undecided criterion, the receipt, the remedy ("fix, then re-run the audit" when a criterion failed, "re-run the audit" when every owed one is undecided) and the issue carrying the check. That issue is captured through the ledger's one filer — a `major` `bug` for a failure, a `minor` `inconsistency` for an undecided verdict, related to the intent, with the filing-time match — and a later undecided audit of the same receipt links to it while it is open rather than filing a second. A later failed audit links to it only where the release's findings gate would stop the next cut for it, asked of the gate's own rule: `major` or `critical`, outside the standing backlog, and not deferred for this cut. Otherwise the ingest files a new `major` (`critical` where an issue it replaces is) that names what it replaces, declines the old one as its duplicate and names the new one in the flag, since a failed re-run is new evidence for this cut. A tag or ledger that cannot be read, or an open carrier deferred past a release tag the clone does not hold, refuses the ingest before anything moves. The ledger lock is held across the scan for an open carrier and the filing, so concurrent ingests of one verdict file one issue, and where several open issues carry one receipt's check the most severe that may be linked is kept, the oldest among equals, and the others are declined as its duplicates (`wontfix` with a `duplicates` link). The block is composed and checked (citations, size, redaction) before the ledger is asked, so a refused verdict moves nothing; a write that fails after the ledger has moved puts the issues back, a record it had just filed among them, except what another run's recorded verdict rests on (an issue its flag names, or whose flag it cleared), and a refusal says nothing was written only where nothing was. The record is written under the ledger's lock and the intent store's, once an owed check's flag names an issue that still carries it, or a passing verdict's check has no open issue; where another run moved them meanwhile, the ledger is asked again, at most three times. A ledger that cannot file or resolve refuses the ingest the same way. Each issue the ingest resolves or declines stands on a dry run abcd draws itself, after any issue it files and before the first move, and again immediately before each one (iss-2611281623098395): a record or a linking file that changed in between, the ingest's own earlier moves aside, refuses the ingest under `dry-run/required`, naming the paths, and puts the ledger back. The dry run shows each move a passing verdict makes from `open/` to `resolved/`. A re-emit of a flagged receipt rewrites its request for the re-run (`check_owed`), and a re-run that judges no criterion `NOT_MET` or `INCONCLUSIVE` replaces the block without the flag, leaves a dated line below it saying the flag was cleared, and resolves every open issue carrying the receipt's check (impact `fix`, resolved by the intent). Every passing verdict sweeps those open issues, flag or no flag, so one left open on an unflagged receipt, by an ingest that filed it and then failed to write the intent, does not outlive the check. The result names the owed criteria, the issue, and whether it was already open, or the issue a pass resolved as it cleared the flag. | (no move; updates `## Audit Notes`; files or links one issue for a failed or undecided check, never leaving a failed one carried by an issue the next cut would pass, and declines any other open carrier of it as a duplicate; a pass resolves every open carrier of its receipt) |
| Condition disposition (one shipped intent id, optionally one condition id) | **The second writer into the scope-condition disposition surface.** With the intent alone it is read-only: every scope condition the intent carries, with its standing disposition and the block that disposition came from, or `untested (no block)`; the machine-readable form carries the whole history and the fold. With a condition identity it writes one disposition against a **shipped** intent — `survived`, `narrowed`, `falsified` or `untested` — joined to what occasioned it: a reading item at any position, or a delivered intent in `shipped/` whose delivery changed the condition's standing. It appends one dated block to `## Audit Notes`, beside the fidelity verdict's blocks and in the same bullet shape. A condition's standing is its latest reading-occasioned block where it has one, and otherwise its latest verdict block: a verdict overrides a reading-occasioned block only where its rationale names that block's occasion, wherever the two sit in the section; the verdict ingest reports what it leaves standing, and a re-ingest for the same receipt that names the occasion replaces the ingested verdict. Refused, with nothing written: an intent not in `shipped/` (naming its bucket), an identity the intent does not carry or carries twice, a value outside the four, grounds below the substance floor, `narrowed` without a narrowing or a narrowing on any other value, an occasion that does not resolve, and the intent itself as its own occasion. Grounds and narrowing are redacted before the write. When a reading item's `constraint_in_play` cites a different condition's identity, the mismatch is reported and never refused: the reading names the tension and the researcher marks the condition. The block sits under the heading every reading's assembler withholds, so no disposition reaches a reading. | (no move; appends to `## Audit Notes`) |
| Consistency (the whole corpus, or one intent id) | **Role 2 — cross-document fidelity** (itd-48). Assembles the corpus — every brief page, and every intent outside `superseded/` reduced to its title, press release, scope, decisions and rule — into one input under the local tier, and writes the request beside it: the five judgement classes (terminology drift, premise contradictions, scope leakage, sequencing impossibilities, naming conflicts), the rubric, the findings shape rendered from the structure the ingest decodes, the host-computed provenance pair the audit's request carries, and the commit the tree stood at. A corpus larger than the request limit is reviewed in chunks, planned from the corpus and the limit alone so that, in a run over the whole corpus, every pair of reviewed documents shares a chunk and one chunk alone reports it, a document too large for any chunk being named as not reviewed; on a provider route a plan of more chunks than one run may send (eight unless the person says otherwise) is refused, naming its count and bytes. With an intent id the pass is that intent against the rest of the corpus, and every finding must have an end in it; a superseded or unknown intent is refused. The judgement rides the host: the intent-auditor's Role 2 reads the corpus and returns findings, each naming exactly two ends, quoted. The receipt is deterministic over the scope and the corpus, so a re-emit over an unchanged corpus reuses it. | (no move; writes the request and the corpus to the local tier) |
| Consistency ingest (a findings JSON path, one per chunk of an overflowing corpus) | Validates the returned findings fail-closed before anything is written, an overflowing corpus's findings one file per chunk, each checked against the chunk it answers: the request was issued here, the corpus has not moved since (the receipt is recomputed), the provenance pair is the one issued, every class and severity is in its set, each end's path is a corpus document whose text holds the end's quote (twelve characters at least), and no finding repeats another. A finding it would file whose text cites a record id that names no record is refused too, naming the finding and the id, wherever the repository's record-lint gates prose citations in the issue ledger — every finding is checked before the first is filed, so nothing is written. Then it files one capture per finding — an `inconsistency` from an `agent-finding`, found during the pass that names the report, located at its first end, with the report as its evidence — unless an open record already quotes either end and names its document, in which case the finding is linked to that record rather than filed twice; a finding it files runs capture's filing-time match on its summary and explanation, never against a record the same pass filed, and carries a `duplicates:` or `refines:` link naming each likely double; and it writes a dated report on the reviews shelf naming, in its `review_of_commit` pin, the commit the pass read — marked `dirty: true`, with the uncommitted corpus paths named, when the emit or the ingest's own second reading of the tree against that commit finds a corpus document edited, untracked or deleted relative to it — the union of the two, so the mark is never lost to an edited request or a commit made since the emit — since the pass reads the working tree (itd-28's dirty-tree policy: mark, do not block) — then the receipt and every finding with both ends quoted and located and the record it was filed as or linked to. A second run the same day takes the next free suffix; the same findings ingested again are a no-op naming the report. Neither half writes the brief or an intent. | (no move; writes the report and the ledger) |
| `/abcd:intent shape [<itd-N>]` | **Role 3 — kind classification.** Examines whether an intent's declared `kind` (the noun) still fits the corpus. Surfaces *suggested* reclassifications across three live types: `kind_change`, `bundle`, `supersession`. **Bare** scans the corpus; **with `<itd-N>`** checks one intent. Pairs with the reclassify step (action verb that commits a `shape` finding). On-demand only per spc-29 (predecessor store; a later phase); findings land in `.abcd/.work.local/logs/audit/shape-<ts>/report.{json,md}`. Concurrency via `flock(2)` on `.abcd/coordination/shape.lock` (see § 7). Scheduled / continuous invocation is a deferred follow-up. | (stays) |
| Reclassify (one intent id, its new kind) | **Late reclassification** (itd-34). A kind change — standalone ↔ bundle-member, joining a bundle another record already names — on a draft or planned record rewrites the kind (and the bundle, set or cleared) in place. A supersession, naming the successor (an intent `itd-M`, or an ADR `adr-M` when a decision redecided the question) and a reason, moves the file to `superseded/` with `superseded_by`, `kind_at_supersession` and the supersession note, and appends the record to the successor's `supersedes` in the same write; superseding one member of a bundle of two leaves the other a bundle-member whose history says the bundle now has one member. Every change appends a `reclassification_history` entry; the reason is one line, redacted, required for a supersession and optional for a kind change, whose entry then carries no `reason`. Refused with nothing written: a shipped intent's kind change (the remedy for a rule found after the fact is a discipline that supersedes it), any move into disciplines/, a planned member leaving its bundle's shared spec, a missing or superseded successor, and a held record. The result names every path moved and written. | `→ superseded/` for a supersession; otherwise no move |
| Hold (one intent id and a reason) | Holds a draft or planned intent: writes `held: "<reason>"` — the reason is required, single-line and redacted through the store's scanner before the write, and the JSON reports `redacted` like the other write verbs. Planning and closing a spec refuse a held record before anything moves, naming the reason and the unhold that lifts it; `abcd <itd-N>` reports the hold as the next move. Refused on a record already held (naming the standing reason — an updated reason is an unhold then a hold) and on a shipped, superseded or discipline record. The `record_provenance` lint rule reports a `held` value in a shape the verb never writes; a legal hand-typed line is byte-identical to the write and is not reported. | (no move; writes `held`) |
| Target (one planned intent id and a release) | Names the release a planned intent must land by: writes `target_release: <vX.Y.Z\|next>` (itd-2609212103572513). A second target replaces the first and the result names the one it replaced; the same target again writes nothing and says so. Refused with nothing written: a draft (its target is given as it is planned, by planning it with a target), a shipped, superseded or discipline record, a value that is neither a release tag `vX.Y.Z` nor `next`, and a `target_release` value in a shape no verb writes. Planning a single draft with a target writes it in the planning write; a bundle takes none, and a record already planned is sent to this sub-verb. The launch preview and the cut report the target and never refuse on it. | (no move; writes `target_release`) |
| Unhold (one intent id) | Lifts a hold: removes the `held:` line the hold wrote and reports the reason that stood. Refused on a record not held, on a terminal record, and on a `held` value in a shape the verb never writes (a hand repair record-lint names). | (no move; removes `held`) |
| Edge (one intent id and the edges to add or remove) | Adds and removes the record's dependency edges, `blocked_by` (cannot ship before) and `builds_on` (cheaper or better if the other exists first), the intent store's counterpart of the capture ledger's link (iss-2610040758579292): the build's blocked check reads `blocked_by`, and before this no verb wrote it. Removals are applied before additions, so one id on both sides is a net no-op, and an id the list already holds collapses. Every target must be an intent the store holds, in any bucket; refused with nothing written: an id that is not `itd-N`, an id no intent store holds, the record naming itself, and a removal of an edge the list does not hold (naming the current list). The subject may sit in any bucket. An emptied list is written `[]`, and a list spelled as a block sequence stays one. The JSON carries both lists as written. | (no move; writes `blocked_by` and `builds_on`) |
| Link (one intent id and one spec id) | Manual completion of a half-made link: used if the auto-link missed (rare) or for retroactive linking of pre-existing specs. It writes ONE side, the intent's `spec_id`, and refuses unless the spec already declares this intent, so it completes a link from the spec side rather than forging one. A spec that realises a different intent is a mismatch and fails closed. The intent must be in `planned/` | (no move; writes the intent's `spec_id`) |

**No aggregator verb.** A check subverb that runs the audit, consistency and shape passes together is *not* provided — the three primitives have very different runtime costs (the audit is code+oracle expensive; consistency is corpus-wide expensive; shape is cheap on demand). Bundling them produces a slow verb users avoid. Release-readiness is `/abcd:launch`'s pre-flight job. (Note: a scheduled / pre-commit shape leg is a **deferred follow-up**; the predecessor's spc-29 shape surface is on demand only.)

**Bare-command-as-help is a common abcd convention, not a universal one** — many commands in the surface set (the enumeration lives in the [surfaces README](README.md)) show a status board when invoked without args, while others print a plain block instead: the root's version flag renders a version/install/vintage/staleness block, and a few sub-verb groups, the docs verb's citation group and ahoy's remote group, print their help with no board; the `docs`, `history` and `disembark` parents each render a summary board. Suggested-next-actions is a design target rather than a shipped guarantee on every bare invocation. It provides discoverability without forcing the user to remember subcommand names.

## 3. Press-release format (standalone + bundle-member kinds)

Standalone and bundle-member intents use this template:

```markdown
---
id: itd-N
slug: <kebab-case>
# NOTE: no `status:` field. Lifecycle state is encoded by directory location only
#   (drafts/ | planned/ | shipped/ | disciplines/ | superseded/) — uniform across all kinds.
#   Per the 2026-05-08 directive: "directory IS the state, no cached mirror."
# The ten keys below are the canonical seed skeleton the quoted-text create writes:
spec_id: null            # or spc-N (set at planning)
kind: null               # set at planning: "standalone" | "bundle-member"
suggested_kind: null     # advisory: the create seeds null, a human may set a hint, and nothing reads it
reclassification_history: []   # appended to by the reclassify step (kind changes only)
builds_on: []            # itd-N ids this intent builds on
severity: minor          # seeded capture-grain severity of the draft
origin: researcher-authored   # arrival path (itd-178), DERIVED from which command ran and carried by no flag:
                              #   researcher-authored | extracted-from-record (an issue's promotion) |
                              #   contributed-by-reading <rdg-N>/<rdi-N> (minted only by capture's promotion of a reading item).
                              #   Stamped at mint and never rewritten.
production_mode: hand-written # how the text was produced: hand-written | dictated-and-formatted |
                              #   scribe-transcribed. Closed choice carried by a production-mode flag; an absent
                              #   flag takes the repo's declared default from .abcd/config/provenance.json
                              #   (in a repo not yet migrated, the production_mode of .abcd/config/identity.json),
                              #   falling back to hand-written.
# Written at mint too, but only by the path that has a value for it:
#   related_issues: [iss-N | rdi-N, ...] — the intent half of the promote join (itd-4 AC3),
#                                   written by the capture/reading promote path and appended to
#                                   by a later link of an existing intent; the first entry is the
#                                   record the intent was promoted from. The ledger record names
#                                   the intent back in its related_intents. Absent on a quoted-text
#                                   draft, which graduated from nothing. The shipped
#                                   record_provenance rule holds it against origin:
#                                   extracted-from-record / contributed-by-reading
#   duplicates: [iss-N | itd-N, ...] — written by the filing-time match (itd-2609212137116617)
#   refines: [iss-N | itd-N, ...]      when a record clears match.threshold: a near-identical
#                                   double, or a broader record this draft is the narrower case of.
#                                   A person confirms a link by leaving it and removes it by
#                                   deleting the line; record_schema resolves both like every
#                                   other cross-reference
# Added later, not part of the seed skeleton:
#   held: "<reason>"              — the hold the intent verb writes and its unhold removes, on a
#                                   drafts/ or planned/ record only: one non-empty line, redacted before the
#                                   write. Planning and closing a spec refuse while it stands. The record_provenance rule
#                                   reports a value in a shape no verb writes; a legal hand-typed line is
#                                   byte-identical to the verb's and is not reported
#   bundle: <id>                  — for kind: bundle-member, the bundle ID
#   impact: additive|breaking|fix — the compatibility judgement the derived version is computed from. Never "internal" (a press-release-first intent is user-facing by definition), and required before the intent may move to shipped/. Three verbs stamp it: the create at create time, planning at the planning interview (the moment the judgement is made), and the close of its last spec at the move. A verb refuses to overwrite a judgement the record already holds, so a judgement that changed is revised by editing the record — the refusal names the path
#   surface_history: []           — appended when an intent's user-facing surface shape changes (e.g., skill → sub-verb, top-level command → sub-verb, command → flag) WITHOUT changing kind. Distinct from reclassification_history. Schema: { date, from, to, reason }
---

# <Headline — what user-facing capability exists>

## Press Release

> **abcd ships with <capability>.** <2-4 sentences in present tense.>
>
> "<Customer quote>," said <persona> <role>.

## Why This Matters
## What's In Scope
## What's Out of Scope

## Mechanism                # Prompted, nullable (claim-recording-gradient discipline, per adr-51):
                            #   a falsifiable "we expect X because Y", not the outcome restated.
                            #   A blank section is reported on the readiness gate's advisory row as
                            #   neither a claim nor a recorded decline; only the exact token
                            #   `None stated.` alone on its line records the nullity — an absent
                            #   field and a recorded nullity are never collapsed
## Scope Conditions         # Reported at the readiness gate on an advisory row (claim-recording-gradient discipline):
                            #   the population/platform/scale/assumptions the claim holds under, each
                            #   condition carrying a persistent identity that survives edits to its
                            #   text — or the explicit nullity `None stated.`, spelled exactly so and
                            #   alone on its line. An absent section (no conditions AND no nullity)
                            #   is reported on the advisory row, naming the field, and never
                            #   withholds readiness

## Grounds                  # Reported at the readiness gate on an advisory row for a press-release
                            #   intent (a discipline record is exempt), and never withholds
                            #   readiness. One bullet per gate decision, appended by
                            #   the readiness gate's grounds; the section is append-only (adr-57), so a
                            #   later decision adds a bullet beside the earlier one. Each reads
                            #   `- <pursued|deferred|declined>: <what is expected, and what would
                            #   show it wrong>`

## Acceptance Criteria      # Required (per the itd-1 discipline); Given-When-Then bullets

## Open Questions
## Audit Notes               # populated by the Role 1 audit
```

The two sections follow the claim recording gradient — criteria mandatory
(itd-1), mechanism prompted-and-nullable, scope conditions asked for with an
explicit nullity. Planning enforces the criteria; the two claim sections are
reported on the readiness gate's advisory rows, which never withhold readiness
(iss-2609091009111294), so the staged gate
[adr-51](../../decisions/adrs/0051-intents-declare-mechanism-and-scope.md)
anticipated ("its own record on the itd-84/itd-1 pattern") reports and does not
refuse. The distinction
the gate preserves: an absent field is a claim not carried; a recorded
nullity is a claim considered and declined. They are never collapsed.

Discipline-kind intents use a different template — see § 1 "Discipline format" above.

## 4. Persona registry

`.abcd/development/personas.json` is the machine-checked persona roster (SSOT): the `persona_registry` lint rule resolves every press-release quote attribution against the names in that JSON file (its path is set by `.abcd/record-lint.json`). The prose page [`01-product/05-personas.md`](../01-product/05-personas.md) describes the roster and carries the codified abcd principle (no real names, no "hypothetical user"), but defers to `personas.json` as the roster's home — the lint checks the JSON, not the page.

## 5. Frontmatter fields (spc-3 (predecessor store) additions — a later phase)

spc-3 (predecessor store) adds the following optional frontmatter fields to intent files. All are additive — pre-existing intents without them remain valid (a legacy design named an `intent.schema.json` for them; no such schema ships, and no shipped check reads these fields). **Not shipped:** the grill sub-verb that writes these fields and the PRD at `.abcd/intents/<itd-N>/prd.md` are a design target (its intent itd-27 is in `intents/superseded/`, superseded by itd-94); the shipped quoted-text create seeds none of them (see § 1's seed skeleton).

| Field | Type | When set | Purpose |
|-------|------|----------|---------|
| `contexts` | `[list]` | optional; required when a cited term has cross-context collision | Bounded contexts this intent references; used by GL003 to resolve cross-context ambiguity |
| `glossary_terms_used` | `[list]` | auto-populated by grill sub-verb | Qualified `<context>/<term>` IDs cited in the intent body. Machine-readable only — body prose uses canonical display names, not qualified IDs |
| `warrants_assumed` | `[list]` | optional; populated by grill sub-verb | Toulmin warrants surfaced during grill that the author chose to assume rather than make explicit in acceptance criteria |
| `grilled_at` | ISO8601 | set by grill sub-verb | UTC timestamp of Phase 1 grill completion |
| `grill_session_id` | UUID | set by grill sub-verb | UUIDv4 of the Phase 1 grill session that produced the latest grill report |
| `grilled_intent_hash` | SHA-256 | set by grill sub-verb | Hash of the intent at grill time (intent_source_hash recipe). Copied to PRD as `source_intent_hash`. Used at planning to detect intent-edited-after-grill |
| `prd_path` | string or null | set by grill sub-verb Phase 2 | Relative path to the PRD at `.abcd/intents/<itd-N>/prd.md`. Null until grilled |
| `prd_grandfathered` | bool or null | set by one-shot migration | True for pre-spc-3 (predecessor store) planned intents. Suppresses GR002 and GL005 as info-only (not blocker). Cleared when intent is regrilled |

### Term ID semantics — machine vs body prose

**Machine-readable fields** (qualified `<context>/<term>` form REQUIRED):
- `glossary_terms_used` frontmatter field
- PRD frontmatter `glossary_terms_used`
- Grill report `glossary_candidates`
- Lint output and `internal/core/lint` JSON output
- Schema enforcement

**Body prose** (canonical display name only): intent body markdown uses the term's canonical display name (e.g., `persona`, not `core/persona`). Lint extractor for GL005 knows both shapes. Optional explicit citation in body: `[persona](glossary:core/persona)` is supported; lint treats the link target as authoritative when present.

### The grill step as the PRD-producing sub-verb

The grill step, on one intent id, runs two phases over a single session context:

1. **Phase 1 (interactive)**: Socratic adversarial interview. Produces a grill-report at `.abcd/.work.local/logs/grill/<ts>-<itd-N>/grill-report.json`. Writes `grill_session_id`, `grilled_at`, `grilled_intent_hash`, `glossary_terms_used` back to intent frontmatter.
2. **Phase 2 (silent synthesis)**: Consumes the sharpened intent + glossary citations + grill findings. Produces the PRD at `.abcd/intents/<itd-N>/prd.md` with all required frontmatter including `source_intent_hash`, `grill_report_path`, `grill_report_hash`. Sets `prd_path` on the intent.

The PRD is a **frozen contract** artefact (not a session log). It lives at a per-intent path, not under the ephemeral logs tier.

### Planning: the later-phase PRD-validating + freezing front end

The later-phase PRD-freeze front end for planning runs this ordered sequence (the shipped plan step mints the spec, links both sides, and moves drafts → planned — see § 1):

1. Reads `prd_path` from intent frontmatter; refuses if null (no PRD yet).
2. Validates PRD file exists, non-empty, passes section and frontmatter validators.
3. **Provenance verification**: computes `current_intent_hash` (intent_source_hash recipe); verifies it matches PRD's `source_intent_hash`; verifies PRD's `grill_report_hash` against on-disk report. Refuses on any mismatch.
4. **Draft+deprecated term stabilisation**: surfaces any cited term with `status: draft` or `status: deprecated`; user resolves before promotion continues.
5. Computes `frozen_content_hash` (frozen_content_hash recipe; provenance fields INCLUDED to prevent tampering).
6. Writes `frozen_at`, `frozen_content_hash`, `planning_attempt_id` to PRD (atomic).
7. Writes durable attempt journal at `.abcd/intents/<itd-N>/.planning-attempt.json`.
8. Passes intent + frozen PRD to the native plan step as primary context.
9. Writes `## Links` block to the new spec (atomic; idempotent).
10. Writes `spec: spc-N` back to PRD frontmatter.

In that design, the press-release intent and the frozen PRD are both immutable input artefacts after promotion. The press release is the elevator pitch; the PRD is the AI-consumption contract. What ships freezes neither: no PRD is written, and a planned intent's record still changes, through its planning interview and the intent sub-verbs that write its hold, target release, dependency edges, spec link, kind and impact judgement, stamp identities onto its scope conditions and append to its grounds ([intent](../glossary/core/intent.md)).

## 6. Acceptance gates and bidirectional link verification

`internal/core/lint` (cross-cutting; its shipped wiring is the docs currency lint and the `cmd/record-lint` gate) is the record-lint over the committed intent tree — it does not run inside planning; the acceptance-criteria refusal at plan time is the intent package's own `hasAcceptanceCriteria` check (`internal/core/intent`). The armed record-lint rules that bear on the intent tree are `intent_lifecycle` (the directory/kind/`spec_id` invariants and the `status:`-key ban below), `intent_impact_valid` (the `impact:` field's legal value set), `intent_sota` (a `planned/` intent carries a non-empty `## SOTA` declaration, armed at warn), `intent_layout` (a draft or planned intent with a fence or comment that never closes, or fences or comments whose extent turns on the layout around them, each named on its line, armed at warn and read by the same reader as the `open_questions` row, which already refuses it at a build's start, when the intent is planned automatically and when it is judged ready), `persona_registry` (press-release quote attributions resolve to the persona roster), `record_schema` (the `itd` store's filename↔id agreement, and `superseded_by` handle validity with two-way agreement across stores), `record_provenance` (the `origin`/`production_mode` disclosure pair and the `related_issues` back-edge), `spec_lifecycle` and `spec_id_unique` (the itd↔spc bidirectional agreement below, and the buckets' agreement: a planned intent has an open spec, and a shipped intent has none left open), `spec_steps_serial` (an open spec with two or more steps still to build where none after the first declares what it needs, so its steps run fully serial, armed at warn and judged by the same reading of the steps as the readiness gate), `spec_unsettled` (an open spec with a sentence opening "Not READY", a bold "Open:" label on any line but the one an open question's item opens on, a fence or comment that never closes, or fences or comments whose extent turns on the layout around them, armed as a blocker and read by the same reader as the readiness gate's `spec_body` row), `delivery_state` (no CHANGELOG delivery entry, under `Added` or `Changed`, cites an intent still sitting in `drafts/`), `stale_edge` and `edge_cycle` (the dependency edges below, armed at warn), and `builds_on_reciprocal`, `routed_from_acknowledged` and `related_issues_backlink` (links the other end never answers, below, armed at warn). The legacy `IL0xx` numbering (`IL012` below) names no shipped rule: the engine names its rules rather than numbering them ([`05-internals/06-lint.md`](../05-internals/06-lint.md)).

The invariants below are the contract the tree is held to, and each names what holds it. A bullet marked **(convention)** is practice the corpus follows by hand, with no shipped check behind it:

- **Acceptance criteria present and well-formed** (per the itd-1 discipline): an intent cannot be planned without a `## Acceptance Criteria` section carrying at least one top-level `-` or `*` bullet; the itd-1 discipline asks for Given-When-Then bullets, a shape neither planning nor the readiness gate checks. The block is at plan time, not in the record-lint: the refusal is the intent package's own `hasAcceptanceCriteria` check on a draft, plus the `acceptance_criteria` row of the readiness gate. Everything in `planned/` and `shipped/` has therefore passed it. The two buckets the plan step never crosses are held by hand and are **(convention)**: a draft still on the bench may carry none, and so may a discipline, whose route into `disciplines/` does not run through planning at all. Both are true of this corpus today — three bench drafts and ten of the seventeen disciplines carry no section. No record-lint rule reads it, so a committed intent that lost one still passes the gate.
- **A planned intent declares the state of the art** (per [sota-per-intent](../../principles/sota-per-intent.md)): a `## SOTA` section naming the existing alternatives, each one's rough maturity, and the path taken. `intent_sota` flags a `planned/` intent with no such section, or with a heading and nothing under it, at warn severity — the warn-first rung of a ratchet whose next rung is blocker once the planned bucket is back-filled. It judges presence, not the path's spelling, and reads neither `drafts/` (not yet shaped) nor `shipped/` (history, most of it older than the principle).
- **`kind` is set on intents in `planned/`, `shipped/`, `disciplines/`, and `superseded/`.** Intents in `drafts/` may have `kind: null`. The shipped plan step neither infers a kind nor asks for one: it writes `standalone` wherever the draft left the field null, so `standalone` is what an unstated kind becomes. **A later phase** replaces that default with the proposal the user confirms or overrides (§ 1, "Later phase — plan grows a PRD-freeze front end and multi-kind dispatch"). What the record lint holds meanwhile is the value set per bucket: a draft's kind must be null, `standalone` or `bundle-member`, and a planned or shipped record's must be one of the latter two, non-null (`intent_lifecycle`).
- **`kind: bundle-member` requires a `bundle:` field** pointing to a bundle ID; *all* members of a bundle reference the same bundle ID, and bundles are bidirectional in their members' frontmatter. `record_schema` refuses a bundle-member naming a bundle no other record names, unless its `reclassification_history` states the bundle now has one member (the survivor a supersession leaves); a bundle-member carrying no `bundle:` at all is **(convention)**, since both writers stamp the name and the shipped records without one are settled. **Exception for superseded bundle-members:** intents in `superseded/` with `kind_at_supersession: bundle-member` carry `bundle: null` AND `bundle_at_supersession: <bundle-id>` (preserves the bundle the intent was part of when retired, while signalling the bundle is no longer active); the reclassify verb writes both, and no lint reads `bundle_at_supersession`.
- **A dependency edge names a live record, and the edges form no cycle.** `stale_edge` flags a `planned/` or `drafts/` intent whose `builds_on` or `blocked_by` names an intent in `superseded/`, one finding per edge, naming the record the superseded intent's chain ends at: the same walk along `superseded_by` the build's blocked check follows (`intent.SupersessionChainOf`), or why the chain cannot be finished. `edge_cycle` flags a cycle through `builds_on` and `blocked_by` together, across every intent not superseded, in one finding naming every record on it. Both are armed at warn, because this tree carries three `edge_cycle` findings that each wait on a decision rather than a repair: itd-2609201916056194 and itd-2609201916151817 build on each other (iss-2609300848016421); and itd-14 and itd-15, and itd-2609081951381895 and itd-2609170822093401, build on each other (iss-2609300903551032). Both rules become blockers once those are decided.
- **A link is answered from its other end.** `builds_on_reciprocal` flags a `builds_on` whose target's file never names the source by id; `routed_from_acknowledged` flags a `routed_from` entry `<record>:<item>` whose record carries the item but never names the receiver; `related_issues_backlink` flags an intent's `related_issues` entry whose issue's `related_intents` omits the intent. A target the corpus does not hold is skipped. Each finding names both files and ends with its finding key (`cfk-…`). All three are armed at warn; the one-way `builds_on` edges standing when the rule landed sit in its own `exempt_edges` list, which never grows.
- **Bundle invariant: no member is blocked by another.** Planning several intents as a bundle refuses a member naming another member in `blocked_by`, naming the edge, before anything moves. See § 1 "Bundle invariant" for the canonical statement.
- **`surface_history` entries are well-formed.** Every entry includes `date` (ISO YYYY-MM-DD), `from` (free-form surface descriptor), `to`, and `reason` (non-empty). This is **(convention)**: no shipped check reads `surface_history`, and the legacy code `IL012` names no rule the engine carries. See itd-27's `surface_history` (skill → sub-verb on 2026-05-07) for a worked example.
- **`kind: discipline` lives only in `disciplines/` or `superseded/`.** A discipline-kind record in `drafts/` is an error, caught by the record lint over the committed tree rather than at plan time: the `intent_lifecycle` drafts rule admits only a null, `standalone` or `bundle-member` kind, and the disciplines rule demands `discipline`. The gate is the commit, not the promotion.
- **No intent has a `status` field — across any kind.** Lifecycle state is encoded by directory location only (`drafts/` / `planned/` / `shipped/` / `disciplines/` / `superseded/`). The 2026-05-08 directive removed the cached-mirror option: directory IS the state, no exceptions. Lint hard-blocks any frontmatter containing a `status:` key (shipped lint rule: `intent_lifecycle`, severity: blocker; templates and existing files were stripped in the 2026-05-08 sweep). The historical `status: draft | planned | shipped` field on standalone/bundle-member intents has been retired; uniform "directory is canonical" applies to all kinds.
- Every intent in `drafts/` has `spec_id: null` (drafts have no plan yet).
- Every intent in `planned/` has `spec_id: null` (unscheduled) or a `spc-N` id; a non-null `spec_id` points to an existing native-spec-store `<spec_id>-*.md` whose frontmatter `intent` field matches the intent's `id` (or contains the intent's `id` as one of a list, for bundle-member intents).
- **An intent owns one or more specs, and it ships when its last spec closes.** The intent↔spec relation is 1:n (invariant 17 in [`02-constraints/03-invariants.md`](../02-constraints/03-invariants.md), per [adr-2609151513118583](../../decisions/adrs/2609151513118583-an-intent-owns-one-or-more-specs-and-it.md)). The spec's own `intent:` field is the source of truth for the link: the intent's scalar `spec_id` names the spec it was planned with, and the set of specs realising an intent is derived from the back-links (`spec.Store.SpecsForIntent`, `lint.SpecLinkIndex.SpecsForIntent`) — no field carries a list. The bidirectional check is therefore membership, not equality: a spec naming an intent is clean when that intent's `spec_id` names *some* spec realising it (`spec_lifecycle`), so a remainder spec is not drift. Closing a spec ships the intent only when no open spec is left naming it; a remainder slug given on the close mints the follow-on spec in the same operation, carrying the closing spec's steps not marked landed, and the impact is demanded at the close that ships and refused at any earlier one. The release cut's stale-intent refusal asks whether a planned intent has any OPEN spec, never whether its spec has closed — a planned intent with one closed and one open spec is the correct steady state of a partial delivery. A close that ships an intent first refuses while its `related_issues` names an issue that is not in `resolved/`, the question issue-drift asks at preflight, naming each one and the ways out; it then runs the doc-fidelity gate over it ([`10-docs.md`](10-docs.md), itd-60) in the repository whose brief describes the binary: a surface no chapter names, a missing or stale docs review, or a confirmed false sentence refuses the close, and neither the spec nor the intent moves. A close that ships none still refuses a surface no chapter names, and needs no docs review. Every close follows a dry run of the same call (iss-2611281623098395): the dry run makes each of those checks and every check the close makes, refusing as the close would with the same code and exit, and names each write the close would make — the spec's move, the close-hook's move of the intent or of each bundle member, a remainder spec it would mint, the intent's OWED marker, the review request, and every file whose links would be repointed — changing nothing. It leaves a receipt in the checkout's local tier keyed on the call, the checkout's HEAD and a digest of every file it would touch; the close plans again and refuses under `dry-run/required`, moving nothing, unless that receipt is from within the last 30 minutes and what it read is unchanged, and it consumes the receipt.
- **A move repoints the links that named the moved record.** An intent's and a spec's folder is its status, so planning (`drafts/ → planned/`) and closing (`open/ → closed/`, and on the close that ships `planned/ → shipped/`) are renames, and the verb that renames is the one place that knows both paths. It rewrites every relative markdown link in the tree that named an old path, from any folder — a spec already closed pointing at `../open/<the closing spec>`, an ADR or a plan naming the intent's `planned/` path, a draft naming both, and the moved record's own links, written from the folder it left — through the one link-repoint primitive (`core/relink`) the ledger's resolve and wontfix share. A link that never resolved is left as written. The result lists each rewrite (`relinked`), so the close leaves a tree record-lint's `links_resolve` accepts, with no hand survey. The close derives its moves from where the records are now, so a re-run repoints every link other files still hold to an old path; it re-reads a record's own links from the folder it left only when that same run moved the record, because a record an earlier run moved may have been edited where it is (a bare `README.md` link names the `closed/` index, not the `open/` one). A repoint failure is a warning, never a failed close; the moved records' own links an attempt that failed before or during the repoint left unrewritten are ones `links_resolve` names, to repair by hand.
- **A bundle is the opposite relation and is untouched.** `kind: bundle-member` with a `bundle:` link is N:1 — several intents sharing one spec — and the bundle invariant above (no member blocked by another) holds; the shared spec's `intents:` list is what the derived set reads for every member after the first. 1:n and N:1 are different relations, not two names for one thing; composing them into N:M is not authorised by anything in the record. An intent's own specs may land in different releases, because the reason a second spec exists is that the work did not fit the cycle that carried the first.
- Every intent in `shipped/` has `kind` set (`standalone` or `bundle-member`) and a non-null `spec_id`. (The stronger invariant — the linked spec exists and is closed, or `spec_id: null` + a `manual_ship_reason` for the no-spec case — is a later-phase gate; the shipped rule checks only that `spec_id` is non-null.)
- Discipline-kind intents have `spec_id: null` always (disciplines never get a spec; this is structurally enforced).
- **Every intent in `superseded/` has both `superseded_by: <handle>` AND `kind_at_supersession: <original-kind>`.** The first names the record that formally supersedes this intent — either a later intent (`itd-M`) or the ADR (`adr-M`) that redecided the question; the second preserves what shape the intent had when it was retired (standalone vs bundle-member vs discipline change the meaning of "superseded"). Both are required, and the two are held differently: `intent_lifecycle` blocks a `superseded/` record whose `superseded_by` is absent or malformed or names an intent no bucket holds, and `record_schema` resolves the handle across stores, while `kind_at_supersession` is **(convention)** — the reclassify verb writes it and no lint reads it, so nothing reports that three records in `superseded/` (itd-17, itd-27 and itd-58) carry none. If `kind_at_supersession: bundle-member`, the intent ALSO carries `bundle_at_supersession: <bundle-id>`, preserving the bundle membership at retirement time even though the active `bundle:` field is `null`; the verb writes that field too, and no lint reads it.
- No intent ID collisions; no spec referencing a non-existent intent ID.
- File location matches `kind` frontmatter (drift between dir and field flagged).
- For intents promoted from issues (per itd-4): bidirectional `related_issues` ↔ `related_intents` linkage holds. Checked by the intent-auditor's issue-drift role (the predecessor store's spc-23 shape; the issue-drift row of the forms table above), not by the record-lint.

Drift triggers a warning, not a block (since spec-store state may legitimately lag intent state during work in progress). A kind/directory mismatch is a hard block in `intent_lifecycle`, because the kind/directory contract is what makes the lifecycle navigable. Acceptance-criteria absence blocks too, at plan time and at the readiness gate rather than in the record-lint: the whole point of the itd-1 discipline is to force the AC discipline before an intent is committed to build.

## 7. The `intent-auditor` agent (three roles, three verbs)

`intent-auditor` is a single agent in the catalog (per `05-internals/01-agents.md`) that owns three roles. Roles share the agent's prompt scaffolding, oracle backend resolution, and receipts; they differ in what they review, when they run, where findings land, and **which subverb users invoke them through**. Each role has its own dedicated verb — no role-by-kind dispatch, no hidden-state forking. The first two ship; the third is a design target, with no verb registered.

The audit verb names Role 1, per adr-40: it emits family-2 promise-vs-reality verdicts, and the four-bucket vocabulary reserves *review* for family-1 change-judgement (`plan-review`, `impl-review` stay family-1 nouns). The top-level conformance check is `abcd lint`, with `/abcd:audit` reserved for itd-16's hash-chain fidelity checks. Each verb means one thing.

### Role 1 — single-document fidelity → the audit

The audit is the **manual** Role 1 surface. The bucket is what
it gates on, not the kind: only an intent in `shipped/` is accepted, and any
other is refused naming the bucket it is in. That reaches the same records the
kind framing describes — `shipped/` holds `standalone` and `bundle-member`
intents and nothing else — but it also means a standalone intent still awaiting
its build is turned away, as it should be. Compares:
- **Intent press release + acceptance criteria** ("what user-facing capability exists, plus the verifiable bar")
- **Delivered reality** (current state of the source repo — code, configs, docs, tests)

This is product-tier review. The opponent is the codebase. Distinct from the spec store's `completion-review` (engineering-tier — code vs spec) — both can pass or fail independently, and disagreement between them is signal: the spec may have mistranslated the press release.

**Two passes, two destinations.** Role 1 judges two document kinds and writes each verdict to its own destination:
- the **itd-1 acceptance pass** (a shipped intent) writes per-criterion verdicts into that intent's `## Audit Notes` (the verdict of record), with the review request staged under `.abcd/.work.local/reviews/`;
- the **itd-37 `MG004` pass** (a native spec's `## Modification Grammar`) writes its `PASS` / `FAIL` verdict to an `audit/spec-mg-<ts>/` receipt under the local ephemeral logs tier — native specs have no `## Audit Notes` section, so the verdict cannot land in-file (a later phase).

**What the predecessor's spc-12 ships.** The predecessor's spc-12 ships the **discipline-judgement subset** of the audit — the itd-1 per-criterion acceptance verdicts, with their writer and receipt. The itd-37 `MG004` boilerplate check is a later phase, as the two-passes note above records: no `MG004` check, writer or receipt exists in this tree. The **press-release prose review** ships with it: The verdict's `gap_audit` sorts the press release's promises into `honoured`, `diverged` and `missing` (the buckets below), each entry citing evidence, and the ingest writes them into `## Audit Notes` under `Gap audit:`. Other prose, terminology and PRD-fidelity outputs are **deferred** to a later spec. It also ships the **manual** review surface; spc-28 (predecessor store) ships the on-close hook (move `planned → shipped` + make the audit owed on that transition). A hand-run close leaves the audit owed and sends it to no provider, and the owed set is paid on demand by the bounded drain (the drain form of the audit sub-verb, itd-53), which the plugin page runs one audit at a time. A build run audits on the lane whose landing closes the intent's last open spec, before that lane lands; a run of the top-level drain verb ([`35-drain.md`](35-drain.md)), whose lanes are issues, never audits, since an issue has no criteria.

**The issue-drift role.** The issue-drift form of the audit verb is the role the predecessor store's spc-23 specified — a corpus-wide bidirectional cross-reference walk between the intent store and the `iss-N` ledger (per itd-4), with receipts under `.abcd/.work.local/logs/audit/issue-drift-<ts>/`, a default exit 0 with warnings to stderr, and a strict exit-1 mode for CI gates. It is deterministic: it reads frontmatter and folder membership and delegates nothing to the host.

Outputs findings with two layers:

**Per-criterion verdicts** (per the itd-1 discipline) — for every Given-When-Then bullet in the acceptance section:
- `[MET]` — verified
- `[MET_WITH_CONCERNS]` — partially observed
- `[NOT_MET]` — divergence (with explicit "what was delivered vs what was promised")
- `[INCONCLUSIVE]` — could not verify

**Press-release prose review** (three buckets — `honoured` / `diverged` / `missing`):
- **honoured** — capabilities the press release promised that exist as described
- **diverged** — capabilities present but materially different from the press release
- **missing** — capabilities the press release promised that aren't observable in delivered reality

Findings appended to the intent's `## Audit Notes` section. Manual re-run of the audit available at any time. **Acceptance rollup:** The ingest writes the count of each verdict (`MET`, `MET_WITH_CONCERNS`, `NOT_MET`, `INCONCLUSIVE`), which must sum to the number of criteria; no overall verdict is computed, and a verdict judging any criterion `NOT_MET` or `INCONCLUSIVE` never reads as a pass and carries the audit-owed flag (ruling DQ1c). (The verdict tags and the verb now share the audit register, per adr-40.)

For bundle-member intents, this role runs *per intent* against the same delivered reality (each member's acceptance criteria checked separately).

#### The audit loop — record-only vs loop-to-acceptance (itd-50, shipped as the build's last stage; the per-intent modes below are not built; spc-52, predecessor store)

Role 1 records per-criterion verdicts; **itd-50 adds the POLICY that decides what happens to a recorded verdict.** The policy rides the review-queue drainer on the run seam (adr-27) — it is NEVER in the pure on-close lifecycle hook (the lifecycle close stays a pure data function; the mode logic lives in the drainer/policy layer).

**Two audit-loop modes, facilitator-elected per intent** via the `audit_mode` frontmatter key. This per-intent shape predates itd-50's 2026-09-21 re-scope, which makes the loop the last stage of `abcd build` rather than a per-intent mode; the rewrite is tracked as iss-2610160855131633. No intent carries the key and no shipped code reads `audit_mode` or `audit_budget`. What ships records the verdicts in `## Audit Notes`, and an audit that fails or comes back undecided captures one issue carrying the owed check; no work re-opens.

- **`record-only`** (the default) — a `NOT_MET` is written to `## Audit Notes`; no re-work is triggered. An **absent** `audit_mode` key resolves to `record-only` (additive, spc-28/spc-43-compatible — predecessor store).
- **`loop-to-acceptance`** — a `NOT_MET` re-opens the linked work and iterates against the same acceptance criteria until they read `MET`, bounded by `audit_budget` (the spec-grain SHIP/NEEDS_WORK fix-loop lifted to the intent grain). See `05-internals/03-configuration.md` for the `audit_mode` / `audit_budget` keys, the default budget (`3`), and the fail-closed rule for a malformed/zero/negative budget.

**Full state-coverage table** (every Family-2 rollup maps to a defined action — no dead-ends; the loop trigger is `NOT_MET` only):

| Reviewer rollup | Loop action (`loop-to-acceptance`) |
|---|---|
| all `MET` | Succeed → manual-verification gate. `audit_outcome=MET`. |
| `MET_WITH_CONCERNS` (no `NOT_MET`) | Proceed to the gate (concerns are advisory; the product thinker sees them). Does NOT consume budget. `audit_outcome=MET`. |
| `NOT_MET` (budget remaining) | Re-open linked work (re-enqueue at the queue layer), `audit_iterations_used += 1`. |
| `NOT_MET` (budget exhausted) | Terminate `UNACHIEVABLE` (budget-exhausted) → replan invitation. |
| `NOT_MET` + reviewer judges criteria unmeetable | Terminate `UNACHIEVABLE` (reviewer-impossible) **early**, before budget exhaustion → replan invitation. |
| `INCONCLUSIVE` | Fail-closed: recorded as the shipped audit records it, no iterate, no summons, no replan; never flips to `UNACHIEVABLE`. |

`UNACHIEVABLE` is an intent-level **rollup** terminal the policy layer writes — it is **NOT** a per-criterion verdict (`ACCEPTANCE_VERDICTS = {MET, MET_WITH_CONCERNS, NOT_MET, INCONCLUSIVE}` is unchanged) and is recognised at the `Overall:` / rollup parse layer only.

**The `UNACHIEVABLE` replan surface (no rollback).** A terminal `UNACHIEVABLE` writes a `why-unachievable` explanation + a **replan invitation** block (naming both the product thinker and the facilitator) into the intent's `## Audit Notes`. The intent **stays in `shipped/`** — its `spec_id` / `kind` / directory + delivered artifacts are byte-untouched (a `drafts/` move would break the lifecycle invariant + spc-48 (predecessor store) lint and read as a partial un-ship). The invitation seeds the grill step; no machine authors a replan, nothing is auto-rolled-back.

**Gated manual verification, recorded as a grounds entry (R5).** The manual-verification invitation renders **only** when the machine rollup is acceptance-eligible (all `MET`, or `MET_WITH_CONCERNS` with no `NOT_MET`) — if any criterion is not `MET`/concerns, the loop or replan invitation runs first; the product thinker is never asked to hand-test something the audit already knows is broken. The sign-off is recorded as a **grounds entry on the intent, in the product thinker's words**, not as a separate receipt (itd-50 decision 4, carried by the draft itd-2612090409554137 since dcn-2612090409472166): the product thinker either confirms the intention is delivered, or rejects the criteria themselves because every criterion passes but the *why* is not delivered. The machine verdict of record stays in `## Audit Notes`, and the grounds entry stands beside it in the record's append-only grounds.

**A rejection of the criteria → replan, NOT a synthetic `NOT_MET`.** When the machine says `MET` but the product thinker judges the criteria themselves were wrong, the defect is the *criteria*, not the code — so the rejection routes to the **same replan surface** as `UNACHIEVABLE` (one writer, two entry points), carrying the rejection justification into the seeded grill. It does **not** write a `NOT_MET` (which would re-loop the implementation against criteria that already pass) and does **not** move the intent.

### Role 2 — cross-document fidelity → the consistency pass

Introduced by itd-48 (which superseded itd-31). The opponent is *other documents*: compares the brief and every intent against each other (and against the brief itself), surfacing the five live judgement categories — **terminology drift, premise contradictions, scope leakage, sequencing impossibilities, naming conflicts**. No spec-store analogue — the spec store reviews one artefact at a time; corpus-wide consistency is pure abcd ground.

The judgement half runs on demand as the consistency sub-verb, host-delegated as the audit is: the binary assembles the corpus and validates the return, and the intent-auditor's Role 2 judges on the host. It rides the audit's request/ingest seam — a request under the local tier, a rubric hash and a prompt hash the host computes and the ingest recomputes — rather than a second one. Its report is filed on the reviews shelf, and each finding in the ledger, because the product thinker ruled a report and a capture per finding (itd-48, Decisions 2): the pass leaves its evidence beside the records it files.

The shape role below is not built by itd-48: on 2026-09-21 the product thinker re-homed it to itd-34's kinds lint, and the overlap question to itd-42's pre-pass.

**Deferred follow-up**: the mechanical-half lint categories — schema/state contradictions, reference rot, acknowledgement gaps — were originally planned as `internal/core/lint` cross-doc codes `XD002`/`XD006`/`XD007`, which `05-internals/06-lint.md` no longer lists and no code carries; the lint-code half is deferred to a follow-up intent. Pre-commit hook wiring that would let consistency findings block commits is also deferred.

**Polymorphic on arg presence (same operation, narrowed scope):** bare = scan the whole corpus; with `<itd-N>` = scan one intent's relationship with the rest. This is *not* the forbidden hidden-state dispatch — the operation is identical; the arg just narrows scope (like `git log` vs `git log <path>`).

The report lands at `.abcd/work/reviews/<date>-consistency/00-summary.md` for the corpus and at `.abcd/work/reviews/<date>-consistency-<itd-N>/00-summary.md` for one intent, with each finding in full in `01-findings.md` beside it when every finding would take the summary past the 1 MiB the reviews board reads; the request and the assembled corpus stay under `.abcd/.work.local/reviews/`.

### Role 3 — kind classification → `/abcd:intent shape [<itd-N>]`

Introduced alongside the three intent kinds (per itd-34). The opponent is the *kind taxonomy*: examines whether each intent's declared `kind` (the noun in frontmatter) still fits the corpus. The verb `shape` matches the taxonomy noun and pairs cleanly with the reclassify step (the action verb that commits a `shape` finding).

The on-demand surface is a later phase (spc-29, predecessor store). **Bare** scans the corpus; **with `<itd-N>`** checks one intent. Findings land in a report under `.abcd/.work.local/logs/audit/shape-<ts>/report.{json,md}`. The user accepts a suggestion via the reclassify step; declined suggestions are logged for future review (so the reviewer doesn't re-surface the same suggestion every run).

**Concurrency contract** (between any future scheduled invocation and on-demand `shape`):

```
.abcd/coordination/shape.lock  (file lock via flock(2))
```

- On-demand `/abcd:intent shape` acquires **blocking with 60s timeout**; on timeout, reports "background run in progress; try again or wait for it".
- The intent's `## Audit Notes` section is updated atomically (read full file → modify in memory → write via `.tmp` + `rename(2)`) by the on-demand path.

Far simpler than the reservation that replaced itd-33's file-claim pattern (a claim branch on the shared remote, itd-2609091034175565): A single lock per audit-log subdirectory, no agent identity, no heartbeat.

The three live `suggestion_type` values this role produces:

- **`kind_change`** — a 1:1 reclassification between `standalone` and `discipline`. Example: "intent X has no user moment in its press release (the customer quote describes a process, not a feature); consider `kind: discipline`."
- **`bundle`** — "intents X and Y reference each other in scope/references and target the same release; consider `kind: bundle-member` with shared bundle ID."
- **`supersession`** — "intent X's scope is fully covered by intent Y; consider reclassifying it as superseded by Y."

> **Deferred follow-up**: pre-commit hook wiring for continuous shape scanning, and the `shape(...)` function's `mode="pre_commit"` parameter is preserved as a seam but no hook invokes it. Discipline subtype clustering ("once enough disciplines exist, surfaces 'three disciplines have similar `kind_notes`; consider formalising a subtype'") was named in earlier itd-34 drafts and is *not* shipped by spc-29 (predecessor store) — it is not a live suggestion type.

### Review and audit trail layout

The shipped audit keeps its record in the intent file itself: its ingest of a verdict JSON writes the per-criterion verdict into the shipped intent's `## Audit Notes` section (the verdict of record), and the emit path stages an ephemeral review request under `.abcd/.work.local/reviews/` (gitignored, report-only). Idempotency and review state live in that one committed place — directory/file-as-truth, no side database.

The later-phase review/audit verbs write their per-run receipts under the local ephemeral logs tier, `.abcd/.work.local/logs/audit/<sub-tier>-<ts>/`, where the `audit/` name reflects "this is the on-disk audit trail" regardless of which verb produced it and the sub-tier prefix names the verb:

- The audit (MG004 pass) → `audit/spec-mg-<ts>/` (Role 1 itd-37 `MG004` check on a native spec's `## Modification Grammar`; one per-run batch receipt, one `results[]` entry per spec — native specs have no `## Audit Notes` section, so the verdict lands here, per itd-37 — a later phase)
- The consistency pass (Role 2, per itd-48) keeps no receipt here: its report is filed on the reviews shelf, as Role 2 above records.
- `/abcd:intent shape` → `audit/shape-<ts>/` (Role 3, shape classification per itd-34)
- `/abcd:audit chain` → `audit/chain-<ts>/` (conversation/edit-history Merkle, default application per itd-16 — a later phase)
- `/abcd:audit lifeboat <path>` → `audit/lifeboat-<ts>/` (lifeboat-artefact integrity per itd-35 — a later phase)

`chain` and `lifeboat` are later-phase sub-verbs of the reserved `/abcd:audit` (their backing intents itd-16 and itd-35 sit in `intents/drafts/`); the read-only working-conventions conformance check is `abcd lint`. The audit and the consistency pass are shipped sub-verbs of `/abcd:intent`;
 `shape` is a later phase. Bare `/abcd:intent` is status+help per the common (not universal) bare-command-as-help convention.

**Model-tier routing.** The audit's emit and its verdict ingest dispatch the
intent auditor, and each resolves the model-tier route (itd-2609170822093401,
spc-2609180535002478) of the agent it dispatches before anything else runs,
through the shared resolver (`internal/core/oracle` over
`internal/core/layered`): the invocation's routing override, which the appendix
lists and which names one agent as `<agent>=<tier>[@<connection>][?k=v,...]`,
over the repository's `.abcd/config/oracle-routing.json`, over the machine's
`~/.abcd.noindex/oracle-routing.json`, over the bundled proposal, which applies only
once a table is accepted. The emit writes the request block into the request
document as a `## Routing` section after the provenance block, outside the
hashed prompt, so the verdict's `prompt_hash` does not move with the machine's
routing, and returns it as a `routing` member while the review is still owed.
The request emitted when a spec's close ships its intent carries the same
section. The close is a record move whose emit is report-only, so a routing
table that cannot be read leaves that request without the section, one stderr
warning names the re-emit through the audit that adds it, and the close stands.
The ingest's result carries the receipt. The issue-drift check dispatches no
agent and refuses the override. A step no configured provider can serve at its
tier goes to the harness with the tier named in its request, and one stderr line
says so. The receipt is a `route` member in the JSON and a `route:` line in the
text, carrying `tier_asked`, `connection_tried`, `connection_used`,
`fallback_reason`, `override`, `settings_sent`, `model_reported`,
`provider_call` and `unpinned`. `model_reported` is read from the payload's own
`model` field (a reading's `instrument.model`) and empty when the payload names
none; `provider_call` names the provider, the model asked for and the model it
reported when a provider adapter answered the step, with both sides of the call
(the internals' adapters chapter lists them), and is null on the harness leg;
`unpinned` is the harness leg's list of the fields it could not pin, the
payload's model among them as self-reported, and null on a provider leg, whose
call record carries its own. A routing table that cannot be read, an
override naming an agent this invocation does not dispatch, a tier outside
`local`, `economy`, `frontier` and `host-decides`, or a connection this machine
has not configured exits 2 before anything is written. With no table accepted
and no override, the step asks for `host-decides` on the harness and no stderr
fallback line is printed; the `routing:` line still reports `host-decides`,
decided by `none`, via `harness`.

**No provider is sent the audit of one intent.** The audit's request carries
the auditor's instructions and the intent's criteria, not the delivered code or
its commit range, and a provider call has no tools, so a model there cannot judge
the delivery, while the ingest checks the answer's form alone. When the person's
`oracle.roles.intent-auditor` points at a provider, keyed or not, the audit's
emit and the owed drain exit 2 before anything is written or sent, naming the
reason and the route override for the host; a verdict ingest is refused on
that route too; and the close that ships an intent sends nothing, warns with the
same command, and stands with the audit owed. That override keeps the request and
the ingest on the harness.

**A consistency pass routed to a provider runs there.** Its request and corpus
carry the texts it judges, so the consistency pass's emit sends them there with
the auditor's prompt, ingests the answer, and returns the ingest's result with
the dispatch's receipt. A provider that holds a key takes only self-contained
agents under ruling DR5 of 2026-09-29, and the auditor reads files, so on such a
provider the emit exits 2 before anything is written or sent, naming the rule and
`oracle.bundled_context_providers`. A provider that could not be reached leaves
the written request to the host with one stderr line. Findings the host produced
while the auditor is routed to a provider are refused at exit 2; an override to
`host-decides` keeps one run on the harness.

<!-- surface-appendix:begin — generated from the command tree by `go generate ./internal/surface/cli`; never edit by hand -->

## Appendix: the shipped surface

_Generated from the command tree; a drift test fails `go test` when this appendix and the tree disagree. It lists flags and sub-verbs only. What each flag means is in the [CLI reference](../../../../docs/reference/cli/commands.md), and exit codes, output fields and behaviour are the prose's to state._

### `abcd intent`

Sub-verbs: `abcd intent audit`, `abcd intent condition`, `abcd intent consistency`, `abcd intent edge`, `abcd intent hold`, `abcd intent interview`, `abcd intent link`, `abcd intent plan`, `abcd intent prepass`, `abcd intent ready`, `abcd intent reclassify`, `abcd intent target`, `abcd intent unhold`.

| Flag | Type |
|---|---|
| `--impact` | string |
| `--production-mode` | string |
| `--title` | string |

### `abcd intent audit`

Sub-verbs: `abcd intent audit ingest`.

| Flag | Type |
|---|---|
| `--issue-drift` | bool |
| `--max` | int |
| `--owed` | bool |
| `--route` | stringArray |
| `--strict` | bool |

### `abcd intent audit ingest`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--route` | stringArray |
| `--verdict-json` | string |

### `abcd intent condition`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--disposition` | string |
| `--grounds` | string |
| `--narrowing` | string |
| `--occasioned-by` | string |

### `abcd intent consistency`

Sub-verbs: `abcd intent consistency ingest`.

| Flag | Type |
|---|---|
| `--max-chunks` | int |
| `--route` | stringArray |

### `abcd intent consistency ingest`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--findings-json` | stringArray |
| `--route` | stringArray |

### `abcd intent edge`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--blocked-by` | string |
| `--builds-on` | string |
| `--drop-builds-on` | string |
| `--unblock` | string |

### `abcd intent hold`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--reason` | string |

### `abcd intent interview`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--answered-in` | string |
| `--answers` | string |

### `abcd intent link`

Sub-verbs: none.

Flags: none.

### `abcd intent plan`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--bundle` | string |
| `--impact` | string |
| `--production-mode` | string |
| `--target` | string |

### `abcd intent prepass`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--dry-run` | bool |
| `--findings-json` | string |

### `abcd intent ready`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--grounds` | string |

### `abcd intent reclassify`

Sub-verbs: none.

| Flag | Type |
|---|---|
| `--bundle` | string |
| `--by` | string |
| `--kind` | string |
| `--reason` | string |

### `abcd intent target`

Sub-verbs: none.

Flags: none.

### `abcd intent unhold`

Sub-verbs: none.

Flags: none.

<!-- surface-appendix:end -->
