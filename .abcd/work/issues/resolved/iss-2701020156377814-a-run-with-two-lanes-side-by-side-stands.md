---
schema_version: 1
id: "iss-2701020156377814"
slug: "a-run-with-two-lanes-side-by-side-stands"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "a reading of the build loop for places where a run can stand still"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightfix.go"
remedy: "Note a preflight failure on the one lane whose landing's records commit is made and not yet pushed, or on the lane an optional --lane names; have the drive pass its own lane; refuse any other lane by name with advice that can be followed. Test with two lanes, the later one landing first."
resolution: "A preflight failure is noted on the one lane at an unpushed landing head, or on the lane the new lane flag names, and a drive names its own lane; any other lane is refused by name, with the lane that does stand there. A test runs two lanes with the later one landing first and lands both."
impact: fix
---

A run with two lanes side by side stands still when the later lane reaches its landing first and its preflight fails there. implement step --preflight-failed notes a failure on the current lane, the first one not yet done, so the note is refused. The current lane's landing waits for the later lane's to finish, and the later lane waits for a preflight receipt its failing head cannot get, so neither moves; the way on is to discard one of the two lanes. A drive is not affected, since each of its runs has one lane.
