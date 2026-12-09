---
schema_version: 1
id: "iss-2610161411595610"
slug: "releases-signed-before-the-release-chain"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "security review of the release-chain fix"
origin: researcher-authored
production_mode: hand-written
found_at: "docs"
remedy: "Add a cutover note to the release runbook naming the first release the pinned checks accept and what to do for an older one."
resolution: "commands/launch.md names v0.15.0 as the first release the pinned provenance checks accept and says what to do for an older one (dcn-2612081002084311)."
impact: fix
resolved_by:
  commit: "653696689564c13ceca6fb7b0f1331ad640387c1"
---

Releases signed before the release-chain fix carry a tag-ref signing identity, so the new pinned provenance checks and the emergency redeploy refuse them; the release runbook does not say so.
