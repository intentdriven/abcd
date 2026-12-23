---
id: dcn-2612231018377961
slug: the-mark-that-keeps-a-session-s-prompts
date: 2026-12-23
door: two-way
risk: low
reverse: "Have KeepWakes clear the mark at a later stop that lists no such wake, take the clearing out of NotePrompt, and rewrite the sentences on it in commands/mode.md and 26-mode.md."
files: ["internal/core/autonomy/conversation.go"]
on_auto: true
---
2026-12-23 — Supersedes in part dcn-2611262236204687: the mark that keeps a session's prompts from opening the away window ends with a prompt, not at a stop. A stop sets it and never ends it, so that decision's words that a stop listing the wakes without such a wake reopens the window, and that an empty list clears the mark, no longer hold; the rest of it stands. Once a stop lists the session's wakes without an unmatchable one, the first prompt that is not empty, not one of the host's own and not a known wake ends the mark and opens no window, since it may be that wake, queued. Why the prompt and not the stop: a one-shot wake the host has queued may be off a stop's list and still to be submitted, and the host's scheduled-tasks page (code.claude.com/docs/en/scheduled-tasks) says due tasks are enqueued at low priority, so other prompts can run first; a count of stops cannot tell how many, and host prompts arrive in the middle of a turn too. Accepted cost: prompts of the person's that open no window, their first after a stop has listed the wakes without such a wake, and any before that stop. A wake gone while they were present costs their first prompt under a later away record, since the prompt hook writes no state for this while they are present. The mark answers for one such wake at a time. A prompt the person types before the queued wake is submitted ends the mark too, and the wake then reads as theirs.
