---
schema_version: 1
id: "iss-2612230851270175"
slug: "the-next-step-abcd-gives-after-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/next.go"
remedy: "Add --by \"<who decided>\" to the template in next.go, and say in the step's text that the verdicts other than vulnerability also need their reason flags. Test: the next step of embargo intake, filled in for a vulnerability verdict, gets past the required flag checks."
---

The next step abcd gives after abcd embargo intake leaves out the required --by, so the dry run it names is refused for every verdict. The template in next.go carries only the advisory id, the verdict and --dry-run. The dry run makes the same checks as the triage, and triage.go requires who decided. Three of the four verdicts also need reason flags, and their first refusal names those instead. The command's own text output already shows --by. Each refusal names the missing flag, so a retry or two fixes it. This was found by reading; no embargo command was run. It affects a caller who follows the next steps list and fills only the placeholders.
