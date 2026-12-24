---
schema_version: 1
id: "iss-2612231534251443"
slug: "a-review-folder-holds-no-test-output-and"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Give every review folder the evidence: the commit, the changed lines since the last look, the base's version of each changed file, the result of each test run with the commit it judged, a built program, and one command that runs a named test on a copy inside a sandbox."
---

A review folder holds no test output and no program built from the commit under review, so reviewers read for what one run would show and build the same tools again: a sandbox that denies writes and network, a throwaway repository, a harness lifted out of a test. On 23 December 2026 eight of ten reviewers reported this (counted from their reports), and two test failures were found by reading alone. abcd's own round folder holds the brief it renders and the reviewer's return, with the diff in the request where the reviewer route takes it; it holds no base version of a changed file, no test result and no program. Any project whose changes are reviewed by agents pays the same, once for each reviewer.
