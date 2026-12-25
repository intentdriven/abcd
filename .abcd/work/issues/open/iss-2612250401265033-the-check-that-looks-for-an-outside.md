---
schema_version: 1
id: "iss-2612250401265033"
slug: "the-check-that-looks-for-an-outside"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/external-review.yml"
remedy: "Pass over a row with no user and go on to the next. A test lists such a row before an invited author's and sees the search reach the second."
---

The check that looks for an outside review ends in a failure at a listed pull request whose row names no user, although passing over that row would be as safe.
