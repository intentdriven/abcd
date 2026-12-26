---
schema_version: 1
id: "iss-2612241315425912"
slug: "embargo-lands-held-fixes-and-restores"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "plan review of itd-149, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo"
remedy: "Waits on a decision about shape: file it as its own intent. A verb lands the held branches' code as one change just before the release, with no private record or advisory id in it; the records stay in the embargo store until the advisories are published (invariant 22), and are then restored by the same verb, in place of the listing embargo publish prints today"
---

abcd embargo has no step that lands the private fixes held on local branches together just before a release, with their records redacted, nor one that restores the redacted records after publication; itd-2610112239022766 left both to a later record and only the draft itd-149 stood for them
