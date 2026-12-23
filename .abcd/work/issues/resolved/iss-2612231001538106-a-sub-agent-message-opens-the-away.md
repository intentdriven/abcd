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
resolution: "A prompt opening with the agent-message envelope is read as one the host submitted, so a report from an agent the session started opens no conversation window. Listed with it, without having been seen at the prompt hook, are the envelopes of a host channel event, a wake an external event fires, a relayed message, a teammate's message and artifact comments, each of which can carry text the person did not write; and another session's message is now matched in its mid-turn form too, as are a peer session's and a coordinator's."
impact: fix
---

While the person is away, a message a sub-agent sends to the session that started it is submitted as a prompt opening with <agent-message from="...">. That envelope was not among the host prompts abcd knows, so abcd took the message for the person typing and the prompt hook told an unattended session the person was present for 15 minutes. Seen on 23 December 2026, and the session records on this machine hold many such prompts.
