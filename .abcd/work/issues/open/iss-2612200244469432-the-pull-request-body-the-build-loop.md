---
schema_version: 1
id: "iss-2612200244469432"
slug: "the-pull-request-body-the-build-loop"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reviewers.go"
remedy: "Take the written-by model from the validator return (its Reviewer model line) or from the receipt recorded model, and never from the coordinator or builder model; where the two disagree, say both."
---

The pull-request body the build loop composes says each validator was written by the coordinating session builder model, not by the agent that actually reviewed. On PR #2191 the body says each reviewer was written by claude-sonnet-5-5, asked of the Fable class model, and that its return names claude-opus-5-5; the reviews were in fact written by Opus agents the coordinator dispatched in place of the class model. The written-by field misattributes a review to a model that did not write it, which misleads the fact sheet model comparison.
