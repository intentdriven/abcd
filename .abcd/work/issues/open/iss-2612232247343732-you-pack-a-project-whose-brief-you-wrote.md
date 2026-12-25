---
schema_version: 1
id: "iss-2612232247343732"
slug: "you-pack-a-project-whose-brief-you-wrote"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/synthesis_pressrelease.go"
remedy: "In `deterministicPressRelease`, treat a packed section that is a citation map as not grounded: write the placeholder `(no press release grounded)` that exists, and name the source files the map cites. Say in the pack's report, in `commands/disembark.md`, in the agent's prompt and in embark's report that `brief/` holds pointers and that the source must be kept. Whether the brief's own text should travel is a separate decision. Test first: pack a project with an authored press release; the headline is never `product/press-release`."
---

You pack a project whose brief you wrote. Each file under `brief/` in the lifeboat holds a status and a list of paths in the source, not your text (`internal/core/lifeboat/plan.go:484`). That is the design, and each file says so at its end; the pack's report, `commands/disembark.md` and `abcd embark` do not. `abcd disembark press-release` without a model then reads that pointer as if it were the text (`internal/core/lifeboat/synthesis_pressrelease.go:148`). The headline is `product/press-release`, the body is `Status: grounded (abcd-native, high confidence)` or the line for a partial section, and the exit code is 0. A project with only a README gets the same. The prompt of the agent that writes the press release names the same file as its primary source. The unit test passes because it puts real prose where a pack never does. The source is not touched, so nothing is lost while you keep it. In releases since v0.2.0. Seen in three small repositories.
