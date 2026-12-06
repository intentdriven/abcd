---
schema_version: 1
id: "iss-2612041944364327"
slug: "no-abcd-command-prints-the-whole-command"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "away-mode surge, load investigation"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Give explain a whole-tree form (for example explain --tree, with --json) printed from the command tree the binary already holds, and point the SCRATCH rule's helper-script line at it."
---

No abcd command prints the whole command tree, so an agent that needs it writes its own recursive walk over --help output. On 2026-12-04 one such walk read a Usage line as a sub-command, recursed without end for hours, and starved every load-gated run on the machine.
