---
schema_version: 1
id: "iss-2612170911480630"
slug: "a-release-cut-records-no-start-time-and"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 v0.19.1 cut timing comparison with the person"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog"
remedy: "Have launch ship write a timing record in the local tier at each phase (dry run, docs review, fixes, preflight, pull request, queue, tag, publish), and have reflect's seed show it beside the previous cut's."
resolution: "abcd launch times each phase it runs (preview, emit, pre-flight, release record, payload render) into a cut-timing log in the main checkout's local tier, filed under the cut's base tag, and the reflect seed shows the release's cut beside the previous release's"
impact: additive
---

A release cut records no start time and no time per phase, so two cuts can be compared only on the last stretch from the release pull request to the tag; on 17 Dec the v0.19.1 cut could not be told faster or slower than v0.19.0 overall, and the cost of the 14 docs fixes made on its cut branch is unknown.
