---
schema_version: 1
id: "iss-2612071545165317"
slug: "the-board-ahoy-and-abcd-update-tell-the"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "/abcd:abcd board after a /plugin update, 2026-12-07"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/level.go"
remedy: "Read the committed settings for the copy's scope at HEAD; a copy they enable is declared, is no gap and gets no uninstall command, and abcd update keeps levelling it (dcn-2612071544547822)."
resolution: "ahoy, the board and abcd update name no gap for a copy the committed settings enable, and abcd update still levels it"
impact: fix
---

The board, ahoy and abcd update tell the person to uninstall a project-scope abcd plugin copy that the repository's own committed settings enable, with claude plugin uninstall --scope project --keep-data. The host recreates a copy the committed settings declare, and the uninstall edits a tracked file, so the advice cannot work. Seen on 7 Dec 2026 in this repository, whose committed .claude/settings.json enables abcd@abcd-marketplace for hosted sessions.
