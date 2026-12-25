---
schema_version: 1
id: "iss-2612232016352358"
slug: "a-lane-started-before-a-fix-on-its-base"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "When a gated test run fails, offer one command that runs the failed tests on the branch's base and says which of them fail there too."
---

A lane started before a fix on its base meets the base's failure as if it were its own. On 23 December 2026 three builders ran into the same failing test, one whose name begins `TestTerminalWriters`, because each had started before the fix for it, and each spent time finding out that the failure was not theirs (no time was measured). A failed run does not say whether the same test fails on the commit the branch was cut from, or whether a fix for it has since landed. iss-2611101319479162 asks for a command that runs new tests on the old code; this is the same run asked of a test that failed. Any project where several branches start from one base has the same.
