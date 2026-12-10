---
schema_version: 1
id: "iss-2612090343325344"
slug: "a-drive-whose-loop-panics-leaves-its"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen_test.go"
remedy: "Close the screen on the drive's panic way out as finish does, stopping its timer and drawing nothing more, so no tick outlives the drive"
resolution: "the drive's panic way out closes its screen and stops its timer, so no draw outlives the drive"
impact: fix
resolved_by:
  commit: "0df63069c"
---

A drive whose loop panics leaves its screen's redraw timer ticking, so the race lane flakes when a later test swaps the screen seams
