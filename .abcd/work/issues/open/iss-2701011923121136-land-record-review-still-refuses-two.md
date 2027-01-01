---
schema_version: 1
id: "iss-2701011923121136"
slug: "land-record-review-still-refuses-two"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "record writing, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewer.go"
remedy: "Drop the same-model refusal and keep the refusal of one return text given twice, record a decision that replaces dcn-2612181629370348 and reword the criterion, the spec and the land page with it; settle at the same time whether two returns for one role should count, which abcd cannot tell while a return declares no role."
---

land --record-review still refuses two reviews by the same model

The product thinker has ruled that a model is chosen for each of the two reviews of a change and that both may be the same one. `refuseOneReviewer` in `internal/core/landing/reviewer.go` refuses the pair whenever two returns that `abcd land review` wrote name one model, whichever is the code review and whichever the security review, so a change reviewed twice by one connected model, or twice by Codex on one model, cannot be recorded. Returns with no such header are not compared. The refusal rests on dcn-2612181629370348, a choice of the technical facilitator on auto, and is written into a criterion of itd-2612090324132384, its spec spc-2612300146386688 and the land page of the brief. None of them holds the step that lifts it.
