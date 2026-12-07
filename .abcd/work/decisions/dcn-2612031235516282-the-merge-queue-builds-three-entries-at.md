---
id: dcn-2612031235516282
slug: the-merge-queue-builds-three-entries-at
date: 2026-12-03
---
2026-12-03 — The merge queue builds three entries at once (max_entries_to_build 3, was 2), superseding dcn-2611241459375562: lab 8 R3 models about 11 minutes off the p90 queue wait and 50 to 100 minutes for later entries in a burst like 2 December, for about 0.3% more Linux minutes and a few more rebuilds; the product thinker approved it on 2026-12-03 and applies the ruleset change; revert if the check job's runner-wait p99 exceeds two minutes.
