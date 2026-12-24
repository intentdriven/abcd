---
schema_version: 1
id: "iss-2612230902078904"
slug: "an-issue-of-a-run-with-members-cannot-be"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code and security review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/receipt.go"
remedy: "Decide what a hand-back of one issue past the records commit does: refuse it with a message naming the way out (hand back every issue, or fix forward with a revert), or take a revert commit on top as taking the fix off the branch. Test it at a preflight-fix round of a run with two issues."
resolution: "In a run that holds several issues, once a landing has recorded them as resolved, handing back one issue alone is refused with a message naming the two receipts that pass: fix it on top of the branch, or hand back every issue the run still holds. The brief for such a fix round offers only those two."
impact: fix
resolved_by:
  commit: "367999b0df"
---

An issue of a run with members cannot be handed back once the landing's records commit is made. The hand-back asks that the commit an earlier receipt named as the issue's fix be off the lane's branch (bundleReceiptGaps in internal/core/implement/loop/receipt.go), and recordsKept refuses a branch that no longer carries the records commit, which stands on top of that fix. At a preflight-fix round the implementer can meet neither, so the receipt is refused whichever way it is written, unless every issue of the run is handed back.
