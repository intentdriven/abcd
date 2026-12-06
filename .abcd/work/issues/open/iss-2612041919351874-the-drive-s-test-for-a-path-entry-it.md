---
schema_version: 1
id: "iss-2612041919351874"
slug: "the-drive-s-test-for-a-path-entry-it"
severity: "nitpick"
category: "tech-debt"
source: "user-observation"
found_during: "review of the drive preflight change"
origin: researcher-authored
production_mode: hand-written
found_at: "the drive's preflight PATH notes test"
remedy: "Add an empty PATH entry to the test's PATH and assert the drive names it beside the relative one."
---

The drive's test for a PATH entry it cannot judge checks only the relative entry: TestARelativeOrEmptyPATHEntryIsSaid never asserts that an empty PATH entry is named on the drive's output, so a regression that drops the empty case passes.
