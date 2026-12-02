---
schema_version: 1
id: "iss-2611150658182921"
slug: "the-guard-s-proof-for-a-remote-branch"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Answer unproven when git remote get-url --push origin and git remote get-url origin differ, or either gives more than one address."
resolution: "Fixed by 2871c306e, first released in v0.17.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.0
resolved_by:
  commit: "2871c306e89153b509cfd48911c06651140282e8"
---

The guard's proof for a remote branch delete reads origin's fetch address and does not hold when the push address differs.
