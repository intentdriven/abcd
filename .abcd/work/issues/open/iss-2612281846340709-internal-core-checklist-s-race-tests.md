---
schema_version: 1
id: "iss-2612281846340709"
slug: "internal-core-checklist-s-race-tests"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "building iss-2612281623599846"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/race-times.txt"
remedy: "Profile the package's race tests, bring their time back towards the earlier figure, and lower its line in .github/race-times.txt in the same change"
refines: [iss-2612281623599846]
---

internal/core/checklist's race tests take about 1100 seconds in the Linux suite (merge-queue run 52338450502), about ten times the 103 seconds they took before they slowed (run 52058163924), and .github/race-times.txt holds the slow figure, so the race-time check accepts it.
