---
id: dcn-2612311110442275
slug: how-the-release-clause-of
date: 2026-12-31
door: two-way
risk: low
reverse: "Restore the earlier sentence in invariant 35 and in the principle, make release.yml run the Linux checks and every macOS shard itself with no earlier pass accepted, and record a decision that supersedes this one"
files: [".abcd/development/brief/02-constraints/03-invariants.md", ".abcd/development/principles/each-check-runs-once-where-it-is-cheapest-to-trust.md"]
rule_texts: none
on_auto: true
---
2026-12-31 — How the release clause of adr-2611241456284353 is read, the clause saying a release runs every check on every platform with nothing reused. The rule keeps its aim: each release has every check passed on every platform the product ships to. A passed result counts only where it was made on exactly the released commit. That covers the merge queue's Linux run, which the first gate of release.yml reads, and a passed macOS suite standing in for a shard that could not run, as dcn-2612282203107814 allows. The published ADR stays as written. Invariant 35 (.abcd/development/brief/02-constraints/03-invariants.md) and .abcd/development/principles/each-check-runs-once-where-it-is-cheapest-to-trust.md state this reading. The technical facilitator's ruling.
