---
schema_version: 1
id: "iss-2612092221443205"
slug: "parity-unmapped-guarded-tools"
severity: "minor"
category: "security"
source: "plan-review"
found_during: "Fable review of the itd-22 harness-portability plan (spec spc-2612090343258694) at ae63e9a, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-22-harness-portability.md"
remedy: "Add a carried requirement to each host draft: the supported declaration's live note lists that harness version's tools of each guarded kind, each shown routed to the guard; or record a decision that it was considered and left."
---

Nothing in the harness-portability plan asks whether a host has tools of a guarded kind (a second shell tool, a patch tool) that its profile's tool map does not name, so on a host later declared supported such a call never reaches the pre-tool hook, the guard is unrun, and abcd lint parity still reports supported and health:guard healthy (the intent's own falsifier).
