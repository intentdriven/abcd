---
schema_version: 1
id: "iss-2612162353287318"
slug: "ci-runs-scripts-check-attribution-sh-and"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "depbot-1216 round 2 security review"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-attribution.sh"
remedy: "Run the attribution gate script, and its declaration, from the base commit in CI (check out the base's copy of scripts/ beside the merge tree) so a change to a gate is judged by the gate it replaces; or record why review is the accepted control"
---

CI runs scripts/check-attribution.sh, and the other record gates, from the pull request's own merge ref, so a pull request can change the gate that judges it: a change that weakens the attribution gate is judged by the weakened gate. Review is what catches it today. Raised as a low note by the security review of the dependency-bot bound (depbot-1216), which reads its declaration from the base for the same reason.
