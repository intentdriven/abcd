---
schema_version: 1
id: "iss-2612240423150636"
slug: "a-test-that-guards-held-lanes-never-ran"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading the skips of the package run of asidekeep-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/heldlane_test.go"
remedy: "Make the folder in the test, and let the helper skip only where there is no git and fail on anything else"
resolution: "The test makes its folder and passes; gittest.NewRepoAt skips only without git and fails on any other git init failure"
impact: internal
---

A test that guards held lanes never ran. TestALaneIsHeldHoweverItsFolderIsReached checks that abcd starts no git in a lane a fenced launch holds, however the lane's folder is named. It asked its helper for a repository in a folder it had not made, and the helper took every failure of git init for a machine without git and skipped the test, on every machine, since 16 December 2026. The protection itself works: the test passes once the folder is there.
