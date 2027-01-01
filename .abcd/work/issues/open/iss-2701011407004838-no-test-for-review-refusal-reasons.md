---
schema_version: 1
id: "iss-2701011407004838"
slug: "no-test-for-review-refusal-reasons"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewfirst_test.go"
remedy: "Add a case with a delta receipt that does not stand and one with a receipt holding no passing pair, each expecting its reason in the refusal; see both fail with the switch removed."
---

Two of the refusals abcd land gives before a push have no test: one for a delta review that does not stand and one for a receipt that proves nothing (internal/core/landing/reviewfirst.go:73-78). Only the wording for a head with no receipt at all is reached. If the two reasons were lost, a person who had recorded a review would be told there is none and could not see what is wrong with it.
