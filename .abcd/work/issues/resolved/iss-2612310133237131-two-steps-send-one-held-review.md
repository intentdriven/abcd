---
schema_version: 1
id: "iss-2612310133237131"
slug: "two-steps-send-one-held-review"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "read-only review of the release's new code"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/connected_review.go"
remedy: "write a held place only while it carries the request the step read"
resolution: "a held place is written only while it still carries the reply key the step read it with"
impact: internal
---

Two steps of one run that read the same held connected review can each send it after one change of the provider setting: the second wrote over the first one's newer hold because only the status was compared. A stale step could also turn that newer hold back into a waiting one, which is then sent again with nobody asking.
