---
schema_version: 1
id: "iss-2701011406582185"
slug: "no-test-for-review-check-with-push-off"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewfirst_test.go"
remedy: "Add a case with mode auto, land.push off, no receipt and a head origin does not hold, and expect no refusal about the review pair; see it fail with the push condition removed."
---

No test holds that abcd land skips its review check ahead of the push when land.push is off under facilitator mode auto. reviewBeforePush returns early there (internal/core/landing/reviewfirst.go:40), and the tests of the cases where it steps aside turn land.enqueue off but never the push. Without that condition a person who keeps the push off would be refused over a push abcd was never going to make.
