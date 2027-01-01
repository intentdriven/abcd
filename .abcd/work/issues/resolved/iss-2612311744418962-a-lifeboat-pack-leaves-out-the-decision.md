---
schema_version: 1
id: "iss-2612311744418962"
slug: "a-lifeboat-pack-leaves-out-the-decision"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/plan.go"
remedy: "First declare them in plan.go as an omission giving the count and the folder; then copy them into the pack and have embark restore them. Test: a repository with two decision records plans with an omission naming two and the folder; after the second step the pack holds both and embark writes them back."
resolution: "The pack copies the decision records and the frozen decision log verbatim, embark writes them back, and both join the record-derived closure hash; nothing of them is left to declare except a folder listed only in part."
impact: fix
resolved_by:
  commit: "041c4bd074"
---

A lifeboat pack counts the decision records as grounds and then leaves them out without saying so. The probe in sources_native.go cites the folder of dcn- records as evidence for the trade-offs section, but no step of plan.go copies them, and the plan and the pack's provenance list no omission. A dcn- record that rejects or defers something is quoted in the graveyard; the text of every other one is not in the pack. In this repository the plan lists no file from that folder, which holds 2,832 of them. commands/disembark.md says records deliberately left out are declared.
