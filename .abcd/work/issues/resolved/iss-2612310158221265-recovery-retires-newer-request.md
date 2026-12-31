---
schema_version: 1
id: "iss-2612310158221265"
slug: "recovery-retires-newer-request"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "read-only review of the release's new code"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/connected_review.go"
remedy: "write a place only while it still carries the request the step read, in every state"
resolution: "every write of a reviewer's place now requires the reply key the step read it with or has since sent"
impact: internal
---

A step recovering a review request left out past its time can take a newer request off the same place: it had read no request identifier, so the newer one, still out, was held or given to the host, and its answer could no longer be recorded. The same holds for a Codex launch.
