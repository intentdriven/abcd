---
schema_version: 1
id: "iss-2612240539286907"
slug: "a-comment-in-the-code-can-call-a-gap"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/workflow.go"
remedy: "Let `abcd capture resolve` list the comments that name the record, in its dry run and in its answer, and change none. A test resolves a record that a Go comment names and reads that file and line. Correct the comment above `checkRecordFilenameSlug` in the same change."
---

A comment in the code can call a gap open long after its record is resolved. The comment above `checkRecordFilenameSlug` in `internal/core/lint/schema.go` names a known gap and says iss-2608270908346617 owns the fix; that record has been resolved since August. On 24 December 2026 two reviewers were told the gap was open (about 5 minutes and a correction). Resolving a record rewrites the markdown links to it and lists no code comment that names it. Any project that names issue numbers in comments has the same.
