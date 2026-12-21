---
schema_version: 1
id: "iss-2612210144375158"
slug: "the-away-stop-check-keeps-a-branch-owed"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "In dropChecklisted, let only a row in a state other than dropped keep a branch; a dropped row whose recorded tip is missing or stale retires nothing and keeps nothing, so a drop at the current tip retires the branch"
---

The away stop check keeps a branch owed when any earlier checklist row naming it was dropped at an older tip or before dropped tips were recorded: dropChecklisted counts such a row as kept, so a later drop at the current tip never retires the branch (seen 21 Dec on a held branch with nineteen older dropped rows)
