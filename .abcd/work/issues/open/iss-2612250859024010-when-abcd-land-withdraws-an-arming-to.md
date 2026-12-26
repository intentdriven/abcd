---
schema_version: 1
id: "iss-2612250859024010"
slug: "when-abcd-land-withdraws-an-arming-to"
severity: "nitpick"
category: "observation"
source: "impl-review"
found_during: "review of the checks-before-merge branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "Read the pull request state once more after a failed re-arming, and say DISARMED only where the forge shows it open and neither armed nor queued."
---

When abcd land withdraws an arming to make it again and the second arming command fails, it always reports the pull request as DISARMED, without reading its state again. If the forge did arm or queue it and only its answer never arrived, that report is wrong. No harm comes of taking the advice, because the command it gives holds the arming to that same head commit. In the toggle in enqueue in internal/core/landing/land.go.
