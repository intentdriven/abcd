---
schema_version: 1
id: "iss-2612230003549735"
slug: "the-help-for-abcd-checklist-list-says"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/checklist.go"
remedy: "Correct the flag's usage and the verb's long help in internal/surface/cli/checklist.go to id and state, with the title behind abcd checklist show and --json, and regenerate docs/reference/cli/commands.md. commands/checklist.md is already right."
---

The help for abcd checklist --list says each item is shown with its id, state and title, but the title is not shown. Leaving it out is the decided behaviour (dcn-2612071607259284); only the help was not changed. The published reference page repeats it in two places.
