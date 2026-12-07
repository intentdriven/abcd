---
id: dcn-2612071727388926
slug: where-board-1207-and-versions-1207-meet
date: 2026-12-07
door: two-way
risk: low
files: ["internal/surface/cli/board_summary_test.go", "internal/surface/cli/ahoy_copies_test.go", "commands/abcd.md"]
on_auto: true
---
2026-12-07 — Where board-1207 and versions-1207 meet in the style-1207 batch, both survive: the board's terminal summary leads its warnings with the notice naming the abcd copy behind (versions-1207, dcn-2612071545079102) and names the copy in use as its last count with the title left as the view alone (board-1207, dcn-2612071607407372). The facilitator summary test checks the notice under the bare title and the in-use count after the table; the front-door test's terminal loop checks the in-use count and the notice, and refuses the bare Plugin copies differ warning; the board page lists the in_use fields of both branches beside the summary's last count.
