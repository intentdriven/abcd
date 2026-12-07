---
schema_version: 1
id: "iss-2612071554233459"
slug: "the-drive-s-no-verdict-detail-names-the"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Let the harness-file note accept a version-shaped name (digits and dots) or drop the file name when it equals the version already named, so the line reads harness 2.1.337 exited with status 1; test a dotted harness name"
resolution: "The wait line's harness-file note names a version-shaped file as it is and reads harness <version>, naming the version again only where it differs"
impact: fix
resolved_by:
  commit: "3b845fcb1"
---

The drive's no-verdict detail names the harness file through safeWord, which refuses any name holding a dot, so a harness installed under its version number reads as harness file an error: on 7 Dec 2026 the live check printed 2.1.337 exited with status 1 (harness file an error, version 2.1.337), which reads as a garbled sentence.
