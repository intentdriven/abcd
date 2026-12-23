---
schema_version: 1
id: "iss-2612222330295177"
slug: "a-model-matrix-run-s-spending-cap-does"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/spend.go"
remedy: "Deny the task tool in the sealed configuration of every opencode cell of a matrix run, metered or not, so a capped and an uncapped run of one cell stay the same harness, and check it in the debug-agent ask that already runs; or, if delegation must stay, read the parent's own tool_use event for the task tool, which run mode does print, as a spending report that cannot be read, which already ends the copy as one the cap cannot hold. The first of these changes the configuration dcn-2612160133564383 settled, and what an opencode copy can do, so record the choice between them as a decision in the same change. Correct the headers of spend.go and spending.go, and mark a trial's cost as a floor when its stream shows a task call. Test: a stream with a task call and a cheap parent ends the capped copy or cannot arise."
resolution: "A matrix cell's opencode run is denied the task tool and names the agent it works as, your default_agent or build, and a cell whose agent still has the tool is not started (dcn-2612231501455727); a stream that shows a task call ends a capped copy and marks its cost a floor; the headers of spend.go and spending.go say so."
impact: fix
resolved_by:
  commit: "1c1c84b7c0"
---

A model-matrix run's spending cap does not count what an opencode copy's sub-agents spend. The cap reads only the step_finish events of the launch's own output (spend.go, openCodeSpend), and opencode's run mode prints no event of a child session (opencode 1.18.31, run.ts: a part of another session is skipped), which opencode.go's own header already states. A copy whose model delegates work with the task tool can therefore spend past the cap: the child's calls are neither charged against the cap nor recorded on the trial, nothing ends the copy, and the next copy starts against a remainder that is too high. This was found by reading abcd's code and opencode's source, and no run was seen to pass its cap. The tool is on offer: opencode 1.18.30, asked with debug agent under the settings abcd writes for a run with no pin and no grant, lists the task tool as on, and no rule in its answer denies it. A metered cell's own settings were not asked. The cap came with ed28e916ac and is in no release yet. matrix/spending.go lists the two ways spending can pass the cap and this is not one of them.
