---
schema_version: 1
id: "iss-2612071556025819"
slug: "a-drive-stopped-with-ctrl-c-prints-its"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Print the stopping notice before the end, and size it to what is running: with nothing started, one line (stopped, nothing started); with lanes in work, two short lines (stopping: agents finish their call, press Ctrl-C again to quit now); test both"
resolution: "The first Ctrl-C's notice is said before the stop takes effect, one line before the first move and two short ones after it"
impact: fix
resolved_by:
  commit: "bfe56c57d"
---

A drive stopped with Ctrl-C prints its end before its stopping notice and the notice is one long sentence: on 7 Dec 2026 it printed ended: stopped (nothing started, nothing reserved), then stopping: the agent in a call finishes that call, then the lane's reservation is released, or, where the stop cannot be applied, kept ... press again to kill it, a paragraph about lanes and renewals when no lane had started.
