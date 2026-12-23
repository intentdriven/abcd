---
schema_version: 1
id: "iss-2612222340061175"
slug: "every-bare-abcd-starts-one-git-process"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviews/reviews.go"
remedy: "Read git rev-list --parents of the default branch once, as a stream with a byte cap, and work out from it each receipt's commits-since, which receipts the branch reaches and each docs gate's nearest receipt; pass one default-branch answer to both readers. That is exact on any history and replaces about 50 processes with one. A cheaper first step is to keep the counts in the local tier under the default branch's tip and read again only when the tip moves. Only the board may read that kept copy, since an agent can write it; the release preflight asks the same question (release/emit.go) and must always count from the history. Counting only the oldest receipt from a topological walk is not exact when a receipt sits on a side branch."
---

Every bare abcd starts one git process for each review folder that names a commit, 47 of them here at cfc118748b, at about 12 ms each, so about half a second, and one more with every release because receipts are kept for good. The text board then shows only the oldest one's count and how many could not be reached (reviews/reviews.go, Staleness). The docs-review check added in the range walks the default branch's whole history on top of that and asks for the default branch again. Nothing is kept between runs. It is a small part of the long wait iss-2612161110146771 records for this board.
