---
schema_version: 1
id: "iss-2612241337440518"
slug: "ledger-refusal-names-the-wrong-setting"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the first step of itd-2612232132490271, 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/spendlimit/spendlimit.go"
remedy: "Have the provider say where the weekly figure in force stands, and name that place in the refusal: where it is the provider's own block, say to take it out there. The plan of itd-2612232132490271 has its refusals name the setting under spending, so change that line of the spec in the same change. Test a block figure lower than the one under spending."
---

A refusal of the spending ledger can name a setting that is not the one in force. A provider's weekly limit can stand in two places in the person's machine configuration: under `spending.<provider>`, where abcd writes it, and in the provider's own block, where v0.19.2 writes it. The lower of the two holds. The refusal always names `spending.<provider>.weekly_limit_usd`, so a person who raises that figure by hand while the lower one stands in the block sees no change. The command the refusal names first, `abcd ahoy connect <provider> --weekly-limit <usd>`, takes the block's figure out and does work. No route calls the ledger yet, so nobody meets this today. Found by the security review of the ledger's first step; read in the code, not seen in a run.
