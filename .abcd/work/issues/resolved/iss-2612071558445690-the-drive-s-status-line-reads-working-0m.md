---
schema_version: 1
id: "iss-2612071558445690"
slug: "the-drive-s-status-line-reads-working-0m"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/bars.go"
remedy: "Label the fraction (0 of N lanes) or drop it until lanes open, and show the stage while there are no lanes (judging 988 issues); test the status line before the first lane opens"
resolution: "Until the first lane is taken the status bar names the stage, judging the issues it counted or no lanes yet, in place of a bare 0/0 and nought counts"
impact: fix
resolved_by:
  commit: "6bce81155"
---

The drive's status line reads working 0m 0/0, 0 landed, 0 in hand, 0 queued while the drain judges 988 eligible issues: the bare 0/0 names no unit, and nothing says the drive is judging, so a person sees a run that appears to have nothing to do.
