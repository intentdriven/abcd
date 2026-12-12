---
schema_version: 1
id: "iss-2612111810450785"
slug: "an-agent-session-can-clear-its-own-agent"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "security review of iss-2612111035265445"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/defaults/guard.json"
remedy: "Add a guard rule shape that refuses unsetting or emptying any of occupancy.AgentSessionMarkers (env -u, an empty prefix assignment, unset) ahead of an abcd invocation (abcd, scripts/abcd.sh or the plugin-root binary), with known-bad and known-good fixtures, and say in commands/capture.md that the marker clearing is then refused."
---

An agent session can clear its own agent host's session markers ahead of an abcd verb, with env -u CLAUDECODE -u CLAUDE_CODE_SESSION_ID -u CLAUDE_CODE_ENTRYPOINT or empty prefix assignments, and the record writers then take it for a person and write in a main checkout. The guard registry's env rules (internal/core/guard/defaults/guard.json, the agent-launch-*-env rules) refuse a variable set ahead of a named command but treat env -u as a known good, so no existing rule shape fits clearing a marker; the marker test filters a cooperating agent's mistakes only (decide_gap.go agentOrStageMarker).
