---
schema_version: 1
id: "iss-2612232016344506"
slug: "two-fixes-of-one-issue-can-be-built-side"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "When a branch first resolves a record, and again at `abcd land`, name every open pull request or pushed branch elsewhere whose diff moves the same record out of `open/`."
---

Two fixes of one issue can be built side by side, and nothing says so until someone reads both. On 23 December 2026 iss-2611040555097951 was fixed twice, independently and with different flags (`--confirm` in one pull request, `--replace` in the other). Neither had been reserved. It was found by reading, hours later (reported), and joining the two designs over 22 files (counted) by hand took a builder about 40 minutes (estimate). A reservation warns only where someone reserved. iss-2609211105010877 asks that a lane's brief name the sibling branches that touch its files, and iss-2610152026530442 that an open pull request hold its record at pick time; neither speaks of a second fix met when it is about to land. Any project where several people or sessions work one ledger has the same.

## Figures 2026-12-23, fifth round

The second fix can also be on the default branch already. On 23 December a release bundle resolved an issue that another pull request resolved there 28 minutes (reported) after the bundle's full run had read the default branch. The run would have passed and GitHub would have refused the branch (RS001) about an hour after the push (estimate); it was found by hand. `cmd/merge-check` and `abcd land` already fetch the default branch and merge against it (`CheckPreflightMerge`, `internal/core/landing/mergecheck.go`) and ask only for conflicts: the same step can ask whether an issue the branch resolves has already left `open/` there, which takes seconds (estimate). `abcd reserve` also does not see that two branches resolve one issue when the second only takes in the first one's work. The cost is a CI round, never a wrong release. That the refusal itself names no way out for a branch built from merges is a separate point, not covered here.
