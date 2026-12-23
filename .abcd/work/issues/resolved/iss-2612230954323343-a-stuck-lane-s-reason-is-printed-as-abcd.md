---
schema_version: 1
id: "iss-2612230954323343"
slug: "a-stuck-lane-s-reason-is-printed-as-abcd"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "code review of the intent lane's hand-back wording, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/handback.go"
remedy: "Quote the reason of a stuck lane in both lines where they print it, and say in commands/drain.md that it can carry a program's output. Leave the stored reason as it is: laneBackWords recognises a stuck lane by the refusal its reason ends with. Test both lines."
resolution: "The drain's summary line, the step's own summary, the drive's lines and the issue's handed_back: field quote a stuck lane's reason and, where they give it, why its refusal cannot change. A drive's line that leaves out a host session's command leaves out or keeps a quoted text whole. The drain page says it can carry what git, a hook or the forge printed. The stored reason is unchanged."
impact: fix
---

A stuck lane's reason is printed as abcd's own words though it can carry another program's output. When a lane keeps meeting the same refusal, stuckReason in internal/core/implement/loop/stuck.go puts the refusal's text in the hand-back, and a refusal can hold what git, a repository's hook or the forge wrote to stderr. DrainSummaryLine and handBackSummary print it unquoted, and commands/drain.md says the reasons of those rows are abcd's own words.
