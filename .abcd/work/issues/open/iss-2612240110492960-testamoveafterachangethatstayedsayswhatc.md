---
schema_version: 1
id: "iss-2612240110492960"
slug: "testamoveafterachangethatstayedsayswhatc"
severity: "nitpick"
category: "tech-debt"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_tools_test.go"
remedy: "Set the home to the folder above the one the test names, as `drain_drive_newer_test.go` does, and compare with the shortened form."
---

`TestAMoveAfterAChangeThatStayedSaysWhatChanged` checks that a path under the home is shown with `~` only where the temporary folder lies below the home. It compares the message with `fsutil.RedactHome` of the folder, which changes nothing elsewhere, as on a Mac (read in the change that repairs the Linux failures, not yet on the default branch when read). `drain_drive_newer_test.go` sets the home above the test's folder, so that the shortened form is held on every machine. This is about abcd's own tests.
