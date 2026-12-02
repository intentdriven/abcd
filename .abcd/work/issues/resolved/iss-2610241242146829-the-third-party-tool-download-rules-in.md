---
schema_version: 1
id: "iss-2610241242146829"
slug: "the-third-party-tool-download-rules-in"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "setup redesign build, tools lane, 2026-10-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/tools/fetch.go"
remedy: "move the shared download policy into one package both import (e.g. a small internal/core/fetchpolicy), and have update and tools use it"
decision_needed: "The remedy rewrites the code that enforces the download trust policy (allowed hosts, size and time limits, no proxy, CA overrides ignored) and the request does not show whether the two copies are identical today, so: where the updater's and the tools' rules differ or have drifted, which values does the single shared policy adopt, and does each caller keep its own allowed-host list or do the lists merge and widen what either may fetch?"
resolution: "Fixed by 6d035df84, first released in v0.16.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.0
resolved_by:
  commit: "6d035df8427dba4e678a48985b619670aab5559e"
---

the third-party tool download rules in internal/core/tools/fetch.go are a second copy of the updater's in internal/core/update (allowed hosts, size and time limits, no proxy, CA overrides ignored), because update imports ahoy which imports tools; two copies of a trust policy drift apart.
