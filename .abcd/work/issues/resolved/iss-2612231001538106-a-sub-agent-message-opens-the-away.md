---
schema_version: 1
id: "iss-2612231001538106"
slug: "a-sub-agent-message-opens-the-away"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "a sub-agent report to its session, away mode on"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/conversation.go"
remedy: "Add the agent-message envelope to the prefixes of the prompts the host submits on its own, so such a prompt opens no conversation window."
resolution: "A submitted prompt is read as the host's own, and so opens no conversation window, when after leading white space it opens with a tag other than those a person's prompt opens with (command-message, command-name, command-args, pasted_content, bash-input, terminal, browser, browser_instruction, ide_ names); with a bracketed heading on the first line that says NOT USER INPUT, holds two or more words in capitals and no small letter, begins Artifact comment, Cross-session, Sent to Claude from or Verified human message relayed, or is followed by one of the host's tags; or with one of a few listed sentences, a plugin's message among them. An agent's message opens with a tag, so a report from an agent the session started opens nothing. A hook source of loop_wakeup or schedule_wakeup marks a scheduled firing whatever its text."
impact: fix
---

While the person is away, a message a sub-agent sends to the session that started it is submitted as a prompt opening with <agent-message from="...">. That envelope was not among the host prompts abcd knows, so abcd took the message for the person typing and the prompt hook told an unattended session the person was present for 15 minutes. Seen on 23 December 2026, and the session records on this machine hold many such prompts.
