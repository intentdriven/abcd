---
schema_version: 1
id: "iss-2612280328271009"
slug: "brief-places-gitleaks-two-ways"
severity: "nitpick"
category: "documentation"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/03-configuration.md"
remedy: "Count gitleaks among the adapters outside the capability seams in the tree comment."
resolution: "The tree comment counts gitleaks, the scanner plug-in, among the adapters outside the capability seams."
impact: internal
---

The configuration chapter's source tree lists gitleaks as the scanner plug-in beside the capability seam and leaves it out of the adapters outside the seams, while the build sequence and the adapters chapter count it among them.
