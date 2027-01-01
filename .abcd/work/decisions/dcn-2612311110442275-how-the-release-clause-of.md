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
2026-12-31 — How the release clause of adr-2611241456284353 is read, the clause saying a release runs every check on every platform with nothing reused. The rule keeps its aim: each release has every check passed on every platform the product ships to. A test suite's pass counts only where it was made on exactly the released commit, in the release run or an earlier one. That covers the merge queue's Linux run, which the first gate of release.yml reads, and a passed macOS suite, as dcn-2612282203107814 allows: it stands the release's own shards down before they are tried where no failure on that commit is unsettled, and such a release then runs no macOS test of its own. The two semantic reviews are not test suites and name the content commit. The published ADR stays as written. So does the planned intent itd-2611241456272313, whose scope condition saying that a release reuses nothing is read the same way. Invariant 35 (.abcd/development/brief/02-constraints/03-invariants.md) and .abcd/development/principles/each-check-runs-once-where-it-is-cheapest-to-trust.md state this reading. The technical facilitator's ruling.
