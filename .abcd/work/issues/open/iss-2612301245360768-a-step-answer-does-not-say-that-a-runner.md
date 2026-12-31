---
schema_version: 1
id: "iss-2612301245360768"
slug: "a-step-answer-does-not-say-that-a-runner"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the change that names who made a build review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/loop.go"
remedy: "Say in the step answer that a runner holds the review and until when, and have each answer that tells someone to make a review, a resumed start included, write that name on the receipt in the same write."
---

A step answer does not say that a runner holds a review. While the runner claim is alive the answer must name the runner and until when, so that the receipt names who made the review. A resumed start must write on the receipt whoever it tells to make a review.
