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

abcd land review <provider> takes no --role, so a provider gives one general review where the host's two reviewer roles give two (internal/surface/cli/land_review.go:197; the flag is accepted for codex alone). A branch reviewed that way has no review that was asked the security reviewer's question.
