---
schema_version: 1
id: "iss-2612232323006058"
slug: "after-abcd-site-setup-and-before-the"
severity: "nitpick"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/summary/summary.go"
remedy: "Fit the lines under a table to the window, up to the layout's limit of 52 columns, and not to the table. Test: `abcd site` with one chapter and no build shows both names whole at 80 columns, and no line passes the limit."
---

After `abcd site setup` and before the first `abcd site build`, the screen of `abcd site` shows `Issue…` and `Decision…` in place of `Issue ledger` and `Decision log`, and `not publ…` for `not published`. It does so in a window of 40 columns and in one of 160. `Render` in `internal/surface/cli/summary/summary.go` (line 614) fits the lines under a table to the width of that table, and here the table is the single line `1 chapter`. After a build the table is wider and the words are whole. Seen. Since v0.18.3.
