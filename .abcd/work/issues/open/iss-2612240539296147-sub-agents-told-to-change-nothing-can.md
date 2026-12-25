---
schema_version: 1
id: "iss-2612240539296147"
slug: "sub-agents-told-to-change-nothing-can"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard.go"
remedy: "A reading role told by the sub-agent's type, which the guard hook already gets as `agent_type`: for the types abcd names as readers, its own reviewers first, the guard refuses every abcd command that writes, a preview that writes a log line included. A test sends the hook such a command with a reader's type and sees it refused, and with a builder's type and sees it allowed."
---

Sub-agents told to change nothing can still run abcd commands that write. On 24 December 2026 this happened twice; one of the commands, a release preview, wrote into the main checkout's logs. Finding out what had been written took about 10 minutes (estimate). Any project with abcd's hooks and sub-agents has the same.
