---
schema_version: 1
id: "iss-2612210147010741"
slug: "abcd-checklist-add-and-set-overwrite-a"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/checklist.go"
remedy: "When the checklist files exist and neither decodes, refuse the write (no file changed), naming both files and saying a newer abcd may have written them, so the person updates or repairs; keep starting a new list only where no checklist file exists"
resolution: "add and set refuse with checklist/unreadable and write nothing when a checklist file exists and neither file can be read; a new list starts only where no checklist file exists"
impact: fix
resolved_by:
  commit: "7878401e04"
---

abcd checklist add and set overwrite a checklist they cannot decode: when checklist.json and checklist.last-good.json both exist and fail to decode (an older abcd meeting a key a newer one wrote, such as dropped_heads), the write starts a new list and replaces both files, so every item is lost with no copy kept. On 21 Dec a two-day-old source build did this to a 1,180-item checklist after a current build had recorded dropped tips
