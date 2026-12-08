---
schema_version: 1
id: "iss-2612080951232051"
slug: "the-inbox-package-comment-in-internal"
severity: "nitpick"
category: "drift"
source: "agent-observation"
found_during: "review of handbacks-1208, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/report/report.go"
remedy: "Drop sources from the comment"
resolution: "commit a9410d13d drops it"
impact: internal
---

The inbox package comment in internal/core/report/report.go listed sources among the machine-scoped stores beside the inbox, after the report chapter dropped it (dcn-2612080923291486), so the comment and the brief disagreed.
