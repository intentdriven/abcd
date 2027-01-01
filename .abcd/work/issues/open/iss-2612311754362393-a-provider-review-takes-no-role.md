---
schema_version: 1
id: "iss-2612311754362393"
slug: "a-provider-review-takes-no-role"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/land_review.go"
remedy: "A vertex block takes --role now. Give a block of any other protocol the same: its adapter must offer the three reading tools, then --role stops refusing it."
---

abcd land review <provider> takes --role for a block of the vertex protocol and refuses it for a block of any other (internal/core/landreview/converse.go). Such a block gives one general review where the host's two reviewer roles give two, so a branch reviewed through it has no review that was asked the security reviewer's question.
