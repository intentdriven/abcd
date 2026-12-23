---
schema_version: 1
id: "iss-2612231359155786"
slug: "host-brief-diff-includes-synced-changes"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "second plan review of itd-2612231258074417"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Have writeValidatorBrief and writeJudgeBrief take the base from diffBase, or recordsBase in a records round, as reviewRequest does, with a test over a lane that has synced."
---

The brief of a reviewer the host runs, and the judge's, name the lane's diff from the lane's base to its head, while the request for a reviewer at a provider takes it from the commit the lane's last sync merged in. After a sync the first two therefore hand the reviewer the default branch's merged changes as if the lane had made them, and two reviewers of one round read different diffs.
