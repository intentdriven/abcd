---
id: dcn-2611291309521742
slug: a-waiting-approval-prompt-keeps-the-host
date: 2026-11-29
---
2026-11-29 — A waiting approval prompt keeps the host's notification message only when it has the host's known shape, '<name> needs your permission to use <tool>' with the name at most 32 plain characters and the tool one plain word (hostPromptMessage in internal/core/autonomy/prompts.go), and records that tool; a message of any other shape is not kept, so the summary is empty, only a tool name the hook was given stays, and bare abcd mode names the tool or says an approval prompt is open. Grounds: the hooks reference does not say what the message holds, and the installed host composes it from the tool's name, but a later host could put the command or its input there; keeping only the known shape means such a message never reaches the list, at the cost of losing the text of a harmless message in a new shape. To reverse: widen hostPromptMessage, or drop its check in RecordPrompt so every message passes messageSummary as before, with TestRecordPromptKeepsOnlyTheHostsMessageShape changed to match.
