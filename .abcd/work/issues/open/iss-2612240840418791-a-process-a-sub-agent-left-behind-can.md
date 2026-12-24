---
schema_version: 1
id: "iss-2612240840418791"
slug: "a-process-a-sub-agent-left-behind-can"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "hooks/subagent-stop.sh"
remedy: "When a sub-agent ends, let the stop hook list the processes it started that still run, with their age and command, and end none. The builder first has to find how a process is told to be that sub-agent's."
---

A process a sub-agent left behind can run for hours and look like work in progress. On 24 December 2026 a process that a reviewer's sub-agent had started the afternoon before was found after about 16 hours; its name looked like a running build and it misled two searches. The hook at a sub-agent's end (`hooks/subagent-stop.sh`) lists no processes. Any project that runs sub-agents has the same.
