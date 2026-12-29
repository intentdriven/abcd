---
schema_version: 1
id: "iss-2612231233573711"
slug: "a-stop-blames-an-agent-for-an-unread"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/stop.go"
remedy: "Hand settleStop the read's error beside the table, and where the table was not read end the lane's note with: whether an agent is still in its call cannot be told, since the process table cannot be read, then tableSaid(err). Say the same in limitKeepsHold, naming the lane and role. Keep the words 'an agent is still in its call' inside the stop's note, since heldBySave finds a waiting lane by them. Hold and settle exactly what is held and settled today; test both with a stand-in table that fails to read."
---

A stop and a usage limit say an agent is still in its call when all that happened is that the process table could not be read. haltRun (internal/core/implement/loop/stop.go) passes settleStop no table when its read fails, and limitKeepsHold (terminal.go) goes on without one; agentState then takes an await with a claim in its term, or a driver it cannot judge, to be in its call. Holding the lane is right, since nothing says the agent has ended. The words are not: the person waits on an agent that may be gone, and is not told that the read failed or why. Found by reading. iss-2611060835460248 is the same sentence said for another reason, a runner that returned no receipt.
