---
schema_version: 1
id: "iss-2612081401038761"
slug: "the-drive-refuses-to-start-once-the"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "drive restart, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Launch the drive's agents with account-synced plugins kept out of the drive login where the harness allows it; where it does not, have the wall name each refused plugin as synced from the account and say how to remove it from that login, and decide whether a synced plugin the person owns may be admitted with a notice"
---

The drive refuses to start once the account syncs any plugin into the drive's own login: the plugins wall reads account-synced plugins as loaded by the launch and not the harness's own, so a skill a person adds to their account stops every drive on the machine with no step the person can take from the drive's side. On 8 Dec four account-synced plugins appeared in the drive login and the restart was refused before anything started.
