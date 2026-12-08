---
schema_version: 1
id: "iss-2610262044344649"
slug: "memory-notes-sit-beside-each-rules-json"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 1216 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/planned/itd-2610091918433290-an-agent-working-in-an-abcd-managed.md:64"
remedy: "Add an inline amendment to itd-3's out-of-scope bullet on a global rules file: reversed by itd-117 (spc-23), which layers a machine-level rules file between the bundled domains and the repository's; no intent edit is needed in the memory-notes intent."
related_intents: [itd-2610091918433290, itd-3]
finding_ref: cfk-c3f50407433727fb
resolution: "itd-3 carries a dated amendment naming its reversal by itd-117 (ruling dcn-2612080924031758)"
impact: internal
resolved_by:
  commit: "3764ae11af36089601fa6711426a7ef5cfbd667e"
---

Memory notes sit beside each rules.json layer, including a machine layer, but the shipped rules loader rejected any machine-wide rules.json

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/intents/planned/itd-2610091918433290-an-agent-working-in-an-abcd-managed.md:64` — "a `memory.json` beside each `rules.json` layer. The machine's `~/.abcd.noindex/memory.json` holds personal notes"
- End B: `.abcd/development/intents/shipped/itd-3-modular-rules-loader.md:41` — "Keeping a personal cross-repo rules file recreates exactly the "scaffolding accumulates outside the repo" failure mode this intent exists to fix. Per-repo only."

itd-2610091918433290 keeps notes in a `memory.json` beside each `rules.json` layer, with the machine's file under the user-level home, read by the same loader. itd-3 explicitly rejects a global `rules.json` and is per-repo only. The planned store assumes a loader layer that the shipped loader record rules out.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 1216.
