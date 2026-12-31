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
remedy: "Have the race lane run a thinner sweep of another program's saves, enough for the detector to watch states side by side, and run the full selection without the detector among CI's plain-only guards; then lower the package's line in .github/race-times.txt from a measured GitHub time"
refines: [iss-2612281623599846]
---

internal/core/checklist's race tests take about 1100 seconds in the Linux suite (merge-queue run 52338450502), about ten times the 103 seconds they took before they slowed (run 52058163924), and .github/race-times.txt holds the slow figure, so the race-time check accepts it.

## Measured on 30 December 2026

The tests that write many times now run with git off PATH. Every read and write builds a secret scanner, which asks git config who the caller is, and the checklist refuses secrets alone, so nothing those tests ask turns on the answer. On one 16-core computer, in a run held to two cores' worth of work, without the race detector and with the disk flush skipped, the 12 changed tests took 339 s before and 68 s after. The sweep of another program's saves made 6388 writes both times and went from 519 s to 108 s, summed over its 20 starting states; the stop test went from 29 s to 3.3 s. The two runs were at different times on a computer busy with other work. No GitHub time of the change is measured, and starting git costs less on Linux than on macOS, so the saving there is expected to be smaller.

## What still makes the package slow

The sweep is still the largest test: 6388 writes, each a real write and read of the list's files with a secret scan, on GitHub under the race detector, which instruments all of it. The test that runs a refusal's own command in three shells starts git by design and is unchanged. .github/race-times.txt keeps the earlier line until a GitHub run measures the change.
