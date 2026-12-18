---
schema_version: 1
id: "iss-2612171121199643"
slug: "drive-stage-stop-skips-the-sentinel"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_stop.go"
remedy: "Read the sentinel on the stage path too and put the alarm on stderr there, with a test that drives a stage stop with the sentinel gone; failing that, say in commands/mode.md that a drive's stages are not watched."
---

The stop hook returns for a drive stage's agent before it reads the away sentinel, so a delete under the home folder during a drive raises no alarm until a session outside the drive stops, which may not come before the person returns. The alarm is said to reach every stop exit. Found by the security review of probesafety-1217 at 372a0c83a3.
