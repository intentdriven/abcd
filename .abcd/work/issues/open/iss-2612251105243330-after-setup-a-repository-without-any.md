---
schema_version: 1
id: "iss-2612251105243330"
slug: "after-setup-a-repository-without-any"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "record review of 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_summary.go"
remedy: "When a repository has no intent yet, invite the person to write one: either a single line on the status board or an entry in the menu planned beneath it (itd-2610031215002409). That menu's limits still apply: four entries at the very most, with Nothing for now at the end, and it is not shown when no one is there to reply. Declining leaves the repository untouched."
reported_in: ["https://github.com/intentdriven/abcd/issues/2142"]
---

After setup, a repository that has no intent shows a status board whose counts are all zero (building, ready to build, parked), and neither setup nor the board offers to write down a first intent. itd-21 does not cover this: it scaffolds an empty directory and refuses one that holds source. Reported in https://github.com/intentdriven/abcd/issues/2142. Please credit whoever reported this in the same change that fixes it.
