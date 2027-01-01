---
schema_version: 1
id: "iss-2701011750421797"
slug: "rollup-readers-count-a-part-delivered"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "records review of restored criteria"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/compose.go"
remedy: "Have both readers take the delivered state from the record as well as the rollup, treating an intent with a criterion marked not delivered as not met, once itd-2612311747126330 settles how that state is recorded; leave the audit notes as written"
related_intents: [itd-2612311747126330]
---

The site and the retrospective seed read only an intent's Acceptance rollup line, so itd-50 still counts as met: its rollup says none not met while two of its five criteria are not delivered. The site can feature it as an intent whose audit passed, and the reflect seed adds its counts as they stand.
