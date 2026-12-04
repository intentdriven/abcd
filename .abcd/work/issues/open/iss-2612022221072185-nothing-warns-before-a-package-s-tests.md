---
schema_version: 1
id: "iss-2612022221072185"
slug: "nothing-warns-before-a-package-s-tests"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
refines: [iss-2611061059489399]
remedy: "preflight records each package's race-stage time per commit in the local tier and warns when a package's time, scaled by a recorded local-to-runner ratio, passes three quarters of its shard's go test -timeout, naming the package, its trend and the shard; the ratio is refreshed from the nightly runs"
deferred_after: v0.18.0
deferral_reason: "The split of the loop package's macOS run into three parts (#1971, which the cut waits for) keeps it inside the suite's time. The loop package lab (3 Dec 2026) measured its growth at about 6.4% a day over 18 nightlies and forecast when a part nears its timeout; the warning is built on that forecast next cycle."
---

Nothing warns before a package's tests outgrow their CI limit. The loop package's macOS time went 88, 115, 124 and then past 150 minutes over 26 Nov to 2 Dec, and the first sign anyone saw was the v0.18.0 release shard timing out at its 150-minute go test limit.

This is the warning half of iss-2611061059489399's remedy (warn at a package's share of its leg), made to fire before CI rather than in it; iss-2612021835566678 is the speed half.

## Deferral 2026-12-03

Deferred past v0.18.0: The split of the loop package's macOS run into three parts (#1971, which the cut waits for) keeps it inside the suite's time. The loop package lab (3 Dec 2026) measured its growth at about 6.4% a day over 18 nightlies and forecast when a part nears its timeout; the warning is built on that forecast next cycle.
