---
schema_version: 1
id: "iss-2612251829049191"
slug: "the-comment-on-keptby-in-the-delete"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Rewrite the comment to say that ancestry keeps the commits themselves, while a rebase, a squash or a merged pull request is taken as proof that the content landed."
resolution: "The comment on keptBy now says that ancestry keeps the commits themselves, while a rebase, a squash or a merged pull request is taken as proof that the content landed."
impact: internal
---

The comment on keptBy in the delete proof says every commit of a branch is kept by the default branch, which is untrue for a squash. keptBy in internal/core/sweep/deleteproof.go also answers yes for a branch that the merged judgement finds rebased or squashed. After a squash none of the commits of the branch is on the default branch, only their content, and what the branch added and took back again may be nowhere. Someone who reads the comment to decide what a delete can lose is told it loses nothing. Found by reading on 25 December 2026.
