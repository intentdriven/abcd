---
id: dcn-2612231501455727
slug: a-model-matrix-cell-s-opencode-run-is
date: 2026-12-23
door: two-way
risk: low
reverse: "Drop the cell field of the opencode runner, its denial, its --agent flag, the default-agent ask and the check of the agent's tools in internal/core/runner."
files: ["internal/core/runner/opencode_grant.go", "internal/core/runner/opencode.go"]
on_auto: true
---
2026-12-23 — A model-matrix cell's opencode run is given no sub-agent. Its sealed configuration denies the task tool, under a pattern key so the denial is read after the rules the person wrote for that tool, its run names the agent it works as, the person's default_agent as opencode debug config reports it, or build where they set none, and the ask that already runs (opencode debug agent, of that name) says whether that agent still has the tool: a cell where it does, or where opencode does not say, or whose configuration cannot be read for the default agent, is not started. Naming the default agent keeps the denials the person set for it on the copy, which naming build would drop. This amends dcn-2612160133564383, which left an opencode run's tools and agent to the person's configuration beyond the folder grant; runs that are no cell are unchanged. Grounds: opencode's run mode prints no event of a sub-agent's session, so a copy that delegated could spend past the run's spending cap with nothing to show it, and denying the tool in every opencode cell, metered or not, keeps a capped and an uncapped run of one cell the same harness. Rejected: keeping delegation and reading the parent's call of the task tool as spending that cannot be read, since run mode prints that call only once the sub-agent has spent; that reading is kept as a second check. Cost: an opencode copy cannot delegate; a cell asks opencode for its whole configuration, of which abcd reads the default_agent; and a person whose own rules give that agent the tool back has each opencode copy recorded as not started.
