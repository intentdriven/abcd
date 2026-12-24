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
resolution: "The away stop check marks an own branch as waiting while a counted preflight runs at a commit that contains it, and says to start none of its own. When that run has ended the branch is asked for again: an unpushed one until the bigger branch is pushed, a stacked one until it lands or the checklist drops it. The receipt half of the remedy moved to iss-2612172040468454, with its condition (dcn-2612232035317065)."
impact: fix
resolved_by:
  commit: "e2092451058a76dd60423d0a1fe179cac52951d1"
---

The away stop check names a branch as owing its own preflight while that branch is merged into another owned branch whose preflight is running or holds a receipt (servedslice-1218 inside vertexoc-1218, 20 Dec 00:40-00:50), and after two wakes refuses the turn's end although only the containing branch's preflight can move it.

The receipt half refines iss-2612172040468454; the running-preflight half is the reverse of iss-2612170206216925, where a base runs and the stacked branch waits.
