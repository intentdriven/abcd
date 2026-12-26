---
schema_version: 1
id: "iss-2612251753375210"
slug: "a-run-has-no-stage-for-a-failed-ci-check"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-third round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightfix.go"
remedy: "Let `abcd implement step` take the log of a failed required check for a pushed lane, withdraw its merge arming and open a fix round as for a failed preflight, judged by a round of its own before the new head is pushed and armed. Test, failing first: a pushed lane given such a log gets a fix round and a review, and nothing is armed until that round has passed."
---

A run has no stage that repairs a failed check of its pull request and reviews the repair.

Before the push, a drive or a host-run build answers a failed full check with a fix round: a fresh implementer, then a round of review (`abcd implement step --preflight-failed <log>`). Once the branch is pushed that is refused. When a check then fails on the pull request or in the merge queue, the run can only arm the same head again or stop. The repair is made by hand outside the run, so the run state holds no round for that repair, and a review of it is seen on the review fact sheet at most, as dcn-2612251128172157 records. Read in the code and the command page, not run. A project whose forge runs checks that the local run does not has the same.
