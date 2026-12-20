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

In the pull-request body the loop composes, the phrase from modelsPhrase (`internal/core/implement/loop/reviewers.go`) appears in validator lines such as PR #2191's, which read "reviewer 0: written by X, asked of Y, its return naming Z" (modelsPhrase has several phrasings; the reviewer prefix appears only when the validator has a class). X is the model that wrote the lane's code (WriterModels, built by laneWriters from the implementer receipts, the models launched for a writing role, and a runner-reported model), not the review's author. With no subject, the phrase reads as if X wrote the review. On PR #2191 the builder was Sonnet and the reviews were asked of the Fable class model and their returns named Opus, yet the line reads as if Sonnet wrote them. The data is right by design; only the wording misleads a reader comparing models.

modelsPhrase also feeds the validation note (`internal/core/implement/loop/validate.go`) and the build status output (`internal/surface/cli/build.go`), so the wording change covers all three. Tests that pin the current wording (`internal/core/implement/loop/validate_other_model_test.go`, `internal/surface/cli/build_reviewset_surface_test.go`) would change with it.
