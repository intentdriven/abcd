---
schema_version: 1
id: "iss-2701011948574005"
slug: "abcd-history-capture-accepts-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "check of lab findings on an existing project history"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/reconstruct.go"
remedy: "Where a stored record has lines and the reader draws no turn from any of them, say in the summary, the document and the telemetry that its form is not read, naming the tool the record declares; prove it with a test on a well-formed file of another shape."
---

`abcd history capture` accepts a transcript whose line format its reader cannot follow and exits 0, and `abcd history reconstruct` on it then finds no turn and exits 0 as well. The reader (internal/core/history/reconstruct.go) takes turns only from lines whose `type` is `user` or `assistant`; any other line that parses as JSON is passed over, and only a line that does not parse is counted. Tried on 2027-01-01 at a050314c6f with a four-line file of another shape, stored under `--tool codex`: both commands exit 0, the summary shows 0 turns and the telemetry 0 unparseable lines. The written document does say that no conversational turns were recovered, but nothing says the form was not read, so it passes for an empty session. The stored text is all there, after redaction, so nothing is lost. A caller that goes by the exit code takes the session as read and moves on.

iss-217, which is parked, asks for an import path for sessions kept by another capture tool. This fault does not wait on that decision: the store takes such a file today, so the reader owes a plain statement whether or not a reader for that form is ever built.
