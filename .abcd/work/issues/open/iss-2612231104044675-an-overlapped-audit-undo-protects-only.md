---
schema_version: 1
id: "iss-2612231104044675"
slug: "an-overlapped-audit-undo-protects-only"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/auditundo.go"
remedy: "Have the undo leave resolved every issue another run's passing verdict rests on, not only the one the flag names, and make both messages name everything that was kept."
---

The undo of an overlapped audit ingest protects only the issue the flag names. The check at internal/core/capture/auditundo.go line 119 covers that one issue, so the undo can reopen an issue another passing run resolved, which holds a release too long and never too short. The two messages of what an undo keeps, at internal/core/intent/audit_owed.go line 138, also say slightly less than what was kept.
