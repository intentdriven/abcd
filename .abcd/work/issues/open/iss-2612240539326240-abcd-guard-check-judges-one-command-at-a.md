---
schema_version: 1
id: "iss-2612240539326240"
slug: "abcd-guard-check-judges-one-command-at-a"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard.go"
remedy: "Let `abcd guard check` take a file of cases, one command each, and print one verdict for each, so that two builds can be compared by their output. The file is JSON, one object a line, so a case can hold line breaks. A test gives three cases and reads three verdicts in order."
---

`abcd guard check` judges one command at a time, so checking many cases is a script written each time. On 23 and 24 December 2026 such a helper was built by hand three more times: a file of cases, judged by several builds, with the differences listed; and one that asks about every line of a script. Any project that changes its guard rules has the same.
