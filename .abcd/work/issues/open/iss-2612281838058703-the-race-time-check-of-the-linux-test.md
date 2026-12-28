---
schema_version: 1
id: "iss-2612281838058703"
slug: "the-race-time-check-of-the-linux-test"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "building iss-2612281623599846"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/ci-race-times/main.go"
remedy: "Give the longest packages a lower limit of their own in .github/race-times.txt once enough merge-queue runs show how far their times vary"
refines: [iss-2612281623599846]
---

The race-time check of the Linux test jobs flags a package only past three times its figure once the runner's speed is divided out, and go test fails a package at about 70 minutes (4200 seconds). It cannot flag internal/core/implement/loop below that limit: its job holds that one package and compares it as measured, and three times 1417 seconds is 4250. It flags internal/surface/cli (1828 seconds) and internal/core/guard (1583) below the limit only on a runner fast enough, whose speed ratio is under about 0.77 and 0.88; on a slower one their thresholds, 5484 and 4750 seconds times the ratio, are past it. There a growth that stays under the limit merges unflagged, and one past it fails as a timeout, not as a finding.
