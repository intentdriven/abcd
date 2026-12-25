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
remedy: "At a restart, a take-over and a stop, move the report and the definition of done's output aside with the partial receipt, at the names the loop assigned them and by the rules the consumed receipt already uses (moveNamed), and name them in aside.json. Test, seen to fail first: a lane with a report and no receipt is restarted, the next agent hands in a receipt that names a report it never wrote, and the receipt is refused as missing its report."
---

A restarted lane keeps the report of the agent before it. When a lane's agent is gone, a restart sets its uncommitted work and its partial receipt aside and leaves its report.md and dod.log in the lane's directory (saveAside in internal/core/implement/loop/restart.go). The next agent normally writes over them. Where it cannot write the report, as a host sub-agent often cannot (iss-2611101318517814), but does write its receipt, the loop takes the receipt: it checks only that the named report is a file there that is not empty (laneFileGap in internal/core/implement/loop/receipt.go). The reviewers are then given the earlier agent's account as this one's. The same holds for the output of the definition of done. A drive that sets aside a refused receipt already moves both files with it. Read in the code, not reproduced.
