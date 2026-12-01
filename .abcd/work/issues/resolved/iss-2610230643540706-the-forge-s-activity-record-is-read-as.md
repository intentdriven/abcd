---
schema_version: 1
id: "iss-2610230643540706"
slug: "the-forge-s-activity-record-is-read-as"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "release-hold round 4 (iss-2610222014550692)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/github/activity.go"
remedy: "Page through the activity record (github.Pushers) until the push that made the branch, within a bound, so a long release branch is read in full"
resolution: "Fixed by f0319ba79, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "f0319ba79156220fb5032405b91b741c7d657929"
---

The forge's activity record is read as one page of 100 entries. A release branch with more than 100 activities is read partial for ever, so every withdrawal on it reads not yet verified on every act and is never re-armed by abcd.
