---
schema_version: 1
id: "iss-2612230245076409"
slug: "a-status-badge-that-an-agent-sets-when"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/mode/question.go"
remedy: "Waits on a ruling by the product thinker: when an agent sets the badge at a stop that is not a question and its session then ends, should the next session start clear it? If no, say on commands/mode.md and in the brief's chapter on the board that such a state survives, and that an agent which finds one with nobody waiting sets it to managed. If yes, record the id of the session that set it in a file of its own. Do not use the question marker for that, because it would also clear the badge at the person's next message. Never clear a state a person typed in a plain terminal, and leave out the outage stop in commands/build.md, which is meant to outlast its session."
refines: [iss-168]
---

A status badge that an agent sets when it hands a step to the person stays on after that agent's session has ended. The agent sets it with abcd mode <role>, as commands/mode.md and commands/intent.md tell it to, and has to set it back itself. A session that crashes never does, and the next session start leaves it alone, so the badge says that someone is waited for until abcd mode managed is run. A session start clears only a state that an agent's question set (iss-2609291032194222, dcn-2611281201529151, confirmed in dcn-2611281615258288) and takes every other one for a person's. None of these names a state that an agent set without a question.
