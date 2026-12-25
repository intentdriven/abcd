---
schema_version: 1
id: "iss-2612242143539736"
slug: "scripts-records-only-sh-judges-the"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/records-only.sh"
remedy: "Take the changed paths from the tree that git's own merge of the head and the default branch gives, compared with the default branch, so that a path the default branch already holds is not counted, and take the full run where that merge is not clean. The answer names the default branch's commit where it names the merge base now, since scripts/preflight-receipt.sh reads it from that line. A test builds a branch with two merge bases of which git names the landed pull request's head, where the branch has taken in a default-branch change outside the tiers and its own change is records only; it reads full run before the repair and records-only after."
---

scripts/records-only.sh judges the branch's head against one merge base, not what the branch gives once joined with the default branch. The script takes the one base that `git merge-base` prints. Where a branch has two, and git names the head of a pull request that has since landed, a change of the default branch outside the record tiers that the branch has taken in reads as the branch's own, and a branch of records only takes the full run. Any project that skips tests for some changes and lands stacked branches has the same.
