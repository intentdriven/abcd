---
schema_version: 1
id: "iss-2612230236274900"
slug: "no-test-asserts-that-a-relaunch-really"
severity: "nitpick"
category: "tech-debt"
source: "review-followup"
found_during: "killedspend-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/killed_test.go"
remedy: "Record the limits handed to the launch and check that the second is longer than the first."
---

No test asserts that a relaunch really gets a longer limit: the tests of launchUntilSpoken in killed_test.go, on the killedspend-1223 branch and not on main when this was filed, count the launches and never look at the limit. Dropping the line that lengthens it would leave them passing on a fast machine and have a loaded one relaunch at the same short limit until the package times out.
