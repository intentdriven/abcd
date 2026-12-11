---
schema_version: 1
id: "iss-2612100534355020"
slug: "a-comment-in-the-status-line-s-badge"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/statusline/badge.go"
remedy: "Add the building pair to the contrast test, or correct the comment so it names only what the test checks."
refines: [iss-168]
---

A comment in the status line's badge code says the role-badge contrast test holds the building pair to the 4.5 to 1 bar, but that test reads only the fixed pair and the presence default, so nothing asserts the building pair's contrast (it does clear the bar today, at about 5.7 to 1).
