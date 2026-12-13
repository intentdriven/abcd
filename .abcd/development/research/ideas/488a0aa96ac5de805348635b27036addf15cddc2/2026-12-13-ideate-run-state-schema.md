# Ideate verdict — run-state-schema

**Verdict: reframed.** Recorded on 2026-12-13 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

Design and implement a standardised RUN.md or similar document where the agent orchestration holds its tasks, as well as individual worktrees, agents and so on: it unifies hand-rolled versions of NEXT.md, RUN.md and the like in a structured, standardised way so that no run forgets anything, while keeping only pointers to local or committed files for the agent to read; ideally those files can be committed publicly to document progress, possibly only as a SHA or another form that makes them unreadable yet auditable, for example pointing to local documents that are backed up.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| Long-running coding agents lose state across context resets, and a progress file read at session start together with git history is a recognised remedy. | https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents | verified |
| A2A defines tasks with status, artifacts and history but no worktrees or handover. | https://a2a-protocol.org/latest/specification/ | verified |
| MCP Tasks are experimental, per-request state with a TTL, not a run record. | https://modelcontextprotocol.io/specification/2025-11-25/basic/utilities/tasks | verified |
| AGENTS.md is free-form Markdown with no required fields and no run-state or handover concept. | https://agents.md/ | verified |
| OpenTelemetry GenAI agent spans are telemetry at Development stability, carrying no task list, worktree or handover. | https://github.com/open-telemetry/semantic-conventions-genai/blob/main/docs/gen-ai/gen-ai-agent-spans.md | verified |
| LangGraph checkpoints are a documented, cross-tool standard for run state. | https://docs.langchain.com/oss/python/langgraph/persistence | unverifiable |
| A hash commitment binds but hides only with fresh randomness; an unsalted digest of guessable content does not hide it. | https://crypto.stanford.edu/cs355/23sp/lec3.pdf | verified |
| Certificate Transparency logs hashes of private artefacts. | https://www.rfc-editor.org/rfc/rfc9162.html | falsified |
| Sigstore Rekor's hashedrekord logs a digest and signature in place of the full artefact, in an auditable append-only log. | https://github.com/sigstore/rekor/blob/main/types.md | verified |
| Git's object hash is hardened SHA-1 by default, and the SHA-256 object format is optional and not interoperable. | https://git-scm.com/docs/hash-function-transition | verified |
| References rot at a measured rate: over 70% of URLs in law journals no longer lead to the cited material. | https://hls.harvard.edu/bibliography/perma-scoping-and-addressing-the-problem-of-link-and-reference-rot-in-legal-citations | verified |
| Local file-path pointers rot at a measured rate. | https://www.pewresearch.org/data-labs/2024/05/17/when-online-content-disappears/ | unverifiable |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| iss-2609211105021406 | covered | In part: a run manifest as data (lanes, worktrees, roles, gates, handover fields); parked on ruling H. |
| iss-2609240648533996 | covered | In part: a handover block written from run state, resumable alone; same ruling. |
| iss-2610121528179959 | covered | In part: a declared handover store, one file per session, derived index, writer verb; local. |
| iss-2610130501353955 | covered | In part: abcd writes the cross-session handover index. |
| iss-2610090747102654 | contradicted | NEXT.md has no writer or freshness check; its remedy says never committed, against the public half. |
| iss-2610090643232149 | covered | Append-only handover, never overwritten unread. |
| iss-2611262026544035 | covered | A handover holds only what the work needs, never private details. The SCRATCH and LIFEBOAT bundled rules, which keep runtime artefacts local, sit nearest this record. |
| itd-2610170638184486 | covered | In part: the per-working-copy checklist, pointer-style references, re-injected after compaction. |
| itd-2610222029228127 | covered | In part: private shared and optional public checklist copies behind the embargo check. |
| itd-2609201916151817 | covered | In part: implement's local run state and per-run record. |
| itd-2611141610197753 | covered | In part: the drive's local state. |
| itd-2609151838312703 | covered | In part: public fixed-form status branches, the shipped public progress carrier. |
| itd-2610290858096130 | covered | In part: a hashed, redacted bundle with a generated manifest, for moving work between accounts. |
| itd-2609251624540864 | covered | In principle: private input recorded only as shape, size and digest. |
| dcn-2612041843304246 | covered | Precedent: a committed record names a private lab by id, never by path or content. |
| itd-16 | covered | In part: a tamper-evident hash-chain audit, not run-scoped. |
| adr-30 | contradicted | Run trivia lives in local handover notes. |
| dcn-2607100000000005 | contradicted | Hand-written status claims are banned from the committed work tier; a committed generated file was rejected as its own drift problem. |
| itd-2610112239022766 | contradicted | Embargoed advisories stay off the public record; public pointer names, counts and timing could reveal one. |

### Searches

| Terms | Places | Count |
|---|---|---|
| RUN.md | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 7 |
| NEXT.md | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 41 |
| handover; hand-off; handoff | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 138 |
| run state; run-state; run record | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 242 |
| checklist | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 139 |
| progress file | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 5 |
| run manifest; run-manifest | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 8 |
| commitment | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 55 |
| private notes; private-notes | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 6 |
| status-free | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 3 |
| hash; digest; sha; near private or local or unpublished | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 18 |
| audit trail | .abcd/development/; .abcd/work/; commands/; AGENTS.md | 21 |

## Leg 3 — Adversarial review

Conducted fresh-context and off-policy by an evaluator that did not carry
out the research and received the idea as an artefact of unknown
authorship — the evaluator-outside-the-loop principle applied to ideas.
Each reviewer's attempts, verdict and sources are kept under its own label.

Current state: ignored. The reviewers judged the idea as an ambition for
the product this repository builds: a gap between the idea and what the
product ships today was out of scope as a kill, and reads as what the idea
implies building.

### Reviewer reviewer-a — reframed

- **survived** — The need is not real.
- **fatal** — One document fuses a declared manifest, machine-written live state and append-only per-session handover, which have different writers and lifetimes; one shared file with concurrent writers breaks checkout isolation.
- **partial** — So that no run forgets anything is unfalsifiable, and a pointer to a moved or deleted file is itself a forgotten thing.
- **partial** — A hand-kept status file is banned and a committed generated one was rejected (dcn-2607100000000005, adr-30).
- **fatal** — A public hash documents nothing about progress, leaks guessable content unsalted, and its names, counts and timing can reveal embargoed work.
- **partial** — Hosts and protocols will absorb the task half.
- **partial** — Without a supersession map it is another state store beside the checklist, implement, the drive and the handover issues.
- **partial** — Storing worktrees, agents and PRs duplicates git and the ledger, and kept copies drift.

What the idea implies building:

- A run-manifest schema as data, settling ruling H (iss-2609211105021406, iss-2609240648533996).
- A handover writer verb and a session-start reader with a freshness check.
- A pointer type carrying path class, digest and a liveness check, refusing private paths.
- A derived, uncommitted run view joining checklist, implement, drive and handover state.
- A salted-commitment announcement kind behind the embargo check, with salt custody tied to backup.
- A supersession map naming which existing stores fold into the schema.

Sources consulted: iss-2609211105021406, iss-2610121528179959, iss-2610090747102654, itd-2610170638184486, itd-2610222029228127, itd-2609151838312703, dcn-2607100000000005, dcn-2612041843304246, adr-30.

### Reviewer reviewer-b — reframed

- **partial** — The need is met piecewise by records with remedies; only the join is unowned, and completeness cannot be guaranteed by a document.
- **fatal** — A public digest of a private file gives an auditor nothing checkable: no truth, completeness or compliance, and no way to demand an opening.
- **partial** — Public pointers to local files dangle by construction and paths are forbidden in committed records (dcn-2612041843304246); local pointers with a resolve check are sound.
- **fatal** — A committed progress document overturns four standing records without naming them.
- **partial** — It duplicates the run manifest, handover store and checklist, adding a fourth source of truth.
- **fatal** — The wording hides two or three products with different readers, lifetimes and threat models.
- **partial** — Plans, run state and handovers have different lifecycles; one hand-edited file invites the unread overwrite already captured.
- **survived** — A host or standard ships this first.

What the idea implies building:

- Ruling H settled: one schema across manifest, handover store and checklist.
- A writer verb deriving the file from git and the ledger, append-only for the handover part.
- A pointer resolver with freshness and dangling checks at session start and PreCompact.
- A home in the machine store that survives worktree removal.
- A lint refusing absolute paths and private details in any field.
- Only if separately justified: a salted-commitment publisher and verifier behind the embargo check.

Sources consulted: iss-2609211105021406, iss-2610121528179959, iss-2610090747102654, itd-2610170638184486, itd-2610222029228127, itd-2609151838312703, itd-2610290858096130, dcn-2612041843304246, dcn-2607100000000005, itd-16, https://crypto.stanford.edu/cs355/23sp/lec3.pdf.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **One hand-edited RUN.md per run holding tasks, worktrees, agents and handover together.** — Concurrent writers on one file break checkout isolation and repeat the captured unread-overwrite failure; plans, live state and handovers have different lifecycles.
- **Commit the run document publicly with unsalted SHA-256 pointers to private files.** — An unsalted digest leaks guessable content, a salted one proves nothing to a public reader, and names, counts and timing can reveal embargoed work; it also overturns dcn-2607100000000005 and adr-30.
- **Adopt an outward standard (A2A tasks, MCP Tasks, AGENTS.md) as the run-state format.** — None covers tasks, worktrees and handover together; MCP Tasks are experimental and per request, AGENTS.md is free-form.

## The reframing

One run-state schema, not one file: a declared run manifest, per-working-copy live state and per-session append-only handover entries, each written by a verb into the local tier or the machine store (keyed on the root commit, so it survives worktree removal), never hand-edited and never committed. A derived run view joins them on demand, reading worktrees, branches and PRs from git and the ledger rather than storing them; every entry points by record id or store-relative handle with a digest, and a session-start and post-compaction check names any pointer that no longer resolves. It is delivered by settling ruling H, with a map naming which existing stores (checklist, implement run state, drive state, handover notes) fold into it. Public progress stays with the fixed-form status announcements; a salted digest of a run's closing state is a separate, later question, admitted only once a named auditor, the claim it checks and the opening procedure are stated, and never for embargoed work.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
