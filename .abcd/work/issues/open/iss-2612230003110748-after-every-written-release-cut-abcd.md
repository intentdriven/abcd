---
schema_version: 1
id: "iss-2612230003110748"
slug: "after-every-written-release-cut-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "Set the line only when the records added by the cut include a shipped intent; both places in ship.go already hold that set. Read the criterion on this line in itd-24 as covering releases that shipped an intent, and say so in the change. Test a cut that holds only a resolved issue: it prints no such line."
---

After every written release cut, abcd launch ship says a retrospective is owed and that the board will name it until it is written, even when the release shipped no intent. For such a release commands/launch.md says none is owed, abcd reflect refuses, and the board never names it. An agent that follows the line runs a command that can only fail. v0.19.1 shipped no intent, so the line was wrong for it.
