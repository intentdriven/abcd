---
schema_version: 1
id: "iss-2612111525367881"
slug: "every-abcd-command-that-draws-a-header"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Print the running version in grey on the header line beside the command, e.g. abcd drain  v0.18.3, and for a build that is not a release its short commit and kind (dogfood or checkout), e.g. abcd drain  main@3296db9 dogfood; leave piped and JSON output unchanged except for a version member in JSON"
---

Every abcd command that draws a header (abcd drain --drive, abcd capture, abcd intent and the rest) should show, in grey, the version of abcd that is running. On 11 Dec nobody could tell from the drive's screen whether it ran the installed release, a dogfood build of main or the checkout's own build, and that question decided why the drive stopped.
