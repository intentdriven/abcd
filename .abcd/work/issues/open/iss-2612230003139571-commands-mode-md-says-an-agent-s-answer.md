---
schema_version: 1
id: "iss-2612230003139571"
slug: "commands-mode-md-says-an-agent-s-answer"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/mode.md"
remedy: "Correct that sentence in commands/mode.md: the triage verdict and guard settings read the mode on origin, while a hand-back is answered on this copy's last fetch, nothing refuses it there, and the merge gate checks origin when the answer lands. Leave abcd decide as it is, since it works offline today."
---

commands/mode.md says an agent's answer to a question a drain hands back is checked against the facilitator's mode on origin, fetched at the time. It is not: abcd decide reads the mode as this copy last fetched it, uses it only to mark the decision, and refuses nothing. An agent relying on the page expects a stale copy to be caught here. The merge gate does read origin, so the answer still cannot land without that check.
