---
schema_version: 1
id: "iss-2612261419089745"
slug: "the-build-loop-s-check-go-gives-each-of"
severity: "nitpick"
category: "tech-debt"
source: "user-observation"
found_during: "record review, 2026-12-26"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/check.go"
remedy: "Add CheckReported beside the other constants and name the row in the comment."
---

The build loop's check.go gives each of intent's start checks a Check constant except StartCheckReported, and the comment over Check leaves the reported_in row out too.
