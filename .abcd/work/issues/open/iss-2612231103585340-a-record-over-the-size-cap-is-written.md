---
schema_version: 1
id: "iss-2612231103585340"
slug: "a-record-over-the-size-cap-is-written"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/history.go"
remedy: "Check the marshalled record against maxTranscriptBytes before writing it, keep the staged copy, and do not redact that copy again on every prompt."
---

A transcript just under 64 MiB can be stored as a record over the size cap. The source is capped at maxTranscriptBytes when it is read, but the record commitRedacted writes in internal/core/history/history.go adds a header, and redaction can leave longer text than it replaces, so the record can be over the cap. It is written, never listed or shown, its staged copy is deleted, and each re-staging stores it again. Found by reading the code; it has not been run.
