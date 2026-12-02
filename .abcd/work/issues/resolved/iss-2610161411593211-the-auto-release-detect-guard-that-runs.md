---
schema_version: 1
id: "iss-2610161411593211"
slug: "the-auto-release-detect-guard-that-runs"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "security review of the release-chain fix"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows"
remedy: "Remove the dead guard or re-point it at the event that now carries verify, and rewrite its header comment to match."
decision_needed: "The remedy leaves open whether to delete the auto-release detect guard or re-point it at the event that now carries verify, and re-pointing would make a currently dead gate live again and able to refuse a release: should auto-release be gated on a verify run at all, and if so on which event's run, or should the guard be removed so releases proceed without that check?"
resolution: "Fixed by f07325774, first released in v0.15.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.15.0
resolved_by:
  commit: "f07325774efa6a12091d74bf1efed8b252baa636"
---

The auto-release detect guard that runs gh run list --event push can no longer fire, because verify is always skipped on tag runs; its header comment describes the old behaviour.
