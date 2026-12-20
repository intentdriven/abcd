---
schema_version: 1
id: "iss-2612200244469432"
slug: "the-pull-request-body-the-build-loop"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reviewers.go"
remedy: "Change only the phrasing in modelsPhrase so the subject is explicit (for example 'code written by X; review asked of Y; its return names Z'); keep WriterModels as the source, since the reviewer-differs-from-writer check (differsFromAll) reads it."
---

In the pull-request body the loop composes (modelsPhrase, `internal/core/implement/loop/reviewers.go`), each validator line reads "reviewer 0: written by X, asked of Y, its return naming Z". X is the model that wrote the lane's code (WriterModels, taken from the implementer receipts), not the review's author. With no subject, the phrase reads as if X wrote the review. On PR #2191 the builder was Sonnet and the reviews were written by Opus, yet the line reads as if Sonnet wrote them. The data is right by design; only the wording misleads a reader comparing models.
