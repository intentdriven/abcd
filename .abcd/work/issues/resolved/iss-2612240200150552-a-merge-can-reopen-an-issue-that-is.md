---
schema_version: 1
id: "iss-2612240200150552"
slug: "a-merge-can-reopen-an-issue-that-is"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining the landing after v0.19.2, 24 December"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-issue-resolution.sh"
remedy: "In the check of the commits, compare the folders as well: refuse a record that stands in resolved/ or wontfix/ at the merge base of the base and the head, and in open/ at the head, unless a commit in the range moves it back to open/ with a Refs line for it. A revert that only takes back a closing made in the same range does not count as such a commit. Name the record, the commit that closed it on the base, and the way back: take the base's copy. Build it together with iss-2612232158296143, whose way past a doubled closing leads here. Cases: merge the other closing, take back the own one, merge again (refused); a deliberate reopening (passes); a deliberate reopening followed by a merge of the base (passes); a branch cut before the closing that never touched the record (passes)."
resolution: "The check of the commits now refuses, as RS007, a record that stands in resolved/ or wontfix/ at a merge base of the base and the head and in open/ at the head but not at the base's tip, unless a commit in the range moves it back to open/, is no revert of a closing made in the range, and either reverts a closing already on the base or carries a Refs line. scripts/check-issue-resolution-cases.sh stages the order that reopened a record and watches it refused."
impact: fix
---

A merge can reopen an issue that is closed on the default branch, and the resolution check does not say so. It happens when a branch already holds the default branch's closing of the issue, takes back a closing of its own, and then merges a head that holds the other closing too. The common ancestor has the issue closed, so for git only the branch changed the record: it meets no conflict and leaves the issue in open/. A branch that takes back its own closing before it meets the other one is not affected, because git then takes the closed copy. Both orders were tried on 24 December in a throwaway repository. While the other closing is not on the default branch yet, the resolution check refuses the branch, because a Resolves line in its range is not met. Once it is there, both the check of the commits and the check of the ledger pass. Tried the same day with a commit that no branch points to: refused against the default branch before the other closing had landed, exit 0 against the head that carries it.
