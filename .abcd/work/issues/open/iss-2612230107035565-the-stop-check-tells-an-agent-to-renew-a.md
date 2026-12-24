---
schema_version: 1
id: "iss-2612230107035565"
slug: "the-stop-check-tells-an-agent-to-renew-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "In autonomy/owedread.go, name abcd reserve --renew with the id for an issue or an intent, and keep the short form for releases. Name --renew in the refusal as well (claim/prepare.go, about line 318), and give the full form in the similar advice in autonomy/judge.go. Add a test that passes each command a stop reason names through the reserve command's own checks."
---

The stop check tells an agent to renew a reservation with a command that is refused. It names abcd reserve and the record's id, but for an issue or an intent that form needs the paths of the work. The refusal asks for those paths and never mentions --renew, which is the command that works. An agent that follows the refusal and names fewer paths than before gives up the others, with only a warning.
