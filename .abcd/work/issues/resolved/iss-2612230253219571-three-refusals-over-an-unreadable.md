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
remedy: "End each of the four reasons with tableSaid(err)."
resolution: "Each of the four refusals says in its reason what the read of the process table failed with, as the other refusals over that read already did. The fast-forward's says it ahead of the act that frees the run, and a drain's stop, which quotes the save's reason, gives that reason last. What is refused is unchanged."
impact: fix
---

Four refusals over an unreadable process table do not say what the read failed with: a drive's fast-forward (ffabandoned.go, judgeFFRun), the discard of a lane nobody holds and the adoption of a pull request, which share one check (discard_unheld.go, runLiveFor), the save of a run this session cannot be told to drive (control.go, mayWholeSave), and a drive's claim over a run held from its own terminal, where the second read, under the run's lock, fails (control.go, claimDriverMade). Each drops the read's error, so a person refused there cannot tell what to fix; every other refusal of a claim over that read, a take-over's and a drive's start already end their reason with it. This record named three when it was filed, and left out the last.
