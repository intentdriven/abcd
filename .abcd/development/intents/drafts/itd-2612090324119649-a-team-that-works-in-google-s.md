---
id: itd-2612090324119649
slug: a-team-that-works-in-google-s
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
blocked_by: [itd-22, itd-2612081252093459]
---

# abcd's plugin for Antigravity does everything its reference plugin does

## Press Release

> A team that works in Google's Antigravity installs abcd's plugin there and gets identical commands, agents and hook behaviour to abcd's Claude Code plugin, proven by the shared hook corpus: writing the same records and holding the same checks, the guard's own failures included. abcd checks it on every change: a command, an agent or a hook added for one host and not given its counterpart on the other fails the gate, so the change does not land.

## Why This Matters

The product thinker ruled on 2026-12-09 (dcn-2612090322126851) that by the end of the current development surge an abcd plugin for Antigravity carries exactly the functionality of the reference host's plugin, and that from then on the two develop at the same speed: a change to one that the other lacks is a parity failure. On 2026-12-18 the product thinker moved the date (dcn-2612181340221872): this intent is planned in the week after that ruling, when tokens allow, and its build may wait until abcd is close to v1.0; the antigravity runner and the MCP floor come first. itd-22 builds the shared machinery (the parity manifest derived from the plugin surface, the host profile seam, the adaptor ladder and the gate, adr-2612090323109607). This intent is Antigravity's adoption under adr-39 rule 6: the adaptor that maps every manifest entry onto Antigravity's own forms, the plugin it emits, and the change that declares Antigravity supported, after which the gate holds both hosts level on every change.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Seeded proposals, confirmed at planning._

- **Given** the parity manifest and Antigravity's adaptor, **when** `abcd lint parity` runs, **then** Antigravity is reported `supported` with no missing entry.
- **Given** the parity manifest and Antigravity's adaptor, **when** `abcd lint parity` runs, **then** Antigravity's report lists no degradation.
- **Given** a command added to the reference host's plugin with no Antigravity counterpart, **when** the precheck runs, **then** it fails naming the command and Antigravity.
- **Given** the emitted plugin installed for a person, **when** the install finishes, **then** no file was written inside any repository's tree.
- **Given** the live check's saved research note, **when** itd-22's allowlist test (`TestParityNoteAllowlist`) reads it, **then** it holds no field outside the allowlist, no home path, no email address and no token shape.
- **Given** a launch of the antigravity runner, **when** the installed plugin exists in the person's Antigravity configuration, **then** the launch loads no part of it.
- **Given** the change that declares Antigravity `supported`, **when** it is read, **then** it cites a dated live note for that harness version showing a denied call unrun, a held call unrun and a passed call meeting agy's own permission prompt.

## What's In Scope

- Antigravity's host profile behind itd-22's seam: agy's documented hook contract (its `PreToolUse` answer of `allow`, `deny`, `ask` or `force_ask`, a shallow `overwrite`, strict parsing), with a pass never encoded as `allow`, which approves the call past the person's own permission policy, and no `overwrite` on the plugin's hook path and every other event agy documents, mapped from the reference host's events.
- The emitter: Antigravity's plugin generated from the reference host's files, every command, agent, skill and hook event given its counterpart in agy's own forms (workflows or skills, subagents, `hooks.json`), never written by hand.
- Installation at the user level, so the repository's tree holds no Antigravity customization folder (the antigravity runner, itd-2612081252093459, refuses a tree that does).
- A live check on a signed-in profile, saved as a dated research note naming agy's version, as the evidence of the close (dcn-2612090322591660); the note carries the harness version and the results only, held by the allowlist itd-22's report clause states for every host's note (dcn-2612091939505508), as the antigravity runner's gate-log rule holds its log: no field outside the allowlist, no home path, no email address, no account or project field and no token shape (dcn-2612090406131297).
- Antigravity's own page in the per-host docs folder itd-22's skeleton opens.
- The change that declares Antigravity `supported`, with no missing entry and no degradation (dcn-2612090323588436).
- ahoy's install check for this host, and its own guard-health check behind itd-22's seam, the counterpart of the `health:guard` entry (dcn-2612090405569118).
- Carried from itd-22 (dcn-2612090543315343), if this is the first host adoption intent planned, or what an earlier one left undelivered: a guarded pre-tool call that this host's profile cannot place, a tool missing from its map, is held rather than let through with exit 1; `TestReferenceShimOlderBinary` gains a run of the pre-tool shim's old-home branch; the reference shims are run once against the last released binary, as evidence beside the hermetic fixture; and the hostile `ABCD_HOST` runs of `hook-corpus` reach every generated shim's old-home branch (dcn-2612090619278584).
- Carried from itd-22 (dcn-2612091939492990): a call abcd's guard passes is no decision on this host, its own permission flow deciding, so the profile encodes a pass as the host's no-decision answer and never as its approval, and `hook-corpus` fails a profile that does; the hook path carries no rewritten-command answer. A system message or a session title the profile cannot carry is a degradation the emitter declares on each entry whose reference answers carry it, with an open issue and under every other degradation rule (dcn-2612092113345013).
- Carried from itd-22 (dcn-2612091939492200): the change that declares Antigravity `supported` cites a dated live note for the harness version it declares, written under itd-22's note allowlist (dcn-2612091939505508), showing a call abcd's guard denies left unrun, a call the shim holds (the guard killed by a signal, or the old home folder present) left unrun, and a call the guard passes still meeting agy's own permission prompt; every required check reads agy's answers back through its own profile, so this note is what shows the profile's model of the host is right.

## What's Out of Scope

- The antigravity runner, which starts agy as a sandboxed agent: itd-2612081252093459, which comes first (dcn-2612090322585526).
- Driving agy through its agent client protocol, which the antigravity runner's records leave for later.
- Which work stays on the reference host, such as security review: a later question to the product thinker, on the runner and parity evidence (dcn-2612090322585526).

## Open Questions

- Where agy loads a user-level plugin from, and whether every reference hook event has an agy counterpart: agy 1.5.26's bundled `hooks.md` documents `PreToolUse`; the other eleven events the reference host's `hooks/hooks.json` wires need a counterpart each, natively or through another seam, since no degradation is accepted on this host.
- Whether a reference command maps to an agy workflow or an agy skill, judged by which one a person invokes by name the way the reference host's slash commands are.
- Which agy answer leaves a call to agy's own permission flow, as a pass must (dcn-2612091939492990): agy documents `allow`, `deny`, `ask` and `force_ask`, and whether exit 0 with no decision does so is unobserved; and which agy answer, if any, carries a message with no decision, as the host notice on a passed first call needs, and which, if any, carries a session title; a part no agy answer carries is a degradation of each entry whose answers carry it, which on this host is a question for the product thinker (dcn-2612090323588436, dcn-2612092113345013), and where it is the message on a pass the notice is left off a pass and rides the next answer that can carry it (dcn-2612091939492990).
- How the installed plugin and the antigravity runner's sealed profile stay apart: a criterion holds the runner's profile to loading no part of the person's plugin (dcn-2612090406131297), and the plugin must never be written into the tree the runner checks.

## Typed Links

- builds on itd-22 (the parity machinery), recorded as `blocked_by`.
- waits on itd-2612081252093459 (the antigravity runner), recorded as `blocked_by` (dcn-2612090322585526, dcn-2612090323588436).
- refines adr-39 rule 6 for one host.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
