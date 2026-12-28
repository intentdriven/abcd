---
schema_version: 1
id: "iss-2612280851133509"
slug: "silent-agent-test-needs-a-start-under"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal_longrun_test.go"
remedy: "Make the hang a stand-in held before it does anything, and end the first run at its first wait."
resolution: "The hang is now a stand-in held before it does anything, set by the test, and the first run ends at its first wait, so nothing asks the stand-in to get anywhere within the 200 ms limit. The launch limit's two other uses give every launch after the first the same hanging line, so by their scripts a launch cut before it takes its line comes to the same as one cut after; they are unchanged."
impact: internal
---

TestASilentAgentIsAHangWithRecovery failed on a Mac job of the v0.19.3 release (run 52247055254, attempt 1, job macos-suite-3, main 0bc12bb839, 28 December 2026, after 1416 s): "the run waits with no deadline", every implementer launch cut off at the 200 ms hang limit until the test's guard ended it at its 300 waits. Run 52212081025 the night before had passed all five Mac jobs, the three that run this package's tests among them. The cause is read from the log and the code, not measured on that machine: the test retried the hanging launch until the stand-in's own count said the hang had taken its line of the script, so a machine that takes longer than 200 ms to start the stand-in never got there. Holding the stand-in's start for 1 s reproduces it (298 launches cut off, the same message).

## Grounds

- pursued: the test no longer depends on how fast a machine starts the stand-in; it failing again with no wait deadline, or passing with the hang limit not cutting the launch, would show it wrong
