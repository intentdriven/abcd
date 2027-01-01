---
schema_version: 1
id: "iss-2612311754304185"
slug: "spend-ledger-test-comment-describes-an"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/spendstore_test.go"
remedy: "Reword the comment to match the package's own description."
---

The comment over the spend ledger's guard test is out of date (internal/core/guard/spendstore_test.go:10-15): it speaks of a weekly spend and of a launch refused once a limit is reached. The ledger now holds caps by day, week and month and reserves a call before it starts (internal/core/spendlimit/spendlimit.go), for a build's connected review (internal/core/guard/spendstore.go).
