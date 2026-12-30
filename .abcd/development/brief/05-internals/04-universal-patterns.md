# Universal Patterns

All abcd commands share these patterns. Implement once in shared helpers, not per-command.

## 1. Transparent prompts

Every `AskUserQuestion` (or equivalent harness call) shows:

1. **Current state** ("Current: private")
2. **Consequence of each option** ("Switching to public removes the `.abcd/` namespace (design record, native spec store, memory) from tracking")
3. **The question + how to change later** ("Keep private? — change later by re-running `abcd ahoy install --visibility public`")

No silent defaults. No surprises.

Setup meets the three in two steps
([adr-2610241101463288](../../decisions/adrs/2610241101463288-setup-asks-short-questions-and-lists-its.md)):
its plan screen accounts for every change and every default before anything
is written, stating them as counts whose answer `?` lists each one, each
default with where to change it, and each of its questions is one line whose
answer `?` shows all three before asking again.

Every question also has one layout (itd-2610030810350727, itd-201;
spc-2610030944505997), and abcd's question check in `abcd guard hook` refuses
an abcd question that breaks it, naming the part, the value, and the limit. The
rows limit is the exception: a question too tall for the narrow window is
shown, and the agent is told afterwards to keep the next one within it. The
`abcd:question-drafter` agent, abcd's question writer, writes a question to
these rules and checks every draft with `abcd guard question` until it is
clean:

- **The header is abcd's number** for the question (`Q1`, `Q1a` for a part,
  `Q2/5` with the interview's total); the agent sets the mode to the person it
  is for before the question is written, so the check reads that person. The older form with a role word first ("Product
  Q2") is still read, and the Terminal-drawn interviews keep it.
- **The thing being decided comes first**, quoted in full in paragraphs and
  lists, never referred to; then the `Now:` and `Change later:` lines, which
  carry items 1 and 3 above into every question, each saying "not
  applicable" where it does not apply; then the one plain question, last.
- **The options widen rather than recommend.** Each label is a few words and
  each description says what choosing it means, with its gain and cost (item 2
  above); the last option is the decide-later answer; none is marked, styled,
  or ordered as recommended. No option carries a side preview: the host hides
  every description while a preview shows and cuts the preview to the rows it
  has, so the check refuses one.
- **One question fits the narrow window.** Parts of one thing are asked as
  tabs; a question whose answer depends on another is asked alone, after it.

The limits themselves (the chip's width, the options per question, the words
per label, the sentences per description, the rows at the narrow window's
width) are stated once, in `question.Default` in `internal/core/question`, and
nowhere else in this brief: read them in the generated asking-rules block of
`commands/intent.md`, which `cmd/asking-sync` renders from that value, or in
`abcd rules GRILL`, whose domain is generated from the same call. A limit
changed there changes the check, the rule text, and the page together.

## 2. Host-delegated by default, oracle adapters opt-in

Every step that needs a model follows this pattern:

```
host-delegated (abcd hands a prompt to the host's subagent dispatch)
    └─ or, when an operator wires one → an oracle adapter (native | CLI | API | MCP)
```

abcd's core does the deterministic work and hands a **prompt** to the host's subagent dispatch; the host owns model choice, credentials, and execution, and abcd consumes the structured result. No model plumbing is required by default (adr-25). Concrete oracle backends — native, CLI, API, MCP — are opt-in adapters behind the same seam, selected when an operator wants abcd to reach a model directly.

Examples:
- **Oracle seam** (lifeboat-reviewer, press-release-composer, intent-auditor): host-delegated by default. The two lifeboat agents stay on the host: abcd builds no request carrying the packed lifeboat, so a provider route for either is refused. `intent-auditor` may be pointed at a provider with `oracle.roles.intent-auditor`, one whose block names no key (ruling DR5, [`02-adapters.md`](02-adapters.md)), and that route serves its consistency pass alone: no provider is sent the audit of one intent, whose request does not carry the delivered code.
- **Code-rescuer** *(design target, [`01-agents.md`](01-agents.md))*: would select files natively from a spec's git window, refined by a codemap adapter when one is wired.
- **Scoped + broad reviewers** (adr-25 adapter guidance): when an operator wires two oracle adapters for a high-stakes review, a **scoped** reviewer (seeing only a selection) and a **broad** reviewer (reasoning over the whole repo) have complementary blind spots and are trusted **asymmetrically** — the scoped verdict gates, the broad reviewer is mined for findings, and the review-fix loop declares its stopping rule up front. Guidance the adapter layer offers, never a cascade the core imposes.
- Future agents follow the same pattern by default.

## 3. Native by default, peer interop over conventions and MCP

abcd runs fully on its own native code with no peer installed. When a peer tool is present — the companion harness above all — abcd interoperates with it as a **peer over shared conventions**, and over MCP once abcd has its MCP front door (a design target), never a code dependency in either direction (adr-24). Interoperation is a capability, never a prerequisite.

```
native default (abcd's own core)
    └─ when a peer is present → interoperate over conventions (shared on-disk shapes) + MCP (design target)
```

- **Conventions** are the ground-level contract: shared on-disk markdown shapes — the `ccpm` spec/task layout (adr-26) — that either tool reads and writes without linking to the other.
- **MCP** *(design target)* is the intended runtime contract: once abcd has its MCP front door ([`../06-delivery/01-build-sequence.md`](../06-delivery/01-build-sequence.md) marks it a design target, and `internal/surface/` holds no MCP front door: its one MCP server, `guard approve`, only answers the permission prompts of an agent the claude runner starts), abcd and the companion harness will interoperate as two independent MCP servers, each a front door over its own core (adr-23). Today abcd and a peer interoperate over shared on-disk conventions only.
- **Spec/task creation**: `/abcd:intent plan <itd-N>` scaffolds the bidirectionally-linked spec in the native minimal spec store (adr-26); the canonical create `/abcd:intent "<text>"` only writes a draft. When the companion harness's `ccpm` is wired as the deeper backend, the same on-disk shape is read and written at the convention level.
- **Future**: any abcd capability with a strong peer counterpart interoperates at the convention/MCP boundary, never by importing or vendoring it.

## 4. JSON internal, MD render

Inter-agent data is JSON for fourteen of the eighteen agents; the implement loop's two reviewers return prose read by its one `### Verdict` heading, the docs-currency reviewer a table and the SOTA researcher a ranked list ([`01-agents.md`](01-agents.md)). Markdown is a render step at the end of each pass.

- Each JSON artefact is validated by a strict Go decoder in the core package that owns it (shared checks in `internal/core/jsonstrict`, the record families in `internal/core/issueschema`); no JSON Schema file exists
- Each package renders its own markdown from that JSON, deterministically; there is no shared render package
- Easier to validate, agents are unit-testable against schemas
- Re-rendering with different templates is cheap

## 5. Reports as JSON + MD pairs

**A design target: no shipped verb writes such a pair yet.** Every command emits `<command>-report.json` (full structured detail) and `<command>-report.md` (human skim summary, rendered from JSON). Both stored in `.abcd/.work.local/logs/<command>/<timestamp>/`.

What ships today is narrower. Most verbs write no report at all: `lint` and its targets, `--version`, `rules`, bare `banlist` and bare `spec` write nothing, and `capture`, `intent`, `spec close`, `identity` and `guard` write their records or state, and `banlist add`, `remove` and `migrate` the banned-names layers, but no report; `abcd lint` in particular is documented as performing zero writes. Where run output exists it lands in the local ephemeral tier under `.abcd/.work.local/logs/<area>/<run>/`, which is the shape the pattern generalises.

## 6. `.abcd/.work.local/logs/` layout

**Also a design target, and one already relocated once.** The tree below is what the tier is designed to hold rather than what a checkout holds today. Its root was once `.abcd/logbook/`; a 2026-07-12 adjudication moved run output to the local ephemeral tier and retired that name, which must not be re-minted and is held retired by an armed detector (iss-73, [`02-constraints/04-naming.md`](../02-constraints/04-naming.md)). What the tier actually holds today is narrower and differently shaped: the memory lint's run output at `logs/memory/`, launch's pre-flight report at `logs/launch/<instant>/preflight.{json,md}`, the issue-drift report at `logs/audit/issue-drift-<ts>/report.json`, `abcd land review`'s record of a call that went out and drew no usable answer at `logs/land-review/<instant>-<provider>-<head>.md` in the main checkout, the drain drive's log and state (`logs/drain-drive-<ts>.log`, `logs/drive-state.json`), and the scan and audit-history directories the privacy scanner skips over.

```
.abcd/.work.local/logs/
├── ahoy/<timestamp>/
│   ├── ahoy-report.json
│   ├── ahoy-report.md
│   └── prompts.json              # what was asked, what was answered
├── disembark/<timestamp>/
│   ├── disembark-report.{json,md}
│   ├── _state.json               # forensic checkpoint state (no resume; for post-mortem only)
│   ├── progress.log              # streaming progress (tail -f friendly)
│   └── agents/<agent>/<run>.{json,md}
├── embark/<timestamp>/
│   └── embark-report.{json,md}
├── launch/<timestamp>/
│   ├── launch-report.{json,md}
│   └── preflight.{json,md}       # PII/secret scan output
├── intent/<timestamp>/
│   └── intent-report.{json,md}   # one per /abcd:intent invocation
├── capture/<timestamp>/
│   └── capture-report.{json,md}  # one per /abcd:capture invocation (per itd-4)
├── grill/<utc-ts>-<intent-id>/   # one per /abcd:intent grill session (per itd-27)
│   └── grill-report.{json,md}    # glossary terms are written inline to terminology/, not batched here
├── audit/<sub-tier>-<ts>/        # review/audit reports across five sub-tiers land here
│   └── report.{json,md}          # sub-tier ∈ {review, spec-mg, shape, chain, lifeboat}:
│                                 #   audit/review-<ts>/      (Role 1 itd-1 pass / /abcd:intent audit,        itd-1)
│                                 #   audit/spec-mg-<ts>/     (Role 1 MG004 pass / itd-37 boilerplate receipt, itd-37)
│                                 #   (Role 2, /abcd:intent consistency, itd-48, files its report on the
│                                 #   reviews shelf, .abcd/work/reviews/<date>-consistency[-<itd-N>]/, not here)
│                                 #   audit/shape-<ts>/       (Role 3 / /abcd:intent shape,         itd-34, design target)
│                                 #   audit/chain-<ts>/       (default app of /abcd:audit chain,    itd-16, a draft)
│                                 #   audit/lifeboat-<ts>/    (sibling app of /abcd:audit lifeboat, itd-35, a draft)
│                                 # Directory name (audit/) reflects "this is the on-disk audit trail"
│                                 # regardless of which verb produced it; sub-tier prefix names the verb.
│                                 # `audit` and `consistency` (each with its `ingest` child) are the
│                                 # registered audit sub-verbs of /abcd:intent (adr-40); `shape` is a designed
│                                 # sub-verb of it, and `chain` and `lifeboat` of the /abcd:audit
│                                 # umbrella, none of the three registered on the shipped surface.
│                                 # Bare /abcd:intent is status+help only; /abcd:audit is reserved
│                                 # for itd-16 and registered nowhere.
├── sota-audits/<date>.{json,md}  # periodic prompt SOTA audit findings (option D)
└── phase/<phase-id>/             # history: validation outputs per retired phase (Phase 0 study, Phase 1 acceptance); no verb writes it
    └── <test-name>.{json,md}
```

**Note: `.abcd/.work.local/logs/` is for reports only.** Multi-agent claims are reservations on the shared remote (`abcd reserve`, itd-2609091034175565, which superseded itd-33), never a directory under `.abcd/`. Only the designed `shape` verb's lock is drawn at `.abcd/coordination/shape.lock`, its own directory under `.abcd/` rather than a subdirectory of the log tier; see `04-surfaces/05-intent.md § 7` for that lock-path contract.

**Later additions to `.abcd/.work.local/logs/`** (appear when their parent intent ships):
- `dredge/<timestamp>/` — cross-corpus synthesis output (itd-25)
- `frontier/<timestamp>/` — per-run frontier-mapping events (Frontier Awareness; idea-4)
- No `doc-fidelity/` directory: the doc-fidelity gate has shipped (itd-60, spc-2609020903498198) and keeps its saved docs review beside the log tier rather than in it, at `.abcd/.work.local/doc-fidelity/<commit>/doc-fidelity.json`, keyed by the reviewed commit rather than a timestamp; the edits it drafts are flagged in `.abcd/work/brief-review-flags.json`.

**Forward-source provenance marker (planned — the itd-61/spc-75 dedup contract).** Under **draft intent itd-61** (`intents/drafts/`; specs spc-74/spc-75, not yet in the live store), a brief delta drafted to repair forward drift is designed to carry a **paired** HTML-comment stamp so the covered region is unambiguous; the shipped doc-fidelity gate (itd-60) applies the edits it drafts with no such stamp:

```
<!-- abcd:forward-doc-sync:begin origin=itd-60 spec=spc-N input_fingerprint=<hex> consumed_receipts_sha=<hex> -->
...the drafted delta lines...
<!-- abcd:forward-doc-sync:end -->
```

The pairing is load-bearing: a single self-closing comment cannot delimit a multi-line block, so itd-61/spc-75's derivation dedup needs a **matched** begin/end pair to exclude exactly the freshly-stamped lines and nothing else. `consumed_receipts_sha` is the sha256 over the sorted per-receipt **stable trust-and-reality digests** — the same `{spec_id, parse_error, rollup_agreement, criteria:[{criterion, verdict, detail_key}]}` digest the report's `input_fingerprint` uses (deterministic trust+reality fields only; no LLM-authored `detail` *value*, no timestamp). So the marker is reproducible across reviewer re-runs, does not churn on a forensic-prose rewording, but **does** change when a trust field changes. The grammar pins `origin=itd-60` and requires full lowercase sha256 widths (a short or foreign-origin marker is not valid coverage). **spc-75 will fail closed on any unmatched or legacy single-line marker.** No package owns the grammar yet: the doc-fidelity package (`internal/core/docfidelity`) ships with the gate and carries no stamping. The design gives the grammar to it under spc-74.3, for the CI gate, the pre-commit advisory wrapper, and the spec-close preflight to reference rather than re-implement.

**No sibling additions under `.abcd/` are planned for coordination state.** itd-33's multi-agent coordination append-log (`.abcd/coordination/audit/`) and its local `active-work.json` are superseded by reservations on the shared remote (itd-2609091034175565), which keep nothing under `.abcd/`.

The log tier sits in `.abcd/.work.local/`, which is gitignored whatever the visibility ([`03-configuration.md § 1`](03-configuration.md#1-visibility-driven-gitignore-policy)): a private repository ignores that tier alone and a public one all of `.abcd/`, so no run report is ever committed. Sensitivity is handled at launch time: the launch payload manifest ([`../04-surfaces/04-launch.md § 2`](../04-surfaces/04-launch.md#2-curated-release-artefact-default-deny)) excludes the entire `.abcd/` namespace from what ships publicly.

**The log tier vs `voyage/`:** `.work.local/logs/<command>/<timestamp>/` holds *per-run* command output (reports, prompts asked, forensic checkpoint state — abcd ships no resume sub-verb, so checkpoints are post-mortem only) — ephemeral relative to a single invocation. `~/.abcd.noindex/voyage/<source-root-sha>/` (operator level, per adr-35; see [`../04-surfaces/03-embark.md § 7`](../04-surfaces/03-embark.md#7-voyage-layout--embarkdisembark-provenance-and-history)) holds *cross-run* disembark history, `disembark/history.jsonl`, one line per pack, that the project carries forward; embark writes nothing there. Neither is committed: the log tier is in the gitignored local tier, and the voyage record is in the operator's home, outside every repository; they answer different questions ("what happened in this run?" vs "what is the lifeboat history of this repo?").

**The tier is read only as the checkout's own.** The state abcd keeps in `.abcd/.work.local/` (the run, drain and series state with the lanes' receipts and returns, the preflight, review and doc-fidelity receipts, the copy key and reservation notes, what the status branches' reading kept and the fetch stamps, the mode and its question marker, a repository's interview records, parked reading and scribe runs, the embargo store's state and drafts, and the private banlist layer) is read through one guard, `internal/localtier`, which asks git first and refuses a file git tracks: a file a commit carries was written by whoever made the commit, not by this checkout, so it is never read as this checkout's state. What git tracks is judged by the file it names, not by its spelling, so an entry that a case-folding filesystem opens as the file being read or a directory above it, or a link or submodule standing in for the tier or for `.abcd`, is refused as surely as the file's own name; an entry elsewhere in the tier leaves a read it supplies nothing to alone. A tree git cannot answer for is refused the same way, never read as nothing tracked. The refusal names the file and says to untrack it with `git rm --cached`. The pre-push hook's receipt check counts no receipt in a tier git tracks anything in, by any spelling that opens it, and record-lint's `local_tier_untracked` rule refuses the change that would track a file there.

## 7. Vendor-agnostic adapters with environment branching

This is the core internals story. **Every capability abcd could take from an external tool is instead a seam over the Go core: an interface, a native default, and an optional external plug-in.** No external tool is a hard dependency (adr-22); abcd runs fully with none installed, and a present tool is an upgrade the seam keeps cheap — never a floor abcd stands on. Each dropped hard dependency maps to exactly one seam:

| Seam (`internal/adapter/<seam>`) | Native default | Optional external plug-in(s) |
|---|---|---|
| **oracle** | host-delegated LLM (adr-25) | native / CLI / API / MCP oracle backends (RepoPrompt, codex, …) |
| **history** | native local redacted transcript store (adr-29) | specstory capture source |
| **spec** | native minimal spec/task store (adr-26) | the companion harness `ccpm` over conventions (adr-24) |
| **run** | thin native Go loop (adr-27) | Claude Workflows, the companion harness's agent loop |
| **scanner** | native secret/PII scan | gitleaks, Presidio, TruffleHog, … |

Each seam is a Go interface in `internal/adapter/<seam>` with a native implementation that ships in the binary; concrete external backends live behind the same interface, opted into per use. Consumers in `internal/core` depend on the **interface**, never on a vendor — they consume "an oracle", "a transcript store", "a spec store", not "RepoPrompt" or "specstory". Adding a backend = implement the interface and register it in a registry (the design target `internal/registry`, which does not exist yet); no edits to consumers. Of the five, only `scanner` is a directory under `internal/adapter/` in the tree; `oracle`, `history`, `spec` and `run` are design targets, each introduced by the intent that first consumes it, and today their native paths live in `internal/core` (`oracle`, `history`, `spec`, `implement`). `internal/adapter/` also holds adapters that are not capability seams: `gitleaks`, `hosting`, `modelapi`, `openaiapi`, `repoprompt`, `tailscale` and `vertexai`. [`internal/README.md`](../../../../internal/README.md) § Planned seams is the gated list.

**Backend resolution: the native default, opt-in routes.**

- No `<seam>.backend` key selects a backend: install records `oracle.backend` and nothing reads it ([`01-agents.md`](01-agents.md)). The **default is the seam's native path**: host-delegated for the `oracle` seam (adr-25), the native store/loop/scan for `history` / `spec` / `run` / `scanner`.
- The default requires no external tool: abcd works out of the box with no backend wired.
- A route is opted into where it is used: `oracle.roles.<agent>` sends an agent to a provider, `roles.<role>.runner` a role to a runner, `oracle.review` a build lane's reviews to RepoPrompt, and `.abcd/config/gitleaks.json` adds gitleaks to the native scan.
- A failing backend is handled per seam: a review RepoPrompt does not return goes back to the host with a fallback receipt, while a configured gitleaks that is not installed fails launch closed rather than degrading (capture, history and memory record the gap and go on).

**Why the seam, not vendor coupling:** the vendor layer is implementation detail behind the interface, so every front door (adr-23) inherits whichever backend is configured, and no vendor's absence disables abcd. A second backend for a seam is additive — implement the interface, register it — and never touches the consumers (`review-collator`, `principle-distiller`, etc.).

## 8. Artefact-lifecycle taxonomy

abcd produces three classes of durable artefact, each with distinct curation rules. **A design target: each artefact namespace's parent README is to declare its lifecycle class, and a lint is to block curation that disagrees with it.** Neither exists as a general rule: no lint rule reads a declared class, and `06-lint.md` reserves no code for one. The nearest is the reviews shelf, whose README states it append-only and whose `RD002` gate refuses an edit to a written review.

**Three classes, three behaviours:**

| Class | Behaviour | Examples |
|---|---|---|
| **Regenerable** | Overwritten in place; regenerated from authoritative inputs on next run. Single canonical version at any time; history preserved separately if at all. | the lifeboat at `<dest>` (latest disembark snapshot only, out-of-tree per adr-35), `~/.abcd.noindex/voyage/<source-root-sha>/` cards, sota-audit findings, intent-fidelity audit reports |
| **Append-only** | Never modified after creation; new entries accrete; old entries preserved verbatim. | `.abcd/.work.local/logs/<command>/<timestamp>/` per-run reports, `~/.abcd.noindex/voyage/<source-root-sha>/disembark/history.jsonl` |
| **Compounding-curated** | Accumulates across sessions/runs; pages added, modified, contradicted, deprecated by curator. Carries provenance per entry; lint surfaces drift between curated form and source-of-truth. | `.abcd/memory/` (multi-upstream knowledge substrate per itd-36), `.abcd/work/` (shared working record — CONTEXT.md, the `.abcd/work/decisions/` folder, the `.abcd/work/issues/` ledger), the brief itself |

**Why the taxonomy is load-bearing:** without it, "regenerable" and "compounding" get conflated, the curator agent (e.g., `principle-distiller` post-itd-36) loses its contract with consumers, and a pattern like itd-36's memory-unification looks like ceremony when it's actually a different lifecycle class than the lifeboat. Naming the three classes lets each artefact namespace declare its rules explicitly and lets cross-document fidelity audit (Role 2) catch drift.

**Recomputation discipline for regenerable artefacts.** Regenerable artefacts use **full-crawl-on-demand** recomputation, not incremental delta-application. Three failure modes that justify the discipline:

1. **Drift-without-detection.** Delta-application accumulates small bookkeeping errors silently; full crawl is stateless and idempotent.
2. **Schema fragility.** Schema bumps require re-interpreting every past delta; full crawl re-parses with the current schema each run, no museum of past schemas.
3. **False O(1).** Deltas that reference cross-cutting state ("this spec newly depends on spec-N's output") read back into the corpus, collapsing the O(1) claim where it matters most.

Cadence for regenerable artefacts: **on-demand + at release boundaries**, NOT every state-change event. The cadence rests on a corpus of 10-30 specs (~4 sub-bullets each), where a full crawl runs in seconds, and is to be re-evaluated past ~50 entries; the corpus now holds hundreds of specs and intents, so that re-evaluation is owed.

**Why compounding-curated is NOT regenerable.** A compounding artefact's value is the curated synthesis across upstream sources — it cannot be reconstructed from sources alone without the curator agent's accumulated decisions (which contradictions to surface, which sources to weight, which entries to deprecate). Regenerable artefacts are stateless functions of inputs; compounding-curated artefacts carry curator state.

