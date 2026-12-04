---
schema_version: 1
id: "iss-2612041638219943"
slug: "the-repository-s-actions-event-policy"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "release-pipeline lab harvest, 4 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/rulesets/repo-settings.json"
remedy: "Mirror the event policy in .abcd/work/rulesets/ beside repo-settings.json, have ahoy remote apply lay it and ahoy --remote report its drift, as the rulesets already are"
---

The repository's Actions event policy, which since 2 December 2026 decides whether a workflow's pull_request_target, pull_request_review and merge_group events may start, lives only on the forge. Neither the rulesets mirror in .abcd/work/rulesets/ nor repo-settings.json records it, and no setup verb lays or checks it, so a repository set up by ahoy remote apply would meet the same refused workflow starts this one met on 2 and 3 December.
