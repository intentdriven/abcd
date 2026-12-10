---
schema_version: 1
id: "iss-2612091916081528"
slug: "a-session-s-notes-cannot-hold-a-restart"
severity: "minor"
category: "observation"
source: "agent-observation"
found_during: "session notes of 9 Dec, writing a restart line for a drive on a dogfood build"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drive_bound.go"
remedy: "Give the dogfood store a stable entry for a checkout's current verified build, a fixed path that always names it, and have a drive started from a dogfood build print its resume line through that entry, so notes can carry one command that stays valid."
---

A session's notes cannot hold a restart command that stays right for a drive started from a dogfood build. The resume line the drive prints after the yes is a bare abcd drain --drive, which on PATH runs the installed release rather than the build the drive ran; and the dogfood build's own path changes with every tip of the reviewed branch, so a path written into the notes goes stale at the next merge and is pruned soon after. The pin the dogfoodpin-1209 branch adds keeps a build while a drive runs from it, not after the drive has ended, which is when a restart is needed.
