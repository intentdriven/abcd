---
schema_version: 1
id: "iss-2612250014097527"
slug: "a-restarted-lane-keeps-the-report-of-the"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the token plans, 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "Where an implementer's await is set aside or handed out again, move the report.md and dod.log that stand beside that await's receipt aside with it: in the lane's directory at the implement stage, in the round's own directory at a fix or sync round. Cover a restart, a take-over, a stop, a rate-limit checkpoint, a runner's retry and a paused role released to the host (releaseToHost). Move neither file for a validator's await or where no await is out, nor when a runner is next started for a role kept after a kill (keepKilled), which is meant to write its receipt from that report; the state does not mark such a role, so add a mark, and let a restart, a take-over or a stop of it move the files. On every path first hold the receipt's path to the lane's own directory as laneOwnReceipt does, and refuse a link or a file that is not a regular one as moveNamed does. Name the files in aside.json. Tests, seen to fail first, for a restart at the implement stage, a restart at a fix round and a runner's retry: an agent leaves a report and an output and no receipt, the lane is handed out again, the next agent hands in a receipt naming files it never wrote, and the receipt is refused as missing both. One more holds that a restarted validator leaves the implementer's report where it is."
---

A restarted lane keeps the report of the agent before it. When a lane's agent is gone, a restart sets its uncommitted work and its partial receipt aside and leaves its report.md and dod.log where they stand (saveAside in internal/core/implement/loop/restart.go). A hand-out and a runner's retry move only the receipt too (setAsideForAgent), and a paused role released to the host moves nothing (releaseToHost). The next agent normally writes over both files. Where it cannot write the report, as a host sub-agent often cannot (iss-2611101318517814), but does write its receipt, the loop takes the receipt: it checks only that the named report is a file there that is not empty (laneFileGap in internal/core/implement/loop/receipt.go). The reviewers are then pointed at the earlier agent's account as this one's. A fix or sync round has the same fault in its own directory. The receipt check accepts an earlier output of the definition of done in the same way.

A second effect: workStands (internal/core/implement/loop/runner_pause.go) reads the same report. Where the lane keeps the earlier agent's commits, a new runner killed before it wrote anything can count as one whose work stood.

At the implement stage a drive that sets a refused receipt aside already moves both files, where the receipt names them as the loop assigned them; at a fix or sync round it moves the receipt alone. That rule is therefore not enough for a restart. saveAside also serves validators and lanes with no await out, where moving the report would take away one that a verified receipt names and stop the lane.

Read in the code, not reproduced.
