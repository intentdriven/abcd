---
id: dcn-2612050806107004
slug: the-early-headless-messages-work-on
date: 2026-12-05
---
2026-12-05 — The early headless-messages work on drivetui-b10 (step 10 of spc-2611251808081374, the driveproto package) is not merged into Milestone B: it stays on its branch for the follow-on spec the close mints with its remainder, as dcn-2612021739062131 split the spec. Grounds: Milestone B lands steps 1 to 9; driveproto merged now would be a package nothing calls, which the wired-or-it-is-not-done boundary refuses, and the headless half wants its own security review. Cost: the follow-on builder rebases drivetui-b10 onto whatever Milestone B lands. To reverse: build steps 10 to 12 on Milestone B before the close and close without the remainder.
