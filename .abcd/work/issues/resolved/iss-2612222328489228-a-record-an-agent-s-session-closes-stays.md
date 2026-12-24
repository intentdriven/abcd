---
schema_version: 1
id: "iss-2612222328489228"
slug: "a-record-an-agent-s-session-closes-stays"
severity: "major"
category: "bug"
source: "review-followup"
found_during: "review of queueact-1220 (PR 2203), rounds 3 and 4"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "Keep the session and the agent mark on the closing, as a settling does; show such a record in bare abcd mode and abcd mode queue, with its steps and who closed it, until the person acknowledges it at their own terminal; carry its steps when the mode is set again; and say so on the mode page, in the away block and in the verb's help."
resolution: "The closing now keeps the session id and agent marker; bare abcd mode and abcd mode queue show an agent-closed record's steps, hand-backs, stops and closer, and setting the mode again carries them, until the person runs abcd mode back --ack, which refuses an agent's session with exit 3"
impact: fix
resolved_by:
  commit: "5c6108deb7"
---

A record of the away mode that an agent's session closes should stay in front of the person, with the steps it holds and who closed it, until they acknowledge it.
