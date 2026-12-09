---
id: dcn-2612082313165170
slug: the-quiet-agent-call-event-that-the
date: 2026-12-08
on_auto: true
---
2026-12-08 — The quiet agent-call event that the drive board added, sent once per agent call between a stage's start and its end, is intended: it is how the board's run detail counts and lists a run's agent calls, and the log records it as a line of its own. The loop's recording testdata/drive-retry-set-aside-work.jsonl was written before that event existed, so it is re-recorded with ABCD_RETRY_GOT to include it. The drive screen tests that replay the recording are run against the new file. To reverse: drop the EventAgentCall emit in sayStep and record again.
