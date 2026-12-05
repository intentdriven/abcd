---
schema_version: 1
id: "iss-2612031237052170"
slug: "the-loop-package-s-simulated-long-run"
severity: "major"
category: "process"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "End each simulated run at the event its test asserts, hand the commit-msg hook a binary built once per test process, and deal the test processes by measured weight rather than round-robin by name"
resolution: "The long-run loop tests take fewer looks or stop at the event they assert, the outbound abcd is built once per test process and handed to the commit-msg hook, and testshard deals the processes and parts by a committed weight table"
impact: internal
---

The loop package's simulated long-run tests do real git work on every simulated tick, so a handful of them start thousands of git processes each, and with the commit-msg hook test building abcd twice and the test processes dealt round-robin by name, the macOS suite's loop shards approach their timeout
