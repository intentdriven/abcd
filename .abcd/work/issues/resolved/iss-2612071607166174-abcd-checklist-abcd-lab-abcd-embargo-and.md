---
schema_version: 1
id: "iss-2612071607166174"
slug: "abcd-checklist-abcd-lab-abcd-embargo-and"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/checklist.go"
remedy: "Draw each bare verb as a summary through the shared renderer: counts by state or layer with a grey command per group and one Run line, the rows behind --list, --state or banlist list, safety notices as short warnings, and --json unchanged"
resolution: "Bare checklist, lab, embargo and banlist now draw summaries through the shared renderer, with the rows behind --list, --state or banlist list and --json unchanged"
impact: fix
resolved_by:
  commit: "6598335ad"
---

abcd checklist, abcd lab, abcd embargo and abcd banlist still print the old prose style: checklist prints every item with every field and a session id under a timestamped header, lab a pin hash and the full question per row, embargo and banlist an instruction sentence or a reach paragraph per row, all past 52 columns
