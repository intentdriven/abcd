---
schema_version: 1
id: "iss-2612310323118379"
slug: "drain-says-nothing-to-drain-over-a-copy"
severity: "nitpick"
category: "ux"
source: "review-followup"
found_during: "review of the placement repair"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/history.go"
remedy: "Placement reports the copies it passed over, and the drain names them instead of saying there is nothing to drain"
---

abcd history drain can pass over a pending copy that was staged again while it was being filed, and then say there is nothing to drain though the copy still waits. The staged listing counts it and the next session start files it.
