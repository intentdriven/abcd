---
schema_version: 1
id: "iss-2612081212130966"
slug: "the-ci-limits-reading"
severity: "minor"
category: "future-work-seed"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/dashboard/server.go"
remedy: "When the dashboard's facilitator view lands with its status tiles, add a CI limits tile of the 'only says' kind that reads cilimits.ReadCache and draws each warning's setting, margin and predicted date, turning to the warning kind while a warning holds, with a test that the tile and the board row read the same figures."
---

The CI limits reading (iss-2612060929398072) has no dashboard tile: the person ruled on 8 December that the technical facilitator's dashboard records and shows each CI time limit's current setting, the warning when measured run times near it, and the predicted date the trend reaches it, reading the same figures as the CLI warning. The dashboard in internal/surface/dashboard still serves only its step-1 page naming the person let in, with no project content, no facilitator view and no tile code; the tile kinds exist only in itd-2610032150577708's decisions 49 and 50. So the first slice of the CI limits work shows its figures on ahoy --remote and the bare board only, and keeps them in the local tier (.abcd/.work.local/ci-limits.json) for the tile to read.
