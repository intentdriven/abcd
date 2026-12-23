---
schema_version: 1
id: "iss-2612200214065900"
slug: "stop-check-owes-a-branch-riding-another"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
refines: ["iss-2612172040468454"]
remedy: "Excuse only the preflight need of a branch that has no open pull request of its own, read from a pull-request listing that was actually read (an unread listing excuses nothing), whose head is an ancestor of another owned branch's head that a receipt names, or of the recorded head of a preflight the lane or load-gate holder state shows running (a run that records no head proves nothing, and never a note or a queued step); say it rides that branch, and keep every other need owed."
---

The away stop check names a branch as owing its own preflight while that branch is merged into another owned branch whose preflight is running or holds a receipt (servedslice-1218 inside vertexoc-1218, 20 Dec 00:40-00:50), and after two wakes refuses the turn's end although only the containing branch's preflight can move it.

The receipt half refines iss-2612172040468454; the running-preflight half is the reverse of iss-2612170206216925, where a base runs and the stacked branch waits.
