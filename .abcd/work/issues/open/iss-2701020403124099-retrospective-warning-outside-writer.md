---
schema_version: 1
id: "iss-2701020403124099"
slug: "retrospective-warning-outside-writer"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_retrospectives.go"
remedy: "Move retrospectivesWarning into board_summary.go, or add its file to terminalWriterFileSets, and see the guard test read it before relying on it."
---

The summary warning for an owed retrospective, which names abcd reflect, is built by retrospectivesWarning in internal/surface/cli/board_retrospectives.go. The tests that hold terminal writers to the promise of a summary read only the files matching *_summary.go, barestate.go and record_open.go (terminalWriterFileSets in terminal_writers_test.go), so they never look at this function. Nothing is wrong on screen today; a later change could let the warning print unprepared text or a command that does not exist, and no test would fail.
