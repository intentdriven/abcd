---
schema_version: 1
id: "iss-2612231856257019"
slug: "a-person-pays-from-a-weekly-limit-or-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/conversation.go"
remedy: "In the stop check's rows 5 and 7 and the conversation window's row, ask: one-time, or repeating and deleted once the away time ends. Do not demand one-time: a turn ending on a model service error gets no stop check, and only a repeating wake survives a second error. In the prompt hook, when an away time has ended and none holds, say once, as a wake that this session set fires: the away time is over; delete a wake set only for it, keep one the person asked for. Tests, failing first: said once; never while away holds, at a typed prompt, or without an away time."
---

A person pays, from a weekly limit or a bill, for model turns that repeating wakes set for the away time go on starting after it ends, for seven days at most while the session lives. Rows 5 and 7 of the stop check (`judge.go`) ask for `a cron that fires by then`, a repeating one qualifies, and no text of abcd asks for the wake to be taken away. Seen three times on this computer: 17, 65 and 13 later firings, about a third of those turns nearly idle (at most two tool calls). One such turn read a median 683,000 to 875,000 tokens again from the cache, with about 1,600 to 3,300 new input and 500 to 1,300 output tokens. The cause was read in the code; no test was run.
