---
schema_version: 1
id: "iss-2612301935280626"
slug: "the-build-page-gives-too-low-a-longest"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/build.md"
remedy: "In the build page paragraph on the length of a step that starts Codex, replace the total of two and a quarter hours with the rule: each further open Codex place that ends with nothing started can add the bound of its review, about 45 minutes where unset."
---

The build page gives too low a longest time for an implement step that starts Codex. `commands/build.md` says such a step can run about 90 minutes, and two and a quarter hours in all where both bounds are 45 minutes. The second figure holds for two open Codex places only. `connectedPass` (`internal/core/implement/loop/connected_review.go`) goes through the open reviewer places of a run and stops starting them only once a request was made. A Codex place whose wait for the profile ends with nothing started made no request, so the step goes on to the next open place, which may wait as long again. While other launches keep the profile held, each further open place adds up to the bound of its review (`roles.<role>.timeout`, 45 minutes where unset), so three places can take about three hours. Neither the text nor the code is on the default branch yet: the change that brings both is the Codex reviewer of itd-2612090324132384 (branch `codexstep2f-1230`). Found by reading; no step was timed.
