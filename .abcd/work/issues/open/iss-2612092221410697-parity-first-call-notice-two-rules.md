---
schema_version: 1
id: "iss-2612092221410697"
slug: "parity-first-call-notice-two-rules"
severity: "minor"
category: "inconsistency"
source: "plan-review"
found_during: "Fable review of the itd-22 harness-portability plan (spec spc-2612090343258694) at ae63e9a, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-22-harness-portability.md"
remedy: "Bring the ADR and the decision to the spec's narrower rule (named on the first refusal where a pass carries no message), and reword spec :66 so the hook's outcome and context are never degraded while its system message may be."
---

The harness-portability ADR (2612090323109607:76-78) and dcn-2612092113345013 say every accepted degradation is named on the guard's first call, while the spec (:66), the intent and step 5's test say a passed first call names nothing on a host that carries no message on a pass; the spec sentence also calls the pre-tool hook never degraded and then names its degradation.
