---
schema_version: 1
id: "iss-2701011406532813"
slug: "no-test-for-releases-before-first"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reflect/owed_test.go"
remedy: "Add a case to owed_test.go that writes only the retrospective of v0.2.0 and expects v0.4.0 alone; it must fail when the floor is moved to the last tag."
---

No test would fail if abcd began to name releases older than the first retrospective as owed. Owed stops at the oldest release the store answers for (internal/core/reflect/owed.go:47-57), but the only test that writes a retrospective writes it for the first release of its fixture, so no release lies below it. A repository that took up retrospectives late would then be told on every bare abcd that all its earlier releases owe one.
