---
schema_version: 1
id: "iss-2612311753335911"
slug: "files-read-count-checks-every-path"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/codex_answer.go"
remedy: "Index the shown names once and look up only the candidates a line can end at, keeping the longest-name and duplicate rules; a test sees the comparisons about double when the paths double."
---

Counting what a Codex return says of each file compares every line of its section with every path of the change. filesSpokenOf (internal/core/landreview/codex_answer.go:93) compiles one expression for each path (:108-111) and then tries each section line against all of them (:114-127). A change of 2,000 paths answered one line a path takes four million comparisons, while the Codex profile is held. Read from the code, not run.
