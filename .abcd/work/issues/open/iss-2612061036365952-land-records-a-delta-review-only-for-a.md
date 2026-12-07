---
schema_version: 1
id: "iss-2612061036365952"
slug: "land-records-a-delta-review-only-for-a"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/review.go"
remedy: "Let land record a code delta resting on recorded pairs: the return names its range, --rests-on takes one base per parent (two for a bundle's merge), land checks each base's pair is recorded and that the delta's range covers every commit since them, and the receipt keeps the chain, so no return is relabelled to pass."
---

land records a delta review only for a change confined to docs and record paths, so every code follow-up to a reviewed head (a merge with the default branch, a one-line fix of a review finding, the merge of two reviewed branches into a bundle) needs a pair whose return names the new head as reviewed whole. In the 5-6 December cut every such pair was briefed as a delta, read only the delta, and was then labelled as a head review so land would record it, which makes the receipt claim more coverage than the reviewers gave. A bundle of two reviewed branches has two bases, which --rests-on cannot name at all.
