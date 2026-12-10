---
id: dcn-2612091939492200
slug: itd-22-on-the-security-review-of-the
date: 2026-12-09
door: two-way
risk: low
on_auto: true
---
2026-12-09 — itd-22, on the security review of the plan at 7a10517, each host adoption intent declares its host supported only in a change that cites a dated live note for that harness version showing a call the guard denies left unrun, a call the shim holds left unrun, and a call the guard passes still meeting the host's own permission prompt; the four host drafts carry it as a scope item and a seeded criterion. Grounds: every required conformance check reads a host's answers back through that host's own profile and every check that runs the real harness is informative, so a profile whose model of the host is wrong (agy logs a failed hook and fails open) could pass every required check while a held call runs; the antigravity runner already admits an agy version only on a committed passing log of its live run (dcn-2612090233571704), and the plugin's move to supported had no equivalent. Reverse: a required check that runs each host's own harness in the test suite, which would make the note redundant.
