---
schema_version: 1
id: "iss-2612231150320674"
slug: "a-sub-agent-that-is-continued-has-its"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/resumable.go"
remedy: "Fix iss-2612230914109568 first, then count again. Keep the redacted parts for two hours after the record is stored, in a folder named by session and agent under staging/progress, behind the folder checks the parts have now and never under records/, and let that agent's next capture reuse them under the checks reusable() makes now. Take no text back from the stored record, which resweep may have rewritten. Every drain removes kept parts older than two hours, not those whose staged file is gone. An applied abcd history resweep removes every kept part of each transcript store it sweeps, for all agents. abcd history discard removes those of the agent whose file it discards, and its practice run lists them. A refusal by the second scan removes that agent's too, as it does today. Test, failing first: store a text of several parts, add lines, capture again; redactPart sees only the last old part and the new text, and the record equals one pass. A changed byte redacts again from there; old, reswept and discarded parts are gone."
---

A sub-agent that is continued has its transcript redacted again from its first byte each time it stops, although the stored record already holds the redacted beginning. captureStaged (internal/core/history/resumable.go) takes earlier work only from the parts kept under staging/progress, and the drain removes them once the record is stored. The longer copy is then redacted whole and replaces the old record. Counted for 16 to 22 December in this repository: 286 captures redacted about 789 MiB a second time, a little over half of all sub-agent text redacted that week. At the code's own speed that is about 10 minutes in the week, and the longest single wait about 6 seconds. As observed on a busy computer it was roughly an hour, which is an estimate. Mostly the coordinating session waits, at the prompt that a finished task causes. Counted by replaying saved session records; no hook was run. Older than the reviewed commits. Related: iss-2611101302324425, which brought in the parts, and iss-2612230914109568, the cost per byte.

Added 23 December 2026: stored transcripts show a session's own compaction waiting for the same foreground redaction: 100 runs in 4 sessions in two days, 28 minutes, median 13.1 s, longest 166 s; a new start usually takes 1 s. Testing the sub-agent field does not cure this; a detached redaction would.
