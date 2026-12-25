---
schema_version: 1
id: "iss-2612231601200363"
slug: "a-person-running-abcd-drain-drive-is"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/model.go"
remedy: "In `end`, where the run is handed back and the new outcome is landed or merged, return false. `landed` runs before `end`, so guard it too, or the card shows the stages passed and the pull request's number. Leave held runs as they are. A new run of the issue clears the outcome when it opens, so a later landing still counts. Test, beside `TestModelASetAsideAfterAHandBackLeavesTheRunYours`: open and hand back under one run, then send a merge with no issue and a landing with the issue; each time it stays yours, none is landed and no pull request number is shown. Under a new run a landing counts. See it fail first."
---

A person running `abcd drain --drive` is told that an issue landed which nobody fixed, and it leaves the list of what is theirs to decide. It happens where a lane takes several issues, hands back only its first one and lands the rest, so only with `drain.bundle_max` above 1 (1 by default). `carriedLead` then sends the merge with no issue on purpose; the screen files it under the run's first issue, and `end` in `drivescreen/model.go` lets merged replace handed back, since it protects a hand-back only from set aside and passed over. The lane's landing step names that issue outright and does the same. The closing summary counts it as landed. The issue's record stays open and `abcd drain --full` still names the hand-back. Read in the code, not seen, and no test ran.
