---
id: dcn-2612240539186645
slug: release-v0-19-2-is-not-held-for
date: 2026-12-24
door: two-way
risk: low
reverse: "Before the tag: take pull request 2221 out of the merge queue, correct the words first and cut again. After it: ship the corrected words in the next release."
files: ["commands/agents.md", "commands/drain.md"]
on_auto: true
---
2026-12-24 — Release v0.19.2 is not held for iss-2612240537541421, a major issue known before its tag: where a subscription has paid usage credits switched on, a drive goes on past the limit of the plan for real money, and abcd reports that no money was spent. Grounds: the issue was graded major while the release pull request 2221 stood in the merge queue. The false sentence has been out since v0.16.2 and the release changes nothing about it, so holding the release would protect nobody and would keep back the repairs the release brings. The fault needs a setting the person switched on at the provider, which can be capped there. It was read in the code and the help page of the provider; no run with credits in use has been seen. What follows: one of the first changes after the release corrects the words in the drive's plan and on the two command pages, and only that change lowers the record to minor; the record stays open for the second step, in which abcd reads from the stream whether credits are in use and waits for the reset. No session starts or advises a drive that could run past a limit until whoever pays for the subscription has checked this setting at the provider.
