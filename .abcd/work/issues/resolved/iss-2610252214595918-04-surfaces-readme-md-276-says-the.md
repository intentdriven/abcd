---
schema_version: 1
id: "iss-2610252214595918"
slug: "04-surfaces-readme-md-276-says-the"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S11"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/README.md"
remedy: "Name stop and stop-failure in the hook row, or point at the snapshot instead of counting."
resolution: "Fixed by 6b39408c0, first released in v0.16.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.16.0
resolved_by:
  commit: "6b39408c0746cf53214a176e480365d6706ff120"
---

04-surfaces/README.md:276 says the hidden hook has 'six host hook entrypoints'; the binary registers eight (stop, stop-failure added: internal/surface/cli/hook_stop.go:90, :259; hooks/hooks.json).
