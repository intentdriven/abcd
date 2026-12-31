---
schema_version: 1
id: "iss-2612311754035599"
slug: "principle-distiller-describes-the-packed"
severity: "nitpick"
category: "drift"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/principle-distiller.md"
remedy: "Say that the pack holds issues of every status and that an open one settles nothing; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The principle distiller is told the packed issues are resolved and closed ones (agents/principle-distiller.md:24), but the pack carries every status, open issues included (internal/core/lifeboat/plan.go:245, nativeIssueStates at sources_native.go:200). An open issue can be read as a settled one.
