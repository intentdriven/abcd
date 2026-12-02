---
schema_version: 1
id: "iss-2609300536290276"
slug: "abcd-capture-has-no-claim-verb-a-ledger"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "teachingprep-autonomous-run-2026-09-23"
origin: researcher-authored
production_mode: hand-written
resolution: "Fixed by c88632b1b, first released in v0.14.2; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.14.2
resolved_by:
  commit: "c88632b1b33100d2a71876902cd42cb96a8c21bc"
---

abcd capture has no claim verb: A ledger drain kept a hand-written skip list of 13 issues that other sessions owned. A claim would name the session, branch or pull request working on an issue, and a drain would skip claimed issues without a list.
