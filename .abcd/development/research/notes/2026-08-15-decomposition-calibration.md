# Decomposition calibration — graded hand-runs of the itd-84 protocol

The calibration corpus for the
[itd-84](../../intents/disciplines/itd-84-intent-decomposition.md) hand-run
decomposition protocol (the four-piece table in the `/abcd:intent` surface
page). Every hand-run appends one graded entry; roughly **50 graded captures**
is the recorded threshold before the automated capture-time validator may be
built, and the grading follows the
[itd-81](../../intents/disciplines/itd-81-judge-calibration.md) recipe: the
initial routing is the prediction, the human-confirmed routing is the label.

## Entry format

Per hand-run, append:

- **Date, proposal** (one line), and the session context.
- **Initial routing table** — part | type | home, plus typed links and any
  reversal flags, exactly as proposed before the human ruled.
- **Confirmed routing** — what the human adopted, with edits marked.
- **Verdict** — FILE-AS-IS / SPLIT / HOLD, and whether the initial verdict
  survived confirmation (the graded outcome).
- **Notes** — over-flags, missed parts, taxonomy ambiguities (feeds the
  open-question on the enum).

## Graded entries

### 2026-07-13 — the auto-merge proposal (founding case, graded retrospectively)

- **Proposal:** a single "`--auto-merge` feature" intent.
- **Initial routing (as filed at the time):** one part | intent | intents/ —
  a monolith.
- **Confirmed routing (from the 2026-07-13 review):** four parts — the
  auto-merge *experience* | intent | intents/; the *trust rule* on what may
  merge unattended | ADR + brief invariant | decisions/adrs/ + brief; the
  additive-vs-editing *stance* | principle | principles/; the eligibility
  *plumbing* | brief | brief.
- **Verdict:** SPLIT. The initial (implicit FILE-AS-IS) routing did **not**
  survive review — the case that motivated itd-84.
- **Notes:** graded from the review record, not a live protocol run; counts
  toward the corpus as the canonical SPLIT exemplar.

### 2026-08-15 — itd-111 planning interview (first live hand-run)

- **Proposal:** itd-111 (staleness detection), an already-filed draft at its
  planning interview — the decomposition ran over the draft before promotion.
- **Initial routing:** five parts — staleness detection + refusal
  (capability | this intent); the network trichotomy (trust rule | ADR +
  brief invariant — flagged as system-binding: "no version-discovery request
  exists anywhere in abcd" outlives the feature); anti-wallpaper micro-prompt
  (capability seed | already extracted to iss-230); vintage-comparison seam
  (plumbing | brief via the spec); platform parity (verification | itd-109
  calibration set, `refines`). One advisory reversal flag: the SessionStart
  staleness notice vs the iss-206 skew-notice retirement (install-experience
  decision 7).
- **Confirmed routing:** adopted unchanged. The reversal flag was ruled a
  **scoped replacement** (`refines`, not `reverses`): steady-state machinery
  stays retired; itd-111 covers the non-steady states.
- **Verdict:** SPLIT (network posture → adr-38 + brief invariant 7),
  proposed and confirmed — the initial verdict survived confirmation.
- **Notes:** no over-flags; the one reversal candidate was genuinely
  ambiguous and worth the human ruling (advisory-only behaved as designed).
  Taxonomy: "trust rule → ADR + brief invariant" fit cleanly; no enum
  ambiguity encountered.

### 2026-08-16 — the multi-harness proposal (hand-run at user confirmation)

- **Proposal:** "make abcd available on further harnesses, as native as
  possible, mapping concepts where the host has them, MCP as the fallback,
  never double-writing per host" — plus a host-tier statement (MCP floor for
  any harness; the current plugin host as the assumed SOTA surface for the
  time being; an open-source harness as the eventual default).
- **Initial routing:** four parts — the host-tier policy incl. the
  default-flip gate (trust/strategy rule | ADR | decisions/adrs/); the shared
  adaptor machinery — host profile seam, ladder semantics, parity suite
  (capability | reworked itd-22, renamed `harness-portability`); the MCP
  front door (capability, the floor | new intent); per-host adoptions incl.
  concept mapping (capability | one intent per host, DEFERRED to explicit
  adoption decisions, nameless until then). Typed links: the 2026-08-15
  decision [dcn-2608150000000005](../../../work/decisions/dcn-2608150000000005-multi-harness-support-is-in-scope.md) `reverses` the out-of-scope annotation on itd-22 (human
  had already confirmed that reversal); adr-39 `refines` that decision;
  itd-22 rework `supersedes` its own prior single-host framing (id kept).
- **Confirmed routing:** adopted structurally unchanged; two content edits at
  confirmation — the reference-host rationale reworded to "assumed SOTA
  surface for the time being", and the routing's own justification prose
  ordered kept OUT of the record.
- **Verdict:** SPLIT, proposed and confirmed — the initial verdict survived.
- **Notes:** the stance piece ("never double-write per host") routed into the
  ADR rather than a standalone principle — it restates one-canonical-primitive
  at the host boundary, so a new principle file would have been a second copy;
  flagged here for the ~50-capture calibration review. Rename executed with a
  retire-the-name ban (`retired-itd-22-slug`).

### 2026-08-16 — itd-114 collision-proof ids (hand-run at capture)

- **Proposal:** abcd mints collision-proof record ids across parallel agents —
  native time+content-hash default, optional GitHub forge backend for capture.
- **Initial routing:** four parts — the collision-proof minting capability
  (capability | intent itd-114); the native-scheme + forge-adapter seam (SOTA
  declaration path-2 | inside the intent's SOTA section); the
  "collision-proof-by-construction, native-default forge-optional" stance
  (stance | embodies existing basics-built-in / adapter-over-native-default /
  prefer-sota principles — no new principle); and the id-FORMAT change
  (architecture decision | a future ADR, only if adopted). One advisory reversal
  flag: a pure time+hash id reverses the human-sequential-readable property of
  today's iss-N.
- **Confirmed routing:** adopted (author-confirmed at capture). No separate
  principle or ADR filed now — both are conditional-on-adoption. Reversal flag
  handled by writing an acceptance criterion that FORBIDS the readability
  regression, leaving the exact scheme (time-sortable / git-style dual id /
  forge number) to the grill.
- **Verdict:** FILE-AS-IS with flags (not SPLIT — nothing separate to file yet).
  Initial verdict survived.
- **Notes:** typed link `refines` iss-80 (the resolved issue whose body deferred
  this exact "SOTA under research" scheme). The reversal flag was the valuable
  part — it forced the readability requirement into the ACs rather than letting
  a hash-only scheme ship. Filed while the peer was concurrently minting iss-N
  in a parallel session: a live instance of the collision class the intent
  addresses (no actual collision — different family).

### 2026-08-16 — itd-115 managed-repo merge policy (hand-run at capture)

- **Proposal:** abcd-managed repos merge PRs without the out-of-sync churn —
  merge queue by default, protocol-level auto-update fallback, strict preserved.
- **Initial routing:** four parts — the merge policy capability (intent
  itd-115); the adopt-merge-queue SOTA + merge_group CI trigger + rung-1 fallback
  (SOTA path-1 declaration | inside the intent); the "strict is the duplicate-id
  gate, never relaxed until ids are collision-proof" trust rule (already recorded
  as iss-172's invariant — RESPECT, do not re-declare); the ruleset/CI-trigger
  wiring (plumbing | itd-92/itd-106 onboarding surface).
- **Confirmed routing:** adopted. The trust-rule part is the interesting one — it
  is ALREADY a recorded invariant (iss-172), so the decomposition's job was to
  route the intent to RESPECT an existing record rather than file a new one. The
  first-pass design (relax strict) would have reversed that invariant; reading
  iss-172 before filing caught it and the design was corrected — the value of the
  decomposition's interdependency pass.
- **Verdict:** FILE-AS-IS with flags. NO reversal flag (the corrected design
  respects iss-172; the rejected relax-strict alternative would have reversed it).
  Initial verdict survived after the correction.
- **Notes:** typed links refines iss-172 / itd-92 / itd-106 / itd-114 (itd-114
  unlocks the future relax-strict option). A clean case of the interdependency
  pass preventing a record-contradicting design.

### 2026-08-16 — itd-119 capture promote (hand-run at planning, process plan intent 1)

- **Proposal:** `abcd capture promote <iss-N>` — an issue graduates into an
  intent without retyping; `promoted_to` stamped in the same invocation (the
  first walkability intent of the process-coherence plan).
- **Initial routing:** four parts — the promote capability (capability | this
  intent); the "capture now, decide later" stance (already embodied in the
  Which-ledger note + `PromotedTo` schema — cite, file nothing); the docs
  corrections (capture.md / 04-naming.md / 04-surfaces | ride the sweep); the
  intent-side reciprocal edge field (spec detail | spec body). Typed link:
  `refines` iss-245 (its `promoted_to` half). No reversal flags.
- **Confirmed routing:** adopted structurally unchanged. Two AC-level edits at
  the walk/grill: the proposal's only-open-issues restriction was struck
  (promotion ruled orthogonal to fix-status — the maintainer's challenge), and
  the seed moved from body-copy to a by-id pointer + first line (SSOT) after
  the maintainer floated the link alternative mid-grill.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived.
- **Notes:** the interesting failure was an *over-restriction*, not an
  over-flag: the proposed AC invented a status gate the schema never implied.
  Grill surfaced a real unimplementability (two-store atomicity) that became
  the mint-first + `--intent` repair contract. Filed as itd-119/spc-24.

### 2026-08-16 — itd-120 resolve provenance (hand-run at planning, process plan intent 2)

- **Proposal:** `abcd capture resolve` writes `resolved_by` via `--intent` /
  `--spec` / `--commit` (the second walkability intent of the
  process-coherence plan).
- **Initial routing:** four parts — the provenance-write capability
  (capability | this intent); validation depth (spec detail | spec body);
  docs (capture.md + issues README | ride the sweep); the two-evidence-
  standards observation (motivation | press-release prose, no new record).
  Typed link: `refines` iss-245 (its `resolved_by` half). No reversal flags.
- **Confirmed routing:** adopted unchanged. Rulings at the walk: provenance
  optional (never defaulted, never demanded); existence-checked ids,
  shape-checked sha; backfill of already-resolved issues ruled OUT of scope.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived.
- **Notes:** clean run; the only near-part was the backfill idea, which the
  grill surfaced and the maintainer scoped out rather than routed. Filed as
  itd-120/spc-25.

### 2026-08-16 — itd-121 record-id dispatch (hand-run at planning, process plan intent 3)

- **Proposal:** `abcd <id>` — dispatch on a record id, report what it is and
  the next move (the third walkability intent of the process-coherence plan).
- **Initial routing:** four parts — the dispatch capability (capability |
  this intent); the next-move mapping (spec detail | spec body, one Go
  table); the bare-vs-id mental model (already recorded in the plan — cite);
  docs (root surface page + 04-surfaces | ride the sweep). Duplicate check
  vs itd-86 (cold reading) and itd-112 (banner): negative. No reversal
  flags; SD001-safe by construction.
- **Confirmed routing:** adopted unchanged. Rulings at the walk: `adr-N`
  joins the dispatch read-only (a scope widening the proposal had left out);
  the next-move mapping gains an anti-drift test asserting every recommended
  verb resolves in the cobra tree.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived.
- **Notes:** the maintainer widened scope (adr-N) where the proposal had
  narrowed to the plan's three families — the second time this session the
  human's edit was toward *less* restriction than proposed. Filed as
  itd-121/spc-26.

### 2026-08-16 — itd-122 sub-verb tables (hand-run at planning, process plan intent 4)

- **Proposal:** sub-verb tables in every `04-surfaces/` file plus an extended
  `surface_coverage` checking each row against registered sub-commands both
  ways (the coherence keystone of the process plan; adr-40 decision 6).
- **Initial routing:** five parts — the tables + extended check (capability |
  this intent); the population pass (same change, per adr-40's consequence);
  the four-bucket vocabulary (already adr-40 — cite); the bucket-enum
  registration in 04-naming.md (rides the sweep, VR001); the no-`partial`
  ruling (recorded in draft prose). Typed link: `refines` iss-246. No
  reversal flags — implements a recorded decision.
- **Confirmed routing:** adopted unchanged. Rulings at the walk/grill:
  exemptions are explicit config like `bare_command` (host-delegated
  surfaces, operator-internal verbs); three arguable bucketings pre-ruled
  binding (identity = audit, launch changelog guardrail = gate, guard check
  = gate) so the unattended build never faces the ambiguity STOP on a known
  case.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived.
- **Notes:** the grill's value was schedule-shaped: pre-ruling the arguable
  buckets moves a predictable overnight STOP into the human session. The
  committed `surface.json` snapshot dissolved the expected layering problem
  (core/lint never imports the cobra tree). Filed as itd-122/spc-27.

### 2026-08-16 — itd-123 intent-audit rename (hand-run at planning, process plan intent 5)

- **Proposal:** `abcd intent review` → `abcd intent audit`, breaking, with
  the agent and task-class token moving (adr-40's first named rename).
- **Initial routing:** four parts — the rename sweep (capability, breaking |
  this intent); the vocabulary decision (already adr-40 — cite); the
  sub-verb table row flip (same change, gated by itd-122); the no-aliases
  stance (settled — cite, not reopened). No reversal flags — implements a
  recorded decision.
- **Confirmed routing:** adopted unchanged. Rulings at the walk: the agent
  becomes `intent-auditor` (maintainer's counter-proposal over the proposed
  `intent-fidelity-auditor` — the intent-grain auditor of the three audit
  grains, mirroring the verb); the sweep boundary excludes historical/dated
  records, which keep the old name as history.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived; one naming edit at confirmation.
- **Notes:** the live sweep enumerates to 23 files (the plan's ~37 counted
  historical records the boundary ruling excludes). Filed as itd-123/spc-28.

### 2026-08-16 — itd-124 audit→lint rename (hand-run at planning, process plan intent 6)

- **Proposal:** `abcd audit` → `abcd lint`, breaking; `/abcd:audit` returns
  to itd-16's reservation (adr-40's second named rename; name ruled in
  planning question 1).
- **Initial routing:** four parts — the rename sweep (capability, breaking |
  this intent); the reservation return (already recorded in 04-naming.md —
  the sweep reinstates it); the chosen name (ruled today — recorded in
  draft); no-aliases (settled — cite). No reversal flags.
- **Confirmed routing:** adopted unchanged. The grill's package question
  (`repolint` vs merging the two lint engines) went to adversarial review at
  the maintainer's direction: rename-only won — the engines have different
  rule models and blast radii, and adr-40 rules implementation orthogonal to
  bucket. The merge is captured as iss-251, a deliberate future intent.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived.
- **Notes:** the maintainer's instruction to review both adversarially is a
  useful grill pattern: the review moved the ruling from taste to facts
  (importer counts, existing cross-import, contract differences). Filed as
  itd-124/spc-29.

### 2026-08-16 — itd-125 disembark-review rename (hand-run at planning, process plan intent 7)

- **Proposal:** `disembark oracle` → `disembark review`, breaking — the
  seventh intent, created by the session's own investigation of planning
  question 2 (the plan had recommended keep-the-verb).
- **Initial routing:** three parts — the rename sweep incl. artefacts and
  agent (capability, breaking | this intent); the adr-40 §5 amendment
  (decision | home ruled by the maintainer: dated in-place amendment in
  adr-40 + the decision [dcn-2608160000000005](../../../work/decisions/dcn-2608160000000005-adr-40-5-reversed-at-the.md)); the oracle seam itself (adr-25 — cite,
  untouched). **One reversal flag, the session's first genuine one:**
  reverses adr-40 §5, investigated and confirmed by the maintainer before
  routing.
- **Confirmed routing:** adopted unchanged. Rulings: agent becomes
  `lifeboat-reviewer` and artefacts `review/review-<manifest12>.*`
  (target-grain + role, self-describing basenames); older lifeboats get
  clean replacement across the rename (the grill's AC — one manifest never
  holds two verdicts).
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived.
- **Notes:** the reversal path worked as itd-84 designed it: flagged
  advisory, investigated against the code (the verb never invokes the seam
  — compute-or-ingest only), ruled by the human, homed before filing. Filed
  as itd-125/spc-30.

### 2026-08-16 — itd-116 GitHub-issue adoption into the ledger (hand-run at capture)

- **Proposal:** a verb that selects validated GitHub issues (the bughunt's
  filings), reviews them, and captures them into the ledger — "bug-adoption
  owner" made a tool.
- **Initial routing:** four parts — the adoption capability (intent itd-116);
  the host-delegated select/review + fail-closed ingest trust rule (already
  adr-25 + the core boundary — spec constraint, no new ADR); the
  human-adoption-gate stance (already `verifier-selects-gates-decide` — cite,
  don't re-file); provenance/dedupe plumbing (spec detail; consumes itd-87
  later). Duplicate check against itd-82 (drain) came back negative: opposite
  pipeline directions (GitHub→ledger vs ledger→PRs).
- **Confirmed routing:** adopted, with one live design exchange at capture —
  the author floated `drain --github-issues` as an alternative surface; set
  aside (drain is an unbuilt draft already stubbing itd-46; different blast
  radius) in favour of a capture extension, recorded in the draft as
  considered-and-rejected. Mint stays capture-only (one-canonical-primitive).
- **Verdict:** FILE-AS-IS (no reversal flags). Initial verdict survived; the
  surface-spelling exchange narrowed open question 1 rather than changing the
  routing.
- **Notes:** typed links builds_on itd-4; refines the DECISIONS.md
  bughunt-hybrid line ("adoption is a downstream human/fix step"); prose
  cross-refs itd-82 (downstream consumer) and itd-87 (recurrence semantics).
  Filed the same day the bughunt's first validated issue (#250) landed —
  itself the first adoption candidate.

### 2026-08-16 — itd-76 sources corpus (hand-run at planning)

- **Proposal:** the existing itd-76 draft — personal corpus + provenance
  ledger + guards, team share/ingest, and paper reconstruction in one
  intent, with three open questions and no acceptance criteria.
- **Initial routing:** six parts — personal core verbs
  (capability | itd-76, narrowed); team share/ingest (capability | new
  draft); paper reconstruction (capability | new draft); "documents and
  ledgers never travel; citation requires both gates" (trust rule | ADR +
  brief invariant); consult-freely-cite-deliberately (stance | principle);
  store formats and folder-as-classification (plumbing | brief/spec).
  Typed links: the split drafts `refines` itd-76; itd-76 `builds_on`
  itd-74 (shipped) and itd-77 (draft, non-gating — default path works).
  No reversal flags.
- **Confirmed routing:** adopted unchanged, plus three interview rulings the
  proposal had surfaced as open questions: the share surface is the existing
  `references.csl.json` research store, not a second `.abcd/work` exchange
  file (one committed bibliography); the "Dogfood (already running)" claim
  was stale and is rewritten as target (no corpus exists on the development
  machine); multi-machine ledger ownership is explicitly deferred. Seven
  Given-When-Then criteria authored and accepted in full; persona corrected
  Maya→Alice per the intents discipline.
- **Verdict:** SPLIT, proposed and confirmed — the initial verdict survived.
- **Notes:** filed as itd-76/spc-31 (planned), itd-126 and itd-127 (drafts,
  seeded criteria marked unconfirmed), adr-41 (proposed), brief invariant 9,
  and the consult-freely-cite-deliberately principle. Both prior share/ingest
  open questions moved to itd-126 with a third (share vs the store's
  admission criteria) added at the walk.

### 2026-08-19 — the itd-92 capability-ladder extension — EXCLUDED from the corpus

- **Excluded from the calibration count:** the human directed the home before
  any table ran, asking for the extension to itd-92 to be drafted, so there is no blind
  prediction to grade — the label preceded the prediction. Recorded for the
  protocol's history, not as a sample toward the ~50-capture threshold.
- **Proposal:** bring the collaborator fence (built by hand on this repo,
  2026-08-19) to abcd-managed repos gracefully for users without GitHub or
  an organisation — tiers, per-piece verdicts, loud degradation.
- **Initial routing (as first filed):** four parts — doctor + apply + gate
  (capability | itd-92 in place); never-mutate-a-remote-uninvited (stance |
  claimed as carried by loud-staging); verdict mechanics (plumbing | intent
  body); evidence (research | the field note). Two adversarial reviews the
  same day refuted the routing: loud-staging does not carry the
  remote-mutation rule (it is a trust rule, homeless as filed), and a second
  trust rule — identity from caller-local facts, already binding the shipped
  launch scanner (iss-283) — was never routed at all.
- **Corrected routing:** read-only doctor + drift + tier report (capability |
  itd-92, extended in place); apply-on-request (capability | future intent,
  named in itd-92's out-of-scope); both trust rules (ADR |
  [adr-44](../../decisions/adrs/0044-remote-mutation-and-caller-identity.md),
  proposed, brief invariant at adoption); gate refusal policy (deferred to
  its own decision record after doctor field experience — out of itd-92's
  press release entirely); verdict mechanics (plumbing | spec at planning);
  evidence (research | the field note). Record relations: itd-92 will close
  iss-277 when shipped; iss-281 and iss-282 remain open gaps the fence
  tracks; iss-283 is resolved and serves as evidence only. No reversal flags.
- **Verdict:** SPLIT (capability kept in itd-92; trust rules to adr-44; apply
  and gate descoped) — reached only after adversarial review overturned the
  initial FILE-AS-IS. Not a graded sample (see exclusion above), but the
  overturn itself is calibration signal: a pre-directed routing survived
  neither reviewer.
- **Notes:** acceptance criteria rebuilt against what a read-only probe can
  decide per caller; the draft stays in `drafts/` for the planning interview.

### 2026-08-19 — one canonical YAML scalar resolver (itd-128)

- **Proposal:** from the PR #294 commissioned review's F6 — the fix widened
  two of four independent YAML scalar decoders; extract one exported
  resolution helper and have every decoder delegate.
- **Initial routing (proposed before the human ruled):** capability (the
  exported resolver, all four decoders delegating) | intent | itd-128;
  trust rule (ledger-canonical issue store, per-field ownership — decided the
  same session but a distinct part) | decision log now, ADR at graduation;
  stance (fix the class, not the instance) | already carried by the existing
  one-canonical-primitive principle, no new filing; plumbing (where quoting
  normalisation lives, whether the dump-path null list folds in) | intent
  open questions, settled at planning. Typed links: itd-128 closes iss-285;
  iss-287 is evidence. No reversal flags.
- **Confirmed routing:** adopted unchanged (human confirmation 2026-08-19,
  after filing — the prediction preceded the label).
- **Verdict:** FILE-AS-IS — survived confirmation unedited.
- **Notes:** the stance slot resolving to an *existing* principle (no
  artefact filed) is a case the four-piece table handles but the entry format
  under-describes: "home" here is a citation, not a filing. Worth a line in
  the protocol page when the enum question is next revisited.

### 2026-08-20 — `abcd update` in one verb (itd-130)

- **Proposal:** from the update-mechanism investigation — automatic updates
  for abcd across its two install shapes (plugin, standalone CLI), covering
  the self-update verb, plugin-side delivery, Homebrew, and the bootstrap
  script's future.
- **Initial routing (proposed before the human ruled):** capability (the
  `abcd update` verb: fetch/verify/swap, dispatch, refusals, progress) |
  intent | itd-130; trust rules ("never touches a plugin-root binary",
  "never ambient") | citations of existing records, not filings — adr-38
  tier 3 and itd-108's one-cut coherence carry both, no new ADR; stance
  (notify-only-plus-explicit-verb over silent auto-update) | already carried
  by adr-38, no new principle; decision (Homebrew parked until the verb
  exists; install-channel refusal ships with the verb) | dated decision
  [dcn-2608200000000006](../../../work/decisions/dcn-2608200000000006-homebrew-distribution-recorded-and.md); plumbing (bootstrap.sh demoted to cold-start trampoline)
  | itd-130 open question (sequencing + delegation hardening), brief
  internals when it lands; defect discovered en route (stranded PATH symlink
  classifies foreign) | iss-345, fixed test-first the same day, independent
  of the verb. Typed links: itd-130 builds_on itd-105, itd-108. No reversal
  flags.
- **Confirmed routing:** adopted unchanged (human confirmation 2026-08-20,
  in-session, after two adversarial reviews had already reshaped the draft's
  scope — the reviews moved the trampoline from scope commitment to open
  question before the human saw the table).
- **Verdict:** FILE-AS-IS — survived confirmation unedited.
- **Notes:** like itd-128's stance slot, three of the six parts resolved to
  citations of existing records rather than filings; the four-piece table
  keeps working when "home" means "already recorded there". The defect slot
  (a bug found while investigating a capability) is a fifth part-type the
  table absorbs under plumbing-adjacent routing but the protocol page does
  not name; second data point for the enum revisit.

### 2026-08-20 — itd-114 planning interview (re-run after two adversarial reviews)

- **Proposal:** itd-114 (collision-proof record ids) at its planning
  interview, after the two-reviewer prerequisite.
- **Initial routing (the 2026-08-16 table):** FILE-AS-IS with flags — one
  capability, format change deferred to "a future ADR at adoption", stance
  claimed as carried by existing principles.
- **Confirmed routing:** the initial verdict did **not** survive. Both
  reviewers overturned it on the adr-44 precedent: the id format and the
  forge network posture are trust rules extracted to adr-45 + brief
  invariant 11 AT planning; the stance citation was corrected (the claimed
  principle did not exist — it reduces to brief invariant 2 + prefer-sota);
  the forge option was reframed from store to allocator with a typed
  builds_on edge to itd-129, whose ledger-canonical decision the original
  draft had silently reversed. Maintainer confirmed the corrected routing at
  the interview and ruled the four open forks (timestamp-numeric; captures
  first then all families; loud native fallback; detectors kept).
- **Verdict:** SPLIT (capability in itd-114/spc-33; trust rules in
  adr-45 + invariant 11), reviewer-proposed and maintainer-confirmed — the
  initial FILE-AS-IS was overturned. Counts as a graded sample: the 08-16
  table was the blind prediction, the interview the label.
- **Notes:** second consecutive FILE-AS-IS overturned by the two-reviewer
  prerequisite (itd-92 was the first) — the prerequisite is earning its
  cost; the calibration question for the eventual automated pre-pass is
  whether "trust rule parked in intent prose" is mechanically detectable.

### 2026-08-21 — managed-repo identity gate, routine extension (itd-131)

- **Proposal:** from a session finding — ahoy/new-repo setup should establish
  the human git identity so autonomous-routine commits pass the attribution
  gate (a routine defaults to `Claude <noreply@anthropic.com>` and its PR
  reads as unmergeable). Captured as `iss-…367948`
  (ahoy-setup-routine-git-identity).
- **Initial routing (proposed before the human ruled):** capability (guarantee
  the human git identity on every commit incl. routines) | intent — but the
  grill found iss-62 (managed-repo-identity-gate) ALREADY owns this capability,
  so the routing was PROMOTE iss-62, not file-new; the new capture refines it
  (cloud-routine instance). Trust rule ("human is author of record; AI only in
  the trailer) | already a convention (AGENTS.md § Attribution + check-attribution),
  no new ADR. Stance (how AI is acknowledged) | itd-91, cited not duplicated.
  Plumbing (local attribution mirror; lint the pushed tree) | the two sibling
  captures filed the same session. Typed links: new capture refines iss-62;
  intent refines/relates itd-91; adr-44 adjacent.
- **Confirmed routing:** adopted (human confirmation 2026-08-21) — PROMOTE
  iss-62 to itd-131, fold in the routine refinement, cite itd-91.
- **Verdict:** SPLIT/HOLD reached, NOT file-as-is — the decomposition caught
  that a fresh intent would duplicate iss-62. This is the discipline working:
  the grill's "already owned by iss-62" is exactly the miss itd-84 exists to
  prevent, and it landed before an intent was minted, not after.
- **Notes:** third session data point (with itd-128, itd-130) where the grill
  redirected a would-be new intent to an existing owner — twice to a citation
  (itd-128, itd-130), once to a promote (itd-131). Worth a line in the protocol
  page: "promote an existing seed" is a distinct routing outcome from "file new"
  and "cite existing," and the four-piece table should name it.

### 2026-08-21 — hook binary to persistent data dir (itd-132)

- **Proposal:** from the plugin-update post-mortem (session 8db3dbd6) — the
  hook binary lives in the harness's re-cloned, GC'd plugin cache dir, so
  every update re-downloads it, an update-then-quit cancels the SessionEnd
  bootstrap and loses the transcript, and the pinned PATH symlink dangles
  when the orphaned dir is collected. Five ledger captures
  (iss-2608210934566221..225) preceded the routing.
- **Initial routing (proposed, human confirmed same session):** capability
  (binary + .binary-meta relocate to the harness persistent data dir; PATH
  symlink retargets; refresh only on release-tag change) | intent | itd-132,
  absorbing iss-…222; trust rule (persistence must not weaken the spc-21
  verification posture; SessionEnd performs no network work) | ADR + brief
  invariant, drafted alongside the spec; stance (store durable state where
  the platform documents it survives — never fight the harness lifecycle
  inside the cache dir) | principle candidate; plumbing (pluginBinaryPath
  consumers, hooks.json exec order, meta relocation, migration) | spec
  detail; independent defect (SessionEnd bootstraps at exit) | iss-…223,
  fixed test-first on its own branch, no intent; seeds (missed-capture
  recovery sweep, statusline verb) | iss-…224/225 held in the ledger.
  Typed links: itd-132 builds_on itd-105; supersedes spc-21's cache-dir
  fast-path contract (flagged for the human — spc-21's "update into fresh
  cache dir heals by re-fetch" AC is deliberately reversed to "update never
  re-fetches unless the release changed"). No other reversal flags.
- **Confirmed routing:** SPLIT, human-confirmed 2026-08-21 in-session.
  Sequencing caveat for calibration: confirmation preceded the two-reviewer
  prerequisite (reviews launched after, per the interview protocol) — the
  reverse of itd-130's order. The planning interview is the final label;
  relabel here if the reviewers or the interview overturn the table.
- **Verdict:** SPLIT (blind prediction, confirmed pre-review).
- **Notes:** the defect slot recurs (iss-…223 mirrors itd-130's iss-345:
  a bug found en route, fixed test-first, routed outside the intent) —
  third data point for naming that part-type in the protocol enum. The
  reversal flag here is of a shipped spec's acceptance criterion rather
  than an invariant; the table's supersedes link carried it naturally.
  **Interview label (2026-08-21, same day):** the SPLIT table survived the
  two-reviewer prerequisite and the interview unchanged — routing homes and
  typed links held; the reviews instead overturned the *capability's
  internal shape* (relocate-execution → download-cache + per-root copy +
  owned PATH regular file, maintainer-ruled) and forced the record fixes
  (builds_on written, supersession flag recorded, SPLIT parts captured as
  iss-2608210934566226/227 before planning). Counts as a graded sample:
  routing prediction correct; shape prediction wrong. Planned same session
  as itd-132/spc-35.

### 2026-08-21 — the visual-identity proposal (itd-133)

- **Proposal:** one visual identity for abcd — a block-pixel duckling mascot,
  an official logo spelling a-b-c-d in true maritime signal flags, and
  lifeboat art scoped to the lifeboat verbs — rendered on any CLI and as
  HTML/SVG (forge README and web). Live session; the artwork was iterated
  interactively before filing.
- **Initial routing:** three parts — the identity assets and their
  multi-surface rendering (capability | this intent, filed as itd-133); the
  pixel-grid single source of truth with ANSI/SVG generators (plumbing |
  spec body at planning); the role assignment duckling=mascot /
  flags=logo / lifeboat=lifeboat-verbs (intent content, not a separate
  record). Typed link: itd-133 `refines` itd-112 — the banner draft
  explicitly leaves its "small colour logo — an obvious object" open, and
  this supplies it. No reversal flags.
- **Confirmed routing:** adopted unchanged — the maintainer directed the
  filing, asking for it to be recorded as an intent, after choosing the three assets
  in-session.
- **Verdict:** FILE-AS-IS, proposed and confirmed — the initial verdict
  survived confirmation.
- **Notes:** first aesthetic/identity capability in the corpus; the
  stance-shaped part (role assignment) routed *into* the intent rather than
  to a principle because it is the capability's content, not a standing
  rule — a data point for the enum's stance boundary. Confirmation preceded
  the two-reviewer prerequisite (as with itd-132); the planning interview is
  the final label.
  **Interview label (2026-08-21, same day):** the two reviews
  (design/feasibility + record-discipline) overturned the routing in part:
  the terminal-rendering slice (ANSI, colour detection, fallbacks) was
  re-routed *out* of itd-133 to itd-112, which already claimed those
  obligations — so FILE-AS-IS was optimistic; the honest retro-label is
  SPLIT-at-interview. The role-assignment part additionally graduated to a
  decision-log entry (the reviewers' RD4: an "official logo" designation
  needs a durable home beyond the intent), refining the stance-boundary
  data point above. Typed links held but had to be made machine-visible
  (frontmatter `related_intents` written; prose-only `refines` was
  invisible to the lexical pass), and a missed relation to itd-102
  surfaced. A reversal-adjacent flag the initial table missed: itd-133
  forecloses itd-112's object-vs-text-logo open question
  (maintainer-confirmed at interview). Graded: routing prediction partly
  wrong (scope boundary and one link missed); the interview corrected it.
  Planned same session.
### 2026-08-22 — the abcdev.app website proposal

- **Proposal:** "give abcd a website generated from the repository" — the
  full 2026-08-21 site plan (landing page, record explorer, install.sh,
  README migration, `site` verb family, deploy pipeline) arriving as one
  body of investigation.
- **Initial routing table:** capability — the landing page | intent |
  itd-135 (umbrella); capability — the record explorer, split further per
  decompose-before-filing because one press release could not carry both
  the reading surface and the visual chart | intents | itd-136 (record
  pages, contributors, references) + itd-137 (relationship chart,
  genealogy), `builds_on` itd-135; capability — install.sh | intent |
  itd-138, `builds_on` itd-135; capability (gated) — the generic explorer
  on a second instance | intent | itd-139, `builds_on` itd-135/136, held
  in drafts pending its fixture demonstration; trust rules — the
  single-source rule + the adr-30 amendment ("never bundled, rendered
  read-only") | ADR | adr-47; trust rule — deploy-from-tag only | ADR |
  adr-48; stance — the generic/specific boundary (genericity demonstrated,
  never asserted; working-tier crossing by opt-in) | discipline | itd-140;
  plumbing — README migration + the `site` verb family | brief |
  05-internals/10-site.md. Typed links as recorded in the files; no
  reversal flags (the adr-30 boundary change was routed as an amendment
  recorded inside adr-47, not a reversal).
- **Confirmed routing:** the coarse routing (three website intents +
  plumbing-to-brief + two ADRs) was human-dictated in the facilitation
  instructions before the run — the label preceded the prediction for
  those parts. The explorer split (136/137), the discipline, and the gated
  adoption intent follow the two ideate verdicts
  (abcdev-site: survives; record-explorer-generalisation: reframed) and
  await the interview label.
- **Verdict:** SPLIT (eight parts across four record types), part-confirmed
  in advance; the session-added parts pending interview confirmation.
- **Notes:** first hand-run where an ideate reframing minted a discipline
  (the boundary stance came out of the adversarial leg, not the proposal);
  the "capability gated on demonstration" part-type (itd-139) is new to
  the enum — a capability whose filing is confirmed but whose planning is
  explicitly blocked on evidence.


### 2026-08-22 — itd-112 planning interview (post-grill hand-run)

- **Proposal:** itd-112 (the bare-abcd banner), already grilled 2026-08-21
  (scope split to itd-134 confirmed there), at its planning interview after
  two adversarial reviews (design/feasibility and record-discipline).
- **Initial routing:** five parts — the banner capability (this intent);
  the managed-repo generator (already split to itd-134 at the grill); the
  emission-discipline trust rules — TTY-only decoration plus the termsafe
  carve-out, one boundary — (trust rule | one ADR + one brief invariant,
  adr-49 + invariant 13, not two records); the colour ladder and TTY seam
  (plumbing, but a shared primitive with a declared second consumer —
  named in-scope as exported primitives, with itd-110 gaining
  `builds_on: [itd-112]` rather than minting its own record, per
  one-canonical-primitive); the identity bake (plumbing | spec). Typed
  links: itd-112 `builds_on` itd-133, `refines` itd-102; itd-134 carries
  its own `refines` itd-112 (the coined `refined-by` direction was struck —
  not in the enum; the corpus records the pair from the child's side).
- **Confirmed routing:** adopted; the maintainer additionally ruled the
  slug rename (retire-the-name ban on the old slug) and eight design forks
  (identity baked at build time; half-blocks on a painted panel; five-row
  shade-block mono; tagline-below layout; truecolor rung + pinned tables;
  root-local --no-color; dev-build version render; Windows scoped out by
  the release matrix).
- **Verdict:** SPLIT overall (the generator half left at the grill; the
  trust rules left at the interview) — proposed and confirmed in stages
  across the two sessions.
- **Notes:** first hand-run where the reviews moved parts the grill had
  already settled *in prose* into their record homes — evidence for the
  "grill settles, interview routes" division of labour. The
  shared-primitive part (colour ladder) deliberately did NOT get its own
  record: no user moment, so the routing is an in-scope export plus a
  dependency edge — a taxonomy data point for plumbing-with-two-consumers.

### 2026-08-22 — the brief-creation interview (hand-run at capture)

- **Proposal:** the brief-creation interview workstream from the 2026-08-22
  filing handover: staged elicitation (narrative → frontier rounds → options
  at conjectural questions → per-item confirm), four question regimes with an
  escalation rule, a hold register, the two-output rule, and one entry door
  for brownfield (probe-populated) and greenfield (all-blank coverage).
- **Initial routing:** four parts — the interview surface (capability |
  intent itd-142, command-shaped per the `05-internals/08-skills.md`
  boundary: it mutates state, and abcd ships zero skills); "framing traces
  are never committed and never visible to automated reviewers" (trust rule |
  adr-50 + brief invariant 14); "at conjectural questions the tool widens
  options, never recommends" (stance | principle
  `widen-options-never-recommend`); provenance stamps + the hold-register
  store (plumbing | brief, via the itd-142 spec). Typed link: itd-142
  `refines` itd-90 — the deterministic shortlist over `drafts/` surfaced the
  existing coverage-blanks interview before minting, so the overlap filed as
  a typed refinement instead of a duplicate. Open sign-offs (escalation
  rule; one-vs-three intents at the final round; a held working-principle at
  the final round) stayed in the intent as Open Questions — routed nowhere.
- **Confirmed routing:** maintainer confirmed 2026-08-22 (file all homes
  now; only the spec waits, until the collaborating prototype has run once).
- **Verdict:** SPLIT, proposed and confirmed.
- **Notes:** the candidate pass earned its keep — without it this session
  would have minted a second blanks-interview beside itd-90. The
  hold-register *home* question deliberately stayed unrouted (open ledger
  seed iss-2608220750029991 + the evidence chapter's open question), a
  taxonomy data point: a part whose home is itself the open question routes
  to a seed, not a record.

### 2026-08-22 — the framing chapter (hand-run at capture)

- **Proposal:** a framing section under `01-product/` — the macro-why home,
  also the destination for the interview's committed framing products.
- **Initial routing:** three parts — the framing home + its brief↔lifeboat
  mapping row (capability | intent itd-143); this repository's own framing
  content (plumbing | brief, written when the section ships); the
  glossary-as-deliberate-frame-surface note (docs | `brief/glossary/README.md`,
  filed in the same change).
- **Confirmed routing:** maintainer confirmed 2026-08-22.
- **Verdict:** SPLIT, proposed and confirmed.
- **Notes:** the mapping row makes this a code-touching intent (mapping.go +
  round-trip tests), not a docs-only change — the routing caught that early.

### 2026-08-22 — intent-shape additions (hand-run at capture)

- **Proposal:** intents gain a mechanism claim ("we expect this to work
  because…") and a scope-conditions section.
- **Initial routing:** two parts — the record-shape change (architecture
  decision | adr-51 + the `04-surfaces/05-intent.md` template); enforcement
  (discipline question | explicitly deferred, no record minted — if it
  comes, it files on the itd-84/itd-1 staged-gate pattern).
- **Confirmed routing:** maintainer confirmed 2026-08-22 (ADR + page now).
- **Verdict:** FILE-AS-IS (as the routed ADR), proposed and confirmed.
- **Notes:** both sections optional and unenforced; `enforcement-claims-are-facts`
  keeps the template honest about that.
### 2026-08-22 — the writing style guide (hand-run at capture)

- **Proposal:** one canonical writing style guide (maintainer request,
  2026-08-22): consolidate the scattered rules (British/US split, present
  tense, Diátaxis) plus new punctuation rules (no em dash in list items — use
  a colon; capital after a colon; lower case after a semicolon), enforce the
  machine-checkable subset, and record the loader pointer.
- **Initial routing:** four parts — the docs-lint enforcement of the
  machine-checkable subset (capability | intent itd-141); the canonical guide
  page (docs | `docs/reference/writing-style.md`, linked from
  CONTRIBUTING.md); the loader pointer (config plumbing | a DOCUMENTATION
  override in `.abcd/rules.json`, the point-don't-copy pattern); the Vale
  ruling and the adopt-an-open-licensed-guide exploration (SOTA | inside
  itd-141's SOTA section, per sota-per-intent — no separate record). No new
  principle: point-don't-copy restates the existing OPINIONS pattern; no ADR:
  no new rule family (maintainer pre-ruled).
- **Confirmed routing:** pre-confirmed — the maintainer's 2026-08-22 request
  arrived already decomposed into these homes, with the Vale ruling and the
  no-ADR condition explicit; filed as ruled.
- **Verdict:** SPLIT, proposed and confirmed (all parts filed in one change).
- **Notes:** first hand-run where the human's proposal arrived pre-routed;
  the protocol's value here was verifying no part was missing a home, not
  discovering the split. `enforcement-claims-are-facts` did real work: the
  guide labels the staged rules `review` until the lint ships.

### 2026-08-22 — the livery-placement and credit-enforcement captures

- **Proposal:** two threads surfaced by an end-of-session sweep — where the
  unwired livery marks belong (the lifeboat shown on `disembark` and mirrored
  on `embark`, the duckling as the harness mascot, the icon for the website),
  and how the acknowledgement convention stops depending on the author
  remembering.
- **Initial routing:** four parts. Mark placement across surfaces (capability
  | intent | itd-144); the forge/web logo decision itd-112 deferred (decision
  | resolved inside itd-144's planning, `refines` itd-112 — not a separate
  ADR: it is a positioning choice, not a trust rule); credit enforcement
  (capability | intent | itd-145, shaped after itd-141's lint-arms-a-
  convention precedent); the detector's heuristic — what counts as an
  uncredited citation (plumbing | itd-145's spec at planning). Typed links:
  itd-144 `builds_on` itd-133 and itd-112, `refines` itd-112; itd-145 carries
  none, the itd-141 kinship being a shape precedent rather than a
  supersedes/reverses/duplicates/refines edge. No reversal flags.
- **Confirmed routing:** adopted; the maintainer directed both filings and
  ruled the placement work explicitly non-urgent.
- **Verdict:** FILE-AS-IS for both, proposed and confirmed.
- **Notes:** itd-145 is the second instance of the "arm the convention that
  currently relies on vigilance" shape in two days (iss-2608220750029993, the
  session-presence detector, is the first) — both were surfaced by a live miss
  rather than by review, which is worth watching as the corpus grows: the
  protocol catches structure, but the missing-detector class keeps arriving
  through incidents. The closed typed-link enum had no value for a
  same-shape-different-subject sibling; recorded here rather than inventing a
  fifth link type.



### 2026-08-23 — the brief's surface chapters drift (hand-run at capture)

- **Proposal:** the brief's surface chapters become a generated reflection of
  the shipped surface, so shape claims cannot drift. Prompted by a full-tier
  `iss35-brief-surface-crosscheck` returning 125 discrepancies at the 0.6.2
  release gate (iss-2608231346137587).
- **Initial routing:** four parts — the generated chapters (capability |
  intent); shape claims are derived, never hand-authored (trust rule | ADR +
  brief invariant); the underlying stance (stance | none new,
  `one-canonical-primitive` already says it, so this is an application rather
  than a new rule); the generation mechanism and its seam (plumbing | brief).
- **Confirmed routing:** maintainer confirmed 2026-08-23, with the intent to be
  filed after the 0.6.2 cut rather than during it.
- **Verdict:** SPLIT, confirmed.
- **Notes:** the stance leg is the interesting one — the hand-run's first
  instinct was to mint a principle, and the four-piece table is what caught
  that `one-canonical-primitive` already covers it. Recording "none new, this is
  an application" is a routing outcome the table should keep making easy, since
  a fifth principle restating a fourth is the failure mode a stance leg invites.
  Evidence base preserved out-of-tree at
  `.abcd/.work.local/scratch/brief-drift-2026-08-23/`; it earns promotion to a
  dated research note when the intent is filed, and the issue says explicitly
  not to fix the 124 by hand before mining it.

### 2026-08-22 — the CLI verb taxonomy — EXCLUDED from the corpus

- **Excluded from the calibration count:** the routing was confirmed before the
  adversarial gate ran, and the gate then changed the payload the routing had
  been confirmed over. The prediction and the label therefore describe two
  different proposals, and grading the verdict enum across that break would
  book a correct prediction from a run whose content did not survive. Recorded
  for the protocol's history, not as a sample toward the ~50-capture threshold.
- **Proposal:** the top-level verb list keeps growing and risks becoming
  unmanageable, so regroup the verbs into a noun-verb hierarchy (`abcd quality
  banlist`; `memory` as a category), with the CLI tree decoupled from the flat
  plugin command surface.
- **Initial routing:** four parts, plus one held. The SOTA finding and the
  verdict (research | a dated note). The shippable capability, read at the time
  as grouped help *plus hiding the operator-internal verbs* (capability | one
  intent). Folding `changelog` under `launch` (plumbing | a capture). The
  design-time test for new verbs (stance | a capture). HELD: the
  CLI-as-engine-API ruling (structural rule | ADR), not filed because the
  maintainer had not ruled and an ADR records a ratified choice.
- **Confirmed routing:** the human confirmed the four homes as proposed, with
  the ADR left held. **Edits at the second confirmation, after leg 3:** the
  hiding half of part 2 was struck, leaving grouped help alone as the intent
  (filed as itd-146); part 3 was struck entirely, `changelog` surviving only as
  an open question inside itd-146; part 4 was confirmed unchanged (filed as
  iss-2608221310142705); part 1 was confirmed unchanged. No home changed at
  either confirmation. A fifth part was added at the second confirmation, not
  present in the initial table: an intent for review-finding disposition.
- **Verdict:** SPLIT, proposed and confirmed. Ungraded, per the exclusion above.
- **Notes: the routing was right and the payload was wrong, and the protocol
  measures only the first.** Every home held across both confirmations, which
  under the itd-81 recipe reads as a clean hit. What the table never saw is that
  two of the five parts were later withdrawn outright: the fifth part's central
  evidence was falsified by a second adversarial pass, and part 3 rested on a
  claim about a pending breaking cut that `iss-284` disproved. A protocol that
  grades destination and never content will score a run like this as a success.
- **Second note, on ordering:** the protocol has no step that re-opens a
  confirmed routing when a later gate changes what there is to file. Routing
  confirmed on a pre-adversarial proposal is provisional, and saying so at
  confirmation time is cheaper than discovering it at filing time.
- **Third note, on what the grill bought:** `iss-284` showed the adr-40 renames
  had already shipped in v0.6.0, which falsified the justification the
  `changelog`-folding alternative rested on. The citation-proving step forced
  that check. The limit of that same step is recorded in the verdict note's
  errata: it proves a cited id resolves and proves nothing about whether the
  claim beside it is true, and a claim marked `verified` in leg 1 of that run
  was false.

### 2026-08-26 — the worktree-first proposal (itd-148)

- **Proposal:** "automate the worktree step": primary checkout read-only,
  every change starts in a worktree, hard-block enforcement, sweep of stale
  worktrees, cross-worktree agent communication, scaffolded to all
  abcd-managed repos. Live interview session; two peer sessions active.
- **Initial routing:** seven parts — worktree-first discipline (capability |
  new intent); mutation block (mechanism | same intent); all-repos scaffolding
  (plumbing | the spec); merged-worktree removal (**duplicates itd-118** |
  routed there, consumed via `builds_on`); abandoned-worktree dossier sweep
  (capability | new intent, `builds_on: itd-118`); cross-worktree
  communication (**overlaps itd-33** | flagged for the human — fold, layer, or
  advance itd-33); timestamp mint (prerequisite | already
  iss-2608210737260468, linked as blocker, not filed). Bundle candidates
  surfaced from the ledger: iss-370, iss-2608230847432285 + iss-213,
  iss-2608230957104179, iss-2608210738378295.
- **Confirmed routing:** adopted unchanged, with the itd-33 overlap resolved
  as **layered** (announce-duty AC in the new intent; mechanism stays
  itd-33's) and all four bundle candidates confirmed into scope. One addition
  from the human at confirmation: the iss-370 seeding gains a four-category
  pre-population floor for the private banlist (home/user paths, machine
  hostnames, personal email, real surname — categories committed, values
  never).
- **Verdict:** SPLIT, proposed and confirmed — the initial verdict survived
  confirmation; filed as itd-148.
- **Notes:** no over-flags; no reversal candidates. The duplicate detection
  (itd-118) came from a ledger grep before the table was built — the scan
  step earns its place. The communication part shows the taxonomy gap for
  "requirement whose mechanism lives in another draft": neither `refines`
  nor `duplicates` fits; recorded here as *layered* pending the enum
  question.

### 2026-08-27 — the pilot-note automation proposal (hand-run at filing)

- **Proposal:** the security-advisory pilot's closing instruction — "abcd
  handles inbound security advisories and issues, and cuts the release, for
  every managed repo", citing F-A…F-W as acceptance criteria with F-U and
  F-Q load-bearing.
- **Initial routing:** four parts — the end-to-end loop (capability | new
  intent); the verified gate-arming trust rules F-N/F-Q/F-U (trust rule |
  ADR + brief invariant, held as iss-2608271817300337 until the ADR's own
  filing); the F-W authorship default — adopt an external contributor's
  commit, `Reported-by` is the fallback (stance | principle, held as
  iss-2608271817309715); receipt mechanics, F-S detector pairing, F-R
  re-roll classification and the S1–S6 intake stages (plumbing | brief at
  spec time). Typed links: **refines itd-93** (planned release-gate
  scaffolding), **refines itd-82** (draft ledger triage), **refines** the
  intake.md S1–S6 protocol, whose graduation is already recorded as
  iss-2608271702469341.
- **Confirmed routing:** adopted unchanged.
- **Verdict:** SPLIT, proposed and confirmed; filed as itd-149.
- **Notes:** no reversal candidates; the standing stances the loop relies on
  (evaluator-outside-the-loop, record-before-fix, sweep-the-pattern) are
  cited, not re-homed — only F-W's authorship default was a genuinely
  unhoused stance.

### 2026-08-28 — itd-141 at its planning interview (hand-run, graded)

- **Proposal:** plan itd-141 (the staged punctuation lint), after the em-dash
  core had shipped as a banned token in the same session's docs sweep.
- **Initial routing:** four parts — the casing lints with masking
  (capability | itd-141, KEEP); the shipped em-dash line rule (capability |
  already delivered by iss-2608280706531199, REMOVE from the promise, cite as
  prior art); the continuation-line residual (capability | itd-141, KEEP);
  the guide-adoption-via-`.abcd/rules.json` open question (capability, a
  different one | route out to a future record when live). Proposed by the
  record-discipline reviewer.
- **Confirmed routing:** the maintainer's interview verdict went further than
  the proposal: the design review's corpus evidence (0 true positives on
  every remaining rule; unclosable false-positive classes; promotion
  impossible under warn-then-promote) collapsed both KEEP parts — the casing
  rules re-route to a permanent `review` label with recorded reasons, the
  residual to an accepted non-build. Confirmed home: adr-54 supersedes the
  intent; the routed-out guide-adoption question is captured to the ledger.
- **Verdict:** SPLIT proposed, SUPERSEDE confirmed — the first hand-run where
  the interview's outcome was that the record under decomposition should not
  exist. The initial routing did not survive, and the miss was systematic:
  the shape-lens pass routed parts correctly but could not see yield; only
  the corpus-measuring pass could rule the parts unbuildable.
- **Notes:** calibration lesson for the automated rung — a decomposition
  pre-pass that routes without measuring corpus yield will confidently route
  dead capabilities; the design/feasibility lens is not optional for
  lint-shaped intents. `enforcement-claims-are-facts` did the closing work
  twice: it caught the draft's stale claim about the guide, and it forced the
  guide's forward-claim ("staged lints mask code spans") out in the same
  change.

### 2026-08-28 — the deterministic attribution machinery (hand-run at filing)

- **Proposal:** from the 2026-08-28 attribution review's closing
  recommendation — cited sources must resolve into the references, credit
  must surface transparently in the acknowledgements, and a source's licence
  is vetted before it is used, "deterministically in some way".
- **Initial routing:** five parts — the reference-closure and
  acknowledgements-mirror gate with its influence registry (capability |
  new intent); the licence-vetting admission check (capability | second
  new intent, since it needs the refresh verb, a baseline schema, and a
  licence backfill the first gate does not); "no source enters the record
  without a vetted licence; the gate never dials out" (trust rule | ADR +
  brief invariant, landed with the second intent); "every design-shaping
  influence is credited on the canonical surface" (stance | already
  half-stated in the acknowledgements header; principle line to be
  confirmed at planning); the acknowledgements backfill itself (not an
  intent | issue, filed as iss-2608280824478819, resolved by the change
  that arms the first gate). Typed links: itd-164 **builds_on** itd-163;
  itd-163 **refines itd-145** (the acknowledgement convention arming
  itself); both extend the spc-17 citation lint family rather than adding
  a parallel checker.
- **Confirmed routing:** the two-intent split and the issue-first order
  were proposed to the human and confirmed in-session before filing,
  the human agreeing to capture the issue and draft the two intents; the stance line's
  final home is left as a planning question.
- **Verdict:** SPLIT, proposed and confirmed; filed as itd-163 and
  itd-164.
- **Notes:** the ordering follows record-before-fix — the backfill issue
  is captured ahead of the gate that will refuse its absence, and day-one
  green is an acceptance criterion of itd-163 so the arming change and
  the backfill are forced into the same diff. Mint coordination: three
  peer sessions were consulted before minting (itd-150–162 were taken on
  queued PRs invisible to this checkout's tree); the binary's mint ledger
  agreed and produced 163/164 directly. A miss, caught late: the
  candidate scan over `drafts/` ran only after minting, when the brief's
  later-phase index refused the new ids — it surfaced itd-145 as an
  existing owner of the credit-enforcement aim. The overlap filed as
  itd-163 `refines` itd-145 with an advisory supersession flag left for
  the human at planning; had the scan run first, the routing might have
  been PROMOTE itd-145 rather than file-new. Fourth data point for the
  scan step earning its place, and the first where skipping it cost a
  mint. **Ruling (same day):** the maintainer ruled itd-145 superseded —
  the link is `supersedes`, itd-145 moved to `superseded/` with both
  sides stamped, and itd-163 is the canonical credit-enforcement intent.

### 2026-08-30 — claim typing and scope-condition identity (itd-177, hand-run at filing)

- **Proposal:** an intent's claims are typed and its scope conditions keep
  their identity across edits — the readiness gate refuses an intent that
  leaves a context claim unrecorded.
- **Initial routing:** three parts — the typing and the identity marker at the
  gate (capability | intent, itd-177); the gradient's rationale, nullity
  grammar and staging (standing rule | discipline, itd-190); the dispositions
  the identity makes attachable (capability | a second intent, itd-181).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** SPLIT, proposed and confirmed; filed as itd-177 with itd-190
  and itd-181 carrying the other two parts.
- **Notes:** the identity marker is stamped by `intent plan`, never hand-typed;
  adr-51 is consumed rather than reopened, so no ADR part arose.

### 2026-08-30 — origin and production-mode keys (itd-178, hand-run at filing)

- **Proposal:** every record written through a command carries its origin and
  its production mode, stamped by the command and never typed by hand.
- **Initial routing:** two parts — the two keys, resolver support, the
  command-side stamping on every write path and the hand-edit lint (capability
  | intent, itd-178); the three-term production-mode vocabulary (already ruled
  | the decision log, not re-minted here).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** the attribution seam is itd-91's `.abcd/config/identity.json`,
  extended rather than duplicated. Population is forward-only, so no backfill
  part exists to route — the absent stamp is information, not a gap.

### 2026-08-30 — grounds at conjecture granularity (itd-179, hand-run at filing)

- **Proposal:** readiness and triage record grounds for the conjecture being
  acted on, not only for the decision reached.
- **Initial routing:** one part — the grounds argument and its three-value
  vocabulary on `intent ready` and the capture triage routes, refusing on
  absence (capability | intent, itd-179). The ADR family's
  decision-granularity grounds are explicitly out of scope.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** routed as one part because the refusal and the vocabulary land on
  the same command surface. No ADR: the finer grain sits beside the existing
  grounds rather than redeciding them.

### 2026-08-30 — reading records and disposition records (itd-180, hand-run at filing)

- **Proposal:** a cold reading's findings land as reading records and the
  researcher's response is a separate disposition record — two acts, two
  writes, never collapsed.
- **Initial routing:** two workstream items collapsed to one part — one record
  type with a position-typed body plus the separately written disposition
  record (capability | intent, itd-180), `refines` itd-86. The reserved hold
  field's home question is not a part: it stays with iss-2608220750029991.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS, as one record rather than two.
- **Notes:** the interesting call is a merge, not a split — four record types
  were rejected for one envelope, giving one lint, one disposition surface and
  one identifier scheme.

### 2026-08-30 — scope-condition disposition (itd-181, hand-run at filing)

- **Proposal:** a shipped intent's scope conditions are dispositioned by the
  fidelity verdict — what was assumed ex ante and what survived are recorded
  as different things.
- **Initial routing:** one part — the four-value disposition surface keyed to
  condition identity, populated at verdict ingest (capability | intent,
  itd-181), depending on itd-177's identity marker.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** SPLIT, as the disposition half of the itd-177 proposal;
  confirmed.
- **Notes:** kept separate because it lands in `intent audit` ingest and the
  auditor contract, not the readiness gate — different surface, different
  owner, so a single record would have spanned two gates.

### 2026-08-30 — the lapse capture category (itd-182, hand-run at filing)

- **Proposal:** the record's own discipline failures are recorded — a lapse is
  a capture category, timestamped at the lapse rather than at write-up.
- **Initial routing:** two parts — the `lapse` value in capture's validated
  category list (capability | intent, itd-182, one enum line); the first three
  lapse entries (not an intent | ledger captures, written at the outset).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** the smallest record of the cycle, and the only one whose code part
  landed ahead of its intent — the enum line went in first so the three
  entries had a category to be filed under.

### 2026-08-30 — the cold-reading input assembler (itd-183, hand-run at filing)

- **Proposal:** the cold reading sees exactly what the assembler passes —
  positive inclusion, field projection, and a per-run manifest.
- **Initial routing:** four parts — the assembler with its per-position include
  table and field projection (capability | bundle-member intent, itd-183); the
  per-run manifest (same record, it is the assembler's own output); the
  read-block eval (capability | its own intent, itd-186); the amnesia eval
  (capability | its own intent, itd-187).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** SPLIT, proposed and confirmed — the two evals to their own
  drafts.
- **Notes:** the split is on falsifiability: an eval whose oracle reads the
  assembler's include table can only assert that table. The two assembler
  rules ruled the same day stay inside this record — they make the include
  list derivable rather than remembered.

### 2026-08-30 — the four cold-reading definitions (itd-184, hand-run at filing)

- **Proposal:** four cold-reading definitions over one blindness core — each
  position licenses a different output, and none may hold another's licence.
- **Initial routing:** one part — four agent definitions holding object,
  question, byte-identical core, regime value and item shape (capability |
  bundle-member intent, itd-184). The criteria the comparative definition
  consumes route out to itd-191 rather than into this record.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** the count of definitions and the count of contexts are different
  countings and are compatible — four instances within one detector context.
  The ruling is implemented as stated, not re-litigated at filing.

### 2026-08-30 — the cold-reading output contract (itd-185, hand-run at filing)

- **Proposal:** one ingest verb validates every cold-reading output, including
  what the reading was licensed to produce, not only what it saw.
- **Initial routing:** two workstream items collapsed to one part — the ingest
  verb with its strict schema and the supply-regime gate (capability |
  bundle-member intent, itd-185), so the read-block and the contract are
  written in one place.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS, as one record.
- **Notes:** the regime gate is the enforcement half of
  `widen-options-never-recommend`, whose promotion moves to the staged rung in
  the same filing. Whether the signatures lint cleanly in practice stays an
  open question inside the record rather than a routed-out part.

### 2026-08-30 — the read-block eval (itd-186, hand-run at filing)

- **Proposal:** planted warm content that reaches a reading fails the build
  loudly.
- **Initial routing:** one part — the sentinel fixture state, one plant per
  warm location class, and field-level absence assertions with an oracle
  independent of the include table (capability | intent, itd-186).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** SPLIT, as the first of the two instruments taken out of the
  itd-183 proposal; confirmed.
- **Notes:** separate because it carries its own claim and its own verdict.
  Folding it into the assembler would put the falsifier inside the thing it
  exists to falsify.

### 2026-08-30 — the amnesia eval (itd-187, hand-run at filing)

- **Proposal:** the same state assembled twice is byte-identical, so no case
  run is spent evidencing amnesia.
- **Initial routing:** one part — the double-assembly comparison with the
  manifest excluded, and the determinism preconditions it enforces on the
  assembler (capability | intent, itd-187).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** SPLIT, the second instrument out of the itd-183 proposal;
  confirmed.
- **Notes:** filing it as a repository eval is exactly what keeps amnesia off
  the closing case run's list of properties — the routing decision and the
  epistemic claim are the same decision here.

### 2026-08-30 — the scribe context (itd-188, hand-run at filing)

- **Proposal:** machine assistance in maintaining the ledger, without any
  context that holds both ledger content and a reading.
- **Initial routing:** three parts, all routed to one record — the scribe
  definition with the assembler's inverse access rule; the fidelity-flag
  permission and the contribution stamp; the hand-run protocol until the
  ingest verb lands (capability | intent, itd-188, the last part marked
  [HAND]).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** kept whole because each part qualifies one access rule rather than
  standing alone. The contribution stamp is explicitly the precursor of
  itd-178's keys and retires when they ship, which is why it is staging inside
  this record and not a record of its own.

### 2026-08-30 — step-2 admission records (itd-189, hand-run at filing)

- **Proposal:** what the widening reading proposes is admitted or declined on
  the record — grounds on admission, dispositions on declines, and surprises
  as their own entries.
- **Initial routing:** three shapes collapsed into one schema-only record —
  the admission-grounds record, the declined-proposal disposition, and the
  surprise entry (capability | intent, itd-189); schema this cycle, command
  enforcement next.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** [HAND] this iteration — no reading runs, so there is nothing to
  record yet. The surprise entry is deliberately a third shape rather than a
  disposition variant: the reading's output, the researcher's response, and
  the surprise that occasions abduction are three acts.

### 2026-08-30 — the claim recording gradient (itd-190, hand-run at filing)

- **Proposal:** an intent's three claim kinds carry three recording
  requirements, and the readiness gate holds them.
- **Initial routing:** one part — the gradient, the nullity grammar, the
  forward-only population rule and the discipline-kind exemption (standing rule
  | discipline record, itd-190), `builds_on` itd-1.
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** SPLIT, the rationale-and-staging half of the itd-177 proposal;
  confirmed.
- **Notes:** routed to a discipline rather than a principle because it imposes
  an acceptance gate every other intent inherits, which is the discipline
  family's own test. itd-1 already owns the criterion claim, so the gradient
  extends a rule rather than founding one.

### 2026-08-30 — the selection criteria (itd-191, hand-run at filing)

- **Proposal:** a candidate is characterised and selected against criteria the
  record states, never criteria supplied at invocation.
- **Initial routing:** one part — the six-criterion slate, amendable only by
  ordinary discipline amendment, consumed by the comparative definition
  (standing rule | discipline record, itd-191).
- **Confirmed routing:** confirmed by the orchestrator under the
  facilitator's standing authorisation, decision (20) of 2026-08-28, no
  per-run human confirmation — the autonomy is itself under observation this
  cycle.
- **Verdict:** FILE-AS-IS.
- **Notes:** a taxonomy ambiguity the record states about itself — these
  criteria govern selection rather than delivery, so the discipline family is
  the nearest home rather than an exact fit, filed there in preference to
  minting a record family for one record. Feeds the open question on the enum.

### 2026-08-30 — the exclusion floor (itd-194, hand-run at filing)

- **Proposal:** the cold-reading exclusion floor leaks, on ten records, and
  itd-183 shipped over the residue under a facilitator ruling that the floor be
  carried as its own intent.
- **Initial routing:** four parts. (1) The capability: the include table
  refuses what the floor cannot parse, so admission and comprehension describe
  one set (intent, itd-194), `builds_on` itd-183. (2) The trust rule: an
  exclusion control asserts only what it can prove, so a manifest may not claim
  a refusal the floor did not perform (ADR + brief invariant). (3) The stance:
  a control that declines to run must say so rather than report a clean pass.
  (4) The plumbing: the include table's narrowing is a scope decision it makes
  and the floor inherits unstated, which belongs in the brief.
- **Confirmed routing:** confirmed by the orchestrator under the facilitator's
  standing authorisation, decision (20) of 2026-08-28, no per-run human
  confirmation. The design fork underneath part (1) was NOT absorbed into the
  ceremony: iss-2608301450065320 states the remedy is a design question and
  declines to pick, so it was put to the facilitator, who ruled on 2026-08-30
  for narrowing admission rather than widening the floor's parse.
- **Verdict:** SPLIT, into (1) and (2); (3) files nowhere and (4) rides with
  the ADR.
- **Notes:** part (3) is the calibration's own result this run. The stance is
  already held by the `loud-staging` principle, whose letter covers a stage that
  no-ops or degrades saying so, and the floor declining to scan while the
  manifest reports exclusion is that principle's exact shape. Routing it to a
  new principle would have been a third copy of a rule the repository already
  states once, so the hand-run cites `loud-staging` instead of minting against
  it. That is the first time this table has retired a part by finding its home
  already occupied, and it is the outcome the one-canonical-primitive rule
  predicts should be common.

### 2026-08-30 — the review-round cost calibration (hand-run at recording)

- **Proposal:** the maximal review discipline run in cycle 1 was an experiment
  to measure verification overhead; the evidence is in, and what it says should
  bind the remainder of this phase and future phases in abcd and abcd-managed
  repos.
- **Initial routing:** three parts. (1) The stance — review effort scales with
  what CHANGED, not only with what is being crossed (principle). (2) The
  evidence — per-intent commits, rounds and diff sizes, the token accounting,
  and the delta-versus-full-diff waste (dated research note). (3) Any tooling
  that would scope a review to the delta mechanically (a future capability,
  not filed).
- **Confirmed routing:** confirmed by the orchestrator under the facilitator's
  standing authorisation, decision (20) of 2026-08-28. The facilitator set the
  frame explicitly: run it all-in first to see the overhead, then state what
  should be done with the evidence in hand.
- **Verdict:** SPLIT into (1) and (2), with (3) recorded as a future rung
  inside the note rather than filed.
- **Notes:** part (1) did NOT mint a principle. `adversarial-review-scales-
  with-blast-radius` already holds the stance for record crossings and simply
  said nothing about build rounds, so the run EXTENDED it with a build-round
  half rather than adding a near-synonym beside it. That is the second
  consecutive hand-run to close a part by finding the home already occupied
  (the previous one retired a stance into `loud-staging`), which is now enough
  of a pattern to say the table's most common non-trivial outcome is
  consolidation rather than minting.

### 2026-08-31 — a claim about behaviour is executable (itd-195, hand-run at filing)

- **Proposal:** prose stating how another part of the codebase behaves is backed
  by something that runs, or it is not written; and the existing corpus is swept
  for the shape.
- **Initial routing:** three parts. (1) The rule every change inherits, with a
  gate (discipline record, itd-195). (2) The codebase-wide sweep, which is the
  rule's own staging work rather than a separate capability. (3) The stance —
  checked against the principles shelf first, per the last two runs.
- **Confirmed routing:** confirmed by the orchestrator under the facilitator's
  standing authorisation; the facilitator asked for the filing directly
  ("record it as a future intent ... this probably becomes a discipline"), so
  the routing question put to them was the SHAPE, not whether to file.
- **Verdict:** FILE-AS-IS as a discipline, with the sweep carried inside it.
- **Notes:** part (3) is the interesting one and it did NOT close the way the
  last two did. The shelf holds two near neighbours and neither is the home.
  `enforcement-claims-are-facts` forbids describing a gate that does not run —
  a claim about EXISTENCE, judged true or false when written. This rule is about
  a claim STAYING true, which that one cannot reach, because a comment can be
  exactly right the day it is written and false six months later.
  `guards-prove-themselves` is the same instinct scoped to refusal paths. So the
  new record is the GENERAL form and the two adopted principles are its special
  cases; it is filed beside them with that relationship stated, and if adopted
  they should say they are instances of it. Three consecutive hand-runs have now
  turned on "is the home already occupied" — twice yes, once no — which is
  becoming the table's most load-bearing question rather than an afterthought.

### 2026-09-02 — the Iteration 2 cold-reading intents (hand-run at filing, eight proposals)

- **Proposal:** the eight capabilities the design documents require before
  Iteration 2 can open: the comparative channel, the admission and surprise
  verbs, the scribe verbs, the reading-occasioned origin, the calibrated
  presets, the reframe record, the knowledge-record extension, and the
  condition disposition from a reading run.
- **Initial routing:** one intent each, with every part named as capability.
- **Confirmed routing:** the record-discipline adversarial review, run before
  the interview under the maintainer's instruction to plan the eight into
  specs, split two trust rules, one ruling, one record-architecture decision
  and one piece of brief plumbing out of the intents: the
  comparative channel's positional exception to the prior-run exhaust (ADR plus
  brief invariant), the two-sessions property behind the scribe (ADR plus brief
  invariant, with the bundle-shape change as brief plumbing), the rule over
  every construal rewrite (ADR refining adr-55, or a discipline), and the
  principles family becoming a declared record store (ADR on the adr-30
  pattern). Each is captured as an issue in the same change and flagged in the
  intent it left. The scanner fix for absence as a class was routed out of the
  admission intent to its two existing issue records, which is a consolidation
  on the pattern of the three preceding runs rather than a split, so the
  admission intent counts as filed as-is. The maintainer confirmed
  the routing by instruction to file and plan; the reversal flags (itd-199's
  comparative-preset refusal withdrawn, itd-186's exhaust rule gaining an
  exception, adr-55 refined) stay advisory until adopted.
- **Verdict:** SPLIT on four of eight (comparative, scribe, reframe,
  knowledge); FILE-AS-IS on the other four (admission, origin, presets,
  condition), each with typed `refines` links to the record it extends.
- **Notes:** every split was the same shape, a trust rule riding inside a
  capability, which is the failure the table exists to catch and the first
  time it has caught four in one run. None of the eight found its home already
  occupied, unlike the three preceding runs; the record has no comparable
  capability for any of them, which is consistent with the design documents
  having scheduled them for a later iteration.

### 2026-09-08 — the OpenAI-compatible api oracle adapter (hand-run at filing, one proposal in two framings)

- **Proposal:** one capability offered in two framings across consecutive
  prompts — "an OpenRouter api adapter", then "an api adaptor for a local
  server (Gropius)". Both name the same record: abcd reaching a model over a
  direct HTTP API, adr-25's `api` oracle-backend shape, with the provider
  (cloud aggregator vs localhost MLX server) as configuration.
- **Initial routing:** the adapter as the intent (refining adr-25, sibling of
  itd-6's mcp-shape adapter); backend resolution via `oracle.backend` config
  as brief plumbing already designed; provider-credential handling as covered
  by existing scanner/redaction invariants (itd-152, itd-28) unless key
  storage becomes abcd's job; the host-delegated-default stance as already
  settled by adr-25. The ahoy-time "probe OpenRouter and offer it" discovery
  behaviour surfaced as a second part inside the proposal.
- **Confirmed routing:** the human confirmed the generic
  provider-agnostic intent (not a Gropius-only narrow one), and routed the
  OpenRouter discovery-and-offer behaviour OUT to a captured issue
  (iss-2609081951416843) rather than folding it into the intent's acceptance
  criteria. No split: every piece kept its initial home. The intent filed as
  itd-2609081951381895 with the first wired provider the local Gropius MLX
  server and OpenRouter named as config-only.
- **Verdict:** FILE-AS-IS, with one part (ahoy discovery-and-offer) captured
  separately at the human's choice.
- **Notes:** the same proposal arriving twice under two provider framings was
  itself the decomposition signal — the run turned on recognising that
  "OpenRouter" and "Gropius" are values of one configuration axis, not two
  capabilities, so the choice put to the human was generic-vs-narrow rather
  than capability-vs-trust-rule. Second run in a row where the home was
  already occupied (adr-25 names the shape; itd-6 is the sibling adapter) and
  the work was filling an existing slot, not minting a concept.

### 2026-09-09 — the lifeboat widens to narrower sources (hand-run at filing)

- **Proposal:** "expand the lifeboat mechanics to also cover (beside entire
  repos) a worktree, lab session, and otherwise abandoned feature
  test/experiment/implementation" — the widening the press release had
  recorded that morning under the not-yet-real marker.
- **Initial routing:** one capability intent (narrower sources); source-kind
  plumbing and the git-assuming acceptance rows to the brief's disembark
  chapter as a refinement of adr-35; the harness-name confinement on a pack
  from a lab home as already covered by adr-39 rule 6 and scan-before-write,
  flagged rather than filed; the graveyard's tier-0 reading of abandoned
  branches noted as existing behaviour (adr-35 §7). Typed links: refines
  itd-88 and adr-35; touches the 2026-08-31 lab convention, the unfiled
  capstone lab intent, itd-118 and itd-8. No reversal.
- **Confirmed routing:** the human SPLIT by source kind — git sources
  (worktree, branch, abandoned feature work) as one intent, the lab session
  home as another, because the second source is not a repository and its
  packer waits on the lab verb family. Filed as itd-2609090746410233 and
  itd-2609090746414083. The plumbing and trust parts kept their initial homes.
- **Verdict:** SPLIT (proposed FILE-AS-IS; the initial routing did not
  survive on the count of intents, survived on every other part).
- **Notes:** the split axis was the SOURCE's nature (git vs non-git), not a
  trust rule inside a capability — a new split shape for the corpus. Third run
  in a row where the home was already occupied: adr-35 owns the mechanics,
  itd-88 the coverage readout, and both intents fill slots those records left
  rather than minting a concept.
## 2026-09-09 — sub-agent transcript capture (itd-2609090559376002)

- **Proposal:** the transcript store keeps only the top-level session
  transcript, so every sub-agent transcript is missed. Measured on this
  machine's corpus, that is roughly three quarters of all recorded bytes.
- **Initial routing:** five parts. The capture capability to an intent; the
  lineage representation (explicit fields for the spawning session and agent
  kind, against the composite identifier already in hand-use) to an ADR
  refining adr-29; the migration of existing composite records to the intent's
  spec; a cross-repo ingest seam to its own record; and a candidate principle
  about a record being reachable from the identifier a reader holds.
- **Confirmed routing:** the product thinker adopted the SPLIT, then widened
  the intent twice in the same session: reconstruction of a session as one
  agent-readable artefact, and a telemetry file beside it. Both were folded
  into the intent rather than split out, because neither is a separable
  capability: an artefact nothing can read is not a reconstruction, and the
  telemetry is derived from the same bytes in the same pass. The cross-repo
  ingest seam, initially routed out as its own record, came back INTO the
  intent when the product thinker specified that reconstruction is repo-wide
  and covers the history already on disk. The candidate principle was not
  filed; it reads as the ADR's rationale rather than a standing stance.
- **Verdict:** SPLIT, but a narrower split than proposed. One intent
  (capture, ingest, reconstruction, telemetry), one ADR (lineage), one issue
  already filed as the source record. Typed links: `refines itd-59`,
  `refines adr-29`.
- **Notes:** the first run where the initial routing was too aggressive rather
  than too coarse. Three of the five parts were re-merged into the intent by
  the human, and the re-merge was correct each time: the parts were stages of
  one user-visible capability, not separable capabilities, and splitting them
  would have produced records that could not ship independently. The table
  caught the one part that genuinely was a different record type (the lineage
  decision), which is what it exists for. A reversal flag was raised and stands
  advisory: itd-59 records interactive-session capture as already solved, which
  the measurement contradicts for everything below the main thread. The orphan
  case (transcripts whose repository no longer exists, about a quarter of the
  projects here) surfaced only during the interview and not in the initial
  routing, which is a gap in the pre-pass worth noting: the table asks where
  each part lives, not what the part cannot represent.

### 2026-09-11 — lifecycle symmetry across record families

- **Proposal:** all artefacts must be consistent where possible: issues, specs
  and intents should close the same way, and since issues are minted to avoid
  conflicts, specs, intents, ADRs and everything else should be minted the same
  way.
- **Table:**

  | Part | Type | Home |
  | --- | --- | --- |
  | Every write-side family mints through one allocator | already shipped | verify only (adr-45, `recordid.Minter`) |
  | `CLAUDE.md` states ADRs keep a hand-numbered ordinal | defect | issue `iss-2609111002410678` |
  | Terminal moves are asymmetric across families | capability | intent `itd-2609111003026787` |
  | Supersede has no verb for intents or ADRs | capability | same intent (maintainer's routing) |

- **Links:** `related_adrs: adr-45`, cited by analogy. The first routing said
  `refines`, which is wrong twice: `refines` is not a field the schema knows
  (`internal/core/lint/schema.go:113-115`), and adr-45's five rulings are about id
  allocation, which this narrows none of. `related_intents: itd-34` was MISSED at
  routing and is the run's blocking defect — see the correction below.
- **Corrected after the two adversarial reviews (2026-09-11).** The run's
  routing was WRONG in one part and the table's own method produced two false
  numbers. Recorded here because the calibration corpus is worth less if it only
  records the runs that went well.

  **The blocking miss:** the table asserted "Supersede has no verb for intents or
  ADRs". Half wrong. `itd-34` sits in `planned/` and already specifies
  `/abcd:intent reclassify --kind superseded --by`, with a richer contract
  (`kind_at_supersession`) than the draft proposed. The run's own stated lesson —
  check whether each part is already shipped before routing it — was applied
  against SHIPPED CODE only, never against PLANNED RECORDS, and that is exactly
  the blind spot that produced the duplicate. The lesson generalises further than
  it was written: check the record store, not just the tree.

  **Why nothing caught it:** the draft omitted `## Prior Art`, which
  `intents/README.md:206-209` makes required, and which exists precisely to
  surface this. Four of the five minted-era drafts carry it; this was the only one
  without.

  **Two false numbers**, both from counting directory entries rather than
  records: "7 superseded intents" (6 records plus a `README.md`) and "60 ADRs
  carry a superseded edge" (5 carry an edge; 60 was the file count, and every ADR
  carries `superseded_by:` as a null-initialised schema field written at mint by
  `decide.go:222`). A count of files is not a count of acts.

- **Verdict:** SPLIT, confirmed by the maintainer, who chose one intent plus one
  issue over three offered alternatives (a single intent carrying the minting
  audit as a criterion; two intents split by act; hold and file nothing).
- **Notes:** the first run where a whole half of the proposal was found ALREADY
  SHIPPED. The minting half needed no record: every write-side family already
  holds a `recordid.Minter` and names its family tag, `core/decide` last on the
  2026-09-01 ruling. The corpus reads as mixed (295 sequential ids against 34
  minted) only because minting is forward-only, which is a property of ids as
  citations rather than evidence of a split surface — a distinction a table that
  counted filenames would have got backwards.

  That finding was only reachable by measuring the tree and reading the package
  map before routing. A decomposition run from the proposal's own words would
  have filed an intent to build what exists. Worth generalising into the
  protocol: check whether each part is already shipped BEFORE routing it, not
  after.

  The run also turned up a defect the proposal did not mention and could not
  have: `CLAUDE.md` asserts the exact opposite of the shipped minting behaviour,
  in the file the rules loader puts before every session. The table caught it
  because verifying "already shipped" meant reading both the code and the rule
  that describes it, and they disagreed.

## 2026-09-15 — four release-cycle deferrals elevated to intents

- **Proposal:** four findings deferred at the v0.9.0 cut as capabilities rather
  than defects: the release flow for a non-plugin managed artefact, an errata
  disposition for durable records, a surface counting owed fidelity reviews, and
  a claim record for which session holds which worktree.
- **Initial routing:** all four to intents, each promoted from its issue so the
  back-edges are stamped rather than narrated.
- **Confirmed routing:** the product thinker confirmed all four as intents in one
  instruction, after reviewing the deferrals classed by the reason each was not
  fixed. No part was split out: none carries a trust rule or a stance separable
  from the capability, and the plumbing each needs lives inside its own spec.
- **Verdict:** FILE-AS-IS on all four.
- **Notes:** the first run in this corpus where the routing question was asked
  of a whole class at once rather than per proposal, and the class had been drawn
  by the reason for deferral rather than by subject. The routing held because the
  class was already "capability wearing a defect's clothes": the classification
  did the decomposition's work before the table was drawn. Worth noting as a
  pattern: a deferral classed honestly is most of a routing.

## 2026-09-15 — append-only logs conflict on every merge (iss-2609100507439414)

- **Proposal:** a managed repository's `.abcd/work/DECISIONS.md` conflicted on
  the first two of 27 branch merges in a single day's autonomous run, and
  `CHANGELOG.md`'s `[Unreleased]` section conflicted on four of the eight merges
  that carried an entry. abcd had answered both halves for itself — a union
  merge attribute for the log, a derived changelog for the cut — and neither
  answer travelled to a repository it manages.
- **Initial routing:** one capability, framed as propagation. Scaffold the union
  attribute into a managed repository at adoption time, and give the changelog a
  per-change fragment directory; the shape change to the decisions log was listed
  as an alternative in the source record's own "wanted" paragraph, costed as "a
  new id family" and not routed anywhere.
- **Confirmed routing:** the product thinker reframed the question before
  routing it: not how abcd propagates its two workarounds, but why these
  two files conflicted when five record families did not — and the answer is in
  the run's own positive finding, iss-2609100508570803: the two that conflicted
  are the two single append-to-the-bottom files, and the five that did not are
  all one file per entry. That makes the capability a shape change (the decisions
  log becomes a folder of minted records with an assembled index, in abcd and in
  every managed repository) and lifts a shape rule out of it (a decision is a
  record, minted like every other, stored one per file; the index is derived and
  never appended to). Capability → itd-2609151138388536; shape rule →
  adr-2609151138420062. The changelog half was NOT folded in: union is the wrong
  remedy there rather than an unapplied one, and abcd's own answer to it —
  derive the changelog from records at the cut — is a capability a managed
  repository cannot yet use, which is itd-2609150819432059, already filed.
- **Verdict:** SPLIT. One intent, one ADR, the source issue and its positive
  sibling as the evidence, and an existing intent named as the companion that
  closes the other class. Typed links: `related_adrs` adr-2609151138420062,
  `refines` adr-45 (a sixth caller of the id seam, unchanged), `promoted_from`
  iss-2609100507439414.
- **Notes:** the routing changed because the question changed, and the table did
  not catch it — the table asks where each part lives, and every part of the
  proposal as framed lived in one capability. What surfaced the better question
  was the deferral reason already written on the record at the v0.8.0 cut, which
  said in as many words that scaffolding a merge attribute into somebody's
  repository unasked is the act this project's own rule about user-owned space
  tells it to think twice about. A deferral classed honestly named the objection
  to the workaround, and the objection is what made the shape option visible. The
  2026-09-15 run above noted that a deferral classed honestly is most of a
  routing; this is the sharper form of the same observation — it can also be most
  of a reframe. Second note: the evidence for the split was a positive finding.
  iss-2609100508570803 was filed as an observation, not a defect, and it is the
  measurement the whole decision rests on; had it not been recorded, the
  comparison between the two shapes would have had to be reconstructed from
  memory.

## 2026-09-15 — closing a spec ships its intent (iss-2609100508566552)

- **Proposal:** `abcd spec close` moves the spec to `closed/` and, as its
  close-hook, the intent from `planned/` to `shipped/`. A session in an
  autonomous run met a spec that was complete against an intent whose acceptance
  criteria were roughly half met, and stopped rather than close — correctly, since
  every move available to it would have produced a false record.
- **Initial routing:** three options, all of them capabilities, all of them
  changes to what the verb does. Close the spec while leaving the intent planned,
  with the reason recorded on the intent; or split the intent at close, minting a
  successor intent for the unmet criteria and shipping the delivered half; or,
  failing both, make the close refuse — or demand an explicit acknowledgement —
  when the criteria are visibly unmet. The first two are the source record's own
  "wanted" paragraph; the third is its fallback.
- **Confirmed routing:** the product thinker reframed the question before routing
  it: not what the verb should do when an intent is half delivered, but what
  the relationship between an intent and its specs is — and the answer is 1:n. An
  intent that has been thought through stands as written, so a spec that delivers
  part of it is closed on its own terms and a new spec is minted for the
  remainder and attached to the same intent; the intent ships when its last spec
  closes. That makes every one of the three initial options wrong in the same
  way: each keeps the 1:1 link and buys honesty by narrowing something — the
  intent, the shipped claim, or the operator's attention. Because it changes what
  closing a spec means everywhere rather than adding a capability, the confirmed
  routing is a DECISION RECORD plus one brief invariant and no intent:
  adr-2609151513118583, invariant 17. The source record stays open, annotated
  with the ruling, because the build is owed.
- **Verdict:** RULE, NOT CAPABILITY. One ADR, one invariant, zero intents. Typed
  links: `related_intents` itd-80 (the record that shipped the close-hook this
  narrows), `related_adrs` adr-26 and adr-31; the motivating issue and its
  adjacent finding iss-2609091732329046 are cited in prose, the shape an ADR
  already uses for an issue, since no frontmatter field carries that edge.
- **Notes:** the table did not catch this and could not have, which is worth
  recording precisely. It asks where each part lives, and all three proposed
  parts lived in one verb — they differ only in what `spec close` does next, so
  every decomposition of the proposal as framed returns the same home. What
  surfaced the better question was asking what the RECORD should be able to
  represent rather than what the verb should do: the state the field session was
  actually in — work finished, capability not yet whole — had no representation
  at all, and once that is the question the cardinality is the answer and the
  verb behaviour falls out of it. Second note: the rule arrived with a cost that
  a pure-capability routing would have hidden. Three readers assume one spec per
  intent, and one of them is the release cut's stale-intent refusal, which under
  the new rule would refuse a cut during exactly the partial delivery the rule
  exists to permit. Naming that in the ADR's consequences is what stops the
  invariant reading as free.

## 2026-09-15 — the committed banlist cannot exist when a repo most needs it (iss-2609100506269348)

- **Proposal:** on a fresh PUBLIC repository the committed banned-names layer
  cannot be created, because the visibility fence narrows only on positive
  evidence of tracked record files and the fence is what prevents that evidence
  from ever existing. The window in which the layer is unavailable is exactly the
  window in which a repository is being set up to ban a name.
- **Initial routing:** none, and that is the finding's own state. Three candidate
  reconciliations were left for a human to pick between in iss-176 — move the
  config outside the fenced namespace, carve a single un-ignore into a table with
  no exceptions, or declare the committed layer private-visibility-only — and the
  intent the adjacent record iss-223 was promoted into, itd-159, has sat as an
  unfilled skeleton since. The proposal as it reached the routing question was
  therefore "pick one of three", with the fourth shape (a committed-record
  declaration that suppresses the fence) stated in iss-223's own title and routed
  nowhere.
- **Confirmed routing:** the product thinker took the fourth shape and added a
  second capability the tree does not have. (a) A committed declaration lifts the
  fence, so the evidence the narrowing waits on becomes something a repository can
  give on its first commit. (b) A machine-global private banned-names list in the
  user-level home, applying across every repository on the machine — their own
  framing, from the observation that the home already exists and holds the other
  machine-scoped stores. It was made explicit before the ruling that a home list
  cannot be seen by CI and therefore cannot rescue the committed layer; they chose
  BOTH halves with that limit stated, which is what makes them one record rather
  than two. Capability → intent promoted from the issue, itd-2609151516525843,
  `impact: additive`, left in drafts. A shared or multi-user home was held OUT of
  scope as the product thinker's own open question.
- **Verdict:** FILE-AS-IS, one intent carrying both halves. No rule was split
  out: the trust rule this case sits under is already ruled — adr-56, an
  exclusion control asserts only what it can prove — and the intent `refines` it
  rather than restating it, since what changes is that the control is given a
  fact it CAN prove, not what it may assert. Typed links: `builds_on` itd-74 (the
  shipped two-layer banlist), `refines` adr-56, `promoted_from`
  iss-2609100506269348.
- **Notes:** the run's most useful signal is a variant of the table's
  "is the home already occupied" question, which has now turned three consecutive
  hand-runs. Here the home was occupied by a SKELETON: itd-159 exists, names the
  right shape in its title, and contains nothing — no press release, no criteria,
  no mechanism. An occupied home that is a skeleton reads as coverage to a
  scanner and as nothing to a builder, and the table as drawn cannot tell the two
  apart. Second note: the widening again came from the product thinker rather
  than from the decomposition, as it did on 2026-09-09, and again it was correct
  to fold rather than split — the two halves are one user moment (declare a name
  you must never publish, and have the declaration take effect), and the second
  half cannot be stated honestly without the first half's limit beside it. Third:
  this is the first entry in the corpus where the initial routing was not a
  proposed decomposition at all but an unmade choice left in a record, which is
  its own failure mode — three candidates and no owner is indistinguishable, from
  the outside, from a question nobody has asked.
### 2026-09-15 — interview context shown before every question (hand-run at filing)

- **Proposal:** whenever a user is interviewed, provide the appropriate
  context: before asking whether acceptance criteria stand, show them; for
  every interaction during the interview.
### 2026-09-15 — messaging between sessions on one machine and one local network (hand-run at filing)

- **Proposal:** the best way for a local setup that lets agents communicate
  across user accounts and machines on the same network; whether Hermes or
  OpenClaw answer it; whether abcd can carry it, given that abcd comes with
  basic functionality and an external dependency brings full power.
- **Table:**

  | Part | Type | Home |
  | --- | --- | --- |
  | The material under decision is shown in full before each question, at every interview step | capability | intent `itd-2609151541116052` |
  | "Never ask about a text the reader cannot see" as a standing rule | stance | GRILL domain in `.abcd/rules.json`; the bundled default when itd-201 ships |
  | The `/abcd:intent` interview steps say "summarise back" and "walk every bullet"; make "show it first" explicit | plumbing | `commands/intent.md` |

- **Links:** `refines itd-201` (the draft that governs how a question is asked:
  one at a time, one sentence of context, an example per option). No reversal.
- **Verdict:** proposed SPLIT-or-AMEND with four options offered (new intent
  refining itd-201; amend itd-201's draft; GRILL rule only; decide later); the
  maintainer chose a NEW INTENT. Routing survived as one of the offered options,
  not as the table's first line, which had left the choice open.
- **Notes:** the proposal came from the maintainer's own experience of being
  asked "does this criterion stand?" with the criterion out of view. The stance
  and plumbing parts are not filed with the intent; they follow when it is
  planned, because a rule written before the intent it enforces is the shape
  itd-201's own filing avoided.

### 2026-09-15 — advisories publish with the release that fixes them (hand-run at filing)

- **Proposal:** a process so that security advisories are captured, resolved,
  and automatically published once a new release is cut with their fixes;
  perhaps captured as an intent.
- **Table:**

  | Part | Type | Home |
  | --- | --- | --- |
  | The release cut publishes each draft advisory whose fixing record shipped in the cut, and closes one whose record was closed as won't-fix | capability | intent `itd-2609151658486398` |
  | A security record names its advisory in a typed field, not only in its slug and prose | plumbing (schema) | issue `iss-2609151703088754` (split out at the routing) |
  | Publishing needs the forge token; `launch ship` never publishes, so the act belongs to the release workflow | trust rule, already recorded | unchanged; a scope condition on the intent |
  | An advisory's specifics stay out of the committed record until it publishes | stance, already in the pilot note of 2026-08-27 | unchanged |

- **Links:** `builds_on itd-70` (release retention at ship time); the pilot
  note of 2026-08-27 names this publication step as its target and is cited by
  the intent. No reversal.
- **Verdict:** four options offered (one intent; SPLIT into intent plus schema
  issue; HOLD for one more hand-run; decide later); the maintainer chose SPLIT,
  so the typed field can land first on its own. The table had folded the field
  into the intent's spec; the routing moved it out.
- **Notes:** the trigger was a concrete gap found the same day: GHSA-gx3m is
  fixed in v0.8.0 and was still an unpublished draft five days after the tag,
  published by hand at the maintainer's word during this run. The three
  advisories triaged today ended in three different states (fixed and released;
  fix in progress; not a vulnerability, won't-fix), which is the case split the
  intent's criteria have to cover.
  | A shared-directory mailbox between sessions, across accounts and mounts, delivered by the prompt hook | capability | intent `itd-2609151838312703` |
  | An opt-in adapter to an embedded broker for push delivery and cross-machine reach | capability | intent `itd-2609151838327688`, sequenced after the mailbox |
  | "abcd comes with basic functionality; an external dependency brings full power" | stance | principle `basics-built-in-adapters-bring-power` |
  | The survey with its sources and rankings | reference | research note `2026-09-15-agent-messaging-on-a-local-network` |
  | A message from another account is untrusted input: signed, size-capped, sanitised, injected only from a mailbox the recipient owns | trust rule | an ADR at the mailbox's planning; not filed yet |

- **Links:** the adapter `builds_on` the mailbox; both refine the
  host-delegated-by-default boundary in the conventions. No reversal.
- **Verdict:** four options offered (SPLIT into two intents plus principle
  and note; one intent covering both halves; HOLD with the note and the
  principle only; decide later); the maintainer chose SPLIT. The table's
  routing survived as offered.
- **Notes:** two constraints arrived mid-run and reshaped the survey before
  it returned: local machine and local network only, and the
  basics-plus-adapter stance. The first removed the harness's own
  cross-machine path (vendor-relayed) from consideration; the second turned
  a ranking of transports into a pair of rungs. The named tools both turned
  out to be agent runtimes with their own peer protocols, not message paths
  for a foreign harness, which is the finding that made "build it into abcd"
  the answer rather than "adopt one of them".

## 2026-09-18 — per-task oracle routing (itd-2609170822093401, promoted from iss-2609170818061083)

- **Proposal:** configure the oracle choice by task (local model for some,
  harness decides for some, frontier or economy for others) and configure
  whether the harness may use sub-agents and how many. Filed as an issue,
  promoted to a draft, then two independent adversarial reviews
  (design/feasibility; record discipline) before the interview.
- **Table (reviewer-proposed, then confirmed):**

  | Part | Type | Home | Typed link |
  | --- | --- | --- | --- |
  | Routing rows: tier and fan-out per agent, layered bundled → machine → repo → `--route` | capability | this intent | refines adr-25; builds on itd-2, itd-2609081951381895 |
  | Every ingested payload names its model and agent count; refuse silence | capability | its own intent, `itd-2609180517121254` | this intent builds on it |
  | Fan-out ceiling declared on the agent contract, a row may only tighten | trust rule | agent contract (`capability_scope`); enforcement rides the provenance intent | refines adr-2609090636172016 |
  | Refuse-vs-fall-back on an unwired backend | standing stance | loud-staging, applied: fall back to the harness, announced on stderr and the receipt | — |
  | Which settings a provider accepts; refuse an unsupported one | plumbing of the adapter | `itd-2609081951381895` | — |
  | Learned routing across repos | capability | itd-17 refines this (declared rows are the floor) | refines |

- **Verdict:** SPLIT (provenance out to its own intent; fan-out enforcement
  and provider settings to their homes; learning stays itd-17). The human
  adopted the split, then reframed the capability twice in the same
  interview: from operator-written rows the host is asked to honour, to a
  proposal abcd ships and applies on consent with best-effort facilitation
  through configured providers and the harness as the loud fallback; then a
  per-invocation `--route` override for autonomous measurement runs, and
  provider settings layered connection → row → flag.
- **Routing survived?** Partly. The initial key (task class) fell to the
  design review (uneven distribution, no binary schema, proactive agents
  unroutable) and was re-taken twice — verb, then agent — as the frame
  moved from operator-written to abcd-proposed. The near-duplicate with
  itd-17 was resolved as `itd-17 refines this`. The fallback ruling
  reversed mid-interview (refuse → fall back loudly) when the human stated
  that the harness is always the fallback. The adr-25 reversal flag was ruled a refinement
  on the ground that acceptance of the proposal is the opt-in.
- **Notes:** the first run where the two reviews converged on the same
  finding (the binary has no enforcement site on a host-delegated step; the
  honest product is provenance) and the human's reframing dissolved it by
  adding a leg the binary does own. Reviewer evidence that the repo-wide
  `oracle.backend` is read by nothing was decisive and would not have
  surfaced from the record alone.

## 2026-09-20 — the implement verb (itd-2609201916151817)

- **Proposal:** "a new verb (implement) as a fully autonomous implementation
  run for a single intent, verifying that all design decisions have been
  made, then plan, implement, and validate autonomously using sub-agents
  (configurable), incl. for orchestration, implementation, validation;
  multiple agents using either claude CLI and/or opencode/openrouter models."
- **Table (as proposed):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | One verb runs a READY intent to delivered through orchestrator, implementer and validator sub-agents, configurable | capability | this intent | refines itd-29, itd-50, itd-2 |
  | "All design decisions made" as a precondition: no open question, no unanswered claim, not held | gate | refines the readiness gate; the answer verb and the held state are iss-2609200830002711 and iss-2609200830076665 | refines |
  | Validator independent of implementer | stance | evaluator-outside-the-loop, already a principle | cited, nothing new |
  | Agents run through the claude CLI or opencode/openrouter | capability | refines itd-2609170822093401 (per-agent model tier); the opt-in cli oracle rung | refines |
  | "Plan … autonomously" | reversal | the intent page rules `plan` never unattended; flagged for the human | reverses (flagged) |

- **Verdict:** SPLIT. The human ruled the reversal a flagged path (`--plan`
  allowed for a draft whose decisions are all recorded, default refuses,
  ADR owed before that path ships), routed the provider part to its own
  draft (itd-2609201916056194) that this one builds on, and adopted the
  four refinement links.
- **Routing survived?** Yes, with one widening: the proposal's "plan"
  became a flagged path rather than being struck or adopted whole, which
  neither the table's "reverses" nor a plain "refines" would have named;
  the three-way question (never / always / behind a flag) was what let the
  human answer it. The provider part went to a separate draft rather than
  into the planned model-tier intent, on the ground that a remainder spec
  on a planned intent widens what a human already signed off.
- **Notes:** the first run where the field evidence preceded the filing:
  four managed-repo sessions had hand-built the verb's shape (coordinator,
  implementer, three reviewers, adjudicator, pause-and-resume) in the four
  days before, and one of them asked for the recipe outright. The
  decomposition was faster for it; every part had a record to land on.

### Run: `abcd build next` and `abcd drain` (2026-09-21, product thinker's interview)

- **Proposal (as received):** "abcd implement next and abcd implement drain
  as two customised runs: 'next' asks the agent to pick the next intent to
  implement autonomously (and to record why it was picked) and 'drain' drains
  the ledger of issues that do not require a design decision. Conduct SOTA as
  part of the plan to write the intent."
- **Table (as proposed):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | A run that picks the next READY intent itself and records why | capability | new draft (itd-2609211116005482) | builds_on itd-2609201916151817 |
  | The ordering the pick uses | capability | itd-78 already claims the derivation | builds_on or refines itd-78 |
  | A run that drains the ledger of no-decision issues | capability | itd-82 (draft) is this idea; supersede or revive | supersedes itd-82 (flagged) |
  | The rule for "needs no design decision" | trust rule | ADR + brief invariant, owed before the path ships | refines the human-owns-decisions boundary |
  | "A machine-made choice records a falsifiable rationale" | stance | principle | new |
  | `implement next` already names the step interface | plumbing | the implement spec: rename the step or the run | edit |

- **Verdict:** SPLIT. The human revived itd-82 rather than superseding it
  (so the flagged supersession became an edit), filed the pick as a new
  draft that refines itd-78 (filters on edges, ranks on none), kept the
  trust rule as a decision record owed before ship (recorded as the drain
  draft's decision 4, the `--auto-plan` pattern), and folded the stance into
  the new draft's decision 5 ("computed, never composed") with no principle
  file written. The plumbing part became a ruling on the planned implement
  intent (decision 8): `build` for people, `implement` for the machinery,
  the step word renamed from `next` to `step`.
- **Routing survived?** Mostly. Two changes the table did not anticipate:
  the human renamed the whole family (`build` / `drain` / `implement`) from
  a naming question the table had filed as plumbing, and the drain's
  hand-back was routed by kind on the human's own objection that an issue
  is not always a user moment, which turned "promote to intent" into the
  itd-84 routing itself applied at run time. The principle part did not get
  a file; whether it deserves one is left to a later recall.
- **Notes:** the SOTA pass ran independently before the interview
  (evaluator outside the loop) and changed two answers the human would
  otherwise have been asked cold: the ordering (readiest-first, on the
  psychometrics and the dotnet/runtime evidence, over oldest- or
  severity-first) and the rationale's form (computed facts, on the
  audited-ADR failure rate). Questions asked: seven, one at a time; two
  answered with a clarification instead of an option, both taken as the
  answer. One capture filed for a part outside the proposal (the
  person/agent verb split, iss-2609211119023345).

### Run: the fourteen specless planned intents and the two run drafts (2026-09-21, product thinker's interview)

- **Proposal (as received):** "interview me on all remaining intents so that
  the autonomous run can include them, too" — scoped by the human to the
  fourteen planned intents with no spec plus the two drafts of the same
  morning (`abcd build next`, `abcd drain`).
- **Table (as run, one row per record; the routing was the first question
  each time):**

  | Record | Verdict | Home |
  | --- | --- | --- |
  | itd-24 reflect | FILE-AS-IS (re-planned) | intent; two open questions ruled |
  | itd-27 grill | RETIRE | superseded by itd-94 (the planning interview) |
  | itd-28 reviews | SPLIT | the pin and the staleness view kept as the intent; the store, the redaction and the verifier dropped to what the record already holds |
  | itd-34 kinds | SPLIT | the shipped kinds read, not built; the bundle command and the reclassify verb kept |
  | itd-36 memory | CLOSE AS DELIVERED | three remainders to the ledger |
  | itd-42 coherence | FILE-AS-IS (re-scoped) | the itd-84 pre-pass |
  | itd-48 fidelity roles | SPLIT | consistency pass kept; shape role to itd-34's lint; overlap to itd-42 |
  | itd-50 loop | FILE-AS-IS (re-scoped) | build's last stage |
  | itd-53 owed drainer | FILE-AS-IS (re-scoped) | one bounded command; the gate to itd-2609150819445595 |
  | itd-58 verdict | FOLD | an invariant on the build intent (decision 9) |
  | itd-6 RepoPrompt | FILE-AS-IS (re-filed) | one opt-in reviewer adapter |
  | itd-7 RP workspace | HOLD | waits on itd-6 |
  | itd-63 wizard | FILE-AS-IS | intent; three open questions ruled |
  | itd-69 lockstep | CLOSE AS DELIVERED | nothing owed |
  | build next | FILE-AS-IS after two reviews | intent; three rulings on the reviews' findings |
  | drain | SPLIT after two reviews | intent; the issue key to the build intent (decision 10); the eligibility rule to a decision record the spec mints |

- **Verdict:** nine re-planned and READY, two closed as delivered, two
  retired (one folded), one held, two planned after review. A question the
  human raised mid-interview (whether phases survive bundles) was routed to
  a new draft (itd-2609211913453478) rather than answered in passing.
- **Routing survived?** Largely. Three rows moved from where the table
  first put them: itd-58 went from "keep as its own record" to a fold, on
  the observation that the build intent lacked the invariant in so many
  words; itd-53 went from "retire" to "one command", on the human's want
  for the run's batch 0 to have a verb; drain's lane went from "the loop
  stays intent-only" to "the loop grows an issue key", on the design
  review's first finding, which the human ruled rather than the table.
- **Notes:** the two adversarial reviews on the run drafts changed the
  records more than the interview did (seventeen findings applied); the
  design lens caught false premises (a field that does not exist; a lane
  keyed to the wrong record family) that no question to the human would
  have surfaced. The "close as delivered" row is a shape the run file's
  batch 0 hunts for among READY intents and cannot reach among specless
  ones; iss-2609211738504433 records the gap. Fourteen records took three
  hours of the human's time at one question per turn.

### Run: the vocabulary rulings and eight new records (2026-09-21, evening, product thinker's interview)

- **Proposal (as received, in turns):** "do we need new intents for what we
  just decided?"; then CLI discoverability for humans and agents; the help
  sentence per verb; whether 53 verbs all make sense; the website for any
  managed repo; the status-line badge; doubles at filing; the abcd labs;
  never "the maintainer".
- **Table (as run):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | Retire phase, milestone, roadmap; two axes; issues have no spec; batch is internal | decision | adr-2609212115255771 supersedes adr-9 | reverses (confirmed) |
  | The map page, the glossary entries, the lint | capability | itd-2609211913453478 (planned) | builds_on itd-34 |
  | Now / Next / Later status block | capability | new itd-2609212103568351 | builds_on the map, the pick |
  | Steps below a spec | capability | new itd-2609212103565953 | builds_on the build machinery |
  | target_release | capability | new itd-2609212103572513 | builds_on the map |
  | Grouped help, agents block | capability | itd-146 widened and planned | related consolidation, sentence |
  | One sentence per verb | capability | new itd-2609212113220149 | builds_on itd-146 |
  | Verb consolidation | capability, breaking | new itd-2609212130136102 | related the four renames |
  | The badge guarded and reset | capability | new itd-2609212130146198 | builds_on itd-200 |
  | One verb to a live site | capability | itd-2609061543533170 written and planned | builds_on the status block |
  | Doubles linked at filing | capability | new itd-2609212137116617 | builds_on itd-84, itd-42 |
  | Never "the maintainer" | capability + lint | new itd-2609212137129937 (captured for the run, no sweep) | builds_on the badge |
  | abcd lab | capability | new itd-2609212137128014 from the capstone draft | builds_on itd-22 |
  | Four lab findings | issues | two captured (guard workdir; short banlist fragment), two already fixed | |

- **Verdict:** SPLIT throughout; one reversal (adr-9) confirmed by the
  human at the question, not inferred.
- **Routing survived?** Two moves against the first table: Now/Next/Later
  was first offered as a roadmap bucket and became a status block on the
  research pass's own challenge (a second name for the shelves); the badge
  was first offered as event-derived and the human ruled verb-set,
  guard-enforced, hook-reset. Steps were offered three ways and named by
  the human for the loop's word.
- **Notes:** every ruling was taken one question at a time; where the
  human answered with a clarification rather than an option, the
  clarification was taken as the answer and read back. The maintainer
  sweep is the first record of the day captured explicitly *not* to be
  fixed in the session that ruled it.

### Run: Jev, OpenRouter and the allowlist (2026-09-22, product thinker's interview after a research pass)

- **Proposal (as received):** "consider Jev as a new routing model (e.g. via
  openrouter); SOTA on which tasks Jev could help automate"; then "how to
  integrate openrouter and ensure only certain models are accessed via it";
  then classification and library selection as use cases; then the one-time
  setup at `ahoy` with the key kept out of the harness.
- **Table (as run):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | Provider adapters serve listed models only, under a vendor denylist | trust rule | adr-2609221009491186 + brief invariant | refines adr-25 |
  | OpenRouter integration | capability | itd-2609081951381895 written and planned | builds_on the tier |
  | The decision adapter, shadow as a lab, note as evidence | capability | new itd-2609221009495079 | builds_on the lab, the adapter, the tier; supersedes itd-17 |
  | Escalation on a failed fix round | rule | a decision on itd-2609170822093401 | |
  | The one-time setup with three key homes | capability | criteria on itd-2609081951381895 through itd-63's mode | builds_on itd-63 |
  | Model per role, the pick, consistency | not routing | no record | |
  | itd-17 (a learned router) | RETIRE | superseded by the decision adapter | |

- **Verdict:** SPLIT; the research pass changed the proposal's own framing
  (Jev is a typed-decision model, not a router) before any question was
  asked, and the human's questions widened the adapter's judgement list to
  the library and the memory store.
- **Routing survived?** Yes, with one move: the shadow run's evidence was
  first offered as a run-record rate and the human routed it through the lab
  verb filed the night before, which made the research note the evidence
  path rather than a new one.
- **Notes:** the human corrected the vendor mid-pass, saying it was from TypeScript, and
  the pass resolved it as a near-homophone with a primary source rather than
  guessing; a wrong vendor would have routed the whole proposal wrongly.

### Run: the release press release (2026-09-23, product thinker's planning interview)

- **Proposal (as received):** the product thinker's ruling in the run's interview that each release gets a press
  release composed at the cut from its shipped intents' press releases, backward-looking, with this release the
  first; filed by the run as a draft with an advisory table (verdict FILE-AS-IS with flags), then reviewed by two
  independent adversarial reviewers (design/feasibility, record discipline) before the interview.
- **Table (as run):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | `RELEASE.md` composed at the cut, the outgoing page archived | capability | itd-2609231013154443, planned | refines adr-2609212115255771 and itd-67 (prose) |
  | Release pages on the project website | capability | a separate draft, next cycle | builds on this intent |
  | Report only what shipped, no forecast | stance | already recorded: adr-2609212115255771 | |
  | Cited records are data, a mismatch refused before writing | trust rule | already recorded: spc-11's bijection, applied to a second document | no new ADR |
  | Composer prompt, ingest, archive move, rollback | plumbing | spc-2609231435545473 | |

- **Verdict:** SPLIT (the draft proposed FILE-AS-IS); the website half surfaced only when the human answered
  "where else is it read" with the website, a capability the draft had listed as a construal of an open question.
- **Routing survived?** Yes, with one change: the draft's three placements were all declined and the human
  proposed a fourth (latest page at the root, earlier pages in the permanent-record tier), which the table then
  carried as the capability's own shape rather than a new part.
- **Notes:** the prerequisite reviews were missing at handover and were run before the interview; one found the
  draft's premise ("true by construction") contradicted by the record, which became the interview's first
  question and moved the claim into the Mechanism as a falsifiable expectation.

### Run: the load check before abcd's own tests (2026-09-23, product thinker's planning interview)

- **Proposal (as received):** the fourth condition of the product thinker's 2026-09-23 ruling on the load-experiment
  crash, "abcd's own test lanes check machine load before they start and refuse when it is too high, naming what is
  running", filed by the run as a seed draft with no table, then reviewed by two independent adversarial reviewers
  (design/feasibility, record discipline) before the interview; the record review drafted a SPLIT table with an ADR.
- **Table (as run):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | A warning before abcd's own tests start, own strays named, others counted, run-log event | capability | itd-2609231434459890, planned | refines the ruling's fourth condition (prose) |
  | Owned process group, clean by what runs, consent and cap, never kill by pattern | rules | already shipped: the bundled `LOAD` rule domain | |
  | abcd never starts its tests under foreign load | trust rule | not recorded: the human ruled warn-only | (the proposed ADR row dropped) |
  | What a warning may say about other accounts | stance | carried by criteria and scope conditions | |
  | Settings file, platform reads, wiring | plumbing | spc-2609231542463113 | |

- **Verdict:** FILE-AS-IS (the review proposed SPLIT with an ADR).
- **Routing survived?** No, in one row: the ADR the review proposed depended on a refusal, and the human's answer to
  the override question, to warn only, confirmed on a re-ask as a change to their own earlier ruling, removed the
  invariant the ADR would have recorded.
- **Notes:** the design review showed the load average cannot separate the incident from the run's normal state
  (one preflight near 7, eight near 42, the incident near 8 to 12 on 16 cores); that finding opened the interview and
  reframed the signal before any threshold was asked.

### Run: the Group J plan rulings, seven drafts minted without a person present (2026-09-29, lane recGroupJ of autonomous run A)

- **Proposal (as received):** the product thinker's Group J rulings of 2026-09-29 said to plan seven
  records that had no draft (J2, J3 with J4, J5 with J6, J11, J14, J22, J24). The lane minted one draft per
  ruling, the two joined rulings as one draft each, and hand-ran the table at filing. No person confirmed the
  routing: every draft stays in `drafts/`, so each entry below is a **prediction with no label yet**. It is
  graded when the draft's planning interview confirms or edits the routing, and until then it does not count
  toward the corpus threshold.
- **J2, the starter (itd-2609292106557115, from iss-377):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | One starter that fetches only on a machine with no abcd binary, handing over otherwise | capability | intent itd-2609292106557115 | builds on itd-130 |
  | Hand over only to a binary the person owns | trust rule | already recorded: itd-130's Decisions and adr-46's ownership root | no new ADR proposed |
  | The frozen release-asset layout | plumbing | the brief's release chapter, at the spec | |

  Predicted verdict: FILE-AS-IS. itd-108 (the curated plugin payload) touches the same bootstrap and is a
  neighbour, not a double.
- **J3 and J4, metering and size classes (itd-2609292107351737, from iss-2608301744251874,
  iss-2608301856299268 and iss-2608220150157508):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | Token counts kept at capture, and a local report per session, spec and repository | capability | intent itd-2609292107351737 | refines the superseded itd-29's estimator (prose) |
  | Size classes a spec declares before it is built | capability | the same intent, as ruled (J3) | |
  | Reading the transcript store for the report | trust rule | brief invariant 15, flagged: its consumer list is enumerated and "a new consumer is a change to this invariant" | flag for the human: inside the custodian door, or an amendment? |
  | Price table and its explicit refresh | plumbing | spec | adr-38 (no implicit fetch) |

  Predicted verdict: FILE-AS-IS as ruled, with one flag on invariant 15.
- **J5 and J6, sources verbs and the stub backfill (itd-2609292108089653, from iss-27 and iss-55):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | A consult verb and a stub refusal at ingest | capability | intent itd-2609292108089653 | builds on itd-76 |
  | Fetching and converting inside the binary | capability, flagged | open question on the draft | may reverse the ingest page's "abcd fetches and converts nothing": flagged for the human, not classified |
  | Backfilling six entries in a person's own corpus | an act, not a criterion | open question on the draft | refines iss-55 |

  Predicted verdict: FILE-AS-IS as ruled, with two flagged rows. iss-27 was already resolved by itd-76 for
  the corpus contract; the draft carries what the ruling adds.
- **J11, the grill hand-off (itd-2609292108373494, from iss-165):** one capability row (intent) and one stance
  row already recorded (adr-22, native default with an opt-in external tool). Predicted verdict: FILE-AS-IS.
- **J14, the prompt sanitiser (itd-2609292109005937, from iss-2608261543489261):**

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | An opt-in check at prompt submission, results shown | capability | intent itd-2609292109005937 | adr-22 |
  | A missing local model passes the prompt through, loudly | trust rule | proposed ADR: fail-open at a privacy boundary is a posture, not a detail | flag for the human |

  Predicted verdict: SPLIT (intent plus an ADR on the fail-open posture), advisory only.
- **J22, the rules back-end seam (itd-2609292109214516, from iss-64):** capability row (intent, builds on
  itd-3), stance already recorded (adr-22), plumbing row (the `rules.backend` field, in the configuration
  chapter of the brief). itd-39 drafts CARL's memory half and is a neighbour. Predicted verdict: FILE-AS-IS.
- **J24, the scenario suite (itd-2609292109475690, from iss-48):** one row whose type is ambiguous: its user is
  the technical facilitator, not a person using abcd, so the taxonomy reads it as plumbing (the brief's testing
  chapter) while the ruling asks for an intent. Predicted verdict: FILE-AS-IS as ruled, the type ambiguity
  noted for the enum question.
- **Notes:** filing without the person was the ruling's own instruction (plan it, interview owed), so the
  table is the lane's prediction only. The metering flag and the sanitiser's ADR row are the two places the
  prediction most expects the interview to change.

### Run: the worktree store (itd-2609091014076309, 2026-09-30, product thinker's planning interview)

- **Input:** the draft, after two adversarial reviews (design/feasibility, then record-discipline). The
  record-discipline reviewer proposed the table and a HOLD on three record findings, all applied before the
  interview.

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | `abcd ahoy worktree add/list/prune`, the board line, the AGENTS.md pointer | capability | intent itd-2609091014076309 | refines itd-2609201916151817 |
  | The build loop's lane primitive moving into the store package | plumbing | the brief's internals | refines itd-2609201916151817 (spc-2609202134338445 piece 6) |
  | Delete only what passes the proof of belonging | trust rule | already adr-2609091248200336; a brief invariant cites it | none new |
  | The user's directory is theirs | stance | already the principle `the-users-directory-is-theirs` | none new |
  | Quiet-worktree sweep, the local tier on reclaim, exit codes | scope decisions | this interview | carried from itd-148's 2026-08-26 rulings |

- **Verdict:** FILE-AS-IS, confirmed by the product thinker after a plain-language restatement (the first
  statement, in record ids and package names, was sent back unanswered for plain words).
- **Grade:** the prediction held on routing. What it did not predict: the interview added a capability row
  that was not in the draft, a notes archive (a sibling store of the transcript store) that takes a reclaimed
  worktree's local tier instead of deleting it. It joined this intent as part of `prune`, not as a new record,
  because it has no user moment apart from the reclaim.
- **Notes:** the decomposition question is the one most likely to be written for the facilitator by habit.
  Put to the product thinker, it needs an everyday analogy for "record homes" before the rows mean anything.

### Run: the consistency pass follow-ups (itd-2609291923559186, 2026-10-02, product thinker's planning interview)

- **Input:** the draft, after two adversarial reviews (design/feasibility, then record-discipline). The
  record-discipline reviewer listed the defensible homes for A3 and A4 and held the draft on four record
  findings, all applied before the interview.

  | Part | Type | Home | Link |
  | --- | --- | --- | --- |
  | A1, cross-document lint codes (at warn) | capability | intent itd-2609291923559186 | builds on itd-48 |
  | A2, the pre-commit gate (warn / stop / automatic, asked at setup) | capability | this intent; its build waits for the managed pre-commit gates | related_intents itd-62 (ruling J23) |
  | A3, one run beside the kind rules | capability | this intent (homes offered: here, its own intent beside the shipped itd-34, folded into A2) | none new |
  | A4, overflow signal and chunked review | capability | this intent, with its trigger built (homes offered: here, or split until a signal exists) | none new |
  | G1, the stable finding key and `addressed` | capability | this intent, landing first | related_adrs adr-2609300821558671 |

- **Verdict:** FILE-AS-IS, confirmed by the product thinker part by part (A3 kept here; A4 kept, with its signal built).
- **Grade:** the table predicted the homes, and the person picked the in-intent home for both contested parts.
  What it did not predict: the person widened A2 at the interview with an automatic option (fix the obvious,
  file the rest) and a setup question, so a scope row grew without a new record.
- **Notes:** the defensible-homes column (several options, no recommendation) let the routing question be put
  in plain words with one row at a time.

## 2026-10-03: keep abcd's home out of desktop search (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| abcd's home is skipped by desktop search by default, with a setting to turn indexing back on | capability | intent itd-2610030720038073 (draft) |
| abcd achieves it only by changing its own folders, never the computer's search settings or administrator rights | trust rule | adr-2610030720195401 (proposed) + a brief invariant owed at ship |
| method, upgrade path for existing homes | plumbing | the intent's open questions, then its spec |

Links: refines itd-2609091014076309; refines principle the-users-directory-is-theirs. Verdict proposed: SPLIT. Routing survived confirmation: yes (unchanged).

## 2026-10-03: one question layout, and interviews in a plain Terminal (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| every question abcd asks reads the same way, fits a narrow window and uses a wide one, in Claude Code with the web and app views as its degradation | capability | intent itd-2610030810350727 (draft; supersedes itd-110) |
| abcd's interviews run in a plain Terminal with the same layout, drawn by abcd | capability | intent itd-2610030810370060 (draft; builds on the first) |
| the layout rules themselves | plumbing | the brief's universal-patterns chapter, with the first intent's spec |

Links: supersedes itd-110; refines itd-201 and itd-2609151541116052. Verdict proposed: SPLIT (in two), offered beside one intent, extending itd-110, and later. Routing survived confirmation: yes (unchanged). The filing-time matcher linked the second draft to a resolved status-line issue and as refining the first; both corrected (unrelated; builds_on), one defensible answer each, so no question was put.

## 2026-10-03: retire CLAUDE.md in favour of AGENTS.md (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| abcd's own project and every project it sets up keep only AGENTS.md, and setup offers to retire an existing CLAUDE.md | capability | intent itd-2610030814013772 (draft, promoted from iss-2609291925136841) |
| AGENTS.md is the one conventions file abcd writes; never a host-specific copy | standing rule | adr-2610030814023326 (proposed) + a brief platform-constraint line owed at ship |
| the blockers the 2026-09-30 research names (embark target, version floor, CLAUDE.local.md, the import fallback) | plumbing | the intent's build steps |

Links: refines iss-2609291925136841. Verdict proposed: SPLIT. Routing survived confirmation: yes (unchanged).

## 2026-10-03: guided connect from the harness (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| connecting a model service from Claude Code looks up the details (model list, key homes, settings folder), offers choices, then sets it up or prints the command; long lists show suggestions and page through the rest | capability | intent itd-2610030821294016 (draft) |
| an arrow-key, searchable list for long choices in a plain Terminal (opencode-like), model choice as its first example | capability | folded into itd-2610030810370060 (plain-Terminal interviews) |

Links: refines itd-2609081951381895. Verdict proposed: SPLIT (connect here, picker folded into the existing draft), offered beside two new intents, one, and later. Routing survived confirmation: yes (unchanged).

## 2026-10-03: warn when the harness is behind its latest release (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| abcd's check says when the harness is behind its latest release | capability | intent itd-2610031026190632 (draft) |
| finding the latest release asks the internet | trust boundary | existing adr-38 and brief invariant 7 (unchanged: the product thinker chose to reach the internet only when asked) |
| reading the installed harness version | plumbing | the intent's spec, shared with itd-2610030814013772's floor warning |

Links: builds on itd-111. Verdict proposed: SPLIT, offered beside one draft for everything and later. Routing survived confirmation: yes (unchanged). The reversal flag (a daily check at session start would reverse adr-38) was put as its own question and declined.

Correction (2026-10-03, appended): the desktop-search entry above routes "a setting to turn indexing back on"; the reviews found no such setting exists under that draft's rule, and its interview (decisions 1 and 2) widened the route to the whole home, renamed `~/.abcd.noindex`. The routing row stands as graded at the time; the draft carries the outcome.

Addendum (2026-10-03, appended): at the harness draft's interview the product thinker asked that the newer-version-downloaded signal be filed separately; it is itd-2610031325050110 (draft, builds on itd-2610031026190632). The harness draft itself became offline (its decision 7): the internet row of the entry above no longer applies.

## 2026-10-03: setup asks whether abcd keeps parts of the README current (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| setup asks whether abcd manages parts of the README, and which; abcd keeps those parts current | capability | intent itd-2610031348087517 (draft) |
| which README elements tools keep current, and how they mark them | research | a state-of-the-art pass, then the draft's reviews |
| abcd writes only inside marked parts and never rewrites the owner's text | standing stance | existing principle the-users-directory-is-theirs, reused |

Links: refines itd-3's setup interview. Verdict proposed: SPLIT, offered beside waiting for the research and later. Routing survived confirmation: yes (unchanged). The request ended on an unfinished list; asked, the product thinker completed it with the title and the badges, an abcd-managed badge among them, and the like.

## 2026-10-03: a readable status board for the product thinker (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| the board wraps lines past the window's width, indents unevenly, prints raw true/false and lists the next intent twice | defect | issue iss-2610031207397996 |
| a short board leading with whose view it is (role colour) and what comes next, expandable to the facilitator's view, drawn by abcd for the Terminal and the Claude Code session alike | capability | intent itd-2610031214560142 (draft) |
| a "what next?" menu under the board, arrow keys or number in a Terminal, the question tool in a session | capability | intent itd-2610031215002409 (draft) |
| one wrap-to-window helper extended from the banner's fixed-width wrap | plumbing | the issue's remedy (one-canonical-primitive) |

Links: itd-2610031215002409 builds on itd-2610031214560142 and itd-2610030810370060; interacts with iss-2609201954342967 (board rows) and itd-200 (role colours). Verdict proposed: SPLIT, offered beside tidy only, the board alone, and later; the product thinker chose the board plus a menu, then asked whether that meant two drafts in one bundle, answered as two drafts with the bundle decided at planning, since a new bundle forms only there. Routing survived confirmation: yes (the menu was kept as its own draft). The reversal flag (the board setting the status would reverse the board's zero-writes promise and the status's "answer owed" meaning) was put as an option and not chosen; the product thinker added a "view for" label in the role colours instead.

Addendum (2026-10-03, appended): at the README draft's interview the product thinker widened "keeps current" to include a separate check that reports stale parts; filed as itd-2610031651058674 (draft, builds on itd-2610031348087517). The routing row above held for the setup half.

## 2026-10-03: reserving work across people on a public project (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| the project's own people reserve an item with a claim branch abcd lists, on the shared remote, re-checked before merging (narrowed to a branch by itd-2609091034175565 decision 10) | capability (decision on an existing draft) | itd-2609150819440345, decision 4 |
| outside contributors reserve through a draft pull request abcd honours | capability | intent itd-2610031259176838 (draft, not urgent) |
| nothing kept on one computer is the register; claim contents are public | trust rule | recorded in decision 4; an ADR is owed at planning |

Links: itd-2610031259176838 builds on itd-2609150819440345 and refines iss-2609020716570699. Verdict proposed: SPLIT, offered as a draft pull request, a marker on the shared remote, both by person, or later; the product thinker chose the marker, since narrowed to a claim branch abcd lists (itd-2609091034175565, decision 10), and asked for the outside-contributor follow-up. Routing survived confirmation: yes. Not yet routed: the four overlapping claim designs (implement claim, itd-2609091034175565, itd-33, this register), left for the register's planning interview.

## 2026-10-03: a web dashboard for the product thinker, on the home network and later anywhere (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| a dashboard of the project in a web browser on a phone, an iPad or a computer on the home network | capability | intent itd-2610032150577708 (draft) |
| reach from anywhere through Tailscale | capability | intent itd-2610032150580455 (draft, later) |
| abcd listens on a network only while the person runs the dashboard, only for people the person lets in | trust boundary | adr-2610032150581128 (proposed), plus a brief invariant 7 clause when accepted |
| what the dashboard shows and how to serve it safely | research | a state-of-the-art pass, then the drafts' reviews |

Links: builds on itd-2610031214560142 (the board); supersedes itd-139 (the static team site), as the product thinker ruled that the dashboard replaces it. Verdict proposed: SPLIT. Routing survived confirmation: yes (unchanged: the split was confirmed as shown).

Addendum (2026-10-04, appended): at the dashboard's interview the product thinker chose Tailscale first, reverting their earlier decision so that only Tailscale comes first, so the Tailscale draft itd-2610032150580455 was folded into itd-2610032150577708 and superseded; the home network without Tailscale became the later draft itd-2610040740108331. The product thinker named later additions themselves, routed by the facilitator as two more drafts: acting from the dashboard (itd-2610040740122709) and the dashboard for more people (itd-2610040740135705). The original SPLIT survived as to the ADR; the capability split was re-cut by the product thinker's revision.

## 2026-10-04: the dashboard and the public site for every abcd-managed project (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| the private dashboard works on any abcd-managed project, proven on a second, sparse sample project | capability | intent itd-2610040754440360 (draft, later) |
| the public record site for any abcd-managed project | capability | intent itd-2610040754453237 (draft, later) |
| no genericity claim without a second instance | standing rule | existing discipline itd-140, reused |

Links: itd-2610040754440360 builds on itd-2610032150577708; both return, for later, the promise given up at that intent's decision 13 (reversal flag raised in the routing question, confirmed). Verdict proposed: FILE-AS-IS, offered beside two ideas and later; the product thinker chose one idea with the proof inside, then filed the public site as a separate intent for later, not now. Routing survived confirmation: yes.

## 2026-10-04: the brief as target design, traced to what realises it (product thinker, routing decided by the facilitator)

| part | type | home |
|---|---|---|
| each brief section shows what realises it; a brief change names what it touches and proposes its meaning | capability | intent itd-2610040817105016 (draft) |
| a brief edit's implied intents drawn out | capability | existing itd-61, refined |
| the tense of a brief | working hypothesis | the decision log, and itd-61, itd-142, itd-143 |

Verdict: FILE-AS-IS, decided by the facilitator on the product thinker's wish to file what had been decided (one defensible routing: the mechanics are one capability; the hypothesis is not yet a ruling). Routing not put to a separate question; graded as unconfirmed.

## 2026-10-04: labs run end to end (product thinker, routing decided by the facilitator)

| part | type | home |
|---|---|---|
| a lab runs end to end from a question, with the hand-set-up steps of the first downstream lab recorded | capability | intent itd-2610040822131032 (draft) |
| a lab in the real project rather than a snapshot | defect in the discipline | existing iss-2610040758486433 |

Verdict: FILE-AS-IS, decided by the facilitator on the product thinker's view that only an intent or something like it was needed (one defensible routing). Routing not put to a separate question; graded as unconfirmed.

## 2026-10-05: abcd owns the handover-note reminder (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| abcd's plugin reminds a session to refresh `.abcd/.work.local/NEXT.md` only when that session changed the tree, against a baseline taken at session start | capability | intent itd-2610050548126044 (draft) |
| a stop is never blocked for changes another session left behind | acceptance criterion, not a trust rule | the same intent |
| the stop hook's place among abcd's hooks | plumbing | the brief's hook list, when the intent is planned |

Verdict: FILE-AS-IS. The product thinker chose that abcd owns it over fixing or removing the personal hook in the harness's user folder, and agreed to the routing. The personal hook is removed once the intent ships; the same day the product thinker ruled that nothing in that folder calls abcd except the consented status line.

## 2026-10-05: an abcdesign.app page for editing a public project's brief (product thinker, routing confirmed in part)

| part | type | home |
|---|---|---|
| anyone opens a public project's brief, edits it on their own device and submits it as a proposal | capability | intent itd-2610052000411162 (draft) |
| several people edit one brief together, add notes and export the combined work | capability | intent itd-2610052000424067 (draft), builds on the first |
| what a submission may do in someone else's project (a proposal only, never a direct write) | trust rule | open question on itd-2610052000411162; a decision record and brief invariant at planning |
| the state-of-the-art pass on shared, offline editing | research | open question on both; a dated research note before planning |

Verdict: SPLIT. The product thinker chose two intents over one, a new site abcdesign.app over abcd's own site, and filing now with the research owed before planning. The trust-rule and research rows were not put to a separate question; graded as unconfirmed.

## 2026-10-07: abcd works natively on Windows (product thinker, routing confirmed in part)

| part | type | home |
|---|---|---|
| the binary builds and runs on Windows (today `internal/fsutil`, `internal/term` and `internal/term/ptytest` do not compile for `GOOS=windows`), and the release matrix carries it | capability | intent itd-2610070544145422 (draft) |
| the plugin's hooks run on Windows: `hooks/hooks.json` and `hooks/bootstrap.sh` are POSIX shell, and the no-binary cold start needs a PowerShell twin | capability | the same intent; the cold-start shim is existing iss-378, refined by it |
| a Windows CI runner proves both | plumbing | the intent's spec, at planning |
| the README and install guide's "Windows runs the Linux route inside WSL" | documented stance, flagged as a possible reversal for the product thinker to confirm | the same intent |

Verdict: FILE-AS-IS. The product thinker chose one goal over two (tool first, plugin after) and kept the facilitator-drafted press release. The split into one record was confirmed; the iss-378 link and the WSL reversal flag were not put to a question, so those rows are graded as unconfirmed. itd-108's draft names "Windows support, which remains its own future intent"; this is that intent.

## 2026-10-07: a word in a new idea marks it to revisit (product thinker, routing decided by the facilitator)

| part | type | home |
|---|---|---|
| a product thinker marks an idea at filing with one word, optionally | capability | intent itd-2610070549060530 (draft) |
| the board lists marked ideas first, as ones to revisit | capability | the same intent; it builds on the product thinker's board, itd-2610031214560142 |
| whether the mark also raises an idea in the build pick | open question, flagged as a possible change to itd-2609211116005482's record-facts-only scoring | the same intent's Open Questions |

Verdict: FILE-AS-IS, decided by the facilitator on the product thinker's question whether it was clear (one defensible routing: marking and showing are one user moment). Routing not put to a separate question; graded as unconfirmed.

## 2026-10-07: the brief and the intents together on the dashboard (product thinker, routing confirmed in part)

| part | type | home |
|---|---|---|
| review and prioritise intents on the dashboard | capability | intent itd-2610070550516046 (draft) |
| a picture relating brief sections to intents and their state | capability | the same intent; draws the mapping of itd-2610040817105016 |
| "the product thinker owns two things: the brief and the intents" | standing stance | the glossary entry `core/product-thinker`, not yet changed; held as an open question on the intent |
| the product thinker's order deciding what is built next | possible reversal of itd-2609211116005482's record-facts-only pick, flagged for the product thinker | the same intent's Open Questions |

Verdict: FILE-AS-IS. The facilitator proposed one goal or two (review/prioritise, and the picture); the product thinker chose one. The links and the stance's routing were not put to a question, so those rows are graded as unconfirmed.

Follow-up the same day on the revisit mark (itd-2610070549060530): the product thinker answered its six open questions, and ruled that the mark also raises an idea in the build pick, so the row flagged as a possible change to itd-2609211116005482 is now confirmed as an intended change, to be specified at planning.

## 2026-10-09: people's and agents' verbs kept apart (technical facilitator, routing confirmed)

| part | type | home |
|---|---|---|
| a person's /abcd: list shows only the commands people use; agent commands move under one agent namespace or off the list | capability | intent itd-2610090831227812 (draft); refines itd-146, which split the CLI help |
| a review of the whole verb set: keep, merge, rename or retire each, and class it as a person's or an agent's | audit | issue iss-2610090831317531, feeding the intent's spec |
| a rule for which class a verb belongs to | trust rule | held: a decision record only if the audit finds a verb whose class decides who may run it |
| "every verb is reachable from both the CLI and the plugin surface" | standing boundary, flagged as a possible reversal for confirmation | the intent's Open Questions, not decided here |

Verdict: SPLIT. The facilitator proposed the three-way routing, and the product thinker confirmed the split as proposed. The reversal flag was carried in the question, not put to a separate one, so that row is graded unconfirmed.

## 2026-10-09: abcdev.app shows any public abcd-managed project (technical facilitator, routing confirmed)

| part | type | home |
|---|---|---|
| abcdev.app renders a landing page and record for any public abcd-managed GitHub repository, at /<owner>/<repo>/, with abcd's own pages as the showcase at /intentdriven/abcd/ | capability | intent itd-2610091010348892 (draft); builds on itd-135 |
| which repositories may be rendered, how one joins or leaves, and what a page says about who wrote it | trust rule | adr-2610091010387033 (proposed), flagged as reversing adr-47 decision 1 ("this repository and nothing else") |
| building from GitHub within its rate limits and terms | research | iss-2610091010558682, owing a dated research note before planning |
| the overlap with abcdesign.app (itd-2610052000411162) | overlap | asked separately; the product thinker ruled to keep both sites: abcdev.app shows, abcdesign.app edits |

Verdict: SPLIT, confirmed as proposed. The reversal of adr-47 decision 1 was flagged in the question and is carried as the proposed record's open decision, not settled.

## 2026-10-09: the product thinker and facilitator decide on abcdesign.app (technical facilitator, routing confirmed)

| part | type | home |
|---|---|---|
| the product thinker and facilitator of an abcd-managed project make its design decisions on abcdesign.app, read-only for everyone else | capability | intent itd-2610091016262335 (draft), beside itd-2610052000411162 |
| who may change a project, which change each role may make, and how it lands | trust rule | adr-2610091016270711 (proposed) |
| the local dashboard's planned routes for acting | overlap | kept both ("Keep both routes"); itd-2610040740122709 and itd-2610040740135705 stand |

Verdict: SPLIT. The facilitator offered rewriting the existing draft, a new intent beside it, or superseding it; the product thinker chose a new intent beside it, so the proposed routing (a rewrite) did not survive the confirmation.

## 2026-10-09: agents keep memory notes with /abcd:memory (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| an agent adds, lists, removes and promotes memory notes, recalled by the rules loader | capability | intent itd-2610091918433290 (draft); builds on itd-3, beside itd-39 |
| what may enter a note without the person's yes, and how a note is promoted | trust rule | adr-2610091918443997 (proposed) |
| where notes are stored (memory.json beside rules.json, or inside rules.json) | design choice | the intent's Open Questions, with the facilitator's lean |

Verdict: SPLIT, as proposed, the product thinker agreeing to file it as A. The storage file was raised by the product thinker and is carried as an open question.

## 2026-10-10: a general rewriter for abcd-managed repositories (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| an agent hands text with a reader and limits to the rewriter and gets back text that fits, judged by abcd's counters | capability | intent itd-2610100627454580 (draft); grows the question drafter |
| the question gate refuses on the mode though the chip names the addressee | fix | iss-2610100626211810 |
| a refusal lists the rows overrun as a part to fix | fix | iss-2610100626327722 |
| a record's path can pass the Windows limit | fix | iss-2610100626320367 |
| which model is the default | research | the lab already planned in iss-2610090816296964 |

Verdict: SPLIT. The proposal entered as one agent for every writing task; the review routed the counts to code and the register work to the drafter, and the product thinker confirmed the order, C first and then A.

## 2026-10-10: a model-weighted sub-agent budget (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| a run's sub-agent budget, eight of the middle class by default, each class double or half the next, set in the repository's config | capability | intent itd-2610100704270254 (draft); builds on itd-2609201925079472 |
| vendor-neutral class names with each vendor's models mapped onto them | design choice | the same intent, with the routing table's tiers as the neighbour |

Verdict: FILE-AS-IS, confirmed to file as proposed. The product thinker's rough exchange rule did not survive: a rule that each class is worth double the next replaced their first rule, twice the next class minus one, once the facilitator showed the latter's inverse gives 4.5, not 3; the scope narrowed from the machine to each abcd run.

## 2026-10-11: a toggle that automates the technical facilitator (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| a per-project setting for the technical facilitator, human or auto | capability | intent itd-97 (draft, "The facilitator is a mode, not a person"); refines it |
| auto-merge refused as a hard rule while the facilitator is human, armed automatically while it is auto | the first two-mode gate | itd-97's acceptance criteria, with how the guard enforces it as an open question |
| other facilitator responsibilities follow the same pattern | plumbing | the brief, once itd-97 is planned (adr-2609151528057260: every gate declares both modes) |

Verdict: refine, not file. The proposal entered as a new intent; the record grill found itd-97 and the three-roles ADR already holding the switch, and the product thinker confirmed adding it to the draft. A tension surfaced and is carried as an open question: itd-97 keeps irreversible actions with the product thinker in both modes, which would bar an auto facilitator from merging unless a revertable merge is not one.

## 2026-10-14: abcd's home ignores itself (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| abcd lays `~/.abcd.noindex/.gitignore` holding `*` once, and never again after the person deletes it | capability | intent itd-2610140858048004 (planned, spc-2610140858477542) |
| credentials never sit in a git working tree, ignore file or not; the laid file's removal is respected | trust rule | adr-2610140859394097, with its brief invariant |
| the lay runs at the front door, before and after every command, recorded by a marker | plumbing | the brief (05-internals/03-configuration) |
| a private ideate verdict is allowed in the account's own git-tracked home once it ignores itself | refines iss-2610090740139804 | the same branch |

Verdict: SPLIT, confirmed. The routing survived as proposed. The proposal entered from a security review finding on private ideate verdicts in a dotfiles home; the product thinker widened it from ideate alone to the whole of abcd's home, chose a self-ignoring home over refusing every write, since refusing may break things, and kept credentials refused regardless.

## 2026-10-15: sessions announce what they are doing across accounts (product thinker, routing confirmed in part)

| part | type | home |
|---|---|---|
| making, reading and listing fixed-form announcements on the shared remote, `abcd announce` and `abcd status` | capability | intent itd-2609151838312703 (planned, spc-2610150728396006) |
| a release cut held by a reservation the land step reads | capability | the same intent; builds on itd-2609091034175565 and would resolve iss-2609091037191879 |
| a status branch that moves without a preflight receipt, and the ruleset that keeps its history | trust rule | adr-2610150729333337 (proposed); clauses in brief invariants 7 and 10 with the building change |
| when abcd fetches announcements | trust rule | brief invariant 7 as it stands (the intent's decision 14) |
| a peer's message informs and never authorises | stance | cited on the intent (decision 4); no new principle |
| the sub-agent budget | capability | itd-2610100704270254, beside the intent |
| which sessions are running now | capability | itd-2609150819440345 and iss-2608220750029993, kept apart (decision 16) |
| a faster carrier on the local network | capability | itd-2609151838327688, kept as a draft to rewrite later (decision 15) |
| the status board renamed the dashboard | rename | iss-2610150726321422 |
| `abcd peers` given its future meaning, its duplicate check moved under `abcd status --local` | capability seed | iss-2610150726331622 |

Verdict: SPLIT, routing confirmed in part. The product thinker answered both overlap questions (keep the broker draft and rewrite it later; plan apart from the session register) and signed off the plan, but no question put the table as a whole. The routing moved twice after filing:

- **The pre-pass caught a conflict.** The draft's first delivery path was a background fetch from the prompt hook, which conflicts with invariant 7. The product thinker kept the invariant whole: the internet is reached only when a command checks.
- **The naming changed after the criteria were accepted.** `abcd-notes/` became `abcd-status/`, and the note became an announcement, posted with `abcd announce` and read with `abcd status`. Two follow-up captures fell out of the vocabulary: the dashboard rename and the future of `peers`.

The planning interview added two criteria from the product thinker's pushback on scope conditions, so the criteria count rose from 16 to 18:

- senders checked against the forge's push record;
- a cap on how many announcements one prompt shows.

A third added criterion, that an announcement names nobody, was struck when the product thinker returned to GitHub usernames.

## 2026-10-16: Emacs keys in the brief editor

| part | type | home |
|---|---|---|
| a per-person option that switches the brief editor to Emacs keys, off by default, remembered per browser | capability | intent itd-2610161904178040 (draft), blocked by the live brief session intent itd-2610091016262335 |
| page commands as Emacs-style chords | capability | not filed: the product thinker chose the editor option only |
| the editor extension the option needs | plumbing | the spec, at planning; a new vendored dependency needs sign-off first |

Verdict: FILE-AS-IS. The scope question (editor option per person, editor always on, editor plus page commands) was put to the product thinker, who chose the per-person editor option, so the routing survived as proposed.

## 2026-10-16: the agents abcd launches on its own work inside an OS sandbox (product thinker, routing to be read)

| part | type | home |
|---|---|---|
| (A) an agent abcd's runner launches runs inside a boundary the operating system enforces around the whole process, writing only what its run needs (its worktree, its receipt folder, the shared git directory without hooks and config, caches, temp) | capability | intent itd-2610161621364075 (draft) |
| (B) a drain or build the person's own session drives reports how isolated it is before it starts, since abcd cannot fence a session it did not launch | capability | the same draft, as an open question; a second intent if the product thinker splits it |
| (C) network access limited to a declared list of hosts, which narrows mistakes and does not stop code being sent elsewhere | capability | a later intent, not filed |
| an unattended launch executes inside an OS sandbox; the machine checks run outside it; a run without one is the person's choice, in their user layer | trust rule | adr-2610161621415708 (proposed); a brief invariant once accepted |
| parse-layer checks steer, only the execution layer enforces, and a document calls a launch confined only where the boundary runs | stance | adr-42 and the principle `enforcement-claims-are-facts`, cited; no new principle |
| how each platform's sandbox is detected and launched, and the derived write set | plumbing | the brief's runner paragraph in `04-surfaces/34-build.md` (§ The lane), which the adapters chapter's command-line-runner entry points at |

Verdict: SPLIT, proposed. The product thinker asked to file it and will read the routing before it is confirmed. The proposal came from the product thinker during the crash recovery of 2026-10-16. Their question was whether a record already forced agents into a sandbox. adr-42 and the guard chapter of the brief had recorded the principle, that an enforced boundary needs an execution-layer control with the guard in front of it, but no record enacted it, and the research note of 2026-08-18 held the state of the art without a record acting on it.

Initial routing, from the two adversarial reviews before the interview: parts A, B and C as the table gives them. The draft first covered every unattended run with writes limited to the worktree and abcd's home and network limited to origin and the forge. The reviews narrowed it to the launches abcd itself makes (host-driven runs default to the person's session, and abcd never edits the host's settings), replaced "abcd's home" with a derived write set (the home holds the runner routes and other repositories' worktrees, so writing it changes the next launch's policy), and moved the network to part C (no platform sandbox names hosts without a proxy, and an allowed forge still takes a push anywhere the credential reaches). Whether the split survives is the planning interview's to grade.

## 2026-10-16: drains on several accounts (facilitator-on-delegation, routing not put to the product thinker)

| part | type | home |
|---|---|---|
| planning from origin's default branch; held issues skipped before judging; a per-account start; hand-backs published on origin; waits at the cap and when only held work is left; renewing the lane in progress; refusing a fork origin; refusing once on an unreadable worktree; shared generated files and narrowed directory footprints | capability | intent itd-2610161016394967 (bundle drain-many-accounts) |
| a lane that keeps refusing handed back as stuck; parked lanes read from their pull requests; lanes merging the default branch and regenerating generated files | capability | intent itd-2610161016391855 (the same bundle) |
| the judgement routed to a command-line model; take-over after a restart; pace carried into every lane and changeable; changed records re-admitted; a failed fetch waited out; the holder cached; lane stages shown in abcd peers | capability | intent itd-2610161016401115 (the same bundle), building on the other two |
| an issue naming an intent is not drained | rule clause | brief invariant 19, amended by the bundle's step 4 |
| new drain network acts | rule clause | brief invariant 7's drain clause, amended by each step that adds one |
| the hand-back kind and lane stage on the shared remote | cited | the reservation family (adr-2610031352212697) and the fixed-form rule (dcn-2610150000000001); no new trust rule |
| regenerating generated files after a lane's merge | cited | the implementer's own fix round under the host's permissions (dcn-2610161040384068); abcd runs no repository-declared command, so no new trust rule |

Verdict: FILE-AS-IS for each draft, as three members of one bundle. The product thinker delegated the planning, so no question put the table; the routing is the facilitator's and is graded as unconfirmed. The drafts were filed from 18 captures of a multi-account drain investigation the same day, already split by outcome (sharing the work, unsticking lanes, running unattended), so the decomposition moved nothing between them. Two parts route to clauses in existing invariants rather than to new records. The routing moved once after two adversarial reviews: the first design had abcd run a regenerate command the repository declares, which the design review showed to be a new trust boundary, so regeneration became the implementer's fix round and the trust-rule row fell away.

## 2026-10-16: one feature built across a model matrix (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| the run: one intent built several times from one frozen start, across builder and reviewer models from the host, OpenRouter and this machine, no copy merged, one comparison report | capability | intent itd-2610161733316518 (draft) |
| every call records the model asked for and the model that served, with version, provider, settings and a local weight fingerprint | capability | itd-166 (existing draft), which the run is blocked by |
| OpenRouter held to one named provider with no silent fallback; local models pinned and usable for tool-using roles; the opencode runner reporting the model that answered | plumbing | captures iss-2610161734413178, iss-2610161734428291, iss-2610161709506207, and after review iss-2610161801358637 |
| reviewers never learn which model wrote the copy they judge, and are scored, never voted | trust rule | adr-2610161733400551 (proposed) |
| a model run is re-runnable from its manifest with drift recorded, never claimed identical | stance | principle a-model-run-is-re-runnable-not-reproducible |

Verdict: SPLIT, confirmed: the product thinker chose the five-record routing as proposed. One premise moved before the question: the facilitator first read the proposal as departing from the adapter intent's decision that frontier models stay on the host; the product thinker corrected it (frontier models never go through OpenRouter, which serves cheaper models to trial before moving them local or to save cost), so no reversal was filed and the rule became a decision on the intent.

Typed links: blocked by itd-166; builds on itd-2609201916151817, itd-2609212137128014, itd-2609201916056194; measures iss-2610140652230444; siblings itd-98 and itd-64 kept apart (intent decision 11). Advisory reversal flags: none. The provider pin refines the out-of-scope line of itd-2609081951381895, flagged on its capture.

After filing, two adversarial reviews (design and record discipline, each an Opus and Sonnet pair) and a SOTA fit-challenge moved the routing in three places:

- **The plumbing captures targeted the wrong seam.** Tool-using roles reach OpenRouter and local models through the opencode runner, not the OpenAI-compatible adapter; both captures were rewritten for both seams, recategorised from observation to future-work-seed, and the opencode stamp to bug.
- **A fourth capture was missing**: a runner takes one model per machine, so a matrix cannot be configured (iss-2610161801358637).
- **The trust-rule row got no brief invariant, on purpose**: the ADR binds matrix runs only, so it is not a system-wide boundary; the ADR's consequences say so.

The SOTA survey was filed as research/notes/2026-10-16-model-matrix-sota.md, and itd-166 was widened to the asked and served sides it was routed. The routing survived as a five-record split; its plumbing row was the part the initial routing got wrong.

## 2026-10-22: abcd drain from a plain terminal (facilitator-on-delegation, routing not yet put to the product thinker)

| part | type | home |
|---|---|---|
| abcd drain --drive in a plain terminal drives itself: repeats its moves, steps each lane, runs its preflight, starts every role through the person's runner, stops at its cap, an empty ledger or Ctrl-C | capability | intent itd-2610222215485265, promoted from iss-2610222000271964, refining the shipped itd-2610161016401115 |
| abcd drives agents with no host session only on the person's own invocation, on a paid key, bounded, handing back what it cannot finish | trust rule | adr-2610222222326104 (proposed): the record itd-2609201916151817's decision 5 owed for the opt-in reversal of the host-delegated boundary |
| the agents it starts are fenced by the operating system | trust rule | cited: itd-2610161621364075 part A covers every runner launch |
| a routed judge's answer steers an unattended lane, so it runs alone in its own directory | trust rule | cited: the shipped judge's directory and grant rules |
| where an unattended terminal drain may run, given the product thinker's C1 answer | cited | the coordination intent's open choice 1; not decided here |
| the loop, its log, its lock and its signals | plumbing | the brief's drain chapter, at planning |

Verdict: SPLIT, proposed: the capability is the intent, the trust rule an ADR. Typed links: `refines` itd-2610161016401115, whose press release promised a plain-terminal drain and whose delivery stopped at one move per call. Advisory reversal flags: one, the host-delegated boundary in AGENTS.md (adr-25), reversed for this opt-in path as itd-2609201916151817's decision 5 anticipated; the first routing graded it FILE-AS-IS with no flag, and the Opus and Sonnet review round 1 found the flag the code already named (drive.go), so the initial routing did not survive.

## 2026-10-22: the checklist and coordination routings, confirmed by the product thinker's answers

The 2026-10-18 checklist routing (below) was graded unconfirmed until the
product thinker answered. Their answers of 2026-10-22 cover two of its rows
by name (the credential rule and the waiting stance); the phone split
follows from their answer on uploads and was not asked; the compaction row
is the facilitator's routing, put to them at the plan's sign-off. As filed:

| part | type | home, as filed on 2026-10-22 |
|---|---|---|
| the private shared option, the public option and the phone | capability | its own draft, itd-2610222029228127, building on both intents (dcn-2610222025212338: not asked, because the answer that full uploads come later settled it) |
| the checklist records a credential's kind, scope and expiry, never its value or anything that retrieves it | trust rule | adr-2610222026265719 (accepted) and brief invariant 24 |
| a wait holds one item, never the session, and a declared dependency holds only the landing | stance | the principle `waiting-holds-one-item-never-a-session` |
| autonomous work survives the host's automatic compaction (iss-2610222026223032, filed by the product thinker the same night) | capability | the checklist intent itself, as the first of two proposed specs; not a new intent, since it is the checklist's on-disk file and its re-injection |

The coordination intent's two deferred records were filed at the same
time: its trust rule as adr-2610222026262980 (proposed until the plan's
sign-off, then a brief invariant) and its stance as the principle
`coordination-lives-on-the-shared-remote`.

Verdict: SPLIT; two rows confirmed by the product thinker's named answers,
the other two facilitator-routed and unconfirmed until the plan's sign-off;
the coordination split of 2026-10-17 stands. One part of the issue's remedy did not survive a check of
the host's hooks reference: no hook can make a session write before an
automatic compaction, so the checklist is kept current at each turn's end
instead (recorded in the checklist draft's decisions). Advisory reversal
flags: one, from the facilitator's confirming question, which the product
thinker answered by reversing: the model budget shared across sessions
reverses itd-2610100704270254's answer that the budget covers each abcd run (dcn-2610222025116937).

## 2026-10-17: headless agents in parallel coordinate through the shared remote (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| a pass any session can run reads the records on the shared remote and acts on them: which change waits on which, held until it lands and rebuilt on top of it; a machine and model budget per agent; work returned when its holder stops renewing | capability | intent itd-2610170634394993 |
| every wait has a deadline; a claim carries a generation number that a push, queue or tag re-checks, and a lapsed claim is retaken only after a delay; a reader refuses a coordination record newer than it knows; an autonomous session never works under the person's own forge login, only under a credential of its own limited to what its work needs (added the same day on the product thinker's ruling) | trust rule | an ADR at planning, then a brief invariant once accepted; not yet minted |
| coordination lives on the shared remote and never only in conversation | stance | a principle at planning; the ruling of 2026-10-03 that coordination is visible on the remote or the forge is its source |
| the record formats and their versions, the dependency line's spelling, and how the pass decides | plumbing | the brief, at planning |

Verdict: SPLIT, confirmed. The capability is filed as the draft; the trust rule and the stance get their own records at planning. The draft was filed after a state-of-the-art pass (`2026-10-17-parallel-headless-agent-coordination.md`) that moved the design away from a coordinator process that must stay alive and toward a pass over shared records with fencing and deadlines. The product thinker asked for the draft and confirmed the split as proposed, with no change.

## 2026-10-16: after a plugin update, offer setup again

The proposal: when abcd's plugin was updated, offer the person to run setup again so new settings and setup questions are picked up.

| part | type | home |
|---|---|---|
| the next session offers to run setup again after an update, never without a yes | capability | intent itd-2610161616086564 (draft) |
| a short what-changed summary for this repository after an update | capability | intent itd-2610161617096084 (draft) |
| noticing an update reads only what is on disk, never the network | trust rule | already stated by itd-111 (shipped); no new record |
| setup changes nothing without the person's yes | trust rule | existing consent rules; no new record |

Verdict: SPLIT. The initial routing proposed one intent (FILE-AS-IS) with the what-changed summary inside it; the product thinker chose to split the summary into its own record, so the routing did not survive as proposed. Both drafts carry `builds_on: [itd-111, itd-105]`. The product thinker then asked for the two new drafts and the two shipped intents they build on to be one bundle; a bundle can only join records not yet shipped, so the two drafts are to be planned as one bundle, linked to the shipped pair through `builds_on`.

## 2026-10-18: every session keeps a checklist on disk (facilitator-on-delegation, routing not yet put to the product thinker)

| part | type | home |
|---|---|---|
| the away mode with an owner and an end time, repeated at every start, compaction and prompt; the stop check that refuses to end a turn with owed work while the person is away; the question reroute and the queue of steps for the person's hands | capability | intent itd-2610180912189125 (planned, spc-2610180914469489), the first slice, which builds on the draft |
| the per-session checklist on disk and its re-injection; waits per item; trigger promises; timed wakes; the states working, waiting and stopped | capability | itd-2610170638184486 (draft) |
| the pre-run blocker sweep, asked by message | capability | the same draft, by the product thinker's choice |
| the two lists for the person's return across sessions | capability | the same draft; the slice's per-repository form moved back here in its review round 1 (dcn-2610180937181929), leaving it only `abcd mode back` printing the queue |
| the technical facilitator set to auto or to a person, and whether a feature's design work is done | capability | the same draft, reading the existing `facilitator.mode` of itd-2610150602547271; no second toggle |
| the private shared option, the public option and the phone | capability | proposed as its own intent in the bundle; split not filed |
| the checklist records a credential's kind, scope and expiry, never its value or anything that retrieves it | trust rule | proposed ADR and brief invariant clause at planning; not filed |
| a public upload passes the embargo check | cited | brief invariant 22; no new rule |
| the stop check's one forge listing per check, made only while the person is away | rule clause | brief invariant 7, amended by the slice's step 3 (step 6 before its review round 1) |
| a wait holds one item, never the session, and a declared dependency holds only the landing | stance | proposed principle; not filed |
| a state shown to a person follows what the machine sees, and the agent's own words are a hint | stance | the coordination intent's decision 6 and the principle `enforcement-claims-are-facts`, cited; no new principle |
| the checklist's JSON format and its crash-safe write | plumbing | the brief's internals, through `internal/fsutil`'s atomic writer |
| idle time per session for a coordinator; each autonomous session's own credential | capability | the coordination intent (headless agents coordinate through the shared remote), not this draft |

Verdict: SPLIT, proposed. The routing is the agent's and has not been put to
the product thinker; it is graded as unconfirmed until the planning interview
on 2026-10-23. Only the first slice was filed, on the orchestrating session's
instruction, so the security and bug-fix release can wait on it alone
(dcn-2610180913379049, dcn-2610180913388445). The other proposed records (the
shared-options and phone intent, the credential ADR, the waiting principle)
are described in the facilitator's note for Thursday and filed only once the
routing is confirmed.

Typed links: itd-2610180912189125 builds on the draft and is the remedy home
of iss-2610170619247185 with it; the coordination intent is the bundle
sibling, kept apart by the draft's scope split. Advisory reversal flags: none.
Two refinements of the issue's remedy wording are recorded rather than
flagged: the away record is held per repository on the machine rather than
per checkout (dcn-2610180913399499), and a coordinator's view of idle time
comes through the coordination intent's central view rather than `abcd
peers`.

The initial routing moved once before filing. The draft first held the stop
check and the away mode inside the checklist itself; carving them into a
separate intent followed from the release cut waiting on them, and from
planning the draft before its criteria are walked being the worse of the two
routes.

## 2026-10-24: the session view reads live agent state from a workspace manager (facilitator, routing confirmed)

Source: a reframed private ideate verdict that rejected making an outside terminal workspace manager the default environment for abcd-managed repositories. The public record names the tool only by capability class.

| part | kind | home |
|---|---|---|
| the session view shows the live per-session state an installed workspace manager reports, read-only | capability | itd-2610241331131356 (this draft) |
| abcd never installs, starts, configures or depends on such a tool | trust rule | adr-22 and the principle `basics-built-in-adapters-bring-power`, cited; no new rule |
| the outside tool never places worktrees | trust rule | adr-2610031751065746, cited; no new rule |
| the native central session view the adapter adds to | capability | itd-2610170634394993, not this draft |

Verdict: FILE-AS-IS, held. The facilitator confirmed the routing and chose to hold the draft until its base, itd-2610170634394993, is planned. Typed link: builds on itd-2610170634394993. Advisory reversal flags: none.

## 2026-10-24: setting abcd up is short, plain, and finishes (product thinker, routing confirmed)

The proposal: "a thorough rethink of the CLI onboarding process (abcd install); it's complicated, too much text, and doesn't seem to be working. SOTA, rethink and then probably a fully functioning and polished TUI."

| Part | Type | Home |
| --- | --- | --- |
| setup that is short, plain and finishes | capability | itd-2610240823055889 |
| state-of-the-art research on setup flows and terminal interfaces | research | a research report, summarised in the intent's Research section |
| the polished terminal interface | capability | builds on itd-2610030810370060 |
| today's failures (status-line order, identity hidden, source build refused) | defects | iss-2610240823574047, iss-2610240824005655, iss-2610240824047504 |

Verdict at filing: SPLIT, confirmed by the product thinker. The initial routing did not survive the two pre-interview reviews: both found the setup intent still held four parts, and on the product thinker's second SPLIT the commit identity (itd-2610240918547728, reversing part of itd-131, confirmed), third-party tool installs (itd-2610240918594138) and the shell-settings edit (itd-2610240919030303, reversing the never-edit-a-shell-profile rule, confirmed) became their own intents. The research's recommendation against a terminal UI framework moved the "polished TUI" part from a new interface to calmer use of the existing question package. Typed links: the three split intents build on itd-2610240823055889. A sixth part, that every flow says up front what it automates and what it asks, was routed to its own draft (itd-2610240913343804) rather than kept in setup.

Grade: the first routing was right at the level of intent versus issue, and wrong at the level of how many intents one setup rethink holds; both reviewers caught it independently.

## 2026-10-26: private repos land checked work without renting CI (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| how a managed repository's changes are checked and landed: results reused across worktrees, one check per landing, the local landing queue, the result posted as a status, the route chosen from the plan with its price | capability | itd-2610261025516272 (draft) |
| a self-reported local result may replace duplicate hosted work and gate a landing only for the person's and their agents' changes, never an outside contribution, and a release cut never reuses a result | trust rule | proposed ADR and brief invariant at planning; not filed |
| each check runs once, where it is cheapest to trust | stance | proposed principle at planning; not filed |
| the gate list's schema, the receipt's fields, `-trimpath`, the declared tests whose inputs the cache cannot see | plumbing | the spec and the brief |

Verdict: SPLIT, confirmed. The routing was the agent's, put to the product
thinker as a recommendation with its reasons, and accepted with a plain yes
on the same day, unchanged; the initial routing survived confirmation.

Typed links, as confirmed: supersedes itd-115 (its no-wait landing want is met on
every plan, and the local queue replaces its poll-and-update fallback);
refines itd-106; builds on itd-2610161647248332. itd-2610110940216682 stays
the hosted-CI shape for a repository whose default branch a queue gates, a
sibling with no typed link. Advisory reversal flags: none; the strict
up-to-date setting stays on wherever the plan allows it, so iss-172's
invariant holds. One refinement is flagged rather than reversed: the draft's
pull-request criterion tightens itd-2610110940216682's first criterion.

The routing moved once, at filing. The drafting missed itd-2610110940216682;
the create command's near-miss list surfaced it (score 0.297, below the
threshold). The draft was then scoped to the repositories without a queue,
plus the local half for every repository, and the sibling keeps the hosted
shape. A lexical near-miss at 0.3 was the only thing that found a draft with
the same title idea, which is worth a look by the automated rung.

## 2026-10-26: abcd sizes its own test admission from what it measures (product thinker, routing confirmed)

The proposal: "is there a way to autonomously adjust the number of preflights depending on load?", with the earlier ask that `load.preflights` be adjusted up or down as more evidence comes in.

| Part | Type | Home |
| --- | --- | --- |
| admission sized from measured runs, every heavy stage metered, a short-run lane | capability | itd-2610262127138979 |
| the person's setting is the ceiling and a repository never raises it | trust rule | already standing in the LOAD rules domain; restated in the intent, no new ADR |
| the per-machine measurement log under `~/.abcd.noindex/` | plumbing | the brief, at planning |
| self-optimisation of the whole setup (CPU, tokens, everything measurable) | capability | stays iss-2610241215547722; this intent is its narrowest case |

Verdict at filing: FILE-AS-IS, confirmed by the product thinker, who agreed to file it. Verdict at planning: SPLIT, confirmed by the product thinker the same evening, after both pre-interview reviewers (design and feasibility; record discipline) returned SPLIT independently: itd-2610262127138979 became the first piece (a preflight waits for its turn as one whole run, a fix), with itd-2610262140595217 (the run record) and itd-2610262141001890 (the automatic count) after it; idle-slot release went to iss-2610262155232329 and the short-run lane stayed iss-2610260845422800. Typed links: the first piece builds on itd-2609231434459890 and itd-2609201925079472, and each later piece builds on and is blocked by the one before. Advisory reversal flag, confirmed by the product thinker: the count is adjusted automatically and never by hand, reversing the rule that the person writes it (the LOAD rules, dcn-2610161814279204), carried to itd-2610262141001890.

Grade: the first routing did not survive. It was right that the capability is an intent, and wrong that it was one: it held two major fixes, a measurement primitive and a trust decision, the same miss as the 2026-10-24 setup entry, caught again by both reviewers. It moved once before filing, from the person's recollection that an intent already existed to a new one: the nearest draft, itd-2610100704270254, budgets sub-agents by model class and does not touch preflights or load.

## 2026-10-28: the status line says what each session is working on (product thinker, routing confirmed)

The proposal: put the task in each session's title beside its name (for example "Henry working on <task>") rather than the name alone.

| Part | Type | Home |
| --- | --- | --- |
| the status line shows the work a session holds, beside its name | capability | itd-2610281253044600 |
| the session's title stays its bare name, because the host uses the title as the name peers message | trust rule | already standing in itd-2610111707085098 (a name stays put so it can be addressed); cited, no new rule |
| the task shown in the host's session list | capability | not filed: the product thinker accepted that the session list keeps names alone |

Verdict at filing: FILE-AS-IS, confirmed by the product thinker, who chose the status line approach. Typed link: builds on itd-2610111707085098. Advisory reversal flags: none; the title form asked for would have reversed the naming intent's stable address, and was declined in favour of the status line.

Grade: the routing survived. The first reading took the request at its word, a change to the title, and the check that the title is also the host's messaging address moved the part to the status line before anything was filed.

## 2026-10-30: abcd's help fits the screen it is read on (product thinker, routing given in the request)

The proposal: "both abcd --help --agent and abcd --help are not formatted to be readable. capture as an intent to have the output formatted so that it can be read on a small/regular screen; also, conduct SOTA whether abcd --help --agent should be exported as .json by default".

| Part | Type | Home |
| --- | --- | --- |
| both help listings laid out to the terminal's width, readable at 80 columns | capability | itd-2610301327282266 |
| whether `--help --agent` writes JSON by default | capability (a default an agent relies on) | held for the state-of-the-art pass; folds into iss-2610301320457709, the machine-readable listing, or this draft once it returns |

Verdict at filing: SPLIT. The product thinker named the first part an intent in the request itself; the second was asked as research, so it is held, not filed. Typed links: refines itd-146 and itd-2610090831227812. Advisory reversal flags: a JSON default for `--help --agent` would reverse the convention that help is text for a person, flagged for the product thinker when the research returns.

Grade: the routing survived. The research returned no on a JSON default (help stays text, JSON behind `--json`), so the held part folded into iss-2610301320457709 as a remedy rewrite, not a filing, and the reversal flag lapsed with nothing reversed.

## 2026-10-30: an agent learns how to call abcd from the abcd it runs (product thinker, routing confirmed)

The proposal: "SOTA other verbs (e.g. explain) to make it easier for agents to actually use abcd; then interview me to allow planning this as a new feature", after a state-of-the-art pass on agent-facing CLI affordances.

| Part | Type | Home |
| --- | --- | --- |
| explain a command and the exact input it accepts, from the running binary; one source of command facts, generated page blocks, per-command JSON, a prose lint, each page's first line | capability | itd-2610301346085246 |
| refusals with a code, a hint and the next command; next steps on success | capability | itd-2610301428378830 (builds on the first) |
| a practice run of a filled-in input | capability | itd-2610301428390406 |
| a published refusal code is never renumbered | trust rule | an ADR, minted with the spec that introduces codes |
| the plugin pages generated whole from text in the binary | reversal of adr-2610290238168123 Decision 2 | flagged; declined at the interview (generated blocks inside hand-written pages, the program's code as the source) |

Verdict at filing: FILE-AS-IS (one draft). Both pre-interview reviews said SPLIT; the interview first kept every part in one intent, then the product thinker ruled SPLIT three ways after it. Typed links: refines itd-2609212113220149, itd-2610090831227812, itd-111 and itd-121; the second builds on the first. Advisory reversal flag: raised and lapsed unconfirmed, the product thinker choosing code-first derivation after a second state-of-the-art pass rejected a hand-edited JSON source.

Grade: the first routing did not survive. Filing four promises as one intent was the miss both reviewers named, the same bundling miss as the 2026-10-24 and 2026-10-26 entries; the reversal flag was right and decided the pages' form.

## 2026-10-30: a person spot-checks what abcd's agents changed alone (product thinker, routing confirmed)

The proposal: after an ideate run reframed an outside idea, keep only a spot-check of what merged with no person reading it, with state-of-the-art research as its evidence.

| Part | Type | Home |
| --- | --- | --- |
| a draw no agent can steer, across taken, handed-back and auto-merged work, read by a person, each finding filed against the rule | capability | itd-2610301750162657 |
| the rule changes only by a person's decision, never by the findings tuning it | trust rule | already standing in adr-2609291342092738; cited, no new ADR |
| a count of hand-backs per pull request as a review-load proxy | capability | an open question on itd-2610301750162657, to route at planning |
| an orchestration layer and a review-hours gate before widening autonomy | capability | not filed: the ideate reviewers found the first a relabelling of the drain and the second unmeasurable |

Verdict at filing: FILE-AS-IS, the product thinker naming the spot-check as the intent. Typed link: builds on itd-82. Advisory reversal flags: none.

Grade: the routing survived. The ideate pass had already done the splitting: of the proposal's four parts, one became the intent, one was already a standing rule, one waits as an open question, and one was declined with its reasons.

At the planning interview the same evening the routing moved twice, both times at the product thinker's ruling after the two pre-interview reviewers (design and feasibility; record discipline) found that abcd keeps no lasting record of how a change landed: that record became its own draft, itd-2610301850454860, which the spot-check waits for; and the spot-check joined the autonomy grant's bundle (itd-2610240850336695), whose report lists the acts it draws from. The hand-back count, routed as an open question at filing, stayed in the intent. The product thinker also reframed who reads: no person reads code, so a model other than the writer reviews every change, and people check outcomes against specs and intents. Grade at planning: the first routing did not survive; it missed a plumbing prerequisite (the landing record) that only the feasibility review surfaced, the third time a capability was filed whose data did not yet exist.

## 2026-11-01: documentation surfaces rendered from the brief, with a way back (product thinker, routing confirmed)

| part | type | home |
|---|---|---|
| abcd renders the README and the `docs/` pages from each claim's one home; derived sections now, brief-sourced sections compulsory once the brief has an editing surface | capability | intent itd-2611011151475128 (draft) |
| abcd catches hand-written text in a rendered surface, assesses where it belongs and offers it back to the brief in a later iteration | capability | intent itd-2611011151512956 (draft), building on the first and on itd-61 |
| a second authored surface, the how, for how-to guides and learning material, optional per repository | capability | intent itd-2611011239589823 (draft), added after the first confirmation |
| a re-render never discards hand-written text unasked | trust rule | adr-2611011153058085 (proposed) + a brief invariant owed once accepted |
| a documentation surface holds no prose of its own | stance | a new bound in principle every-claim-has-one-home, not a new principle; deferred to the change that ships itd-2611011151475128, since the bound would bind before the rule's stages do |
| which section renders from which home, the marker form, the brief section in a stranger's register | plumbing | the brief's docs and identity surface pages, once the first intent's open question settles it |

Links: the first intent refines itd-102 and reverses in part itd-2610031348087517 (its "never touches the owner's own words"), flagged for the product thinker, not auto-classified. Verdict at filing: SPLIT. Routing survived confirmation: partly. The first table was confirmed unchanged; the person then added the how as a second authored surface, which the same day's research supported with changes, and the second routing (a third intent, the lane and the ADR widened to the how) was confirmed in its turn; review moved the principle bound to ship time. Notes: the person's first framing put everything in the brief; the table moved install, first run and citation to derived facts, and the person agreed they render now. The reverse path came from the person, not the table: the table had made the forward path opt-in for managed repositories, and the person made it compulsory with the way back as its safety.

## 2026-11-01: a build or drain on the person's API key stops at a spending cap they set (product thinker, routing confirmed)

The proposal: after the first live run of the claude runner on the product thinker's own key spent 1.30 USD on two reviews while the run's budget check reported itself skipped, cap what a build or a drain may spend on a key route.

| Part | Type | Home |
| --- | --- | --- |
| stopping at the cap, the harness's budget limit per launch, spent against cap shown per role | capability | itd-2611011230226453 |
| abcd never spends the person's money past a figure they named; an unknown cost counts as reaching it | trust rule | adr-2611011231015519 (proposed), and a brief invariant when it is accepted |
| reading the reported cost and the remaining-budget arithmetic | plumbing | the build and drain brief chapters, carried by the intent |
| (none) | stance | none |

Verdict at filing: SPLIT, intent and ADR, the product thinker choosing both over folding the rule into the intent. Typed links: the intent builds on itd-166; the ADR refines decision 17 of itd-2610161733316518 (advisory, for the product thinker to confirm). Advisory reversal flags: none.

Grade (2026-11-04, the planning interview, dcn-2611041550126639): the SPLIT survived; the ADR's refinement was confirmed and the ADR accepted with its four named residuals. Two routing edits the hand-run missed: the key's home was routed to the intent as a capability when it was already a trust rule in force (adr-2609221017021499, the credential store's three homes), which the design review caught and the interview settled against the draft's keychain-only wording; and a trust-rule line from a later scratch draft (a key at its cap never falls to a subscription, a subscription at its mark never opens a third route) landed in this intent's decisions rather than in an ADR. Over-flag: none. Missed part: the brief invariant the accepted ADR owes, still unfiled.

## 2026-11-01: cutting hosted CI and local compute for private repositories (product thinker, routing confirmed)

The proposal: after a private ideate verdict reframed the idea into an open question of itd-2610261025516272, the product thinker asked for options within a week in three areas (fewer tests, honest self-attestation, an independent machine on the person's network) and for transparent measurement, then added two more (bundling landings into one full check; the check profiles a new repository is offered).

| Part | Type | Home |
| --- | --- | --- |
| per-landing and weekly cost and time, the estimate before a run | capability | itd-2611011325403127 |
| reuse of unchanged test results on the person's machine | capability | itd-2611011325421304 |
| macOS off every landing in a private repository; one landing check for a feature built in several steps | capability | already criteria of itd-2610261025516272 |
| affected-only race, inert changes standing down in the merge queue, batching landings | capability | no home: dropped at the reviews (inert skipping contradicts dcn-2608160000000002; batching was not ruled on), not filed |
| labelled self-attestation behind a switch only the person sets | capability | itd-2611011325428560 |
| a self-attested result is labelled as such and only the person, by an act no agent can perform, switches it on | trust rule | adr-2611011327164895 (proposed) |
| a pull-only checker on a machine the person owns, reporting as its own App | capability | itd-2611011325430933 |
| the check profiles a new repository is offered, with their gates and costs | capability | itd-2611011325449761 |
| the merged tree is the tree tested; a check counts only from its pinned source; an unknown figure is never zero | trust rule | already standing (iss-172, iss-2610290913450522, invariant 16); cited, no new ADR |

Verdict at filing: SPLIT five ways plus one ADR, the product thinker choosing separate intents in this order over folding them into itd-2610261025516272. Typed links: the fewer-tests, self-attestation and checker drafts refine itd-2610261025516272 (advisory); the profiles draft refines itd-106; the measure builds on itd-166. Advisory reversal flags: none.

Grade: pending the planning interviews. Watch for the bundling miss of earlier entries: itd-2611011325421304 carries six criteria; its interview kept it whole and handed macOS scheduling and batching back.

## 2026-11-03: the status line's role views and the launch ledger (product thinker, routing confirmed)

The proposal: a day of lab work on the status line (lab-261103114820-bcba06f, 38 findings; lab-261103115111-bcba06f, 12), with a live trial on the product thinker's own status line, settled what each role must see, how a narrow row sheds, how warnings read, and that the whole table ships as tunable defaults a repository adjusts.

| Part | Type | Home |
| --- | --- | --- |
| role views of the status line: elements, words, visibility, detail stages, dropping order, thresholds, the explain record, configurable throughout with shipped defaults | capability | itd-2611031342000215 |
| a per-session ledger of every agent launch (route, key, model, spend, tokens, API time, outcome, running) | capability | itd-2611031342011261 |
| manual facilitation is holding the major responsibility, not approving each decision | stance | held for the product thinker (dcn-2611031342020115) |
| the facilitator's automatic mode widening to every decision but genuine trade-offs and wide-ranging ones | capability | already the autonomy-grant draft itd-2610240850336695; not filed again |
| the row's width from COLUMNS, links for hover, a refresh interval, the default fonts' coverage | plumbing | the lab findings, for the views intent's spec to carry into the brief |

Verdict at filing: SPLIT, two intents and a held stance, the product thinker choosing the split over folding the ledger into the views intent. Typed links: the views intent builds on itd-2611031342011261 (the ledger), itd-2610301750162657 (the review count) and itd-2610240850336695 (the mode badge's scope); its product-thinker view refines itd-2610032150577708 as interim evidence (advisory). Advisory reversal flags: none.

Grade: pending planning.

## 2026-11-04: where work waits, a promise's test coming back, and what stalled a run (product thinker, routing confirmed)

The proposal: two ideas that came through ideation reframed, plus local telemetry on abcd's own runs, which the product thinker asked about afterwards.

| Part | Type | Home |
| --- | --- | --- |
| stage waits on an explicit ask, with a first place to look | capability | itd-2611041409531723 |
| a promise's own stated test comes back when due, for a dated judgement | capability | itd-2611041410013155 |
| where runs stalled and when a person stepped in, across runs, on this machine | capability | itd-2611041410025208 |
| what each agent cost | capability | already the launch ledger itd-2611031342011261; not filed again |
| usage sent back across people; use of the products built with abcd | capability | discussed and not filed |

Verdict at filing: SPLIT, three intents, the product thinker choosing a draft of its own for the promise's test where the review had pointed at itd-170 and itd-175. Typed links: the promise draft refines itd-170 and itd-175; the wait draft builds on itd-2610301850454860; the runs draft builds on itd-2611031342011261. Advisory reversal flags: none, since nothing filed leaves the machine or needs adr-38 replaced.

Grade: initial routing proposed the promise's test as additions to the two drafts; the product thinker changed that part, and the rest survived. The runs draft narrowed at filing on finding that the run log and its report already exist.

## 2026-11-04: unattended work runs on a named profile, one per agent subscription (product thinker, routing proposed)

The proposal: after the subscription test of 2026-11-03 found that the drive's dedicated configuration directory has no home abcd knows (iss-2611032326573729), that a wall defined by denying connected services left built-in tools reaching the person's account, that a session's tools can change after its start, and that nothing refuses an unwalled start (iss-2611032327111678), the product thinker ruled that the directory is a profile under `~/.abcd.noindex/profiles/`, one per agent subscription, never described as a sandbox.

| Part | Type | Home |
| --- | --- | --- |
| profiles with random names, the readable registry, one creating command with the person's own login step, `ahoy` readiness, the per-tool live proof, the choice by role and window, abcd's hooks wired in, the refusal or warning for a session not on one | capability | itd-2611040344170206 |
| an unattended agent holds only the tools one allow-list names, re-read before each stage; a tool that cannot carry the guard runs no stage; a profile is a login boundary, never an isolation boundary | trust rule | an ADR owed, extending adr-2610222222326104's wall clause; a brief invariant when accepted; held for confirmation |
| a wall is defined by what it admits, never by what it denies | stance | a candidate principle or a bound in an existing one; held for confirmation |
| the directory layout, the registry's shape, each tool's start flags, the allow-list's home, how the tool set is read back from the host | plumbing | the brief's runner and drain chapters, carried by the spec |
| an operating-system user, a container or the host's own sandbox per profile | capability | the planned sandbox intent itd-2610161621364075 and the later step the remedy names; not filed again |

Verdict at filing: FILE-AS-IS, with the trust rule and the stance held for the product thinker rather than filed. Typed links: the intent refines itd-2610222215485265 (the drive's wall becomes a profile among several); the two sandbox drafts itd-2610161710315026 and itd-2610161710316538 are proposed to build on it. Advisory reversal flag: the draft reverses in part the wall list of spc-2610230813348813 (abcd's own hooks kept where the spec disabled all hooks, an allow-list of named tools where it denied connected services), for the product thinker to confirm.

Grade (2026-11-04, the planning interview, dcn-2611041550129278 and dcn-2611041550135566): FILE-AS-IS survived, and the routing was confirmed with the capability widened: one profile per way of paying, keys included, so the key route's bare launch gives way for stages, which moves a clause of adr-2610222222326104 into the ADR owed. The capability's own text was wrong in one part the interview reversed (random names became memorable names from a themed list) and in one it decided (warn, never refuse). The switching half of a later scratch draft (01, HOLD) was folded in here as its routing proposed, confirmed. Over-flag: none. Missed part: none; the trust rule and the stance stay held.

## 2026-11-04: the stop switch, the restart path and the daily digest (product thinker, routing confirmed)

The proposal: three scratch drafts written for an experiment testing a two-week autonomous run, decomposed before filing: 01, the subscription switch (a run uses subscriptions first, moves a stage to a named key at 95 per cent of a window, and returns on reset); 02, the stop switch and the coordinator's restart path together; 03, the daily digest. The product thinker's planning interview confirmed every routing (dcn-2611041550139264, dcn-2611041550129278, dcn-2611041550135566).

| Part | Type | Home |
| --- | --- | --- |
| choosing a route by window, the key as fallback, the return on reset | capability | already itd-2611040344170206 (criterion 7, decision 6); not refiled |
| the window reading at hand-out, the coordinator's own-subscription case, the wait when both routes are out, the ledger line per switch | capability | an amendment to itd-2611040344170206 (folded in) |
| a key's cap never falls to a subscription, and a subscription's mark never opens a third route | trust rule | one line in itd-2611011230226453's decisions; no ADR |
| a rate limit waits on its own, and every route can report one | plumbing | iss-2610100602595553 and iss-2610100913095172, already open |
| the resume listing, the live-driver record, collect-before-launch, saved-aside work, the drain's judging entry | capability | itd-2611041549461012, the restart path |
| one command stops every run on the machine at its next move, lifted only by the person | capability | itd-2611041549471712, the stop switch |
| a stop is a recorded state read at each move, never a signal to a terminal; an agent's session may never lift it; one shared folder on an unshared machine is the one file outside the owner-only rule | trust rule | an ADR owed, extending adr-2610240850193281 and dcn-2611031722512037; held, not filed |
| a run's account of itself lives in abcd's files, never in a session's memory | stance | a candidate principle; held |
| the daily page, its five sections, composed from records once a day | capability | itd-2611041549483696, the digest |
| the run reports through a page the person opens, never through a channel that reaches them | trust rule | one line in the same ADR owed |
| a report is derived from records or it is not written | stance | already abcd's; no new principle |
| the stop file's place and shape, the digest's file shape and day boundary, the driver fields | plumbing | the brief's loop chapter, through each spec |

Verdicts at filing: 01 HOLD (its rule already filed, its amendment folded into the profiles draft); 02 SPLIT into two intents; 03 FILE-AS-IS. Typed links: the restart path and the stop switch each refine itd-2610222215485265 and build on itd-2609201925079472, itd-2611031342011261 and itd-2610180912189125; the digest builds on itd-2611031342011261, itd-2610240850336695 and itd-2610032150577708. Advisory reversal flags: the stop switch narrows the autonomous mode's reading that only `abcd mode back` ends it; the digest's file home sets aside the dashboard spec's one-renderer rule for where the page lives, not how it is composed.

Grade: all three verdicts survived confirmation (HOLD, SPLIT, FILE-AS-IS), and the one place choice both 02 and 03 held open was settled once for both, as 03 asked. Over-flag: none. Missed part: 02's trust rule did not name the store ownership exception the place choice needs; it was added at filing. Two of 03's technical questions (the composer, the quiet day) and two of 01's (the reading's source, the staleness bound) were not put and took the draft's proposal under the standing stance that abcd ships a sensible default the person configures; graded as proposals the record carries, not as confirmed rulings.

## itd-2611041636196213 (agents corrected and steered), filed 2026-11-04

| Part | Kind | Home |
| --- | --- | --- |
| the prompt hook held under the host cap, and an honest session record | capability | the intent, resolving iss-2611041419354106 |
| refused shell hazards carried by the guard, warned ones steered | capability | the intent, refining itd-103 |
| rule-by-rule rewording of the snapshot of 129 | plumbing | a later change, once the product thinker has marked up the review page |
| refusal counts per hazard | capability | not filed: the mechanism reads logs already kept |

Verdict at filing: ONE, the two capabilities kept together because both change what one hook sends and each alone leaves the other overflowing. Typed links: builds on itd-3 and itd-103. Advisory reversal flags: the teaching plane of itd-103 (rulings J10, CK1), confirmed by the product thinker at sign-off.

Grade: ONE held at planning; the design review removed the only part that wanted a second home, a state for sending the rest of an overflowing domain later.

## 2026-11-06: a drive takes new releases itself at a lane boundary (technical facilitator, routing named with the design)

The proposal: `abcd drain --drive` runs for weeks and ends on a changed binary, so a release cannot reach a running drive without a stop and a restart, which the technical facilitator ruled a long run never has (dcn-2611062149362998). The settled design: at a lane boundary, about once an hour, the drive checks for a newer stable release, fetches it into a staging file through the update verb's verification, proves it in the drive's own live launch before the installed binary is touched, swaps atomically keeping the previous binary, and re-executes itself to resume from the drain's state; `--no-self-update` turns it off; a source build never self-updates. The design arrived with its routing named: the capability to an intent, the rule to a proposed ADR with a brief invariant.

| Part | Type | Home |
| --- | --- | --- |
| the hourly check at a lane boundary, the staged fetch, the proof from the staging file, the atomic swap keeping the previous binary, the re-execution that resumes the drain's state, the one line, the consent line, the flag | capability | itd-2611062149308723, planned with spc-2611062151392235 |
| an unattended process replaces its own binary only after the update verb's verification and a live proof the new binary passes, on the person's yes, and nothing a stage writes decides it; a source build never self-updates | trust rule | adr-2611062149324491, proposed; the invariant's wording in its consequences, added to the brief on acceptance |
| a long unattended run has no stops and no restarts | ruling | dcn-2611062149362998; no principle |
| a drive's own release check, which adr-38 names as needing a record in the open | trust rule, existing | adr-38, refined for this one verb by the ADR above; advisory reversal flag for a person to confirm as refinement, not reversal |
| the running binary's classification, the staged fetch and the candidate proof, the swap with the kept copy, the hidden resume flag, the drain state read back | plumbing | the spec, then the brief's drain and update chapters |
| the drain's state is what a drive resumes from | capability, existing | itd-2611041549461012; cited |

Verdict at filing: FILE-AS-IS, with the trust rule in its own proposed ADR as the instruction named. Typed links: the intent refines itd-2610222215485265 and builds on itd-130 and itd-2611041549461012. Advisory reversal flag: adr-38's consequence that checking for updates is forever a verb the person runs.

Grade: the prediction is the label here, since the routing came with the design, so this entry counts toward the protocol's history and not toward the ~50-capture threshold (the itd-92 precedent). What the table found that the design did not name: the adr-38 flag, which no part of the settled design mentioned and which the code's own records make binding, and the exposure of the staging file to the proof's own launch, which became a criterion. Over-flag: none. The ADR's acceptance and the reversal flag's ruling are a person's, pending.

## 2026-11-04: a dead run is noticed, can be finished, and problems are noted before they are taken (product thinker, routing proposed)

The proposal: after a private idea review, an interview of six questions settled a check for dead runs, finishing a dead run alone, and notes the person approves into issues.

| Part | Type | Home |
| --- | --- | --- |
| a timer on the person's computer, off until they turn it on, that tells them a run died, with a pop-up first and the phone later | capability | itd-2611041656012738 |
| a dead run the person started is finished inside its limit, on by default, wherever the check is on | capability | itd-2611041656024409 |
| that permission is standing rather than per run, and a repository may only switch it off | trust rule | adr-2611041656056312 (proposed) |
| a note of what abcd would have taken, which becomes an issue only on approval | capability | itd-2611041656042921 |
| how a dead run is told from a waiting one, the timer per operating system, the limit on pick-ups | plumbing | open questions on the intents, for their specs to carry into the brief |

Verdict at filing: SPLIT, three intents and an ADR, the product thinker choosing to keep the check and the finishing apart so the check can ship first. Typed links: adr-2611041656056312 refines adr-2610222222326104, narrowing condition 1, a reversal the product thinker confirmed in the interview; itd-2611041656012738 refines itd-2610161016391855 and the "schedules nothing" line of itd-2610180912189125.

Grade: the initial routing changed under questioning before filing. The first framing, a timer on the same computer that reports the computer's death, was corrected by the product thinker, and the proposed tell-only check became a check that may also finish. Pending the planning interviews.

## 2026-11-04: a run checks it has the repository's tools before it starts (product thinker, routing proposed)

The proposal: abcd should help when the tools a repository needs are not on PATH, by checking before a run and finding a copy already on the machine, with installing later.

| Part | Type | Home |
| --- | --- | --- |
| a read-only report of what the repository needs and what was found, a start check, and a wrapper that runs a command with the found tools | capability | itd-2611041815429986 |
| installing a missing tool on a per-tool yes | capability | itd-2611041815433220 |
| declarations are data, the search is the person's, probes are sealed, a name from a repository is never run | trust rule | adr-2611041815445203 (proposed), with a brief invariant owed at planning |
| the table of tools, files and store directories | plumbing | the brief's chapter for the verb, carried by the spec |

Verdict at filing: SPLIT, two intents and an ADR, the product thinker having chosen finding before installing. Typed links: itd-2611041815429986 refines itd-63 (explain-then-install, for the repository's tools rather than abcd's own); no reversal is flagged.

Grade: the routing survived two reviewers, while the design did not: a drain spent before the check, a host session passed falsely, and a Go that can switch was refused. The `scripts/abcd.sh` criterion left for an issue. The interview then changed the capability: a list the technical facilitator authorises and registers replaced inference from files and a table of places, so the routing's first row was right in home and wrong in content. Pending sign-off.

Second grade, the same day: the security review then refuted the approval step and the product thinker ruled that a person always says where a tool lives. The routing changed again, to three stages of one capability plus the install: itd-2611041815429986 (list, registration, test), itd-2611042148411751 (an agent's request as a pull request, and the wrapper), itd-2611042148424105 (other languages' versions and a stage's exit 127). Typed links: itd-2611042148411751 refines itd-2611041815429986. No reversal is flagged. The first decomposition was too large and carried a trust rule inside a capability, which the two reviewers caught and the hand-run table did not. The product thinker confirmed the routing at sign-off on 2026-11-04, with invariant 2 read as covering abcd's own adapters and pointing to the new invariant 26.

## 2026-11-10: the model set is the person's (technical facilitator on delegation, routing not confirmed by a person)

The proposal: a fully customisable model set, the classes renamed for their use (research, top, default, small), the research and default classes as the default review pair with the top class as judge, and high effort by default.

| Part | Type | Home |
| --- | --- | --- |
| the renamed classes, the new default pair and judge, and a settable effort per class | capability | itd-2611101419006280 |
| which model a class holds and how hard it works are the machine's alone to set | trust rule | already held by decision 3 of itd-2610240922461281 and the runner's machine-only rule; the intent extends it to effort in its decision 6, with no new ADR |
| no judge runs before a judge agent is calibrated | trust rule | itd-81, unchanged; the intent's decision 5 keeps it |
| the state's schema version, the migration of stored labels, the refusal texts | plumbing | the spec, carried into the brief's build and configuration pages |

Verdict at filing: FILE-AS-IS, one intent. Typed links: builds on itd-2610240922461281, and reverses its decision 1 (the bundled pair), a reversal flagged for the product thinker to confirm at review, since they asked for the new pair and were not there to confirm the link. No person confirmed this routing: the product thinker asked for the intent to be filed and built within an unattended run and its decisions recorded for review.

Grade: the routing survived two reviewers; the design did not. Both said fix first: a reused class name could change meaning unseen, the claim that stored run state needed no version was false against the state check, and a waiting judge had no stored shape. All three were settled in the intent before planning.

## 2026-11-21: every result says how far it looked (technical facilitator, routing confirmed at the product thinker's sign-off)

The proposal: a switch on sweep and other commands that makes them go into depth and never assume, so both roles can be certain nothing was missed. It went through the ideate gauntlet first, and what is routed here is that verdict's reframing (dcn-2611211021077161), not the switch.

| Part | Type | Home |
| --- | --- | --- |
| every result names what the run looked at, what the command is known not to look at and what it could not check, with the depth of judging abcd started itself | capability | itd-2611211024360819 |
| no general switch for looking harder and no claim of completeness; a check a command could make cheaply goes in its default run, a slow or risky one gets a flag named for what it adds | stance | the proposed principle `no-general-depth-switch` |
| a result states no more than the examination behind it establishes | trust rule | already held by adr-56 and the brief's invariant 16; the intent applies it to every result, with no new ADR |
| sweep's help says everything and lists five kinds | defect | iss-2611211020368839, fixed in the default run |
| the shared statement type, the per-command declaration, the committed list of commands not yet declared | plumbing | the spec, carried into the brief's surface chapters |
| choosing how hard to look, per project | capability | itd-173, unchanged and still a draft |

Verdict at filing: SPLIT, one intent, one principle and one issue, with three existing drafts kept as they are. Typed links: none asserted. The intent applies adr-56 to new ground without changing it, itd-176 can build on it, and itd-173 and itd-2609180517121254 stay the homes of the depth choice and of what a host's payload states. No reversal is flagged.

Grade: the routing survived two reviewers; the design did not. Both said fix first. The record review found the typed link to adr-56 overstated, a criterion that contradicted the payload draft's refusal, and a ruling left uncited. The design review found three blockers: the declaration was a hand-written claim dressed as a derived one, a result with nothing to disclose fell back to a bare clear, and a criterion about the verdict collided with exit statuses a ruling had already fixed. All were settled in the draft before any question went to the product thinker: what a run looked at is derived from the command's own lists, only the known-not-looked-at list is written by hand and it may not be empty, and a gap changes what a result says and records, never its exit status. The product thinker then read the draft in eleven plain lines, let each stand and signed it off the same day, and added one thing to the routing: the two neighbouring drafts are planned after this intent, the host's payload draft (itd-2609180517121254) second and the choice of depth (itd-173) third.

After the sign-off: a plan review and then final reviews before landing reported, and each said fix first on the design while leaving the routing as it stood. What changed in the neighbouring records is more than "kept as they are" above suggests: itd-173 gained the product thinker's answer that each kind of check has a level of its own, with its place in the order; the host's payload draft gained its place in the order and a note that the part of a result saying how hard a model looked is defined once, in the new intent; and itd-173, itd-176 and the payload draft each gained a `builds_on` edge to it. None was superseded or given a new scope.

## 2026-11-25: abcd alone, in three parts (product thinker chose the parts; the rows not confirmed by a person)

The proposal: before a six-day unattended run, abcd should work with every other part of the host switched off. The writing session split it into three parts and one issue, the product thinker chose the three parts from one sentence each, and the table was hand-run at filing for each part.

| Part | Type | Home |
| --- | --- | --- |
| every sub-agent is told at its start to read the conventions file and how to fetch its rules, and one that did not is reported | capability | itd-2611251725190796 |
| a skipped reading is reported, never refused | stance | none at filing: the draft took it from dcn-2611041550129278, which ruled another case; held for the product thinker |
| the hook's wiring, the output cap, the install report | plumbing | the spec; the brief's configuration and ahoy chapters |
| one command makes the separate login's directory and starts a session on it, holding abcd and a named list of tools | capability | itd-2611251725203320 |
| what a walled agent may hold; only a person starts one; a repository never starts one or widens its tools | trust rule | adr-2610222222326104 as amended on 2026-11-04, and dcn-2611031722512037; no new ADR proposed |
| the directory, the flags, the settings | plumbing | the spec; the brief's runner chapter |
| a build from the plain terminal on the same login | capability | itd-2611251725209625, kept a draft |
| the build adopts the drive's four conditions | trust rule | already adr-2610222222326104 (its Consequences) |
| the away mode is hard to find and to set | defect | iss-2611251657223031 |
| two parts before the run, the third in it | ruling | dcn-2611251726008978 |

Verdict at filing: SPLIT at the proposal (three intents, one issue, one decision record), FILE-AS-IS for each intent. Typed links at filing: itd-2611251725203320 refines itd-2611040344170206; none on the other two. No reversal was flagged.

Grade: The three-way split stood, and it is the only part a person chose: the product thinker gave no wording for a criterion, the criteria were listed to them in plain words, and they said to start building, so the rows are a prediction with no label until they review them. The record review found the Link step missing on two drafts and wrong on the third: The sub-agent draft named none of itd-3, itd-2611041636196213, itd-2610030814013772 and iss-2609300536239512; the build draft did not name the planned itd-2609201916151817, whose process driver it refines; and the session draft carried a hand-typed issue link the ledger did not return, on an issue already promoted to the draft it refines. Missed part: the stance in row two, routed as "no stance" while the draft invoked one. Over-claim: the trust rule's home, since the ADR names a no-host drive and a session start is not one; flagged, not reclassified. One advisory flag added: The finding that the conventions file reached no session narrows a scope condition of itd-2610030814013772. The design review found three criteria of the sub-agent draft that a hook cannot meet (it is shown no task) and three of the session draft that contradicted the wall it stands on. Every link and both reviews' findings were applied before planning.

## 2026-11-25: a confirmed finding is always captured, and abcd holds a session to it (product thinker ruled the rule and the reversal; the other rows not confirmed by a person)

The proposal: a finding met while working is tested and captured before the work moves on, and abcd holds a session to it at its stop and at a landing. The table was hand-run at filing, and a second reader reviewed the draft the same day.

| Part | Type | Home |
| --- | --- | --- |
| a list of findings abcd keeps, a block a sub-agent ends with, a hold at a stop and a refusal at a landing | capability | itd-2611251831138387 |
| a confirmed finding is always captured | stance | the two disciplines: refines itd-2610141956319695, reverses in part itd-2610271130017437 |
| the list, the block, the hooks | plumbing | the spec |
| none named | trust rule | none |

Verdict at filing: FILE-AS-IS. Typed links at filing: refines itd-2610141956319695; reverses in part itd-2610271130017437, flagged and then confirmed by the product thinker (dcn-2611251833399124), with the line between a finding and building ruled the same day (dcn-2611251839563777).

Grade: The verdict stood, and the reversal row is the one with a label: a person confirmed it. Missed part: the row "no trust rule". The draft held a stop while the person was present, against the ruling in force that a stop is refused only while they are away (itd-2610170638184486); the review caught it, the ruling is kept, and a decision says the other course is the product thinker's to take. They took it the same evening: the stop is held whether the person is present or away (dcn-2611252038554826), which reverses that ruling in part. Over-claim: two records had handed this intent the discipline's rungs at the capture verb and at the automatic filers, for which it had no criterion; they are routed back to iss-2610271115000748, whose remedy is amended. Missed link: `builds_on` itd-2611251725190796, whose hook at a sub-agent's start carries the block. Missed at filing and not a routing matter: the impact, stamped additive where a landing accepted before is now refused. The review also found a criterion that would have listed a test written to fail first, a private store that does not exist for a finding a session meets, and three states missing from the block; each is rewritten. The criteria were not listed to the product thinker (dcn-2611251921171761), so every row but the reversal is a prediction with no label until they review it.

## 2026-11-25: a capture says its kind (product thinker ruled it an intent; the rows not confirmed by a person)

The proposal: a capture says whether it files an issue, an intent or a ruling, and one assessed as an intent is promoted in the act of filing. Filed as iss-2611251832355077, ruled an intent, and hand-run when the draft was written.

| Part | Type | Home |
| --- | --- | --- |
| a capture is assessed by kind as it is filed, and a release lists what was assessed as an intent and not promoted | capability | itd-2611251834405352 |
| routing by kind | stance | at filing: the decomposition discipline (itd-84). Wrong home; see the grade |
| none named | trust rule | none |
| the flags, the record's fields, the page, the printed commands, the release list | plumbing | the spec; the brief's capture and launch chapters |

Verdict at filing: FILE-AS-IS. Typed links at filing: refines itd-84 and itd-4. No reversal was flagged.

Grade: The verdict stood; the stance's home and the reversal flag were both wrong. The four-piece table routes a proposal to four homes and not to these kinds; the kinds are the ones a drain's hand-back routes by, so the home is itd-82. Missed links: itd-119, whose promotion the filing now reaches, and itd-82. Missed flags, now raised for the product thinker and not classified: a capture assessed as an intent is promoted with no person confirming the routing, which sets aside itd-84's first criterion and its "no blocking gate or auto-filing"; and a refusal at the capture departs from "never refuse, never drop" (itd-2609212137116617). Missed part: the three kinds left no place for a half-formed observation, which is what the ledger is for; a fourth kind was added. Missed at filing and not a routing matter: the impact (a flag required on an existing command read as a break at the review; the product thinker ruled the intent additive the same evening, dcn-2611252038551109), and what a copy of abcd at the last release does with a record that carries a field it does not know.

## 2026-11-25: every copy of abcd on a computer is known and compared (product thinker ruled it an intent; the split confirmed)

The proposal: every copy of abcd on a computer is known, compared and kept current. Filed as iss-2611251742484774, judged as an idea and reframed (dcn-2611251807556458), ruled an intent, and hand-run when the draft was written.

| Part | Type | Home |
| --- | --- | --- |
| every copy listed, compared from disk, and named with the step that mends it | capability | itd-2611251834407931 |
| abcd asks for its newest release on a standing yes and tells the person alone | capability | a second intent, its text kept in the first's Decomposition, not filed |
| what a check may do and who gives the yes | trust rule | adr-2611251808065076, accepted; brief invariant 7 |
| applying a release unasked | trust rule | none: not ruled on, a person's ruling first, in neither intent |
| the list, the reading of a manifest, the line at a start, the receipt | plumbing | the spec; the brief's ahoy and update chapters |

Verdict at filing: SPLIT. Typed links at filing: the first refines itd-111 and itd-130; the second flagged as reversing in part itd-130, on the ground of the accepted ADR.

Grade: The split stood on review and has no label: it was put to the product thinker on 2026-11-25 and is not confirmed, so the second is held unfiled, which is the rule. The hand-run got the consequence of that wrong. It said the change that ships the first would resolve the issue both halves came from, with the second "filed before this one ships", which bound nobody and would have closed the issue with half of it in no record. Corrected: the first ships alone, the issue stays open, and the draft sets out how its link is moved off the first, which the issue-drift gate accepts (tested on a copy). Missed part: one clause of the reframing, "abcd brings the copies it owns to one release", was routed nowhere while the draft said the verdict was carried as it stands; it is now a deferred question with a capture owed. Missed in the Link step: the note the version line already prints for a superseded root, beneath which the list sits, and the line of itd-130 that puts a nudge at a session's start out, against which the first needed one sentence (it reads the disk and looks for no release, so nothing is reversed).

Confirmed routing, 2026-11-25: the product thinker confirmed the split (dcn-2611252038550260). The edits marked: the second row's home is itd-2611252040542374, filed that day with its text taken out of the first's Decomposition, a `builds_on` edge to the first, and `related_issues` iss-2611251742484774, which came off the first; the fourth row, applying a release unasked, is ruled on (dcn-2611252038565989), is in neither intent, and is held by iss-2611252038564722 until the ADR is refined.

Grade at confirmation: The initial verdict survived: SPLIT was proposed and SPLIT was adopted, with the first three rows and the fifth unchanged, so the split is the part of this entry with a label. The criteria of the second were not listed to the product thinker, and its one advisory flag (it reverses in part itd-130) was not confirmed by name. Missed part, found on writing the second out: the release mark in the bootstrap refuses a release older than the newest the account holds, and the criterion that gives a root the release its own manifest names had not said which of the two rules wins. Missed home: the clause of the reframing that neither intent carries sat as a deferred question on the first, where a shipped first would have left it behind; it is moved to the second, whose issue waits on its capture. Link to be confirmed: the filing's match wrote `refines` iss-2610290709017008 on the second.

## 2026-11-25: an ideate run says what each leg needs before it starts (product thinker ruled it an intent; the rows not confirmed by a person)

The proposal: before its first leg, an ideate run says what each leg needs and whether this session holds it, and offers the parts that can run. Filed as iss-2611251828573245, ruled an intent, and hand-run when the draft was written.

| Part | Type | Home |
| --- | --- | --- |
| a check before the first leg, and a table of what each leg needs | capability | itd-2611251834408574 |
| what a session on abcd alone may hold | trust rule | untouched: adr-2610222222326104 and itd-2611040344170206 |
| ideate is optional and never a gate | stance | already itd-104's |
| the table, the check, the generated block | plumbing | the spec; the brief's ideate chapter |

Verdict at filing: FILE-AS-IS. Typed links at filing: refines itd-104. No reversal was flagged.

Grade: The verdict and every row stood on review; of the four it was the closest. Missed in the Link step: two open issues on the same verb. iss-2611211024539425 asks for another read-only step before the third leg, and the two would have been shaped twice; iss-2611251921169070 was found by the review's own test, that the recorder takes a verdict whose web sources nobody opened. That test also showed a sentence of the draft stating landed behaviour wrongly (it said the recorder would have nothing it could accept). Not a routing error, and a reminder that a claim about what has landed is tested before it is written.

## 2026-11-25: the facilitator's mode is each person's own setting (product thinker ruled the setting; the split made by the session while they are away, the rows not confirmed by a person)

The proposal: the technical facilitator's mode becomes a person's own setting, held for each repository for their git identity, and the status line says which it is. Ruled by the product thinker (dcn-2611252040395990), drafted as itd-2611252049031692, hand-run when the draft was written, and reviewed by another model the same day.

| Part | Type | Home |
| --- | --- | --- |
| a person sets their own facilitator's mode, and always sees it | capability | itd-2611252049031692, in two steps, the row first |
| whose the mode is, and what may hold it to human | trust rule | a new ADR, described and not minted, reversing in part adr-2610150603484802; a brief invariant with it |
| a default must not hand merging over | stance | none new: the security principle |
| the file, the resolver, the kept reading, the command | plumbing | the spec; the brief's chapters |

Verdict at filing: SPLIT, the trust rule to its ADR and one intent for the capability. Typed links at filing: builds_on itd-2610150602547271; refines itd-97 and itd-2611031342000215; the reversal of adr-2610150603484802 flagged.

Grade: The verdict's word stood and its split was drawn in the wrong place. One capability row held three. A person seeing the mode needs no ruling and is useful to someone who never sets anything, so it is an intent of its own, itd-2611252117557299, built first; a person setting it stays in itd-2611252049031692; and ending the reading of a committed `auto` for a person who has typed nothing is a third, breaking, later, named in the second's Decomposition and not filed. The draft's own two steps, "each a change that lands by itself", said the first of these, and its one impact, breaking, hid the third: the sign missed was one impact over parts that differ in it. Re-run after the split (dcn-2611252114265462): SPLIT, two intents filed, one unfiled, the trust rule to its ADR, the stance and the plumbing unchanged; both filed intents are additive. Missed home: which of a person's settings an install follows was a row of the reader table and a criterion, and is the installing intent's (iss-2611252038564722), under adr-2611251808065076, which the draft did not name. Missed in the Link step: itd-2610241015120503, a draft that already holds two of its three questions (the review found it and gave an id that names no record; corrected); itd-2610240918547728 and adr-2610241022541063, whose identity record selects the entry the draft had taken from git; itd-2610301850454860 and itd-2610301750162657, whose listing it changes. Missed reversals, flagged now and confirmed by nobody: the ruling of 2026-10-29 that a maintainer's pull request goes through in `auto`; the decision of that day to show the mode only under `auto`; the rulings of 2026-11-03 on the `auto-merge` badge; the board's `merges:` label (dcn-2610230004263711); and a scope condition of itd-2610150602547271 that this falsifies. Over-flag: itd-2611031342000215 as `refines`, which is a reversal in part and is flagged as one. Link confirmed: the filing's match wrote `refines` iss-2610262036211949 on the new intent, and it is kept.

After the ruling, 2026-11-25 (dcn-2611252132144530): the product thinker ruled how the mode is decided between a project and a person, and the table was run again on the second intent. Their ruling leaves the split into two intents standing (the decision record says so, as the session's reading), and nothing else in this entry has a label: the rows were not put to them. The trust rule's content changed under it: a project enforces auto, prevents it, or leaves it to each, above what a person set, so the reversal of adr-2610150603484802 ("human from any layer wins") is ruled and no longer only flagged, and the ADR that records it is still to be minted. The third capability, the cut that ends a fallback, is withdrawn: it existed only under the session's own reading, so that row was an artefact of an unruled question and should have waited for the answer. A new third capability is named and not filed: in auto, abcd does the rest of the facilitator's work (the owed audits, the failed verdicts, and what a run hands back). It came from the ruling's own words, that auto is everything the facilitator does, against a reading of the code that finds merging done and the other two parts done in part; the check on a technical question stays with the second intent. Missed part, found on writing it out: who may change the project's value is a trust rule of its own, routed to the same ADR, with a person's act on the forge and a check beside it, and it meets the rulings of 2026-10-29 that keep no code-owners file. Missed in the Link step: iss-2611241109321287, which holds the first of the missing parts with its remedy; itd-2610300955026531 and itd-2610300955031405, on an agent with an account of its own; and adr-2611011332427073 (proposed), which the first run called an agreement and which the ruling departs from. The impact was additive for a few hours and is breaking again, for one pairing the ruling changes. Verdict unchanged: SPLIT, two filed, one unfiled, the trust rule to its ADR.
## 2026-11-25: a drive keeps working the ledger across machines (planner within an autonomous run, routing confirmed by the product thinker's request to plan it)

The proposal: drains started with `abcd drain --drive` on several machines and accounts keep working one repository's ledger for as long as the person wants, with nobody watching. A planning note routed it that morning with four product questions open; the product thinker answered all four in a planning interview the same day, and this is the table as their answers left it.

| Part | Type | Home |
| --- | --- | --- |
| a drive runs to an end time, begins each next drain itself and waits on an empty ledger | capability | itd-2611251809580662 |
| each drain holds a set number of lanes in work, one by default | capability | itd-2611251809580662 |
| one person's reservation ceiling is the repository's number | capability | itd-2611251809580662; the ruling recorded on iss-2610231127555243 as dcn-2611251747513582 |
| each drive publishes its state line under a chosen label, and one view shows everything that is one person's | capability | itd-2611251809580662 |
| the start says what ends a drive and prints the command that carries on; nothing starts one again by itself | capability | itd-2611251809580662, and the same answer in the draft itd-2611041656024409 |
| one yes covers many drains, bounded by an end time; a drive never extends its own bound and no repository file can | trust rule | adr-2611251746361324, refining adr-2610222222326104, with a line in the brief's drain chapter |
| what may be published about a machine on the shared remote | trust rule | adr-2611251746369732, with a line in the brief's status chapter |
| a stuck hand-back that is the machine's bars that machine only | capability | iss-2611251810162964; it uses the count of hand-backs in a row the state-line intent's ninth criterion states |
| a machine's fault is not the ledger's verdict | stance | held; one case is not a principle |
| the start fetches before it refuses | plumbing | iss-2611251741261124, resolved |
| the state field, the archive, the published form, the keys and the flag | plumbing | the spec, carried into the brief by its steps |

Verdict at filing: SPLIT, one intent, two ADRs, one decision on an open issue, two issues, one answer into an existing draft. Typed links: builds on itd-2611141610197753; refines itd-2610222215485265, itd-2610161016394967, itd-2610161016401115 and adr-2610222222326104. It also refines dcn-2611222342270127: the repository now sets the ceiling by the product thinker's ruling, a machine may lower it and never raise it, and the clause of that record's grounds that kept `reservation.max_live` the machine's alone is replaced while its ruling on the bundle cap stands.

Grade: the morning's routing did not survive the person's answers unchanged, and the differences are what the pre-pass should learn from. Three of its eleven rows were marked HOLD on a product question, and all three changed shape when answered: the bound lost its daily number, the ceiling question was answered with a limit nobody had routed (a drain's own lanes in work) and then with a second answer that kept the ceiling and moved it, and the restart was ruled out instead of made an opt-in. One row the morning table filed inside the intent (the machine-fault hand-back) was split out at planning, because it depends on a figure another intent has not fixed. One row the morning table said to split out if it grew a surface (the published view) was kept in, with the reason recorded. The routing of the trust rules to two ADRs survived. The reviewer of the records left the routing as it stood and corrected two things before filing: the draft had flagged as a reversal awaiting confirmation the move of the ceiling into the repository, which the product thinker had ruled, so the link became `refines` to dcn-2611222342270127; and it had left out the declined fast-forward that the ruling on itd-2611141610201875 sends to the view, which two criteria now carry.

## 2026-11-26: an agent may apply a ruleset change that only tightens (raised by the person; the rows not confirmed by a person)

The proposal: an agent in an autonomous run applies a forge ruleset change that abcd proves only tightens protection, and queues every other change for the person. Hand-run when the draft itd-2611262009343940 was written.

| Part | Type | Home |
| --- | --- | --- |
| a ruleset change proved tighten-only is applied in an autonomous run; any other is refused and queued for the person | capability | itd-2611262009343940 |
| an agent never loosens a rule that binds it, and a tighten-only change is proved, never judged | trust rule | an ADR and a brief invariant, minted when the intent is planned |
| the evaluator stays outside the loop it evaluates | stance | refines the existing principle; no new one |
| the verb that applies a ruleset and refreshes the mirror | plumbing | the brief |

Verdict at filing: SPLIT. Typed links at filing: none. No reversal was flagged.

Grade: the verdict stood; the links and the reversal flag were missed. The capability lets an agent invoke a remote write with no confirmation from the person, which adr-44 decision 1 reserves to a verb the person invokes and confirms: a partial reversal, now flagged in the draft as `reverses` adr-44 for the person to confirm and not classified. The first review's correction went too far: it claimed no confirmed path applies rulesets, but `abcd ahoy remote apply` applies abcd's three named rulesets behind a confirmation gate, and only a ruleset of another name is applied by hand. The security review caught it. Found by the review of the filing change, not by the hand-run, which is the case the pre-pass should catch: a capability that removes a confirmation step is checked against the ADRs that require one.

## 2026-12-01: every unmet acceptance criterion is listed at each release cut (raised by the person; the routing confirmed by the person's choice of shape)

The proposal: each release cut audits the planned intents whose work changed, keeps every criterion's verdict in its intent, lists the unmet ones across the record, and files a criterion that regressed as an issue. Hand-run when the draft itd-2612010758290896 was written.

| Part | Type | Home |
| --- | --- | --- |
| the cut audits changed planned intents and a listing shows every criterion not yet met | capability | itd-2612010758290896 |
| a criterion that was met and is now unmet is filed once, keyed by intent and criterion | capability | itd-165, which this draft builds on |
| unfinished planned work stays in its intent; only a regression is a defect | stance | held in the draft's decisions; one case is not a principle |
| the cut lists and never refuses on unmet criteria | trust rule | none new: itd-2609150819445595's first decision already holds it |
| where the verdict blocks sit and how the listing reads them | plumbing | the brief's intent chapter, when planned |

Verdict at filing: FILE-AS-IS, one intent. Typed links at filing: builds on itd-165; the list-never-refuse rule is cited from itd-2609150819445595. No reversal was flagged: the audit at ship is kept, and one at each cut is added.

## 2026-12-02: the drive display is rewritten to its approved mock (planning session while the product thinker is away; the rows not confirmed by a person)

The proposal: itd-2611141610192096 and itd-2611150636498012 are amended, and their specs rewritten, to version 2 of the drive display mock, which the product thinker approved on 2026-11-22 and which no record cited. Hand-run when the two intents were amended, because the mock changes what each promises (dcn-2612021739432722).

| Part | Type | Home |
| --- | --- | --- |
| two-line outcomes, the lane card, the key bar, the status bar, colour beside marks and words, the looks as a flag, the redraw after a resize | capability | itd-2611141610192096, amended |
| the keys, the stop question, the help and yours windows, the full-screen view, the questions put to the terminal, the headless mode | capability | itd-2611150636498012, amended |
| answering a held issue from the yours window | capability | the draft itd-2612021739206355, new |
| a key press at the drive's terminal may release what the drain held by rule | trust rule | an ADR, owed when that draft is planned |
| control strings carry only what the drive composed or made safe | trust rule | itd-2611150636498012 decision 11 and its spec's trust-boundary section; no new ADR, since it applies the existing rule on untrusted text |
| the key mode read by the display, the width rule, the id rule | plumbing | the specs, with dcn-2612021739058762 and dcn-2612021739040334 |

Verdict: SPLIT, one part out to a draft. Typed links: itd-2611150636498012 reverses its own decisions 3, 5 and 6 in part, each flagged in the record for the product thinker and none classified; it refines itd-2610222215485265 decision 13. No principle and no brief invariant changes; two ADRs do, for the first interrupt: adr-2610222222326104 takes an amendment of 2026-12-04 and adr-2611050740453233 a matching sentence.

Grade: the reversal row was confirmed by the product thinker's ruling of 2026-12-02 (dcn-2612022147121907): the mock holds on all three. The other rows are not confirmed by a person. The hand-run missed two consequences that the review of the records found: the plain look that keeps its keys left the two specs disagreeing on when keys are read, and the interrupt criterion of itd-2610222215485265 still stated the earlier outcome.

## 2026-12-03: abcd adapts to a forge policy change, asking only for a yes (filed while the person was away; routing not yet confirmed)

The proposal: with the technical facilitator on auto, a forge rule change that stops abcd's work is diagnosed, a narrow change is drafted and checked, the product thinker is asked one plain yes, and abcd applies, proves and records the change. The occasion was the forge's 2 December default refusing `pull_request_target`, which stopped a required check for about seven and a half hours.

| Part | Type | Home |
| --- | --- | --- |
| notice a forge-rule stop, diagnose it from primary sources, choose and check the narrowest change, ask one yes, apply, prove, restart, record | capability | itd-2612030705280559 |
| a forge change abcd makes to restore work stays a confirmed apply, through the dedicated verb, with the committed mirror refreshed | trust rule | invariant 10 and adr-44 as they stand; a new ADR only if the yes becomes standing |
| the product thinker is asked for outcomes, never mechanism | stance | already held by the asking rules |
| reading start-refused workflow runs, and reading and writing the forge's event policies in the remote baseline | plumbing | the brief's ahoy remote chapter, at planning |

Verdict at filing: FILE-AS-IS. Typed links: none asserted; itd-2611262009343940 (tighten-only ruleset changes need no confirmation) stands beside it, since this intent's changes restore work and keep the yes. The one possible reversal, a standing yes against adr-44's per-change confirmation, is an open question on the draft for the person, not assumed.

Grade: pending, the person is away and the routing waits in the away queue. One error was caught before the commit: the first draft named two other workflows as stopped by the same rule from their files alone, and their run history showed both running. The draft gained a criterion that a stop is claimed only from the workflow's run history.

## 2026-12-03: abcd checks its claims with its own instruments before it recommends (filed while the person was away; routing not yet confirmed)

The proposal, which the product thinker asked for so that recommendations rest on evidence: when abcd plans an intent or answers a question, it runs its own ideate gauntlet, labs, state-of-the-art passes and forge reads on the claims a recommendation turns on, and says which claims are checked and which are judgement.

| Part | Type | Home |
| --- | --- | --- |
| abcd picks and runs its own instruments on the claims a plan or an answer turns on, and carries the evidence into the brief or the answer | capability | itd-2612030715435652 |
| an instrument that spends money, needs approval or publishes stays the person's | trust rule | already held: adr-2610300908239458, the lab discipline itd-2609251624540864 and the matrix run's approval |
| check before you recommend | stance | a candidate principle, held for the person; may extend guidance-carries-its-evidence-and-its-purpose |
| where the pre-pass calls the instruments, the budget keys, how a harvest feeds a brief | plumbing | the brief's intent and lab chapters, at planning |

Verdict at filing: SPLIT, one intent now, one stance held. Typed links: builds on itd-2610040822131032, the narrower case in which the product thinker names the lab's question.

Grade: pending, as above. The lexical match found no record at or above the threshold; the nearest (0.35) was unrelated.

## 2026-12-08: abcd calls Gemini on Vertex AI with a Vertex key (planned with the technical facilitator on auto)

The proposal: a person whose organisation issues Vertex AI keys, and no Gemini API key, connects abcd to Gemini with that key, and the next provider protocol is easy to add.

| Part | Type | Home |
| --- | --- | --- |
| Gemini on Vertex with an organisation's key: connect, dispatch, judgements, receipts | capability | itd-2612081243126597 |
| a block names its API kind; every kind is held to the same trust rules; the key only in the kind's header to the pinned address | trust rule | adr-2612081302311943, extending adr-2609300107513982, and brief invariant 29 |
| the model-API seam, the kind registry, the shared wire helpers | plumbing | the brief's adapters chapter and internal/README.md, at the spec's steps 1 to 3 |
| the drain's builder and reviewers on Vertex through a runner | later capability | the draft itd-2612081252093459 |

Verdict: SPLIT. Typed links: refines itd-2609081951381895; builds on itd-2609221009495079. No reversal is flagged: the ADR extends adr-2609300107513982 and changes none of its decisions.

Grade: the first routing put the drain's reviewers inside the capability, as the filed press release said; the plan's read of the seams found that the reviewers and the builder are runner agents the API adapter cannot reach, and the scope decision dcn-2612081252049465 moved them to their own draft. The other rows survived unchanged. No person confirmed the routing; it was settled on the technical facilitator's auto mode.

## 2026-12-08: the drain's builder and reviewers run on Gemini through Antigravity CLI (planned with the technical facilitator on auto)

The proposal: the drain's builder and reviewers run on Gemini through a runner for Google's Antigravity CLI, on the person's own Google sign-in or a Gemini API key, held to abcd's guard as a Claude lane is.

| Part | Type | Home |
| --- | --- | --- |
| the builder, the reviewers and the judge on Gemini through agy: routed roles, the drive and the sign-in | capability | itd-2612081252093459 |
| the key route for routed roles (GEMINI_API_KEY) | capability | itd-2612081252093459 |
| the key route inside drain --drive | capability | itd-2611011230226453 |
| a harness whose repository customizations cannot be switched off launches only where no executable customization root is read, its names matched as the volume matches them, in a home of abcd's checked before every launch; its guard is the only approver under a strict policy, every tool it does not know denied by the settings, and a failing hook shown live to leave the call unrun before any shell or file grant; never skip permissions | trust rule | adr-2612081326465073, extending adr-2610222222326104 and dcn-2610161624025493, and brief invariant 30 |
| a per-runner wall, held credentials and limit probe, and profile kinds | plumbing | the brief's runner chapter and internal/README.md, at the spec's steps 1, 3 and 7 |
| an adapter on agy's agent client protocol | later capability | iss-2612081327385416 |

Verdict: SPLIT. Typed links: builds on itd-2609201916056194; related to itd-2612081243126597 and itd-2611011230226453. No reversal is flagged: the ADR extends adr-2610222222326104 and dcn-2610161624025493 and changes none of their decisions; dcn-2612081326217796 replaces only the harness dcn-2612081252049465 named for this draft, not its ruling that the Vertex intent ships first.

Grade: the draft was filed for a runner set up for Vertex; the person's direction moved it to the Antigravity CLI before planning (dcn-2612081326217796), and the plan's probes of 2026-12-08 moved the sign-in row from a shared keychain sign-in to one the person makes once on an abcd profile, in a drive or not (dcn-2612081327556565). The trust-rule and later-capability rows were added by the plan's read of agy's documentation; the trust rule's failure policy then moved from ask to strict on probes S1 and S2 (dcn-2612081418271920), and its name match to case-insensitive on probe P5 (dcn-2612090125546186); after the reviews of 7dbebd4 the trust rule's live run became a committed probe script on a home kept for it, before which no role launches (dcn-2612090159354705, dcn-2612081345251927), and its hook judges paths where they really land (dcn-2612090159369077); after the review of 985c937 the trust rule admits an agy version only with a committed passing log of that live run for it (dcn-2612090233571704), counts a negative probe only with the hook input for its call (dcn-2612090233400539), and keeps a failing log apart (dcn-2612090233577143); the security review of the same head moved the trust rule's tree search to the directories a launch adds (dcn-2612090246555449) and its hook to deny a walking tool where a link leads out (dcn-2612090246554117). No row was dropped. No person confirmed the routing; it was settled on the technical facilitator's auto mode.

## 2026-12-09: a person names their model vendor once, and code review never falls to the small class (planned with the technical facilitator on auto)

The proposal: a person names the model vendor they use once, every class runs that vendor's current model through its alias, a code reviewer is never moved down to the small class, a repository may require that floor, and an optional lookup says when an alias has gone stale.

| Part | Type | Home |
| --- | --- | --- |
| reviews never fall to small; the bundled aliases; the repository floor; the vendor table and the lookup | capability | itd-2612092118041024, three ordered steps of spc-2612092144538198 |
| a repository never picks which model, effort or route a class runs, and may only restrict | trust rule | the restriction class of adr-2611011332427073 (proposed), and brief invariant 31 |
| the vendor table's shape, the state's floor field, the floor predicate | plumbing | the brief's configuration page, at the spec's steps |
| OpenAI and Gemini rows; tier words in the model comparison | later capability | iss-2612092138550090 |

Verdict: SPLIT. The four capability parts stay one intent because the person ruled them three ordered deliveries of one plan (dcn-2612092130585221). Typed links: builds on itd-2611101419006280 and revises its decision 9 (dcn-2612092117521242, the person's ruling, flagged as a partial reversal). No new ADR: the trust rule is the restriction class an existing proposed ADR already states.

Grade: the filed draft promised one table per vendor; the plan's primary-source read of the vendors' model pages and of the comparison moved OpenAI and Gemini to a later-capability row (dcn-2612092139262664), so the person's ruling is delivered in part. The two plan reviews moved the denylist guard from a check after launch to a match before it (dcn-2612092139106219), admitted aliases on a drive whatever a provider block lists (dcn-2612092139092397), and joined the warning and the refusal into one predicate (dcn-2612092139255462); the trust-rule row survived unchanged. No person confirmed the routing; it was settled on the technical facilitator's auto mode.

## 2026-12-09: abcd vouches that every harness it supports does the same things (planned with the technical facilitator on auto)

The proposal, from the product thinker's direction (dcn-2612090322126851): abcd's plugin reaches Antigravity and opencode first, then Codex and DeepSeek's own harness; the Antigravity plugin carries exactly the reference host's functionality by the end of the surge, and from then on a change to one host that the other lacks is a parity failure. itd-22, a draft since the rebuild, was planned to carry the shared machinery.

| Part | Type | Home |
| --- | --- | --- |
| the parity manifest, the host profile seam, the ladder and host states, the parity check and gate, the conformance suite, the docs skeleton | capability | itd-22 |
| abcd's plugin on Antigravity at full parity | capability | itd-2612090324119649, new draft |
| abcd's plugin on opencode at parity | capability | itd-2612090324124914, new draft |
| a Codex runner, then its plugin at parity | capability | itd-2612090324132384, new draft |
| a runner for DeepSeek's harness, then its plugin at parity | capability | itd-2612090324148809, new draft |
| every supported host carries every surface entry, checked on every change | trust rule | adr-2612090323109607, extending adr-39, and a brief invariant written by the step that lands the gate |
| the manifest's ids, the profile interface, the report's shape | plumbing | the spec and the brief's internals chapter, at its steps |

The product thinker's rulings that came with the proposal (runners first, dcn-2612090322585526; OpenRouter as the stand-in, dcn-2612090322581739) are recorded as decisions, not routed as parts.

Verdict: SPLIT, four parts out to drafts. Typed links: itd-22 refines adr-39 through the new ADR; the drafts are `blocked_by` itd-22, and the Antigravity draft's edge to its runner waited on iss-2612090324565967 while that intent was not yet on the default branch; it reached the default branch before this plan landed, and the edge is now recorded as `blocked_by`, which resolved the issue. No reversal is flagged.

Grade: pending, the product thinker is away; the routing of the per-host parts follows adr-39 rule 6 and the product thinker's ordering. The lexical match at filing linked the opencode draft to the Antigravity draft and the DeepSeek draft to the Codex draft as duplicates; both links were wrong (distinct hosts sharing a template) and were removed. The two plan reviews moved the routing once: the first table typed the parity rule a trust rule with no invariant and carried the rulings as rows of a fifth type; the rule now takes its invariant when its gate lands.

## 2026-12-09: one account asks another, through the shared remote, to release or narrow a reservation (planned with the technical facilitator on auto)

The proposal: an account blocked by another's reservation asks the holder, through the shared remote alone, to release or narrow it, with a fixed-form request abcd proves true before it is sent; the holder's session answers it.

| Part | Type | Home |
| --- | --- | --- |
| asking, showing the request to the holder, answering, showing the answer to the requester | capability | itd-2612092137574573 |
| a request asks and never takes: only the holder's own act gives a hold up, judged true before it is sent and again before it is shown, nothing private, embargoed or a release hold asked about, requests bounded | trust rule | adr-2612092147248131 and brief invariant 32 |
| a reservation act's fetch reads the status branches too | trust rule | brief invariant 7 and adr-38 as they stand, the reservation clause amended in the building change |
| a message from a peer informs and never authorises | stance | already held, itd-2609151838312703 decision 4 |
| the two kinds, their trailers, the reserve forms, the intake and the lines | plumbing | brief 37-reserve, 38-announce and 39-status, at the spec's steps |

Verdict: SPLIT. Typed links: builds on itd-2609151838312703 and itd-2609091034175565. No reversal is flagged: decision 14 of itd-2609151838312703, that only a verb whose job is a fetch fetches announcements, stands, and the fetch is added to a verb's meaning rather than to a hook.

Grade: the filed draft named the hooks as the carrier that would bring the request to the holder; the plan's read of the record (itd-2609151838312703 decision 14, invariant 7, `PromptNotes` reading from disk) moved that to the fetch every reservation act already makes, so the first routing's implied hook change did not survive. The trust-rule row was added by the plan; the capability row survived unchanged. No person confirmed the routing; it was settled on the technical facilitator's auto mode.
## 2026-12-10: a person assigns each role to any route and model class, per context (confirmed by the person)

The proposal: a person places the builder, the reviewers and every other role on any subscription harness or API provider, at any model class, separately for the drive, `abcd build` and a session's own sub-agents, with abcd coordinating.

| Part | Type | Home |
| --- | --- | --- |
| each role takes a route and a class per context, and a read view shows the effective table | capability | itd-2612100728152309 |
| only the person's own layer may make a route spend money | trust rule | adr-2612100728170293 and brief invariant 33 |
| every runner abcd starts meets a fail-closed guard, or gets no write access to a lane | trust rule | adr-2612100728177286, extending adr-2612081326465073 |
| the budget, the cap raise and spend metrics | capability | itd-2611011230226453, itd-2611012123486967 and the draft itd-2612100702043707, on the unmerged branch records-1210a <!-- record-lint: forward-looking --> |
| Antigravity, Vertex and Codex runners and kinds | capability | itd-2612081252093459, itd-2612081243126597, Codex owed |
| a builder on an API-only model | capability | the draft itd-2612100707088457, on the unmerged branch records-1210a <!-- record-lint: forward-looking --> |
| roles name a need, never a vendor; a fallback is evidence | stance | held |
| one resolver section for roles, routes, classes and contexts | plumbing | the brief's configuration chapter, at planning |

Verdict: SPLIT. Typed links: builds on itd-2609081951381895, itd-166 and itd-2611101419006280, with an advisory reversal flag on the last one's decision 7; related to itd-2609170822093401, whose tier half this may supersede, for the product thinker to confirm.

Grade: the routing survey of 2026-12-10 proposed the table with a third trust rule for reviewer independence, a key-route budget amendment and two stance principles. The person confirmed one umbrella intent, the spend ADR with its invariant and the guard ADR (dcn-2612100728080195); the reviewer-independence rule and the stances were held, and the budget stayed with itd-2611011230226453. The guard rule's invariant was not asked for. The capability row survived unchanged.
## 2026-12-13: a person compares builders on ledger issues with the model matrix (technical facilitator, at the person's request)

The proposal: three gaps found while preparing a matrix run that compares a subscription builder and a local model's builder, reviewed by a stronger model, on ledger issues: a code task names only an intent; connecting a local server writes no pin; a subscription model is a runner cell only inside a drive.

| Part | Type | Home |
| --- | --- | --- |
| a code task may name an issue, its copy building the remedy | capability | itd-2612131718202044, with dcn-2612131718112694 |
| connecting a local server writes the local pin | capability | itd-2612131718202044 |
| a subscription model on its harness as a runner cell outside a drive | capability | itd-2612131718202044 |
| the claude runner may run on a subscription outside a drive | trust rule | the open iss-2610240932215918 |

Verdict: FILE-AS-IS. Typed links: builds on itd-2610161733316518; advisory reversal flag on ruling RN2 (dcn-2610020000000016) for a matrix runner cell.

Grade: the first routing filed each gap as its own issue; the technical facilitator rerouted all three to one capability intent before anything was captured, so the initial routing did not survive. No person confirmed the routing; it was settled on the technical facilitator's auto mode.

## 2026-12-16: every agent abcd starts is a role a team can read and shape (the person)

The proposal: a modular agent system, with predefined, configured roles shipped with abcd and configurable per repository, reframed by the private ideate verdict on modular agent roles of 16 December.

| Part | Type | Home |
| --- | --- | --- |
| each agent a role whose identity abcd carries and which states the class it needs, and a repository role layer (on or off, added context); the effective view stays with itd-2612100728152309 | capability | itd-2612161234177016 |
| a change cannot alter the role judging it; an assurance role keeps a floor | trust rule | adr-2612161234535631 (proposed) |
| roles name a need, never a vendor | stance | prn-roles-name-a-need-not-a-vendor |
| a table of each class against each vendor's effort words | plumbing | the brief's configuration chapter, written when the mapping is built |
| UX, accessibility and design-system reviewers | capability | itd-2612161229129789, building on itd-2612161234177016 |

Verdict: SPLIT. Typed links: builds on itd-2612100728152309 and itd-2611101419006280; the stance row lifts the hold the 2026-12-10 routing placed on the same stance.

Grade: the person confirmed the proposed routing unchanged (dcn-2612161240062877), so the initial routing survived. The design and records reviews of the filed draft then moved one boundary: the capability row had claimed the effective view, which the routing draft already owned, so the view, a role's route and class and the sub-agent model hook stay with itd-2612100728152309, and this intent keeps the role record, the repository layer, delivery of a role's identity and the floor data (dcn-2612161246455344). Missed part: the trust rule's base was undefined and covered too few inputs, settled by the technical facilitator on auto (dcn-2612161246550053, dcn-2612161247003859).

## 2026-12-16: who decides which model meets each class (the product thinker's ruling, routed by the technical facilitator)

The proposal: the product thinker's answer to who decides which real models count for each model class (dcn-2612161515497836): the classes are abcd's suggestions and the map is the person's own setting; the model behind each role is recorded on every commit and pull request; a team may ignore a pull request by its models; setup finds the person's options and helps them map the classes.

| Part | Type | Home |
| --- | --- | --- |
| the map from each class to a model is the person's own setting, never a repository's | trust rule | adr-2612100728170293 point 2 and brief invariant 33, already; no new ADR |
| abcd's classes are suggestions | stance | prn-roles-name-a-need-not-a-vendor, its Bounds line settled by citation |
| each role's model on every commit and pull request | capability | itd-2612161516007424 |
| a team may ignore or flag a pull request by its models, optional | capability | itd-2612161516081322 |
| guided model setup in ahoy, basic on the command line now, full in a later web interface or native app | capability | itd-2612161516090811 |
| a project minimum and the security floor judge against the person's map | capability refinement | itd-2612161234177016, a decision line and an open question |
| the trailer's shape for per-role models | plumbing | the attribution convention (adr-43, `scripts/check-attribution.sh`), at planning |

Verdict: SPLIT. Typed links: itd-2612161516007424 builds on itd-166 and itd-2611101419006280 and refines itd-91, with an advisory reversal flag on itd-91's option of no acknowledgement; itd-2612161516081322 builds on itd-2612161516007424; itd-2612161516090811 builds on itd-2611101419006280, itd-2610030821294016 and itd-2612092118041024.

Grade: not yet graded. The routing was made by the technical facilitator on auto and waits for the person's confirmation.

## 2026-12-18: fix rounds, review briefs and using abcd where it exists (the person's rulings)

The proposal: two rulings of the person's on one day. Fix rounds are a per-repository setting, three at the normal effort and two more at one level higher, stopping after five, with minor and nitpick findings filed after round three; and sessions and manual work always use abcd where it offers the act, enforced, with a workaround for an act abcd lacks recorded as a test of it. The private ideate verdict on reviewing fixes in the round, reframed the same day, rides with the second.

| Part | Type | Home |
| --- | --- | --- |
| a workaround for a function abcd lacks is recorded as a test of it | stance | prn-workaround-records-the-defect, widened |
| the guard refuses the raw form of an act abcd offers and files the workaround for one it lacks | capability | itd-2612181618048060 |
| abcd writes every reviewer's brief, whole change first, and the gate refuses another | capability | itd-2612181618023425 |
| fix rounds per repository, escalating effort, minor and nitpick filed after round three | capability | itd-2612181618027464 |

Verdict: SPLIT. Typed links: itd-2612181618027464 refines iss-2612021201375528; itd-2612181618023425 builds on itd-2612181618048060. No reversal flagged.

Grade: the person confirmed the routing as proposed in the session, with the reading that small, cheap fixes are attempted in rounds one to three whatever their severity, so the initial routing survived.

## 2026-12-18: a fact sheet of how each change was reviewed (the person's request, routed by the technical facilitator)

The proposal: the reframed verdict of the fix-rounds ideate (dcn-2612181317242864), a lasting record of how each landed change was reviewed, filed as itd-2612181318193433.

| Part | Type | Home |
| --- | --- | --- |
| a per-landing record of rounds, findings and later checks | capability | itd-2612181318193433 |
| recording every review round of a hand-run lane, the failing ones through an added `abcd land` flag the merge gate never reads | capability | itd-2612181318193433, its D3 |
| sheets stay on the machine, never committed or published | stance | itd-2612181318193433, its D1 |
| no automatic model choice reads the sheets | stance | itd-2612181318193433, its D2, held by a package seam |
| per-reviewer findings across rounds | capability | builds on itd-2610240922461281 |
| severity read as each review brief already gives it, no brief changed | plumbing | itd-2612181318193433, its D5, under itd-81's binary verdicts |
| time from build to merge | capability | itd-2611011325403127 and itd-2610262140595217 |
| controlled scoring of the reviewer models two review sets differ in | capability | itd-2610161733316518, already (it scores each reviewer alone) |

Verdict: FILE-AS-IS. Typed links: refines iss-2610140652230444; builds on itd-2610301850454860, itd-2610240922461281 and itd-2610161733316518; keeps both with itd-2611011325403127 and itd-2612161516007424; D5 keeps itd-81's binary verdicts. The first routing carried two advisory reversal flags (D2, D3); the second plan review found neither confirmed by a person, so D2 was shown to reverse nothing and D3 was rewritten to add flags to `abcd land` and leave its refusal of a failing return as it is.

Grade: the first routing missed itd-2610240922461281 and itd-2611011325403127. Both draft reviewers found them, and the time row moved out of the intent. The second review added the severity-tag row and replaced a separate review-return verb with `abcd land`'s own recording. The first unattended plan review then found that changing the briefs reversed itd-81's binary verdicts, so the severity row now reads what each brief already gives. The person asked for the intent itself; the routing table was the technical facilitator's.

## 2026-12-24: fewer tokens on telling an agent how to work (the person's request, routed by the technical facilitator)

| Part | Type | Home |
| --- | --- | --- |
| command pages an agent gets back whole, with detail on demand | capability | itd-2612241024469494, step 3 |
| a stop note that does not repeat itself | capability | itd-2612241024469494, step 2 |
| shorter first rules, the budget kept | plumbing | itd-2612241024469494, step 4; dcn-2612241039073989 |
| a shorter conventions file | plumbing | itd-2612241024469494, step 5 |
| the asking rules leave the page for a topic | technical choice | dcn-2612241039083648 |
| shortening the block abcd writes into a conventions file | capability | itd-2612241024469494, step 1; ruled in dcn-2612241126373498 |
| the other twenty long pages | plumbing | iss-2612241039093785 |
| the away block once, then one line | capability | already shipped, iss-2612230853209315 |
| measuring what a session costs | capability | already draft itd-2609292107351737 |

Verdict: FILE-AS-IS. Typed links: builds on itd-3 and itd-2610301346085246; refines itd-2610030810350727; step 1 resolves iss-2612241039112255 and step 4 resolves iss-2612091915563299.

Grade: the request named five cuts, and the largest had shipped the day before; the measurement behind it had read an old checkout, so it was found only by measuring again at the default branch's tip. The first routing also carried a narrower recall for one rule domain with an advisory reversal flag; counting the prompts showed it would save almost nothing, and it was dropped. Both draft reviews found that the conventions file could not reach its first limit without changing a block abcd writes into every managed repository, so that part left for the product thinker, who ruled it in the same day; it came back as the first step. Planning it found that the page the block names exists in abcd's own repository alone, and the review that setup's default writes no block, so its reach is smaller than the request said.

## 2026-12-24: abcd says less while an agent works (the person's request, routed by the technical facilitator)

| Part | Type | Home |
| --- | --- | --- |
| lane agents end in one line, and a refused file is not lost | capability | itd-2612241233096868, step 1 |
| abcd's own implementer agent with only the tools it needs | capability | itd-2612241233096868, step 2; the first two criteria of itd-2611041531140641 |
| no facilitator line beside the away block, shorter lines otherwise | technical choice | itd-2612241233096868, step 3; dcn-2612241233112720 |
| the start shows a session its own open work | capability | iss-2612241257577277, for the product thinker's ruling |
| a copied paragraph on the lab page | plumbing | itd-2612241024469494, step 3 |
| six smaller parts | plumbing | iss-2612241233335749, iss-2612241233356840, iss-2612241233375655, iss-2612241233381858, iss-2612241233406932, iss-2612241233423916 |

Verdict: FILE-AS-IS. Typed links: refines itd-2611041531140641; related to itd-2612241024469494.

Grade: three auditors and two verifiers named an implementer agent as new, and it was already the subject of a parked draft; an issue on refused report files, which none of them named, changed what a one-line reply may leave out. The verifiers also found that the first round had missed the ruling of 18 Dec 2026 on page length (dcn-2612181357376227), so its third step now carries that ruling out for five pages. The first routing took the start's checklist as a technical choice; both reviews found that it narrows criteria the product thinker signed, and it left the intent.

## 2026-12-23: a suggested model and effort for each class and each review (the person's rulings, routed by the technical facilitator on auto)

The proposal: the person's ruling on the review and builder models, an effort in the suggested table, and the class rename already ruled, filed as itd-2612230820598786.

| Part | Type | Home |
| --- | --- | --- |
| new class words, a model and an effort per class, an effort per review role, plan reviews that name what they ask for | capability | itd-2612230820598786 |
| a repository never sets an effort or a model for a class | trust rule | brief invariant 31 and adr-2612100728170293, both extended to the role key |
| the table's shape, the key for a role's effort, the record's words for none | plumbing | the brief's configuration chapter, at planning |
| a class and effort for the builder and other roles | later capability | itd-2612100728152309 |
| the setup questions and the reach check | later capability | itd-2612161516090811 |
| rows for other vendors | later capability | iss-2612092138550090 |

Verdict: FILE-AS-IS. Typed links: builds on itd-2611101419006280 and itd-2610240922461281; refines itd-2612161234177016 (takes its rename) and itd-2612092118041024.

Grade: not yet graded. The routing was made by the technical facilitator on auto and waits for a person's confirmation.

## 2026-12-24: dependabot authors its own bumps in every managed repository (the product thinker's ruling, routed by the technical facilitator)

The proposal: abcd stops offering managed repositories a way to put a person's name on dependabot's updates, and says what to remove where the old workflow is installed.

| Part | Type | Home |
| --- | --- | --- |
| dependabot is the only author of its bumps, and nothing abcd lays force-pushes | trust rule | adr-2612241036388772 and brief invariant 20 |
| the workflow, `launch reland` and the board row go; ahoy names what is left behind | capability | itd-2612241036548918 |
| laying abcd's bot declaration in managed repositories | plumbing | nowhere: they get no attribution gate from abcd, so there is nothing to admit |

Verdict: SPLIT. Typed links: the ADR amends adr-2612162248157957, item 6; the intent reverses itd-2609221842494980. The reversal is the product thinker's own ruling (dcn-2612241036379340).

Grade: the first routing expected a replacement declaration; the check of what a managed repository gets removed it. No person has confirmed the table beyond the ruling itself.

## 2026-12-26: filing compares with unlanded issues too (the product thinker's ruling, routed by an agent on auto)

The proposal: before abcd writes a new issue, let it compare that issue also with the ones other sessions have written and the default branch does not yet hold.

| Part | Type | Home |
| --- | --- | --- |
| the match at filing reads those issues and names the branch | capability | itd-2612260936345078 |
| one reader of records on branches not yet landed | plumbing | that intent's planning, shared with iss-2612231150006766 |
| the search a person or agent asks for, and the match by named file | capability | iss-2612231150006766, unchanged |

Verdict: FILE-AS-IS. Typed links: refines itd-2609212137116617; takes its reader from itd-2609091416295622; answers iss-344.

Grade: not yet graded. The ruling bears out that the first part gets a separate intent; no person has confirmed the rest of the table.

## itd-2612090324132384, split into three (2026-12-26)

| Part | Type | Home |
| --- | --- | --- |
| Codex reviews a change it is sent, on a ChatGPT sign-in | capability | itd-2612090324132384 |
| Codex builds, and reviews with the repository open | capability | itd-2612261148287517, new draft |
| abcd's plugin on Codex | capability | itd-2612261148296589, new draft |
| which public repositories Codex may review, and on what machine | stance, ruled | dcn-2612261148211457, dcn-2612261148221704 |

Verdict: SPLIT. Typed links: both new drafts build on itd-2612090324132384.

Grade: the routing of 16 December proposed two records and held for the product thinker, who confirmed the runner and the plugin apart (dcn-2612261148215394). It did not foresee the third: the builder left with its own draft, and took the reviewer that opens the repository with it.

## 2026-12-30: a live brief session starts with one command (the product thinker's criteria, routed by an agent)

The proposal: take a host from nothing set up to a link that works with one command, have abcd manage the Tailscale share itself, and repair what the first use of a session showed.

| Part | Type | Home |
| --- | --- | --- |
| one command that takes a host from nothing set up to a link that works | capability | itd-2612301143198696 |
| abcd changes only a share it made, and never publishes a session on the open internet | trust rule | adr-2612301145285541 (proposed), and the brief at planning |
| how abcd runs the share, waits for the approval and records what it made | plumbing | the brief's session chapter, at planning |
| what was wrong in setup and on the page in the first use | defects | thirteen issues from the report and one found while checking it |

Verdict: FILE-AS-IS. Typed links: refines itd-2610091016262335; the ADR reverses one choice of adr-2610161400542916.

Grade: not yet graded. The product thinker ruled on the share; no person has confirmed the table.

## 2026-12-30: what checks a change, and a test for each thing asked for (two intents confirmed by the person)

The proposal: abcd tells a person what checks a change and connects the checks their project has, and offers tests for what they asked for.

| Part | Type | Home |
| --- | --- | --- |
| saying what checks a change, and connecting the named commands | capability | itd-2612302121430634 |
| offering a test for each accepted criterion | capability | itd-2612302121453261 |
| the gate that judges a change is not the change's to weaken | stance | the principle [evaluator outside the loop](../../principles/evaluator-outside-the-loop.md), already written |
| the declaration's format and the workflow templates | plumbing | itd-2611241456272313 and itd-106 |
| running criteria as checks and handing the rest to a person | capability | itd-109; settled at planning: both records stay |
| showing that a new test fails on the code without the behaviour | plumbing | iss-2611101319479162 |
| a rule about trust | trust rule | none routed at filing; settled at planning for the tests: a test written for a promise runs only inside the sandbox until the change that carries it has passed its two reviews (adr-2612311222136255) |

Verdict: SPLIT. Typed links: itd-2612302121430634 refines itd-106, and itd-92 (added after review, not yet confirmed); itd-2612302121453261 refined itd-109 as filed, and that link was removed at planning.

Grade: the person confirmed the split into two intents; the other rows are not yet confirmed. The filing match proposed three links for the second intent, and all three were removed as wrong.

## 2026-12-31: a command of its own for a project's checks

The proposal: the plain listing of a project's checks, asked for as a command of its own, taken out of the intent filed the day before.

| Part | Type | Home |
| --- | --- | --- |
| the listing, the counts and the gaps | capability | itd-2612310852141162 |
| reading the run history | plumbing | that intent's spec, reused by spc-2611241502223513 |
| naming what a check that starts does not cover | capability | iss-2612310914139707, after itd-2611241456272313 |
| the declaration of checks, the plan and the measured figures | capability | itd-2611241456272313 |
| which runs repeat each other | capability | itd-2610110940216682 |
| offering and connecting checks | capability | itd-2612302121430634, which is blocked by it |
| asking the network only when a command says it will | trust rule | invariant 7, already written |

Verdict: FILE-AS-IS. Typed links: none kept.

Grade: the product thinker decided that the listing is a command of its own; no person has confirmed the rows. The filing match proposed three links, and all three were removed as wrong.

## 2026-12-31: two ideas about working with Codex (the product thinker agreed to the drafts, routed by an agent)

The proposal: have another vendor's model challenge a technical plan before the build, and have abcd prepare a task a person starts Codex on in its own window.

| Part | Type | Home |
| --- | --- | --- |
| another vendor's model challenges a plan, each point checked | capability | itd-2612310009080160, new draft |
| what may leave the computer for a plan | trust rule | an ADR at that intent's planning |
| a task prepared for Codex and started by the person | capability | itd-2612310009101966, new draft |
| Codex builds under a guard that holds every call | capability | itd-2612261148287517, unchanged |

Verdict: FILE-AS-IS for both. Typed links: the second refines itd-2612261148287517.

Grade: not yet graded. The product thinker agreed to filing the two as drafts; no person has confirmed the table.
