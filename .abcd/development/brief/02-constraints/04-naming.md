# Naming Convention

A person who has typed one abcd verb should be able to guess the next. That is
what the naming rules below buy, and it is the only reason they exist: a
consistent namespace is a smaller thing to learn, and a bare verb that renders
state means nobody has to remember a sub-command to find out where they stand.

Commands and abcd-owned directories use ship/voyage metaphors where a maritime
word teaches something. Where none does, the surface is exempt and says so on the
record, so an exemption is a decision rather than an omission.

| Path / command | Meaning |
|---|---|
| `/abcd:ahoy` | hail a project → install abcd into it, or report what is installed. The bare form and the read-only sub-verbs report; `install`, `uninstall`, `connect`, `remote apply`, `worktree add`, `worktree prune`, `worktree trim-cache`, `shared-folder` (given a folder) and `credential` (with `--home`) are the write paths. See [`../04-surfaces/01-ahoy.md`](../04-surfaces/01-ahoy.md) |
| `/abcd:disembark` | leave the ship → pack a lifeboat for the journey |
| `/abcd:embark` | board a new ship → unpack the lifeboat |
| `/abcd:launch` | put the (cleaned) ship to sea publicly |
| `/abcd:dredge` | cross-corpus synthesis: surface latent patterns from accumulated captures (itd-25, a later phase). Maritime: dredging the seabed for what has settled. Pairs with `lifeboat` (per-project rescue) as the cross-corpus counterpart |
| `lifeboat` | the portable artefact (rescue from a sinking project). Written to an **operator-chosen destination**, never back into the source repo, per [adr-35](../../decisions/adrs/0035-lifeboat-as-coverage-experiment.md). The in-tree `.abcd/lifeboat/` home is superseded |
| `~/.abcd.noindex/voyage/` | record of voyages: the operator-level, per-source-root operations namespace, keyed on the root-commit SHA and never committed. See the `voyage/` row in the reserved-vocabulary table below |

**Sense disambiguation:** `/abcd:launch` uses the *nautical* sense (a ship's first
entry to water, the public maiden voyage of a cleaned repo), not the generic
software sense of "run a program".

## What stays outside the metaphor

Reach for a metaphor only when it teaches. The criterion is a natural maritime
cognate that adds meaning — `dredge` literally raises settled material, `loot`
carries a licence-check reflex — and everything else stays exempt, because a
stretched metaphor obscures the verb it names.

The exemptions carrying a rationale of their own:

- `/abcd:intent`: product-framing surface. "Intent" does semantic work the brief
  depends on, and no maritime word carries that meaning.
- `/abcd:capture`: issue-capture surface (itd-4). "Capture" is deliberately
  neutral so the verb does not pre-commit to whether a finding is a bug, a
  nitpick, or a systemic pattern.
- `grill`: Socratic-questioning register, borrowed from prior art
  ([Pocock skills](https://github.com/mattpocock/skills)), signalling adversarial
  interrogation directly. It ships as the second leg of `/abcd:ideate`'s
  admission gauntlet, not as a sub-verb of any command: `/abcd:intent grill` is
  neither registered nor staged, because itd-27's proposal of it is superseded
  by itd-94, whose planning interview (`abcd intent interview`) is the
  grilling.
- `/abcd:audit`: formal verification surface, **staged** (itd-16). Reserved, not
  metaphor-mapped, dignified register.
- `/abcd:reflect`: release-retrospective surface (itd-24). Not
  metaphor-mapped, soft register.
- `/abcd` (bare, top-level): where-am-i status board (itd-121, which supersedes
  itd-20). The namespace root refuses any positional that is not a record id, and neither `status` nor
  `help` routes to the board: `abcd status` is a verb of its own, listing
  everyone's announcements, reservations and releases being cut
  ([`../04-surfaces/39-status.md`](../04-surfaces/39-status.md)), and
  `abcd help` prints the root help, a different render from the bare board.

The remaining surfaces are exempt for the plain reason that no maritime cognate
adds meaning: `agents`, `announce`, `banlist`, `build`, `checklist`, `completion`, `dashboard`,
`decide`, `docs`, `drain`, `embargo`, `experiment`, `explain`, `guard`, `history`, `hook`, `ideate`,
`identity`, `implement`, `inbox`, `lab`, `land`, `landings`, `library`, `lint`,
`memory`, `mode`, `needs`, `peers`, `reading`, `report`, `reserve`, `rules`,
`scribe`, `session`, `site`, `spec`, `start`, `status`, `statusline`, `sweep`, and `update`. They are registered here so the
exemption is on the record. `embargo` is meant in its disclosure sense, an
advisory held private until it is closed or published, not the maritime order
that once kept ships in port.

**Reserved meta-development commands** (later phases; named now to prevent
collisions):

> **Note:** `/abcd:audit` appears both here and in the exemptions above. The two
> listings encode two distinct contracts: the exemptions say the verb is exempt
> from the maritime convention; this table says it is reserved for a later-phase
> intent. Both are true, so both are kept.

| Path / command | Meaning |
|---|---|
| `/abcd:dredge` | cross-corpus synthesis (itd-25, a later phase). Maritime: dredging the seabed. Pairs with `lifeboat` as the cross-corpus counterpart to per-project rescue |
| `/abcd:loot` | OSS-vendor-with-provenance: clone selected files from public repos, recording origin, licence, SHA and rationale (itd-26, a later phase). Maritime: raid the open ocean for outside cargo. The pirate connotation is feature rather than bug — the verb itself prompts a licence-check reflex |
| `/abcd:audit` | formal verification surface: hash-chain and Merkle audit trails, fidelity checks (itd-16, a later phase). Reserved, not metaphor-mapped, dignified register |

Technical files (`config.json`, `rules.json`, and `corpus.json`, which is reserved
here as a name and is not yet in the tree) are exempt — no metaphor needed.

**Retired maritime names.** `.abcd/logbook/` was the maritime name for per-run
logs, state and reports. It is retired and must not be re-minted: run output goes
to the local ephemeral tier, and the operator-level voyage record to
`~/.abcd.noindex/voyage/<source-root-sha>/`. `TestNoRetiredLogbookLocationInSource` in
`internal/adapter/scanner` fails the build if any Go source names the retired
location (iss-73).

## Bare invocation renders, sub-verbs earn their place

Every `/abcd:<verb>` treats the bare invocation as status plus help plus a render
of that namespace's current state. A sub-verb earns its existence by doing
something the bare invocation cannot: mutating state, taking a positional
argument, scoping to a different time-axis or granularity, or performing an
action distinct from rendering.

That is what gives abcd its discoverability — type the verb, see where you stand.
A sub-verb that just renames "show me the state" obscures it instead, so a
`<verb> show`, `<verb> stats` or `<verb> view` that takes no operand, and a plain
unfiltered `<verb> list`, are **forbidden** at design time rather than argued
about in review. The ban is on the operand-less render, not on the name: a
`show <id>` that renders the one record its operand names takes a positional
argument, so it earns its place by the test above, and `inbox show`,
`history show` and `checklist show` conform (dcn-2610271112330536). Lint code
`SD001` is reserved for the check; no implementation exists, so the discipline is
held by review, save that a test in `internal/surface/cli` fails when a
registered `show`, `stats` or `view` sub-verb accepts a bare invocation.

**Conformance is partial, and the gap is the shipped surface's rather than the
discipline's.** Several parents print usage with no state, and several verbs
refuse or act instead of rendering. The one enumeration of where the
convention holds and where it does not lives in
[`../04-surfaces/README.md`](../04-surfaces/README.md#bare-invocation); the
per-verb inventory of registered sub-verbs is the machine-checked `## Sub-verbs`
table in each surface chapter, so neither is restated here.

Sub-verbs that are **staged**, named to hold the shape: `/abcd:audit chain` (itd-16) and
`/abcd:audit lifeboat` (itd-35); and `/abcd:oracle ask <prompt>` — `oracle` is
the model-access seam per adr-25, and
no `oracle` verb is registered.

**Brief-is-current-state discipline** (per
[adr-5](../../decisions/adrs/0005-brief-is-current-state.md)): the brief reflects
the project's *current* state. No version label on the brief, no `archive/`
directory inside it, no version-changelog blobs in its README. History lives in
`git log`; inflection-point rationale lives in
[`../../decisions/adrs/`](../../decisions/adrs); forensic snapshots come from
`/abcd:disembark`.

## Vocabulary-registration requirement (HARD from the start)

Every term introduced in a spec's `## Modification Grammar > Ripple > Vocabulary
delta` sub-bullet (per itd-37) MUST be registered in the same spec, in whichever
of the two registries below fits it. Lint code `VR001` is reserved for the check;
no implementation exists, so registration is enforced by review.

**Why hard from the start, not soft.** A discipline that ships as "soft
initially, hard once stable" is structurally weaker than itd-1 and itd-5, both of
which ship hard from day one. Hard enforcement costs about thirty seconds per new
term. Soft enforcement costs compounding vocabulary drift, found post-hoc by the
cross-document fidelity reviewer instead of blocked at design time.

**Which registry.** The project keeps two, holding different kinds of thing.

- **The glossary** at [`../glossary/`](../glossary) is the one canonical
  glossary and the only place a glossary lives. It holds cross-cutting
  natural-language vocabulary, one file per term per bounded context, each
  declaring its aliases and forbidden synonyms, and it is what the `GL002`
  forbidden-synonym rule reads. A term naming a concept the record uses in prose
  is registered there.
- **This file** is the naming-convention and reserved-vocabulary register: the
  maritime table, the exemptions, and the reserved-vocabulary table below. These
  are closed vocabularies tied to a named spec rather than glossary terms; this
  file is not a glossary and holds no term files.

The Role 2 cross-document audit verifies registration on every plan-review.

**Reserved vocabulary** (controlled enums, PR-to-extend).

Two things to read the table with:

- **A row is a reserved name, not a delivery claim.** Where the machinery a row describes is a design target rather than shipped behaviour, the row says **(staged)** in its Type column, per the truth rule in [`../00-meta.md`](../00-meta.md#the-truth-rule). Current delivery state lives in the status board's Now / Next / Later block (on the bare `abcd` board and at the head of the site's record health page), never here.
- **A row the shipped design has superseded says so.** Some names entered this register from the retired predecessor implementation and describe machinery abcd neither ships nor plans; they stay registered so the name is not re-minted on a different meaning, marked **(predecessor vocabulary; superseded)** with a pointer to what replaced it.
- **Source ids carry their namespace.** A `spc-N` in the Source column that names the retired predecessor store is written *(predecessor store)*, per the two-namespace rule in [`../../specs/README.md`](../../specs/README.md#two-spc-n-namespaces--always-qualify-a-predecessor-id). The two id spaces overlap below the live ceiling, so an unqualified `spc-2` or `spc-3` resolves in the live store to a spec about something else entirely.

| Term | Type | Source |
|---|---|---|
| `release retrospective` | The five-section README (`what went well` / `what could improve` / `lessons learned` / `decisions made` / `metrics`) written by `abcd reflect write <release-tag>` to `.abcd/development/retrospectives/<release-tag>/README.md`, seeded from the intents the tag shipped and their audit notes. Release-grained only: an intent id is refused. Its answers come from the `reflection-composer` interview; the deterministic writer computes the metrics and links, never copies, the changelog section and each intent's audit notes. Replaces the `phase retrospective` of the phase grain adr-2609212115255771 retired. | itd-24, spc-2609211751376504 |
| `planning-interviewer` | The agent that writes the planning interview's questions one turn at a time when `abcd intent interview <itd-N>` runs it in a plain Terminal on the person's own route, each returned as the shared question type for the binary to check and draw, and edits the intent record to what the person confirmed; it never performs the plan act. `capability_scope.task_classes: [spec_planning]`. | itd-2610030810370060, spc-2610030911534855 |
| `question-drafter` | abcd's question writer, the agent that writes one of abcd's own questions before the agent running the interview asks it: handed the material to quote, the addressee, the decision and the defensible answers, it checks every draft with `abcd guard question` until it is clean and returns the check's ready input, its rows and its version. It puts nothing to the person and never marks an option recommended. `capability_scope.task_classes: [surface_render]`. | iss-2610070637562567 |
| `reflection-composer` | The agent that runs a release retrospective's interview from the seed `abcd reflect` renders, one question at a time, meeting a thin answer with one follow-up, and drafts the answers `abcd reflect write` files. `capability_scope.task_classes: [surface_render]`. | itd-24, spc-2609211751376504 |
| `setup-wizard` | **(staged)** The display-only surface (in the Go binary, `internal/core/...`) that explains a missing external dependency when the spc-76 (predecessor store) validation gate fails closed: four fixed-order elements (tool name + version floor / requiring capability / what fails without it / exact install step), sourced from the gate's typed `MissingToolPayload` (single source) with a curated blurb registry for prose only. NEVER weakens the gate — declining stays fail-closed and the decline is recorded to the local ephemeral run-output tier, never to the retired `logbook` name. NOT a top-level command in v1 (rendered through the gate CLI + a standalone `explain` entrypoint). | spc-83 (predecessor store) + `spc-83-operator-surfaces-manifest-lockstep.4` (itd-63) |
| `JSON sidecar` | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** The canonical `review.json` file written into each per-review directory in the review store. Consumers MUST read the JSON sidecar; the rendered `.md` is derived. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.1` (the cited `docs/reference/review-schema.md` schema page does not exist in this repository) |
| `MD render` | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** The derived `review.md` file rendered mechanically from the JSON sidecar (front-matter from metadata, prose from `body_markdown`, "## Findings" from `findings[]`). Not canonical; consumers read the JSON sidecar. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.1` |
| `write-time sanitiser` | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** The Stage 1 sanitiser applied to review body text before writing the JSON sidecar and rendered MD. Strips absolute paths, API keys, and PII patterns. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.3` |
| `Stage 1` (write-time sanitiser) | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** Write-time mutation pass: applied before writing `body_markdown` and before hashing the raw artifact. Strips absolute paths and secret/PII patterns. The only component that mutates content. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.3` |
| `Stage 2` (detect-and-block) | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** Pre-commit/CI secret-scan gate: the verifier runs the configured secret scan over the staged content and **blocks the commit** if secrets survive Stage 1. Detection only — does not rewrite files. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.3` |
| `staleness` (review-freshness) | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** A review is stale when the files listed in `reviewed_files` have changed since `review_of_commit` (detectable when `pinning: "commit"`). Staleness signals that a re-review may be needed. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.4` |
| `body cap` | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** The `body_max_bytes` field: maximum byte length of `body_markdown` in the JSON sidecar before truncation applies. Active cap value stored in `review.json` at generation time. Replaces the legacy `summary cap` term. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.1` |
| `render cap` | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** The `render_max_bytes` field: maximum byte length of the rendered `review.md`. May be smaller than `body cap` since MD adds structure overhead. Active cap value stored in `review.json` at generation time. Replaces the legacy `summary cap` term. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.1` |
| `staging directory` | **(predecessor vocabulary; superseded by the review charter at [`../../../work/reviews/README.md`](../../../work/reviews/README.md))** A `.staging-<NNNN>/` sibling directory used during atomic per-review directory writes. The writer creates the staging directory, populates it, then renames it to the final `<NNNN>-<slug>-<ref>/` name — POSIX rename is atomic within a single filesystem. Staging directories are gitignored. | spc-2 (predecessor store) + `spc-2-move-repoprompt-review-artifacts-into.1` |
| `bucket` ∈ `{lint, review, audit, gate}` | Assessment-surface classifier, separated by *what is compared to what*: `lint` compares an artefact against a rule about its form; `review` compares a change against judgement (family-1 verdicts); `audit` compares reality against a recorded commitment (family-2 verdicts), or one recorded commitment against another (the consistency pass); `gate` consumes findings and decides one action. `—` in a sub-verb table marks a non-assessment verb. Recorded per sub-verb in each `04-surfaces/` file's `## Sub-verbs` table and machine-checked by `surface_coverage`'s sub-verb pass. Closed list, PR-to-extend — an autonomous run given a criterion interprets it; a table lookup either matches or fails. | adr-40 + spc-27 (itd-122) |
| `decision class` ∈ `{intent, RFC, ADR}` | Roadmap-record classifier — three decision-record surfaces with distinct lifecycles (forward-user-facing / forward-contested / retrospective-settled) | adr-1, adr-5; see [`../../decisions/README.md`](../../decisions/README.md) |
| `kind` ∈ `{standalone, bundle-member, discipline}` | Persisted intent kind classifier — stays three-valued; `decision` is NEVER a persisted `kind` (it has no lifecycle directory under thin adoption) | itd-34 |
| `capture verdict` ∈ `{standalone, bundle-member, discipline, decision}` | **(staged)** Capture-TIME classifier verdict, produced by the capture-kind classifier the intent surface is designed to gain; no classifier sub-verb is registered today. The first three mirror the persisted `kind`; `decision` is capture-only: it routes a confirmed standing infrastructure choice to the existing ADR store (`adr-N`), never to a persisted `kind` or the intent lifecycle. Admitted by `suggested_kind` (advisory hint) but REFUSED by `plan_single`/`reclassify`. | itd-44 (spc-56, predecessor store) |
| `source.class` ∈ `{session_memory, external_pdf, external_transcript, external_article, oracle_review, work_notes, issue_ledger, dredge_synthesis, spec_modification_grammar, modification_grammar}` | Memory page source class | itd-36 |
| Lifecycle classes ∈ `{regenerable, append-only, compounding-curated}` | Artefact lifecycle taxonomy | `05-internals/04-universal-patterns.md § 8` |
| Lifeboat review verdicts ∈ `{SHIP, NEEDS_WORK, MAJOR_RETHINK}` | Carmack-style review verdicts, family 1: what `lifeboat-reviewer` returns to `disembark review` on a packed lifeboat. Scoped to the lifeboat review; the other closed verdict sets in use are registered in the rows below, and none of them is family 1. | `05-internals/01-agents.md § Verdict-tag protocol` |
| Docs review verdicts ∈ `{PROMOTE, HOLD, INCONCLUSIVE}` | The saved docs review's `verificationResult`, layer 2 of the doc-fidelity gate, which the receipt reader `internal/core/docfidelity` refuses outside this set; the same receipt shape as the release gate's. What each verdict lets through is the docs chapter's to say. | [`../04-surfaces/10-docs.md`](../04-surfaces/10-docs.md) |
| `ruthless-reviewer` verdicts ∈ `{SHIP, FIX FIRST}` | The implement loop's ruthless reviewer's own verdict words (`internal/core/implement/loop`); `SHIP` lets the lane advance. Not family 1: its `SHIP` shares only the spelling. | `05-internals/01-agents.md § Verdict-tag protocol` |
| `security-reviewer` verdicts ∈ `{APPROVE, BLOCK, NEEDS-INPUT}` | The implement loop's security reviewer's own verdict words (`internal/core/implement/loop`); `APPROVE` lets the lane advance. | `05-internals/01-agents.md § Verdict-tag protocol` |
| Criterion verdicts ∈ `{MET, MET_WITH_CONCERNS, NOT_MET, INCONCLUSIVE}` | Per-criterion intent acceptance | itd-1 |
| `task_classes` (capability_scope tokens) ∈ `{oracle_review, intent_audit, spec_planning, code_rescue, principle_distillation, lifeboat_packing, audit, lint, surface_render, cross_document_audit, cold_reading, intent_consistency}` | Closed enum, agent frontmatter, PR-to-extend. `intent_consistency` names the intent auditor's cross-document role, which reads the brief and the intents together for contradictions (`agents/intent-auditor.md`). `cold_reading` names the four blind reading positions (itd-184): reusing `cross_document_audit` would name them as audits, and an audit judges against a standard, which is precisely the licence a widening reading does not hold. `oracle_review` names review work that reaches a model through the adr-25 **oracle seam** — the seam keeps its name even where the verb that consumes it does not (`disembark review`, spc-30), so the token survived that rename unchanged. This table is the source of truth for the values: the binary carries no `task_classes` schema, and record-lint's agent contract (`internal/core/lint/agentcontract.go`) checks only that an agent reading untrusted input declares the field, never which values it holds (iss-265). | itd-5 extension (idea-4) — lean ~10 tokens drawn from current abcd surfaces |
| `frozen_content_hash` | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** SHA-256 hex string written to PRD frontmatter by `/abcd:intent plan` at freeze time. Non-self-referential: provenance fields included, operational fields excluded. Recipe documented in `prd.schema.json`. | spc-3 (predecessor store), task .5 |
| `intent_source_hash` | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** SHA-256 hex string computed over the parent intent's body + stable frontmatter. Written by grill skill as `grilled_intent_hash`; copied to PRD as `source_intent_hash`. Recipe documented in `prd.schema.json`. | spc-3 (predecessor store), task .5 |
| `planning_attempt_id` | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** UUIDv4 written to PRD frontmatter and the durable attempt journal by `/abcd:intent plan`. Used by GR004 to detect stale planning attempts. | spc-3 (predecessor store), task .5 |
| `prd_grandfathered` | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** Boolean frontmatter field on pre-spc-3 planned intents. When `true`, GR002 and GL005 are suppressed-as-info (not blocker). Cleared on regrill. | spc-3 (predecessor store), task .5 |
| Grandfather migration | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** One-shot sweep at spc-3 ship time: appends `prd_path: null` + `prd_grandfathered: true` to every intent in `planned/` that predates the PRD requirement. | spc-3 (predecessor store), task .5 |
| `promote-check mode` | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** The intent lint's `--promote-check <intent.md>` mode evaluates the intent as if it were already in `planned/`, firing GR002 and GL005 at planned-state severity for pre-flight checks. | spc-3 (predecessor store), task .5 |
| `abandon-attempt mode` | **(predecessor vocabulary; superseded by the native spec store, [`../../specs/README.md`](../../specs/README.md))** The intent lint's `--abandon-attempt <itd-N>` mode (also `/abcd:intent plan --abandon-attempt <itd-N>`) clears a stale planning attempt: removes the attempt journal and sets `planning_attempt_id: null` in the PRD. Freeze fields (`frozen_at`, `frozen_content_hash`, `spec`) are preserved — the PRD itself is not un-frozen. Remediation for GR004. | spc-3 (predecessor store), task .5 |
| `failure_mode_tag` ∈ `{hallucination, scope_drift, stale_context, under_specification_blindness, format_violation}` | Closed enum, in the later-phase Frontier Awareness intent | idea-4, a later phase |
| `work_item.type` ∈ `{intent_promotion, spec_task, command_run}` | **(predecessor vocabulary; superseded by reserving work on the shared remote, `abcd reserve`)** Coordination claim unit | itd-33, superseded by itd-2609091034175565 |
| Claim primitives ∈ `{take, yield, escalate}` | **(predecessor vocabulary; superseded by reserving work on the shared remote, `abcd reserve`)** Coordination conflict-resolution verbs (cooperative-checkpoint semantics, no mid-flight abort) | itd-33, superseded by itd-2609091034175565 |
| Escalation choice ∈ `{wait_then_swap, swap_now, sequence, keep_both}` | **(predecessor vocabulary; superseded by reserving work on the shared remote, `abcd reserve`)** Human-resolved escalation outcomes | itd-33, superseded by itd-2609091034175565 |
| `release.outcome` ∈ `{completed, abandoned}` | **(predecessor vocabulary; superseded by reserving work on the shared remote, `abcd reserve`)** Audit-log outcome on claim release | itd-33, superseded by itd-2609091034175565 |
| `claim.status` ∈ `{active, paused, released}` | **(predecessor vocabulary; superseded by reserving work on the shared remote, `abcd reserve`)** Three-state claim lifecycle; `paused` names the interlock with itd-29's pause/resume/rewind (itd-29 is superseded too) | itd-33, superseded by itd-2609091034175565 |
| `recall` | Keyword-list field on each rules.json domain — natural-language phrases matched word-boundary against user prompts to trigger rule injection. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `domain` | Uppercase grouping key in rules.json (e.g. `COMMITTING`, `DOCUMENTATION`). Domains carry state (`active` / `dormant`), recall keywords, and rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `dormant` | rules.json domain state value (opposite of `active`). Recall-match injection is skipped for dormant domains; star-command `*<DOMAIN>` still activates them. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `active` | rules.json domain state value (default). Recall-match injection fires when prompt matches recall keywords. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `*<DOMAIN>` | Uppercase star command that explicitly activates a domain regardless of recall match. It must start the prompt or follow whitespace, so one later in the prompt activates too. Regex `(?:^|\s)\*([A-Z][A-Z0-9_]*)(?=$|\s)`. Hyphen/period/slash following the domain name fails the boundary (no activation). Several star commands activate every named domain, injected in name-sorted order, whatever order the prompt wrote them in. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.5` |
| `force_refresh_every_n` | `.abcd/config.json` field under the `rules.` namespace. Integer; default 15 (`rules.DefaultRefreshBackstop`), which a missing key or a non-positive value falls back to. Every N prompts, the prompt-router hook forces a full re-inject regardless of dedup signature match (compaction recovery). | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.4` |
| `.abcd/config.json` | Repo-scope config file. Named in the in-repo carve-out in `05-internals/03-configuration.md` § The two `.abcd/` scopes, which places it in the repo scope alongside the rules overrides. Reads include `rules.force_refresh_every_n` and `docs.target`. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.8` |
| `rules.json` | Repo-scope rule overrides file at `<repo>/.abcd/rules.json`. Named in the in-repo carve-out in `05-internals/03-configuration.md` § The two `.abcd/` scopes. Validated by the Go binary rather than against a published schema document. The loader checks the structural invariants (`schema_version` is 1, every domain name is uppercase-anchored, every state is `active` or `dormant`, and no domain is left with nothing to say) and names what it refuses. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `COMMITTING` | Default plugin-bundled domain. Recall keywords trigger injection of commit-discipline rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `DOCUMENTATION` | Default plugin-bundled domain. Recall keywords trigger injection of documentation-discipline rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `ROADMAP` | Default plugin-bundled domain. Recall keywords trigger injection of roadmap/intent rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `ISSUES` | Default plugin-bundled domain. Recall keywords trigger injection of issue-tracking rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `INTENTS` | Default plugin-bundled domain. Recall keywords trigger injection of intent-capture rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `LIFEBOAT` | Default plugin-bundled domain. Recall keywords trigger injection of lifeboat/disembark rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `PII` | Default plugin-bundled domain. Recall keywords trigger injection of PII-protection rules. | spc-14 (predecessor store) + `spc-14-modular-rules-loader-prompt-router-hook.1` |
| `OPINIONS` | Default plugin-bundled domain, the eighth. Recall keywords trigger injection of the repository's standing conventions, whose rules point at the canonical principle pages rather than copying them. | spc-14 (predecessor store) + itd-3 |
| `LOAD` | Default plugin-bundled domain, the ninth. Recall keywords (`burner`, `nohup`, `pgrep`, `preflight`, `go test`, `race run`) and aliases (`under load`, `load test`, `load experiment`, `background load`, `busy loop`, `spin loop`, `load average`, `cpu load`, `process group`, `orphaned process`, `orphan process`, `stress run`, `stress the machine`, `stress test the machine`, `stress the cpu`, `cpu stress`, `stress load`, `peg the cpu`, `pegging the cpu`, `peg the cores`, `peg every core`, `peg all cores`, `on every core`, `on all cores`, `saturate all cores`, `saturate every core`, `saturate the cpu`, `saturate the cores`, `max out the cpu`, `max out the cores`, `cpu hog`) trigger injection of its four rules. The first three are the trust rule for load experiments: background load starts as one owned process group, killed together through a handle kept in a file and re-checked before use, never by pattern and never from a `nohup` with a list of pids as the only handle; clean proven by what is running, never by the list of what was started; and the user's explicit consent and a cap below the core count on a live development machine. The fourth is the load gate for preflights and race runs: a preflight or a race run on a shared machine waits at abcd's waiter, never a hand-written loop. `make preflight` gates itself at `abcd implement load --wait` and waits again before its race stage at `abcd implement load --race-gate`; a lone race run or a package's tests take the command form, `abcd implement load --wait -- go test …`, with `--narrow` for a check of at most three named packages, which waits at its own gate; and how many preflights run at once (`load.preflights`, one by default, four at most) and the memory floor are the person's own settings in `~/.abcd.noindex/config.json`, never a repository's. A word matches in its inflected forms too (`burners`, `stress runs`), but a phrase only as one of the aliases: `pegging every core` and `saturating every core` recall nothing. Bare `orphan` and `stress-test` do not recall it: both are ordinary vocabulary in a repository's own prose. | iss-2609210828122412 + the 2026-09-23 load-experiment decision [dcn-2609230000000013](../../../work/decisions/dcn-2609230000000013-a-load-experiment-is-trusted-only-under.md) |
| `SHELL` | Default plugin-bundled domain, the tenth, and the first generated rather than written: its rules are the shell-hazard registry's entries, one per entry (the command, whether the guard refuses or warns, the why and the safe successor), of which only a line about the guard and the warned entries are sent ahead of time while the guard is on, and its recall keywords are the command heads the registry matches (`rm`, `git push`, `pkill`, …) plus a short fixed list for shell work in general. It is the teaching plane of the guard: it steers before shell work what `abcd guard` warns about, and lists what it refuses when a command runs. | itd-103 / spc-16 ("Two planes, one registry") + iss-151 |
| `GRILL` | Default plugin-bundled domain, the eleventh, generated rather than written as `SHELL` is: its rules are the asking rules every abcd interview follows (one thing at a time, the thing being decided quoted in full, the question's layout, options that widen and never recommend, deferral recorded as an answer), written once beside the question's field limits with every limit filled from them, and its recall keywords are words of asking and choosing (`which`, `choose`, `decide`, `interview`, …). A repository silences it with `{"GRILL": {"state": "dormant"}}`. | itd-201 / spc-2610030944505997 ("GRILL generated from one Go source") |
| `SCRATCH` | Default plugin-bundled domain, the twelfth. Recall keywords (scratch, scratchpad, tmp, temporary, script, watcher, handover) trigger injection of the rule on where a session's working files go: what a later turn, session or agent reruns or reads goes in the main checkout's `.abcd/.work.local/scratch/` (or `logs/`) or a directory under `~/.abcd.noindex/`, never in a linked worktree's local tier, which `git worktree remove` deletes, though a file for one lane's own work, such as a commit message, stays in that lane's worktree tier; a verifier's copy, and anything else an agent writes to read back, goes in a directory of its own under `~/.abcd.noindex/` keyed on the root-commit SHA, which the agent makes itself, never at a shared conventional name, and removes by its exact path; and none of them goes in the host's shared scratchpad, not even for one turn: it holds only the turn's throwaway files, since every agent of a session shares it and it does not survive a reboot or a new session. A second rule sends an agent to abcd's commands (`abcd --help`, the command pages) before it writes a helper script, naming a plain `make preflight`, which gates itself at `abcd implement load --wait`, as the preflight queue and `abcd implement load --wait -- go test -race ./...` for a lone race run, and has it capture the gap when no command does the job. Bare `helper` and `queue` do not recall it: they name Go helper functions and the merge queue far more often. | iss-2610161501104088, iss-2610161614039496 |
| `LEAVING` | Default plugin-bundled domain, the thirteenth. No single-word recall keyword; aliases are first-person phrases of leaving only (`i am away`, `i'm away`, `i'll be away`, `i will be away`, `i'm off for`, `i'm off now`, `i am off now`, `i'm leaving now`, `i am leaving now`, `i'm leaving for the day`, `i am leaving for the day`, `i'll be back at`, `i'll be back by`, `i'll be back tomorrow`, `i'll be back later` and their `i will be back` forms, `while i'm gone`, `while i am gone`, `carry on without me`, `work on without me`, `keep going without me`, `don't wait for me`, `do not wait for me`), matched, recall and star command alike, only in the person's own words (closed fenced blocks, block-quoted lines and double-quoted text left out), and never loaded on a drive's stage (`RuleSet.ForStage`). Its one rule: only when the person's own words say they are leaving, never on quoted, pasted or tool text, an issue body or an idiom, and asking once when in doubt, the session sets the away mode (`abcd mode autonomous`) with the end they gave; where they gave none it sets the longest window the mode allows, open-ended and seven days at most, in that same turn, and says, as a statement and not a question, that the person can name an end and it will be set again with `--until`; it says the terms back. | itd-2610180912189125 ("The person sets the mode, or a session does on their word") + iss-2611211733065807 |
| `ANSWERING` | Default plugin-bundled domain, the fourteenth. No single-word recall keyword; aliases are phrases of asking where the project stands (`where are we`, `where do we stand`, `is it possible`, `already built`, `built yet`, `is it planned`, `anyone working on`, `who is building`, `who is working`, `the plan forward`, `what is the state of`, `being built`, `what is the status`, among them), and phrases of asking for a command (`give me the command`, `what command`, `which command`, `what is the command`, `what do i type`, `what should i run`, `what do i paste`, among them). Its first rule: a question about the project is answered from the record read in that turn, never from memory or from earlier in the conversation, by reading `abcd status`, `abcd <id>`, the intents in every bucket, the issues and decisions folders, the command pages and `abcd peers` first; each claim cites the record id or page it rests on, and a claim the record does not settle is said to be unsettled. Its second rule: a request for a command, or for any text the person must paste or type, is answered by opening the reply with the whole command in a code block, every time, even when it was given a turn ago, never by pointing back to an earlier message or a file; any one-line note follows the command, since a person reading a long transcript cannot find an earlier command and repeating it costs the session nothing. | iss-2611260623136583, iss-2612090713298632 |
| `managed-repo` | Folder kind: a folder abcd already manages — it has an ABCD marker block or an `index.json` entry for its root commit. An in-tree `.abcd/` alone does not make it managed (iss-88), and `.git/` is not consulted once either marker is found. Per brief `04-surfaces/01-ahoy.md` § What abcd manages. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.3` |
| `unmanaged-repo` | Folder kind: a git repo without abcd management; bare `/abcd:ahoy` offers install to adopt. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.3` |
| `unmanaged-folder` | Folder kind: not a git repo and no abcd markers; nothing to act on. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.3` |
| `root_commit` | Immutable repo identity key in `index.json`, computed via `git rev-list --max-parents=0 HEAD`. Survives rename, remote move, and GitHub-handle change. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.2` |
| `index.json` | History-store registry at `~/.abcd.noindex/history/index.json` recording each repo's identity + lineage. The **sole user-scope registry** (abcd is single-repo, adr-28 — there is no `workspaces.json`). Keyed on immutable `root_commit`. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.5` |
| `aliases` | Array of prior names a repo has had (e.g., renamed on GitHub). Recorded in per-root-sha `meta.json`. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.5` |
| `supersedes` | Lineage cross-ref in `index.json` repo entry: this entry was re-founded from another root-sha. | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.5` |
| `superseded_by` | Lineage cross-ref in `index.json` repo entry: this entry was superseded by another root-sha (re-founding produces a new entry). | spc-15 (predecessor store) + `spc-15-folder-classification-workspacesjson.5` |
| `voyage/` | The **operations** namespace (verb-side: what we did), as against `lifeboat` (noun-side: what gets carried). Lives at the **operator level**, `~/.abcd.noindex/voyage/<source-root-sha>/`, keyed on the root-commit SHA like the history store — never inside the source repo, and therefore never committed. Split by operation: `disembark/history.jsonl`, which a disembark pack appends to, is the one file written; `embark/provenance.json` and `embark/from/<timestamp>/` are **(staged)** names for an embark subtree nothing writes yet ([`../04-surfaces/03-embark.md` § 7](../04-surfaces/03-embark.md#7-voyage-layout--embarkdisembark-provenance-and-history)). (adr-4 placed it at `.abcd/development/voyage/`; that collided with the `privacy-hygiene` audit rule, since voyage records absolute source paths.) | adr-35 (supersedes adr-4) |
| `history.jsonl` | The append-only log at `~/.abcd.noindex/voyage/<source-root-sha>/disembark/history.jsonl` — one line per disembark pack: `schema_version`, the event and its time, `manifest_sha256`, the source's name and root commit, the destination, and the file and byte counts. The file list is the lifeboat's own tree, which that hash pins through `_provenance.json`, and no oracle verdict is recorded. Genuinely appended, never rewritten whole. | adr-35 |
| `_provenance.json` | The lifeboat's own record of how it was produced: `schema_version`, source, tiers present, declared exemptions, and `manifest_sha256`. Written **last** — it is both the commit marker for a completed pack and the key to the destination safety gate (abcd never overwrites a directory it did not produce). Excluded from its own hash. | adr-35 |
| `manifest_sha256` | SHA-256 over the concatenation of `"<sha256>  <path>\n"` for every manifest entry, sorted lexicographically by path, POSIX separators, LF only, with `_provenance.json` excluded. adr-4 asserted this chain without defining it; adr-35 pins it. | adr-35 |
| `coverage.json` / `coverage.md` | The lifeboat's **first-class** report of what could *not* be filled: per brief section, the status, the confidence, the evidence cited, what was searched, and the question a human must answer. Schema aggregates across repositories — that aggregate is the experiment's readout. | adr-35, itd-88 |
| `graveyard/` | The lifeboat section carrying what a project tried and abandoned, in three layers: `archaeology.json` (Tier 0 evidence, no interpretation), `abandoned.json` (what the project declared dead), `lessons.json` (host-delegated interpretation — **every entry cites layer-1/layer-2 ids or is dropped by the validator**). | adr-35, itd-11 |
| Coverage status ∈ `{grounded, partial, blank}` | Per-section coverage result. `grounded` = every claim cites a source; `partial` = startable, not completable; `blank` = nothing in the repo grounds it. **A blank is a first-class result, not a failure** — it carries the question a human must answer. Machine-readable source of truth: the Go `Status` enum (`internal/core/lifeboat`). | adr-35, itd-88 |
| Source tier ∈ `{git, conventions, abcd-native}` | The class of source material a section is grounded from. **Cumulative** — a repo with conventions still has git — so a richer tier can never ground a section worse than a poorer one, and a test enforces it. `git` is present in every repository; `abcd-native` only where abcd manages the repo. Machine-readable source of truth: the Go `Tier` enum (`internal/core/lifeboat`). | adr-35, itd-88 |
