---
schema_version: 1
id: "iss-2612280327430551"
slug: "no-tag-advice-says-a-pushed-tag-releases"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/derive.go"
remedy: "Say in the refusal what the launch command page says."
resolution: "The refusal says a pushed tag starts a release only where the tagged commit carries a workflow that a pushed tag starts and that does not refuse it."
impact: fix
---

A release cut refused for want of a release tag says that pushing the tag starts a release where the tagged commit carries the release workflow. abcd's own release workflow, and a scaffolded one with semantic gates, refuse a run started by a pushed tag and release nothing; the launch command page already says so.
