---
schema_version: 1
id: "iss-2612081109316690"
slug: "writer-recorded-before-refused-launch"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/runner_pause.go"
remedy: "Check what reads lane.Launched; if a refused launch leaves a writer recorded, admit the model before recording it or drop the entry on refusal, with a test; correct the four comments"
---

Since the fix that lets runner.claude.model set a drive's implementer model on a subscription (branch drivemodel-1208), a runner.claude.model that only a drive's walled launch admits is refused outside a drive at dispatch (runner/dispatch.go runOn) rather than at config read, and that refusal comes after internal/core/implement/loop/runner_pause.go records the implementer's writer model on the lane's Launched list, so a lane may name a writer that never launched; also four comments (runner/config.go near 171 and 443, surface/cli/drain_drive.go near 478, runner/dispatch.go near 121) still say only class-map routes are admitted by name on a walled launch

Read on 2026-12-08: runner_pause.go adds the runner model to Lane.Launched through launchedWriter, once per model (it returns the list unchanged when the model is already there) and capped at maxLaunchedWriters; reviewers.go reads Launched only to require every reviewer to differ from every writer. So a refused launch leaves one extra writer model that reviewers must also differ from: a stricter reviewer choice, never a weaker one, and no repeated growth. Kept minor; the fix is still to record only launches that were admitted.
