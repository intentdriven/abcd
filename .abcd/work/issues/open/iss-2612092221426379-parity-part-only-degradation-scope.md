---
schema_version: 1
id: "iss-2612092221426379"
slug: "parity-part-only-degradation-scope"
severity: "minor"
category: "inconsistency"
source: "plan-review"
found_during: "Fable review of the itd-22 harness-portability plan (spec spc-2612090343258694) at ae63e9a, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-22-harness-portability.md"
remedy: "Name the two entries in spec :49, add step 4 error cases for a hook-control entry and health:guard declaring a part-only degradation, and word spec :41 to cover the shim's answers and the notice's first call."
---

Which control entries may carry a degradation that names only a part is stated two ways in the harness-portability plan: spec :49 allows it on any control entry, ADR rule 2 (:75-76) on hook:PreToolUse and hook:UserPromptSubmit alone, and no step 4 test decides; the declaring rule at spec :41 also does not reach the hook:PreToolUse system-message declaration the notice depends on (no corpus PreToolUse answer carries one; hooks/pre-tool-use.sh:4 is the only shim that writes one).
