---
id: itd-2612090324124914
slug: a-team-that-works-in-opencode-installs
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

# abcd's plugin for opencode does everything its reference plugin does

## Press Release

> A team that works in opencode installs abcd's plugin there and gets identical commands, agents and hook behaviour to abcd's Claude Code plugin, proven by the shared hook corpus: writing the same records and holding the same checks. Where opencode cannot do something the reference plugin does, abcd says so by name, in the report and in the session, and keeps an open issue for it; never for a safeguard, which opencode must carry in full. abcd's parity check holds the rest on every change.

## Why This Matters

The product thinker ruled on 2026-12-09 (dcn-2612090322126851) that abcd's plugin comes to opencode second, after Antigravity, and that every host abcd supports carries the same functionality, checked on every change. opencode's runner already ships (itd-2609201916056194), so runners-first is met (dcn-2612090322585526). This intent is opencode's adoption under adr-39 rule 6: the adaptor that maps every parity manifest entry onto opencode's own forms, the plugin it emits, and the change that declares opencode supported under adr-2612090323109607.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Seeded proposals, confirmed at planning._

- **Given** the parity manifest and opencode's adaptor, **when** `abcd lint parity` runs, **then** opencode is reported `supported` with no missing entry.
- **Given** an entry opencode can only partly serve, **when** `abcd lint parity` runs, **then** the report shows it as a degradation naming its open issue.
- **Given** a runner launch on opencode, **when** the installed plugin exists in the person's opencode configuration, **then** the launch loads no part of it.
- **Given** the change that declares opencode `supported`, **when** it is read, **then** it cites a dated live note for that harness version showing a denied call unrun, a held call unrun and a passed call meeting opencode's own permission prompt.

## What's In Scope

- opencode's host profile behind itd-22's seam. opencode's plugins are code modules that run in its own process (adr-39's context), so a hook counterpart is a small shim that hands each event to the binary and maps its answer back.
- The emitter: opencode's commands, agents and plugin generated from the reference host's files.
- Every entry mapped; a counterpart that cannot do all the entry does is a degradation naming an open issue (dcn-2612090323004088).
- A live check against an installed opencode, saved as a dated research note naming its version and held to the allowlist itd-22's report clause states for every host's note, which itd-22's `TestParityNoteAllowlist` reads: no field outside it, no home path, no email address, no account or project field and no token shape (dcn-2612091939505508).
- opencode's own page in the per-host docs folder.
- The change that declares opencode `supported`.
- ahoy's install check for opencode, and its own guard-health check behind itd-22's seam, the counterpart of the `health:guard` entry; reading the reference host's files today, they would say nothing of opencode's guard wiring (dcn-2612090405569118).
- Carried from itd-22 (dcn-2612090543315343), if this is the first host adoption intent planned, or what an earlier one left undelivered: a guarded pre-tool call that this host's profile cannot place, a tool missing from its map, is held rather than let through with exit 1; `TestReferenceShimOlderBinary` gains a run of the pre-tool shim's old-home branch; the reference shims are run once against the last released binary, as evidence beside the hermetic fixture; and the hostile `ABCD_HOST` runs of `hook-corpus` reach every generated shim's old-home branch (dcn-2612090619278584).
- Carried from itd-22 (dcn-2612091939492990): a call abcd's guard passes is no decision on this host, its own permission flow deciding, so the profile encodes a pass as the host's no-decision answer and never as its approval, and `hook-corpus` fails a profile that does; the hook path carries no rewritten-command answer. A system message or a session title the profile cannot carry is a degradation the emitter declares on each entry whose reference answers carry it, with an open issue and under every other degradation rule (dcn-2612092113345013).
- Carried from itd-22 (dcn-2612091939492200): the change that declares opencode `supported` cites a dated live note for the harness version it declares, written under itd-22's note allowlist (dcn-2612091939505508), showing a call abcd's guard denies left unrun, a call the shim holds (the guard killed by a signal, or the old home folder present) left unrun, and a call the guard passes still meeting opencode's own permission prompt; every required check reads opencode's answers back through its own profile, so this note is what shows the profile's model of the host is right.

## What's Out of Scope

- The opencode runner, which shipped with itd-2609201916056194.
- Driving opencode through its server's session endpoints, which the runner names as a later adapter.

## Open Questions

- The shim's language: opencode loads plugin modules, so whether the shim is a file abcd ships as it ships its hook scripts, and how it is pinned and verified like the hook binary (invariant 12).
- Which of the reference host's twelve hook events opencode can raise, and which become degradations with open issues.
- Whether the runner's seal keeps this plugin out of a runner launch: `--pure` blocks plugin modules, but the owner's global configuration still applies, so user-level commands and agents the emitter installs may load in a runner launch.

## Typed Links

- builds on itd-22 (the parity machinery), recorded as `blocked_by`.
- builds on itd-2609201916056194 (the opencode runner).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
