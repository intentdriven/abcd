---
id: dcn-2612231354308709
slug: the-merge-gate-counts-only-traced
date: 2026-12-23
reverse: "change the intent's D8 before it is built"
run: run-2612231346427278
agent: 97b817e9-53d9-4484-89ca-2c50edbac4ee
intent: itd-2612231258056955
on_auto: true
---
2026-12-23 — The merge gate counts only traced reviews unless the plugin installed on the computer is a release whose files do not yet say that its hooks keep reviewers' runs; then it judges as before and says so. Where no plugin is installed the rule holds and nothing the host ran is traced. This replaces dcn-2612231326202997, whose marker was written once and could not say whether the hooks of the session at hand keep runs, and it settles that dcn-2612231300033902's clause on a person's approval is replaced by dcn-2612231326182295. Decided by the technical facilitator on auto after the second plan review of itd-2612231258056955. Grounds: the exception ends by itself when the plugin is updated, and cannot last on a computer with no plugin.
