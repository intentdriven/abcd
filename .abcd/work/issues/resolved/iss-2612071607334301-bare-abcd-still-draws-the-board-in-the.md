---
schema_version: 1
id: "iss-2612071607334301"
slug: "bare-abcd-still-draws-the-board-in-the"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_summary.go"
remedy: "Draw the product view as a summary like the facilitator's: title with the view in grey, warnings, building grouped by kind, ready with the next one up, parked, the facilitator mode, the copy in use without its commit, one Run line, and the items behind --list"
resolution: "Bare abcd draws the product view as a summary in the approved style, with the items behind --list and no commit in either title"
impact: fix
resolved_by:
  commit: "998cae804"
---

Bare abcd still draws the board in the old prose style: no empty line and no title, a commit hash beside the copy in use, one cut issue sentence per building item, and a facilitator line that wraps
