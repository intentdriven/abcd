---
id: dcn-2612231018377961
slug: the-mark-that-keeps-a-session-s-prompts
date: 2026-12-23
door: two-way
risk: low
reverse: "Change the clearing rule in KeepWakes so the mark holds until the queued wake has been submitted, or for a set time, and update the sentences on it in commands/mode.md and 26-mode.md."
files: ["internal/core/autonomy/conversation.go"]
on_auto: true
---
2026-12-23 — The mark that keeps a session's prompts from opening the away window keeps its rule, and one case stays open. A one-shot wake and another prompt both wait while a turn runs, the other prompt runs first, that turn's first stop clears the mark, and the wake then reads as the person typing, once. The host's scheduled-tasks page (code.claude.com/docs/en/scheduled-tasks) says due tasks are enqueued at low priority and a scheduled prompt fires between turns, so another prompt can run ahead of a wake. It also says a one-shot task deletes itself after running; whether a queued one leaves the list the stop hook is given is unknown. Grounds: the rule before this branch cleared the mark one stop earlier; holding the mark for a set time long enough to cover several queued turns would keep the person's own prompts from opening the window for that time after every such wake is gone; and the case left costs one window of 15 minutes. A captured stop payload that shows a queued wake missing from the list reopens this.
