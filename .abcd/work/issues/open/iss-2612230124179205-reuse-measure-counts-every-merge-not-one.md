---
schema_version: 1
id: "iss-2612230124179205"
slug: "reuse-measure-counts-every-merge-not-one"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "autonomous build session 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/reuse-measure/main.go"
remedy: "Have the tool take its landings from one account, named to it or read from the reports that account's landings left, instead of every merge on main; or reword the decision and criterion 6 to match the tool."
---

cmd/reuse-measure measures a different set of landings from the one criterion 6 of itd-2611011325421304 now counts. The decision dcn-2612111510316594, and the criterion restated to match it, count ten consecutive landings made from one account. The tool takes its landings from git log --first-parent --merges on the default branch (cmd/reuse-measure/main.go:355-356), whichever account made each, while with no path named it reads reports from this account's own store only (main.go:526-531 and 545-562). A merge another account landed therefore has no report here (main.go:575-579), and any such gap withholds the saving (main.go:634-636). With two accounts landing on main, the tool will usually state no saving even when one account has ten landings in a row with timed reports. Confirmed by reading the code; the tool was not run.
