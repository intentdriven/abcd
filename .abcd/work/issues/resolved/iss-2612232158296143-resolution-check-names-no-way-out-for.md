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
remedy: "In the RS001 and RS005 refusals of a record that became terminal at the base after the branch diverged, name the way that keeps the commits beside the rebase. Tried on small repositories, 23 Dec. Base not merged yet: git revert the declaring commit (where it holds other work too, revert with --no-commit and take those files back first), then merge the base and keep its copy of the record, with none in open/. Base merged already: the revert has a conflict, so its commit moves the record back to open/ and holds the line This reverts commit <sha>. and a Refs: line, and a next commit puts the base's copy back. No commit of either way carries a trailer that declares the record again. Merging the base alone changes nothing, and the text says so. No new mode is needed: commits <base> <branch> judges any branch already. Cases: each way passes, the merge alone is still refused, both refusals name the way, and a record terminal before the branch diverged is told only to drop the trailer, as now."
resolution: "The RS001 and RS005 refusals of a record that became terminal at the base after the branch diverged now name, beside the rebase, the way that keeps the branch's commits, and only the form that fits whether the branch holds the base's closing already. A record already terminal at the declaring commit's own fork point from the base is still told only to drop the trailer. scripts/check-issue-resolution-cases.sh follows each way and watches it pass."
impact: fix
---

The resolution check names no way out that works for a branch built from merges. When main resolves an issue while a branch that also says Resolves for it waits, RS001 refuses the branch and says to rebase, or to drop the trailer. Neither fits a branch of many merged branches: a rebase rewrites every commit the reviews and receipts name, and the trailer stands in a commit that is not the last. Merging main does not help either. What does pass is a revert of the commit that moved the record, then a merge of main that keeps main's copy of it; the script accepts that and does not say so. Nothing warns early either: the check reads main as last fetched when a full run starts, so a resolution that lands during the run is found only on GitHub. On 23 Dec this would have refused the release bundle after a full run of several hours, and one more branch held the same fault.
