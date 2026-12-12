---
schema_version: 1
id: "iss-2612100728567981"
slug: "the-session-start-mode-reset-re-reads"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "fix of the status-line lane's session-start reset, run-2612090641027245 lane-2 at c6b182a, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/mode/question.go"
remedy: "Take one lock in the local tier around MarkQuestionOpen and the reset's re-read-and-clear, so a question admitted during the reset is either seen by its re-read or written after its clear, with a test that interleaves the two."
---

The session-start mode reset re-reads the question marker and session file after reading the live sessions and resets only when both are unchanged, but a question admitted between that re-read and the reset is still cleared, because the reset and MarkQuestionOpen share no lock; the window is narrow and the effect is one question shown under the managed mode while it is open.
