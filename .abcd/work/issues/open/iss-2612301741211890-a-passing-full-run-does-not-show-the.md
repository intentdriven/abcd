---
schema_version: 1
id: "iss-2612301741211890"
slug: "a-passing-full-run-does-not-show-the"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "full runs of the fence lane change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile, the fence and preflight-wall-tests targets, not yet on the default branch"
remedy: "Have the last lines of preflight and its receipt say whether the fence lane ran, with the version of the runtime, or was skipped and why; have the macOS shard of the forge install the pinned runtime and set ABCD_FENCE_REQUIRE, before step 10 of spc-2610161751056096."
---

A passing full run does not show that the fence lane ran. The lane (make fence, tests tagged fence) comes with step 7 of spc-2610161751056096, which is not on the default branch yet; this holds once it is.

make preflight reaches the lane through preflight-wall-tests, before its stages go under the wall. The lane runs the first srt on PATH. Where abcd cannot pass its own check of that runtime (none installed, one it does not admit, a trial that fails, or a run that is fenced already), TestMain prints a line saying the lane was SKIPPED, with the reason, and exits 0. ABCD_FENCE_REQUIRE makes that a failure, and preflight does not set it. The receipt of the run records nothing about the lane. So a developer machine with no usable runtime mints a receipt like one where every fence test ran, and the line about the skip is one among the output of a long run.

The macOS shard of the forge runs the same target (make real-wall-tests). No sandbox runtime is installed there, so the lane is skipped and the job passes, as the comment in macos-suite.yml says.

With srt in another version than the pinned one (TestedVersion in internal/core/fence/srt), the runtime is admitted with a warning where its trial passes, and the lane runs its tests against it, printing the version it met beside the tested one. A pass then is a pass against that version and not against the pinned one.
