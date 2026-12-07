---
schema_version: 1
id: "iss-2612071552382466"
slug: "a-drain-drive-whose-separate-login-has"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "person ran abcd drain --drive"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Classify an authentication_failed result from the harness, at the live check and in any stage, as the login wall rather than an outage: stop the drive (or end the live check) with one line naming the profile and the login step, CLAUDE_CONFIG_DIR=<profile dir> claude then the harness's login, and the --until line to carry on; never wait out a lapsed login"
resolution: "The claude runner reads authentication_failed as the login at the live check, re-proofs, probes, session starts and stages, and the drive ends at once on one line naming the profile, the login step and the --until command"
impact: fix
resolved_by:
  commit: "63fca73a4"
---

A drain drive whose separate login has expired reads the harness's authentication_failed result as an outage: on 7 Dec 2026 the live check at the start exited with status 1, the evidence file held error authentication_failed, and the drive printed that the check came to no verdict, called it an outage and settled in to wait with growing pauses until its end time a week away, never naming the login. The start's wall check catches only a profile with no login at all.
