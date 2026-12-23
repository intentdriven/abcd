---
schema_version: 1
id: "iss-2612230253219571"
slug: "three-refusals-over-an-unreadable"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/ffabandoned.go"
remedy: "End each of the three reasons with tableSaid(err)."
---

Three refusals over an unreadable process table do not say what the read failed with: a drive's fast-forward (ffabandoned.go, judgeFFRun), a discard of an unheld lane (discard_unheld.go, runLiveFor) and the save of a run this session cannot be told to drive (control.go, the process-table case beside the driver check). Each drops the read's error, so a person refused there cannot tell what to fix; a claim, a take-over and a drive's start already end their reason with it.
