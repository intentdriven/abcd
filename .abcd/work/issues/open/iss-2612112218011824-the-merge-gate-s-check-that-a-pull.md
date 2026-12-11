---
schema_version: 1
id: "iss-2612112218011824"
slug: "the-merge-gate-s-check-that-a-pull"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/facilitator.go"
remedy: "Refuse to judge the mode line in a shallow checkout (gitutil.RequireFullHistory, as abcd guard settings now does), counting it as cannot-be-judged, before the merge-base read."
---

The merge gate's check that a pull request does not change the facilitator.mode line asks git for the merge bases of the head and the default branch's tip as stored, but nothing refuses a shallow checkout first: a `.git/shallow` naming a commit cuts history there, so `merge-base --all` can answer an older ancestor whose mode line matches the head, and a change to the line reads as none.
