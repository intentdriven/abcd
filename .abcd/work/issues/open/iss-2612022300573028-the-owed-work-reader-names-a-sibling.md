---
schema_version: 1
id: "iss-2612022300573028"
slug: "the-owed-work-reader-names-a-sibling"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "fixing the v0.18.0 cut's delays"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "When more than one branch holds the fork point and none has it as its tip, diskStackBase returns no base and the reader notes the ambiguity naming the candidates, never owing a merge; a base is named only when exactly one candidate holds the fork point, or one candidate's own commits past it are all in the branch's history. A test with three siblings off a moved base proves no merge is owed."
---

The owed-work reader names a sibling branch as a branch's base and asks for a merge from it. When branches fork from one commit and no branch's tip is that commit any more (its own branch moved on), diskStackBase's second pass returns the first branch whose history holds the fork point, so a sibling with unrelated work reads as the base: on 2 Dec three builder branches forked from one records commit were each reported stacked on another, with 'the merge from its base' as owed work, and an agent following it would fold one fix's commits into another's pull request.
