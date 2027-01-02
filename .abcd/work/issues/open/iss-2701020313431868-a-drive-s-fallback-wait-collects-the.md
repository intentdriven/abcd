---
schema_version: 1
id: "iss-2701020313431868"
slug: "a-drive-s-fallback-wait-collects-the"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "security review of the drive's preflight wait"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_preflight_end.go"
remedy: "Have procgroup wait for an exit without collecting it in a way that needs no descriptor on macOS as on Linux, so the fallback is left to systems with no such wait, and in it stop tracking the group before the wait for the output"
---

A drive that cannot watch a lane's preflight for its exit without collecting it (procgroup.AwaitExit fails, for one with no file descriptor left) falls back to collecting it first. The wait for the rest of the output, up to ten seconds, and the kill of what is left of the group both come after that, so a pause or that kill can address a group number the drive no longer holds. The normal path stops tracking the group before it collects the program; only this fallback keeps the older order. It also stops the clock only once the wait for the output returns, so a preflight that ends with 0 within ten seconds of its bound, while a process still holds its output, is handed back as an overrun instead of passing. Beside that, in the normal path too, the clock takes a gap of more than two minutes between looks for a pause and counts none of it, so a shorter pause still counts as up to a minute and can end a preflight that has less than that left.
