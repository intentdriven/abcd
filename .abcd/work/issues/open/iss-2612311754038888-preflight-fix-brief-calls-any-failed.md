---
schema_version: 1
id: "iss-2612311754038888"
slug: "preflight-fix-brief-calls-any-failed"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightfix.go"
remedy: "Name the records commit and the failed head separately where they differ; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The preflight fix brief calls the head that failed the landing's records commit even on a second round. internal/core/implement/loop/preflightfix.go:337-340 words the failed head (the lane's head at the time, :303) as that commit, and :346 tells the agent to keep it. After a first fix round the failed head is the fix put on top, not the records commit.
