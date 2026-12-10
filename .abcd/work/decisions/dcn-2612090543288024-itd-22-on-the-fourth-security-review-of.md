---
id: dcn-2612090543288024
slug: itd-22-on-the-fourth-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision naming the rungs a host's shim has"
on_auto: true
---
2026-12-09 — itd-22, on the fourth security review of the plan, the hostile ABCD_HOST runs drive every rung of every shim. The hook-corpus run with ABCD_HOST cleared and its two runs under a hostile inherited value, one naming another declared host and one naming none, are each made once for every rung a shim has: the plugin's own binary; an accepted PATH binary, with the plugin's binary absent and the stand-in recorded in the path-entry record; and a dogfood build that the plugin's binary names. Every case on every rung must give the reference host's answer, so a shim that sets ABCD_HOST where it runs one binary and defers to the environment where it runs another fails the check, naming the host and the rung. This replaces the plugin-binary rung alone, the only one a temporary plugin root makes live. Grounds: the review found the hostile runs reached that one rung, so a generated shim deferring on its PATH or dogfood rung passed every required check, and once a second host is declared an inherited value could pick the wrong profile on a machine where that rung is live, where a tool the guard cannot place runs with exit 1. Reverse: a host whose shim has no PATH or dogfood rung, and a decision naming the rungs its runs cover. (Amended 2026-12-09, on the fifth security review: the runs are made per setup and the rungs stated per shim, the reference session-start shim having no PATH rung and answering that setup as the reference shim does, and a failing dogfood build is a fourth setup, so the site where a shim runs the installed binary after its dogfood build failed is reached under both hostile values; dcn-2612090619278584.)
