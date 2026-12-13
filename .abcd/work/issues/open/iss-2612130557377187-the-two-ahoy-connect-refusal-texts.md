---
schema_version: 1
id: "iss-2612130557377187"
slug: "the-two-ahoy-connect-refusal-texts"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "connect-1211 review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "Pin each text in a test, and the cancel note's rewrite after a take-back."
---

The two ahoy connect refusal texts e09df0da4 changed, the request check's and the failed take-back's, have no test, and neither has the rewrite of a refusal's nothing-was-written part after a take-back. Found by the connect-1211 review.
