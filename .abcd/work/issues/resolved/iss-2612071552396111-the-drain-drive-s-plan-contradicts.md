---
schema_version: 1
id: "iss-2612071552396111"
slug: "the-drain-drive-s-plan-contradicts"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "person ran abcd drain --drive"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Say one cap: either the drive's no-cap overrides the drain's recorded cap and the drain line drops it or says it is lifted for this drive, or the recorded cap holds and the cap line says how many lanes are left (11 of 200); test the plan render for a drain with a recorded cap"
resolution: "The plan's cap line names the cap of the drain in progress, which holds, with its lanes left and the drive's next drain after it"
impact: fix
resolved_by:
  commit: "492a4c733"
---

The drain drive's plan contradicts itself about the cap: its cap line says none, the drive opening lanes until its end time, while the drain line beneath it, read from the drain in progress since 7 Nov, says a cap of 200 lanes with 189 opened, so the person cannot tell whether the drive stops after eleven more lanes.
