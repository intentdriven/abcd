---
schema_version: 1
id: "iss-2612232158296143"
slug: "resolution-check-names-no-way-out-for"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining ridesinside-1223 with gateplace-1223, 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-issue-resolution.sh"
remedy: "In the RS001 and RS005 refusals of a record already terminal at the base, add the way that keeps history where the declaring commit moves only the record: git revert that commit, then merge the base, keep the base's copy of the record and put no trailer on the merge. Add a mode that takes a base and several branches and judges each as it is and with the base merged in, writing no ref and no worktree, so the owner of a landing can ask before a full run. Cases: the refusal gives that form, following it passes, and a commit that changes more than the record is not offered it."
---

The resolution check names no way out that works for a branch built from merges. When main resolves an issue while a branch that also says Resolves for it waits, RS001 refuses the branch and says to rebase, or to drop the trailer. Neither fits a branch of many merged branches: a rebase rewrites every commit the reviews and receipts name, and the trailer stands in a commit that is not the last. Merging main does not help either. What does pass is a revert of the commit that moved the record, then a merge of main that keeps main's copy of it; the script accepts that and does not say so. Nothing warns early either: the check reads main as last fetched when a full run starts, so a resolution that lands during the run is found only on GitHub. On 23 Dec this would have refused the release bundle after a full run of several hours, and one more branch held the same fault.
