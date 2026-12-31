---
id: itd-2612261148296589
slug: a-team-that-works-in-codex-installs-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612090324132384]
blocked_by: [itd-22, itd-2612090324132384]
related_intents: [itd-22, itd-2612090324132384, itd-2612261148287517]
related_adrs: [adr-2612090323109607, adr-39]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd's plugin runs inside Codex

## Press Release

> A team that works in Codex installs abcd's plugin there, and abcd's parity check shows, on every change, that it does what the reference plugin does or names where it cannot, as far as the person's ruling for Codex allows.

## Why This Matters

> A team that already works in Codex should not have to move to another host to use abcd. Runners come before plugins (dcn-2612090322585526), and on 26 December the product thinker put every other adaptor after the reviews (dcn-2612261148215394, dcn-2612261027286072). <!-- record-lint: forward-looking -->

## Mechanism

We expect Codex to carry abcd's plugin surface because its plugin format follows the open Agent Plugins schema and its hooks are a normal plugin part. This would be shown wrong if `abcd lint parity` could not report Codex `supported` under the rule the person sets for it.

## Scope Conditions

- The plugin waits on itd-22's parity machinery and on the person's ruling on degradations for Codex.
- adr-2612090323109607 is proposed, and the two parity criteria below bind only once the person accepts it.

## Acceptance Criteria

Moved whole on 2026-12-26 from itd-2612090324132384, proposed by the technical facilitator and not yet confirmed by the person.

- **Given** the parity manifest and Codex's adaptor, **when** `abcd lint parity` runs, **then** Codex is reported `supported` with no missing entry, under the degradation rule the person's decision for Codex sets.
- **Given** the change that declares Codex `supported`, **when** it is read, **then** it cites a dated live note for that harness version written under itd-22's note allowlist (dcn-2612091939492200).

## What's In Scope

**Codex's plugin adaptor under itd-22**: a host profile for Codex's hook contract and an emitter for its plugin format (a root `plugin.json` on the Agent Plugins schema, Codex settings under `extensions.com.openai`, per `.abcd/development/research/notes/2026-10-23-harness-interop-lifeboats-sota.md`), and the change that declares Codex `supported`. The requirements itd-22 hands each host adoption are carried by pointer, not restated: the first-adopter items (dcn-2612090543315343), a pass encoded as no decision (dcn-2612091939492990, dcn-2612092113345013), the dated live note (dcn-2612091939492200), and ahoy's install check and guard-health check (itd-22, What's Out of Scope; dcn-2612090405569118).

## SOTA

- **Codex plugins — usable.** The open Agent Plugins schema with Codex settings under `extensions.com.openai`; hooks are a normal plugin part that a person must trust.

## Open Questions

For the product thinker.

- **Manual install only?** Codex lets a plugin's hooks run only where the plugin was installed by hand into the desktop app, and keeps such a plugin out of its public directory (as the October note read it; OpenAI's plugins page read on 16 December no longer says so, and is checked again at planning). Is installing by hand the one way to get abcd's plugin in Codex acceptable?
- **May the Codex plugin fall short anywhere?** The Antigravity plugin may not differ from the reference plugin at all; opencode's may, where each difference is named with an open issue. Which rule does Codex follow?

## Typed Links

- builds on itd-2612090324132384, and waits on it and on itd-22.
- refines adr-39 rule 6 for one host: Codex's adoption intent.
- related to itd-2612261148287517: split from the same draft.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
