---
id: itd-2612090324148809
slug: a-team-that-works-in-deepseek-s-own
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
blocked_by: [itd-22]
---

# abcd runs DeepSeek's coding harness as a sandboxed agent, then brings its plugin there at parity

## Press Release

> A team that works in DeepSeek's own coding-agent harness can have abcd start it as a sandboxed agent for its builders and reviewers, held to abcd's guard like every other runner, and then install abcd's plugin there and get identical commands, agents and hook behaviour to the reference plugin, proven by the shared hook corpus and checked by abcd's parity gate on every change.

## Why This Matters

The product thinker ruled on 2026-12-09 (dcn-2612090322126851) that abcd's plugin comes to DeepSeek's own coding-agent harness after Antigravity and opencode, and that runners come first (dcn-2612090322585526). This is filed now as a draft and is not planned until Antigravity and opencode are supported.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Seeded proposals, confirmed at planning._

- **Given** the harness enabled as a runner, **when** a lane's implementer runs on it, **then** every tool call reaches abcd's guard.
- **Given** the parity manifest and the harness's adaptor, **when** `abcd lint parity` runs, **then** the harness is reported `supported` with no missing entry.
- **Given** the change that declares the harness `supported`, **when** it is read, **then** it cites a dated live note for that harness version showing a denied call unrun, a held call unrun and a passed call meeting the harness's own permission prompt.

## What's In Scope

- A runner for DeepSeek's harness: the harness started headless as a builder or reviewer, sealed and held to abcd's guard, with receipts naming the model and its tokens.
- That harness's adaptor under itd-22 and the change that declares it `supported`.
- ahoy's install check for this host, and its own guard-health check behind itd-22's seam, the counterpart of the `health:guard` entry (dcn-2612090405569118).
- Carried from itd-22 (dcn-2612090543315343), if this is the first host adoption intent planned, or what an earlier one left undelivered: a guarded pre-tool call that this host's profile cannot place, a tool missing from its map, is held rather than let through with exit 1; `TestReferenceShimOlderBinary` gains a run of the pre-tool shim's old-home branch; the reference shims are run once against the last released binary, as evidence beside the hermetic fixture; and the hostile `ABCD_HOST` runs of `hook-corpus` reach every generated shim's old-home branch (dcn-2612090619278584).
- Carried from itd-22 (dcn-2612091939492990): a call abcd's guard passes is no decision on this host, its own permission flow deciding, so the profile encodes a pass as the host's no-decision answer and never as its approval, and `hook-corpus` fails a profile that does; the hook path carries no rewritten-command answer. A system message or a session title the profile cannot carry is a degradation the emitter declares on each entry whose reference answers carry it, with an open issue and under every other degradation rule (dcn-2612092113345013).
- Carried from itd-22 (dcn-2612091939492200): the change that declares the harness `supported` cites a dated live note for the harness version it declares, written under itd-22's note allowlist, which itd-22's `TestParityNoteAllowlist` reads (dcn-2612091939505508), showing a call abcd's guard denies left unrun, a call the shim holds (the guard killed by a signal, or the old home folder present) left unrun, and a call the guard passes still meeting the harness's own permission prompt; every required check reads the harness's answers back through its own profile, so this note is what shows the profile's model of the host is right.

## What's Out of Scope

- DeepSeek's models reached through OpenRouter, which stay on the OpenRouter route inside the existing runners (dcn-2612090322581739).
- Which work stays on the reference host (dcn-2612090322585526).

## Open Questions

- Which harness this is, by name and version, and whether it offers a headless mode, a hook contract and a plugin format; none is recorded yet, so the draft names it by its maker only.
- Whether its repository customizations can be switched off (the rule the antigravity runner intent, itd-2612081252093459, sets for such a harness applies where they cannot).

## Typed Links

- builds on itd-22, recorded as `blocked_by`; builds on itd-2609201916056194 (the runner seam).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
