# abcd ADRs

Architecture Decision Records — retrospective records of settled decisions, their context, alternatives rejected, and consequences.

---

## What's an ADR?

An **ADR** captures a *settled decision* — written after the decision is made, recording why it was made and what was rejected. ADRs exist to keep decisions intelligible to future readers (and future selves) who weren't in the room when the decision happened.

ADRs are used when **all three** are true:

1. **Hard to reverse** — the cost of changing the decision later is meaningful.
2. **Surprising without context** — a future reader will wonder "why this way?"
3. **Result of a real trade-off** — there were genuine alternatives and one was picked for specific reasons.

If any of the three is missing, skip the ADR. File-scoped rationale (why this section reads this way) lives inline in the brief; project-scoped framework decisions earn an ADR.

ADRs are *not* used for:

- Forward-looking discussion — those are RFCs (`../../roadmap/rfcs/`).
- User-facing capability — those are intents (`../../intents/`).
- Bug fixes, refactors, content edits — git log + commit messages cover deltas.

---

## ADR IDs

ADR IDs follow the pattern `adr-N` (unpadded, mirrors `itd-N` / `rfc-N`) as the prose handle, and the filename is `<N>-<slug>.md` — the number the handle carries, then the slug ([ADR-30](0030-record-information-architecture.md)).

**An ADR is minted by the binary, not numbered by hand:** `abcd decide --adr "<title>"` draws `adr-<yymmddHHMMSS><rrrr>` through the same record-id seam captures, intents and specs mint through ([ADR-45](0045-record-ids-are-timestamp-numeric-and.md), and the ruling of 2026-09-01 ([dcn-2609010000000007](../../../work/decisions/dcn-2609010000000007-adrs-take-timestamp-ids-through-the-same.md)) that this is the family ADR-45's rollout note 3 deferred). The mint reads no maximum anywhere, which is the property being bought: a hand-allocated ordinal is read off the directory, so two branches deciding on the same day allocate the same number — `0055` and `0056` were each minted twice, for different decisions, on the day the ruling was taken.

**`0001`–`0058` keep their IDs and their filenames.** Nothing is renumbered. Those records carry the zero-padded four-digit ordinal (`adr-7` lives in `0007-<slug>.md`); a minted record carries the sixteen-digit stamp (`adr-2609021016286571` lives in `2609021016286571-<slug>.md`). Every reader of an ADR ID admits both vintages through one derivation — the citation resolver, the `abcd <record-id>` dispatch, the `record_schema` and citation-currency gates, the website's decisions index, and the lifeboat packer. Every ordinal is shorter and numerically smaller than every stamp, so the hand-numbered records sort first in both the directory listing and the derived index order.

IDs are capture-stable. Once assigned, an ADR's ID never changes — superseding ADRs use new IDs and link backwards.

---

## Lifecycle (Status Field)

| Status | Meaning |
|---|---|
| `proposed` | Draft; the decision is not yet locked. Rare — most ADRs are written after the fact. |
| `accepted` | The decision is in force. Default for retrospective ADRs. |
| `superseded` | Replaced by a newer record. The successor's `supersedes` and this ADR's `superseded_by` both name the pair, and one of two things follows: the ADR is pruned (its text is fully carried by the successor, and the `supersedes` declaration is the trace the record keeps), or it is retained because later records still cite it. |
| `deprecated` | The decision no longer applies but no successor replaces it (the surface itself was removed). |

`abcd decide accept <adr-id>` makes the `proposed` → `accepted` move: it sets the status and stamps `accepted_by` (the fixed words `the person`) and `accepted_at` (the instant, UTC) beneath it, and refuses a record that is not `proposed`, so the stamp is never overwritten. An agent may run it as well as a person; the commit that lands the acceptance carries the agent's `Assisted-by:` trailer, which is the disclosure.

Transitions are deliberate. Accepted ADRs are retained in the record. A superseded ADR is pruned once its successor lands and carries the transition rationale — git history preserves the original text — unless later records still cite it, in which case it is retained and both halves of the supersession stay in its frontmatter.

---

## Format

`abcd decide --adr "<title>"` writes this shape — the frontmatter, the H1, and the four sections, each carrying the question it answers. Every ADR has frontmatter (machine-readable) plus a Markdown body following this structure:

```markdown
---
id: adr-N
slug: <kebab-case-slug>
status: accepted                 # proposed | accepted | superseded | deprecated
accepted_by: "<name>"            # written by `abcd decide accept`, with accepted_at; absent on older records
accepted_at: <RFC 3339, UTC>
date: YYYY-MM-DD
supersedes: null                 # [adr-N, itd-N, ...] this record replaces
superseded_by: null              # the record that replaced this one (adr-N or itd-N)
related_intents: []              # [itd-N, ...] cross-references
related_rfcs: []                 # [rfc-N, ...] cross-references
related_adrs: []                 # [adr-N, ...] sibling decisions
---

# ADR-N: <Title — short noun phrase, the decision in one line>

## Context

What forced the decision? What was the world look like before? What constraints
were already locked?

## Decision

What did we decide? Stated as a positive declaration: "We will X."

## Alternatives Considered

2–4 options laid out fairly, including the chosen one. For each: what it would
have looked like, why it was rejected (or chosen).

## Consequences

What follows from the decision — both gains and costs. Honest about trade-offs.
What's now easier; what's now harder; what new obligations the decision creates
(lint rules, vocabulary terms, audit gates).
```

---

## Bidirectional Linking

| File | Frontmatter field |
|---|---|
| `adrs/<N>-<slug>.md` | `related_intents: [itd-N, ...]` (intents whose framework this ADR justifies) |
| `adrs/<N>-<slug>.md` | `related_rfcs: [rfc-N, ...]` (RFCs that informed this decision) |
| `adrs/<N>-<slug>.md` | `supersedes: <handle>` / `superseded_by: <handle>` (chain) — **both directions are required**: if A declares `superseded_by: B`, B declares `supersedes: A`. A supersession may cross stores (an ADR that redecides the question an intent rested on retires that intent), so a handle here is `adr-N` or `itd-N`. `record_schema` enforces the pair. |
| `intents/{drafts,planned,shipped,disciplines}/itd-N-<slug>.md` | `related_adrs: [adr-N, ...]` (when an intent references an ADR) |
| `rfcs/rfc-N-<slug>.md` | `related_adrs: [adr-N, ...]` (when an RFC references an ADR or its resolution becomes one) |

The intent lint (a Go implementation) extends to verify these reciprocally.

---

## Index

> **Index maintenance:** the table between the two markers below is generated
> from the records in this directory: the title is each record's H1, any
> supersession is read from its `supersedes` and `superseded_by` fields, and
> status and date are its frontmatter. Never edit it by hand: a wrong title,
> status or date is fixed in the record (its H1 or its frontmatter) and then
> regenerated, not in the table. After `abcd decide --adr` or a status change, run
> `go generate ./internal/surface/cli`; a merge conflict inside the markers is
> resolved the same way, by rerunning it on the merged tree. The `index_drift`
> record-lint rule fails while the table differs from what the records derive.

<!-- index: adr-index -->
| ID | Title | Status | Date |
|---|---|---|---|
| [adr-1](0001-three-layer-mental-model.md) | Three-layer mental model (brief / intent / spec) | accepted | 2026-05-04 |
| [adr-2](0002-three-intent-kinds.md) | Three intent kinds (standalone / bundle-member / discipline) | accepted | 2026-05-07 |
| [adr-3](0003-directory-as-truth-for-lifecycle.md) | Directory location is the source of truth for lifecycle state | accepted | 2026-05-07 |
| [adr-5](0005-brief-is-current-state.md) | Brief is the current state; no version label, no archive directory | accepted | 2026-05-08 |
| [adr-7](0007-grill-skill-and-glossary.md) | `/abcd:intent grill` — One Sub-verb with Two Inseparable Phases | accepted | 2026-05-11 |
| [adr-9](0009-phase-as-product-layer.md) | Phase as a product-reflection layer between brief and intent (superseded by adr-2609212115255771) | superseded | 2026-05-16 |
| [adr-10](0010-phase-negotiator-grounded-tradeoffs.md) | The phase negotiator — a Socratic agent that proposes phases and grounds every trade-off | accepted | 2026-05-16 |
| [adr-11](0011-spec-terminology-rename.md) | One canonical word for a specced block of work — spec | accepted | 2026-05-18 |
| [adr-12](0012-issue-ledger-live-vs-structured.md) | `.work/issues.md` stays the live operational ledger; the structured per-issue store is deferred until the native spec layer schedules the migration (historical) (superseded by adr-32) | superseded | 2026-06-06 |
| [adr-13](0013-fn38-memory-single-writer-and-write-lint.md) | Durable memory writes — single-writer, atomic-rename crash model | accepted | 2026-06-09 |
| [adr-19](0019-plugin-json-version-carve-out.md) | The plugin version lives ONLY in the released artifact; the working tree stays unversioned, and the version location is chosen by a schema-validated decision, not hard-coded | accepted | 2026-07-01 |
| [adr-20](0020-manifest-version-lockstep.md) | The two release manifests stay version-consistent by an anti-drift checker over a pinned path list; the source view stays unversioned; `--allow-dirty` must never bypass it | accepted | 2026-07-03 |
| [adr-21](0021-rebuild-in-go.md) | Rebuild abcd as a Go binary | accepted | 2026-07-06 |
| [adr-22](0022-bundled-deps-as-pluggable-adapters.md) | Bundled dependencies become pluggable adapters over a native default (supersedes adr-14, adr-15, adr-17, itd-47) | accepted | 2026-07-06 |
| [adr-23](0023-transport-agnostic-core.md) | A transport-agnostic Go core behind thin front doors | accepted | 2026-07-06 |
| [adr-24](0024-companion-harness-peer-via-conventions.md) | the companion harness is a peer integrated via conventions and MCP, not a code dependency | accepted | 2026-07-06 |
| [adr-25](0025-host-delegated-llm-default.md) | The LLM is host-delegated by default; oracles are opt-in adapters (supersedes adr-8) | accepted | 2026-07-06 |
| [adr-26](0026-native-spec-layer-ccpm-backend.md) | A native minimal spec layer with the companion harness `ccpm` as the primary deeper backend (supersedes itd-49) | accepted | 2026-07-06 |
| [adr-27](0027-autonomous-run-pluggable-seam.md) | The autonomous run is a pluggable seam, not a Ralph port (supersedes adr-16) | accepted | 2026-07-06 |
| [adr-28](0028-single-repo-curated-release.md) | One repository, a curated release artifact — no dev→public mirror (supersedes adr-18) | accepted | 2026-07-06 |
| [adr-29](0029-native-transcript-corpus.md) | A native local redacted transcript corpus (superseded by adr-2609090717039680) | superseded | 2026-07-06 |
| [adr-30](0030-record-information-architecture.md) | Design-record information architecture — flat artefact-type folders | accepted | 2026-07-06 |
| [adr-31](0031-derived-versioning-from-intents.md) | The release version is derived from the intents in it, never authored | accepted | 2026-07-07 |
| [adr-32](0032-issue-ledger-is-working-tier-data.md) | The issue ledger is working-tier data, not authored record (supersedes adr-12) | accepted | 2026-07-08 |
| [adr-33](0033-launch-phase-ownership-tiered.md) | Launch phase ownership is tiered; the phase index is the sole ownership source | accepted | 2026-07-08 |
| [adr-34](0034-lifecycle-and-scheduling-orthogonal.md) | Intent lifecycle and phase scheduling are orthogonal axes | accepted | 2026-07-08 |
| [adr-35](0035-lifeboat-as-coverage-experiment.md) | The lifeboat is a coverage experiment — read-only, out-of-tree, and proven before it is packed (supersedes adr-4) | accepted | 2026-07-14 |
| [adr-36](0036-coverage-blanks-are-a-fillable-lifecycle.md) | Coverage blanks are a fillable lifecycle — authored is not extracted, and the interview is its own step | accepted | 2026-07-15 |
| [adr-37](0037-changelog-driven-releases.md) | Releases are changelog-driven — rolling `[Unreleased]` is the release decision, and automation tags exactly that commit (supersedes itd-72) | accepted | 2026-07-17 |
| [adr-38](0038-implicit-checks-are-disk-only.md) | Implicit checks are disk-only — the network answers only an explicit ask | accepted | 2026-08-15 |
| [adr-39](0039-host-tier-policy.md) | Host-tier policy — MCP floor, reference host, open-source default | accepted | 2026-08-16 |
| [adr-40](0040-review-audit-lint-are-three-verbs.md) | Review, audit, lint, and gate are four buckets, separated by what each compares | accepted | 2026-08-16 |
| [adr-41](0041-corpus-trust-boundary.md) | Documents and ledgers never leave the user tier; a public citation requires both gates | proposed | 2026-08-16 |
| [adr-42](0042-guard-parse-layer-is-a-mistake-filter.md) | The guard's parse layer is a mistake filter, not a security boundary — matching is two-tier, and completeness is abandoned as a goal | accepted | 2026-08-18 |
| [adr-43](0043-inbound-equals-outbound-and-the-org-role.md) | Contributions are inbound = outbound MIT, and the trust boundary is the organisation's role ladder | accepted | 2026-08-19 |
| [adr-44](0044-remote-mutation-and-caller-identity.md) | abcd never mutates a remote uninvited, and identity derives from caller-local facts | accepted | 2026-08-19 |
| [adr-45](0045-record-ids-are-timestamp-numeric-and.md) | Record ids are timestamp-numeric, capture-stable, and never allocated by looking at the maximum | accepted | 2026-08-20 |
| [adr-46](0046-persistence-never-weakens-the.md) | Persisting the hook binary never weakens the verification posture — every promotion re-verifies, and SessionEnd performs no network work (superseded by adr-2609151706587280) | superseded | 2026-08-21 |
| [adr-47](0047-abcdev-app-rendered-from-this-repository.md) | abcdev.app is rendered from this repository alone | accepted | 2026-08-22 |
| [adr-48](0048-website-deploys-on-release-not-on-merge.md) | The website deploys on release, not on merge | accepted | 2026-08-22 |
| [adr-49](0049-terminal-emission-discipline.md) | Terminal emission discipline — decoration only on interactive TTYs, machine streams undecorated, untrusted text always sanitised | accepted | 2026-08-22 |
| [adr-50](0050-framing-traces-never-enter-the-record.md) | Framing traces never enter the record, and automated reviewers never read them | accepted | 2026-08-22 |
| [adr-51](0051-intents-declare-mechanism-and-scope.md) | An intent can declare its mechanism claim and its scope conditions | accepted | 2026-08-22 |
| [adr-52](0052-the-semantic-gate-sits-on-the-wrong-side.md) | The semantic gate sits on the wrong side of the tag | accepted | 2026-08-23 |
| [adr-53](0053-audience-by-placement.md) | Audience is expressed by placement, never by a prose register | accepted | 2026-08-28 |
| [adr-54](0054-punctuation-enforcement-stays-mechanical.md) | Punctuation enforcement stays mechanical-only (supersedes itd-141) | accepted | 2026-08-28 |
| [adr-55](0055-the-construal-stands-in-the-record-its.md) | The construal stands in the record; its history does not | accepted | 2026-08-28 |
| [adr-56](0056-an-exclusion-control-asserts-only-what.md) | An exclusion control asserts only what it can prove | accepted | 2026-08-30 |
| [adr-57](0057-grounds-accumulate-as-an-append-only.md) | Grounds accumulate as an append-only section, in one shared form | accepted | 2026-08-30 |
| [adr-58](0058-a-reading-is-commissioned-about.md) | A reading is commissioned about something, so the invocation takes a scope (superseded by adr-2609021016286571) | superseded | 2026-08-31 |
| [adr-2609021016270132](2609021016270132-the-principles-family-is-a-declared.md) | The principles family is a declared record store whose entries carry typed claims, and it is read cold by statement and never by citation | accepted | 2026-09-02 |
| [adr-2609021016272867](2609021016272867-the-comparative-reading-receives-one.md) | The comparative reading receives one widening run's candidates, a positional exception to the prior-run exhaust, with the run derived from the record and no operand added | accepted | 2026-09-02 |
| [adr-2609021016275803](2609021016275803-no-session-holds-both-a-reading-and-the.md) | No session holds both a reading and the ledger, and a per-run context stamp is how the record shows it | accepted | 2026-09-02 |
| [adr-2609021016286571](2609021016286571-the-invocation-is-a-position-and-a.md) | The invocation is a position and a target state, and the committed preset for the position supplies the rest (supersedes adr-58) | accepted | 2026-09-02 |
| [adr-2609021016288378](2609021016288378-a-reframe-occasioned-by-a-reading-is-a.md) | A reframe occasioned by a reading is a committed pointer to an event whose content stays local, and the frame it fingerprints is the framing as it presently stands, which adr-55 enumerates as three committed surfaces | accepted | 2026-09-02 |
| [adr-2609090636172016](2609090636172016-sub-agent-transcript-lineage-is-carried.md) | Sub-agent transcript lineage is carried by explicit record fields, not a composite session id | accepted | 2026-09-09 |
| [adr-2609090717039680](2609090717039680-the-transcript-corpus-is-a-sibling-store.md) | The transcript corpus is a sibling store that creates itself, and the per-repo location is an opt-in pull (supersedes adr-29; superseded by adr-2609091248201071) | superseded | 2026-09-09 |
| [adr-2609091014087993](2609091014087993-a-tool-never-creates-directories-in-user.md) | A tool never creates directories in user-owned project space; agent and session scratch is machine-scoped (superseded by adr-2609091248200336) | superseded | 2026-09-09 |
| [adr-2609091248200336](2609091248200336-a-tool-never-creates-directories-in-user.md) | A tool never creates directories in user-owned project space; the store's location binds now and its verbs bind when the store ships (supersedes adr-2609091014087993; superseded by adr-2610031751065746) | superseded | 2026-09-09 |
| [adr-2609091248201071](2609091248201071-the-transcript-corpus-is-a-sibling-store.md) | The transcript corpus is a sibling store that creates itself through the canonical directory primitive (supersedes adr-2609090717039680; superseded by adr-2610031751066232) | superseded | 2026-09-09 |
| [adr-2609151138420062](2609151138420062-the-decisions-log-is-a-folder-of-minted.md) | The decisions log is a folder of minted records, not one appended file (superseded by adr-2610110925465593) | superseded | 2026-09-15 |
| [adr-2609151513118583](2609151513118583-an-intent-owns-one-or-more-specs-and-it.md) | An intent owns one or more specs, and it ships when its last spec closes | accepted | 2026-09-15 |
| [adr-2609151528057131](2609151528057131-abcd-owns-the-product-thinker-s-surface.md) | abcd owns the product thinker's surface | accepted | 2026-08-29 |
| [adr-2609151528057260](2609151528057260-three-roles-who-each-artefact-addresses.md) | Three roles, who each artefact addresses, and when the loop stops | accepted | 2026-08-29 |
| [adr-2609151706587280](2609151706587280-the-cache-reaches-path-only-through-a.md) | The cache reaches PATH only through a home-scoped attestation the environment cannot write (supersedes adr-46) | accepted | 2026-09-15 |
| [adr-2609212115255771](2609212115255771-phases-and-milestones-are-retired.md) | Phases and milestones are retired: sequencing is dependencies rendered as status, the checkpoint is the derived release (supersedes adr-9; superseded by adr-2609292012006845) | superseded | 2026-09-21 |
| [adr-2609221009491186](2609221009491186-a-provider-adapter-serves-only-the.md) | A provider adapter serves only the models it lists, under a vendor denylist no listing overrides; everything else runs on the host (superseded by adr-2609300107513982) | superseded | 2026-09-22 |
| [adr-2609221017021499](2609221017021499-every-external-credential-abcd-holds-is.md) | Every external credential abcd holds is named in configuration and kept in one store the person chose; never the harness, never the repository | accepted | 2026-09-22 |
| [adr-2609231028044006](2609231028044006-surface-chapter-shape-claims-are-derived.md) | Shape claims in the brief's surface chapters are derived, never hand-authored (superseded by adr-2610290238168123) | superseded | 2026-09-23 |
| [adr-2609231048308186](2609231048308186-the-catalog-pins-the-latest-release-s.md) | The catalog pins the latest release's plugin archive | accepted | 2026-09-23 |
| [adr-2609291342092738](2609291342092738-a-drain-takes-an-issue-alone-only-when.md) | A drain takes an issue alone only when its fields say it needs no decision | accepted | 2026-09-29 |
| [adr-2609292012006845](2609292012006845-now-next-and-later-list-an-intent-in-a.md) | Now, Next and Later list an intent in a lane under Now only; phases stay retired (supersedes adr-2609212115255771) | accepted | 2026-09-29 |
| [adr-2609292116133348](2609292116133348-a-dependency-bump-inside-the-bound-is-re.md) | A dependency bump inside the bound is re-authored as the owner and only pushed by an App (superseded by adr-2612162248157957) | superseded | 2026-09-29 |
| [adr-2609300107513982](2609300107513982-a-provider-adapter-s-allowlist-alone.md) | A provider adapter's allowlist alone decides which models it serves, and abcd bundles no vendor denylist (supersedes adr-2609221009491186) | accepted | 2026-09-30 |
| [adr-2609300821558671](2609300821558671-a-reading-finding-is-matched-against-the.md) | A reading finding is matched against the record when it is stored, reversing itd-180's warm-work-only rule | accepted | 2026-09-30 |
| [adr-2609301720596683](2609301720596683-abcd-adds-a-missing-site-label-to-an.md) | abcd adds a missing site label to an existing ui.json and never rewrites one | accepted | 2026-09-30 |
| [adr-2610030720195401](2610030720195401-abcd-keeps-its-own-folders-out-of.md) | abcd keeps its own folders out of desktop indexing only by changing those folders, never the computer's search settings | accepted | 2026-10-03 |
| [adr-2610030814023326](2610030814023326-agents-md-is-the-one-conventions-file.md) | AGENTS.md is the one conventions file abcd writes; it never writes a host-specific copy | proposed | 2026-10-03 |
| [adr-2610031352212697](2610031352212697-claims-are-branches-on-the-shared-remote.md) | Claims are branches on the shared remote; nothing kept on one computer is the register; claim text is data | accepted | 2026-10-03 |
| [adr-2610031751065746](2610031751065746-the-worktree-store-lives-under-the.md) | The worktree store lives under the renamed home, `~/.abcd.noindex/worktrees/<root-sha>/<name>/`, and the rest of its rule is unchanged (supersedes adr-2609091248200336) | accepted | 2026-10-03 |
| [adr-2610031751066232](2610031751066232-the-transcript-store-is-spelled-under.md) | The transcript store is spelled under the renamed home, `~/.abcd.noindex/transcripts/<root-sha>/`, and the rest of its decision is unchanged (supersedes adr-2609091248201071) | accepted | 2026-10-03 |
| [adr-2610032150581128](2610032150581128-abcd-is-reachable-on-a-network-only.md) | abcd is reachable on a network only through the dashboard, only while the person runs it, and only for people the person lets in | accepted | 2026-10-03 |
| [adr-2610050711287503](2610050711287503-abcd-reaches-the-harness-s-user-settings.md) | abcd reaches the harness's user settings only for the status line, with consent | accepted | 2026-10-05 |
| [adr-2610091010387033](2610091010387033-abcdev-app-may-render-public-abcd.md) | abcdev.app may render public abcd-managed repositories other than abcd | deprecated | 2026-10-09 |
| [adr-2610091016270711](2610091016270711-who-may-change-an-abcd-managed-project-s.md) | Who may change an abcd-managed project's design on abcdesign.app, and how a change lands | accepted | 2026-10-09 |
| [adr-2610091150447054](2610091150447054-the-guard-reads-a-script-the-command.md) | The guard reads a script the command names before it judges the command | accepted | 2026-10-09 |
| [adr-2610091918443997](2610091918443997-what-may-enter-abcd-s-memory-notes.md) | What may enter abcd's memory notes without the person's yes, and how a note reaches the record | accepted | 2026-10-09 |
| [adr-2610110925465593](2610110925465593-decisions-are-one-flat-file-each-and-the.md) | Decisions are one flat file each and the single log is retired (supersedes adr-2609151138420062) | accepted | 2026-10-11 |
| [adr-2610120558328615](2610120558328615-a-private-advisory-s-record-never-enters.md) | A private advisory's record never enters the public ledger, its store is never committed, and nothing public carries an advisory id or hint | accepted | 2026-10-12 |
| [adr-2610120937435856](2610120937435856-a-cloud-session-s-unchecked-work-goes.md) | A cloud session's unchecked work goes only to a declared work-in-progress prefix that never reaches the default branch | accepted | 2026-10-12 |
| [adr-2610140859394097](2610140859394097-abcd-s-home-ignores-itself-once-and.md) | abcd's home ignores itself once, and credentials never sit in a working tree | proposed | 2026-10-14 |
| [adr-2610141646523373](2610141646523373-ingested-pages-are-private-by-default.md) | Ingested pages are private by default and reach the project only by a person's promotion | accepted | 2026-10-14 |
| [adr-2610141646525117](2610141646525117-the-librarian-treats-unknown-rights-as.md) | The librarian treats unknown rights as all rights reserved, files privately first, and admits only named ratings | accepted | 2026-10-14 |
| [adr-2610141949110653](2610141949110653-the-brief-session-s-browser-editor-ships.md) | The brief session's browser editor ships as a vendored bundle the binary embeds | accepted | 2026-10-14 |
| [adr-2610142116480836](2610142116480836-ideate-verdicts-are-private-or-public-by.md) | Ideate verdicts are private or public by the person's choice, and an idea's source is named publicly only when it graduates (superseded by adr-2610300908239458) | superseded | 2026-10-14 |
| [adr-2610142147242544](2610142147242544-abcd-s-site-is-built-onto-its-own-github.md) | abcd's record is built onto its own GitHub Pages, and abcdev.app becomes abcd's documentation site | accepted | 2026-10-14 |
| [adr-2610150603484802](2610150603484802-a-fresh-install-s-facilitator-is-a.md) | A fresh install's facilitator is a person until the repository says auto | accepted | 2026-10-15 |
| [adr-2610150729333337](2610150729333337-a-status-branch-moves-without-a.md) | A status branch moves without a preflight receipt | proposed | 2026-10-15 |
| [adr-2610161400542916](2610161400542916-the-brief-session-page-asks-nobody-for-a.md) | The brief session page asks nobody for a relay address or a token, and a local session signs in by GitHub's device flow | accepted | 2026-10-16 |
| [adr-2610161621415708](2610161621415708-abcd-s-command-guard-steers-agents-an-os.md) | Unattended runs abcd launches execute inside an OS sandbox | proposed | 2026-10-16 |
| [adr-2610161733400551](2610161733400551-a-reviewer-in-a-model-matrix-run-never.md) | A reviewer or judge in a model-matrix run is told nothing about which model wrote the copy it judges | proposed | 2026-10-16 |
| [adr-2610161940004937](2610161940004937-spent-reservation-branches-are-deleted.md) | Spent reservation branches are deleted only by one GitHub App the ruleset names | proposed | 2026-10-16 |
| [adr-2610181003541997](2610181003541997-the-away-mode-s-stop-check-reads-the.md) | The away mode's stop check reads the forge once, as its documented meaning | proposed | 2026-10-18 |
| [adr-2610222026262980](2610222026262980-coordination-between-headless-agents-is.md) | Coordination between headless agents is bounded by deadlines, fenced by the claim's tip, version-checked, and done under each session's own credential | accepted | 2026-10-22 |
| [adr-2610222026265719](2610222026265719-a-session-s-checklist-names-a-credential.md) | A session's checklist names a credential by its kind, scope and expiry, never its value or anything that retrieves it | accepted | 2026-10-22 |
| [adr-2610222222326104](2610222222326104-abcd-drives-agents-with-no-host-session.md) | abcd drives agents with no host session only on the person's own invocation, on the person's own account behind a wall, and hands back what it cannot finish | accepted | 2026-10-22 |
| [adr-2610240850193281](2610240850193281-a-human-set-autonomy-grant-permits.md) | A human-set autonomy grant permits, separately from the agent-written waiting-on badge | proposed | 2026-10-24 |
| [adr-2610241022330872](2610241022330872-setup-edits-the-shell-settings-to-put.md) | Setup edits the shell settings to put abcd's folder on the PATH, on a yes | accepted | 2026-10-24 |
| [adr-2610241022541063](2610241022541063-each-person-s-commit-identity-lives-on.md) | Each person's commit identity lives on their own machine, not in the repository | accepted | 2026-10-24 |
| [adr-2610241057124151](2610241057124151-abcd-installs-the-tools-it-needs-from.md) | abcd installs the tools it needs from downloads pinned in its own release | accepted | 2026-10-24 |
| [adr-2610241101463288](2610241101463288-setup-asks-short-questions-and-lists-its.md) | Setup asks short questions and lists its defaults on one plan | accepted | 2026-10-24 |
| [adr-2610281718537125](2610281718537125-a-release-publishes-with-no-approval.md) | A release publishes with no approval step | accepted | 2026-10-28 |
| [adr-2610290238168123](2610290238168123-the-brief-states-the-design-and-why-each.md) | The brief states the design and why; each command's page states what abcd does, once, and is the copy checked against the code (supersedes adr-2609231028044006) | accepted | 2026-10-29 |
| [adr-2610291037481588](2610291037481588-the-contributors-page-counts-people-and.md) | The contributors page counts people and names none | accepted | 2026-10-29 |
| [adr-2610300908239458](2610300908239458-ideate-verdicts-are-private-unless-the.md) | Ideate verdicts are private unless the person says public (supersedes adr-2610142116480836) | accepted | 2026-10-30 |
| [adr-2610301638558260](2610301638558260-a-published-refusal-code-is-never.md) | A published refusal code is never renamed or reused | accepted | 2026-10-30 |
| [adr-2610310235000654](2610310235000654-an-unattended-plan-stands-in-for-the.md) | An unattended plan stands in for the sign-off only on a recorded, reviewed, unchanged draft | proposed | 2026-10-31 |
| [adr-2611011153058085](2611011153058085-a-re-render-never-discards-hand-written.md) | A re-render never discards hand-written text unasked | proposed | 2026-11-01 |
| [adr-2611011231015519](2611011231015519-abcd-never-spends-a-person-s-money-past.md) | The launches abcd makes spend a person's money only within the budget they set, past it only through named residuals | accepted | 2026-11-01 |
| [adr-2611011327164895](2611011327164895-a-self-attested-result-is-labelled-as.md) | A self-attested result is labelled as such, and only the person switches it on, by an act abcd's own verbs refuse to its agents | proposed | 2026-11-01 |
| [adr-2611011332427073](2611011332427073-abcd-resolves-every-layered-setting-by.md) | abcd resolves every layered setting by one precedence rule | proposed | 2026-11-01 |
| [adr-2611011813190527](2611011813190527-a-repository-declares-a-sequence-s-shape.md) | A repository declares a sequence's shape but never a widening flag | proposed | 2026-11-01 |
| [adr-2611011813195749](2611011813195749-abcd-never-runs-a-foreign-executable.md) | abcd never runs a foreign executable under its own name, and no code that writes records is loaded at run time | proposed | 2026-11-01 |
| [adr-2611041656056312](2611041656056312-a-run-the-person-started-may-be-finished.md) | A run the person started may be finished after it dies, by default, inside its own limit | proposed | 2026-11-04 |
| [adr-2611041815445203](2611041815445203-a-repository-names-the-tools-it-needs.md) | A repository names the tools it needs and never where abcd finds them | proposed | 2026-11-04 |
| [adr-2611050740453233](2611050740453233-a-stop-is-recorded-state-a-person-sets.md) | A stop is recorded state a person sets, and one shared folder is the exception to the owner-only store | proposed | 2026-11-05 |
| [adr-2611062149324491](2611062149324491-an-unattended-process-replaces-its-own.md) | An unattended process replaces its own binary only after verification and a passing proof | proposed | 2026-11-06 |
| [adr-2611151105306366](2611151105306366-the-drive-s-own-preflight-runs-in-a.md) | The drive's own preflight runs in a fresh checkout of the lane's stored head | proposed | 2026-11-15 |
| [adr-2611210848450372](2611210848450372-abcdev-app-s-deploy-narrows-to-the.md) | abcdev.app's deploy narrows to the documentation, and both sites deploy on release from released bytes | accepted | 2026-11-21 |
| [adr-2611211251039198](2611211251039198-abcdev-app-narrows-to-the-documentation.md) | abcdev.app narrows to the documentation without forwarding the record's old addresses | accepted | 2026-11-21 |
| [adr-2611241456284353](2611241456284353-the-check-of-the-merged-result-runs.md) | The check of the merged result runs every declared check for every change, and no earlier result stands in for it | accepted | 2026-11-24 |
| [adr-2611241456294452](2611241456294452-an-independent-checker-is-optional-its.md) | An independent checker is optional: its verdict is reported, never required and never waited for | accepted | 2026-11-24 |
| [adr-2611251746361324](2611251746361324-one-drive-may-run-many-drains-bounded-by.md) | One drive may run many drains, bounded by its end time and an optional cap, and never extends its own bound | proposed | 2026-11-25 |
| [adr-2611251746369732](2611251746369732-a-machine-is-published-on-the-shared.md) | A machine is published on the shared remote only as a chosen label, a state word, times and counts | proposed | 2026-11-25 |
| [adr-2611251806496719](2611251806496719-the-spot-check-s-store-branch-is-pushed.md) | The spot-check's store branch is pushed without a preflight receipt | accepted | 2026-11-25 |
| [adr-2611251808065076](2611251808065076-abcd-asks-for-its-newest-release-on-a.md) | abcd asks for its newest release on a standing yes | accepted | 2026-11-25 |
| [adr-2611262044127943](2611262044127943-the-project-s-committed-facilitator-mode.md) | The project's committed facilitator mode decides, then the person's global setting, and nothing else | accepted | 2026-11-26 |
| [adr-2612041634092661](2612041634092661-a-declared-release-schedule-may-start-a.md) | A declared release schedule may start a cut unattended | proposed | 2026-12-04 |
| [adr-2612081302311943](2612081302311943-a-provider-block-names-its-api-kind-and.md) | A provider block names its API kind, and every kind is held to the allowlist, the machine layer and the pinned address, sending the key only in its own header | accepted | 2026-12-08 |
| [adr-2612081326465073](2612081326465073-a-harness-whose-repository.md) | A harness whose repository customizations cannot be switched off launches only from a tree with no executable customization roots, under a guard hook that fails to a strict policy | accepted | 2026-12-08 |
| [adr-2612090323109607](2612090323109607-every-supported-host-carries-every-entry.md) | Every supported host carries every entry of abcd's plugin surface, checked on every change | proposed | 2026-12-09 |
| [adr-2612092147248131](2612092147248131-a-request-to-release-a-hold-asks-and.md) | A request to release a hold asks and never takes | proposed | 2026-12-09 |
| [adr-2612100728170293](2612100728170293-only-the-person-s-own-configuration.md) | Only the person's own configuration layer may make a route spend money | accepted | 2026-12-10 |
| [adr-2612100728177286](2612100728177286-every-runner-abcd-starts-meets-a.md) | Every runner abcd starts meets a fail-closed guard, or gets no write access to a lane | accepted | 2026-12-10 |
| [adr-2612111049468239](2612111049468239-only-the-person-may-let-a-critical.md) | Only the person may let a critical security finding past a release cut | proposed | 2026-12-11 |
| [adr-2612161234535631](2612161234535631-a-change-cannot-alter-the-agent-role.md) | A change cannot alter the agent role that judges it, and an assurance role keeps a floor | proposed | 2026-12-16 |
| [adr-2612162248157957](2612162248157957-the-dependency-bot-authors-its-own-bumps.md) | The dependency bot authors its own bumps inside the declared bound (supersedes adr-2609292116133348) | accepted | 2026-12-16 |
| [adr-2612181424594452](2612181424594452-only-abcd-s-review-roles-issue-the.md) | Only abcd's review roles issue the verdict the landing gates read | proposed | 2026-12-18 |
| [adr-2612231300046742](2612231300046742-only-a-traced-review-lets-a-change-merge.md) | Only a traced review lets a change merge with nobody present | proposed | 2026-12-23 |
| [adr-2612241036388772](2612241036388772-dependabot-authors-its-own-bumps-in.md) | Dependabot authors its own bumps in every repository abcd manages | accepted | 2026-12-24 |
| [adr-2612241302351648](2612241302351648-a-model-that-has-read-an-outsider-s-text.md) | A model that has read an outsider's text holds no login, no private record and no outward words | accepted | 2026-12-24 |
| [adr-2612261026289922](2612261026289922-a-role-at-a-pay-per-use-spending-limit.md) | A role at a pay-per-use spending limit carries on in the person's own session | proposed | 2026-12-26 |
| [adr-2612261029461163](2612261029461163-reviews-of-the-parts-admit-a-merged-head.md) | Reviews of the parts admit a merged head when the merge wrote no file of its own | accepted | 2026-12-26 |
| [adr-2612261157312670](2612261157312670-a-connected-review-may-send-a-change-s.md) | A connected review may send a change's files to a provider with a key | accepted | 2026-12-26 |
| [adr-2612300139537956](2612300139537956-a-fenced-session-asks-and-abcd-outside.md) | A fenced session asks, and abcd outside it starts, pushes and lands | proposed | 2026-12-30 |
| [adr-2612301145285541](2612301145285541-abcd-manages-the-tailscale-share-of-a.md) | abcd manages the Tailscale share of a local live session itself | proposed | 2026-12-30 |
| [adr-2612311222136255](2612311222136255-a-test-an-agent-wrote-runs-only-through.md) | A test the feature's writer wrote runs only through the sandbox seam | proposed | 2026-12-31 |
<!-- /index -->
