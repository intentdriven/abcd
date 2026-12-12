---
schema_version: 1
id: "iss-2612100534332152"
slug: "the-status-line-chip-s-red-waiting-words"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/statusline/badge.go"
remedy: "Record a ruling on the red waiting words or pick colours that clear 4.5 to 1, then pin the chosen pairs in the status line's contrast test."
---

The status-line chip's red waiting words fall below the 4.5 to 1 contrast bar every other chip pair is held to: the red on yellow is about 3.85 to 1 and the red on grey about 3.51 to 1, by hand calculation. The spec prescribes these colours (decision 38), so the code follows the record, but no test holds or exempts them, and a low-vision reader gets the weakest contrast exactly while waiting shows.
