---
schema_version: 1
id: "iss-2612231104011725"
slug: "the-push-check-knows-no-branch-names"
severity: "minor"
category: "process"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/check.go"
remedy: "Let the embargo store carry branch names for an entry, and let the range check search messages and added lines for them."
---

The push check, abcd embargo check --range, knows ids, titles, reserved CVE ids and the store's location, not branch names. The name of a local branch that holds work under embargo passes it, in a record or in a commit message. Until it knows such names, a session's own search has to find them.
