---
schema_version: 1
id: "iss-2701011407405164"
slug: "no-test-for-a-fix-head-that-drops-the"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightfix.go"
remedy: "Add a second-round case that drops the first repair and keeps the records commit, expecting this refusal; see it fail with the refusal removed."
---

No test reaches the refusal of a fix-round head that has moved but lacks the head its preflight failed on (internal/core/implement/loop/preflightfix.go:372-374). TestAPreflightFixReceiptMustCarryAFix covers a head still at the failed one, and its rewritten case is stopped earlier by the check for a dropped records commit. On a second fix round, a head that throws away the first repair and keeps the records commit could be accepted unseen.
