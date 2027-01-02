---
schema_version: 1
id: "iss-2701020404127646"
slug: "stop-while-connecting-is-charged"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/modelapi/wire.go"
remedy: "Keep the never-connected answer on a cancelled call, so the request is counted as free; test first a stop that lands while the connection is being made."
---

A review stopped while its request is still connecting is charged as if the request had been sent. CallError (internal/adapter/modelapi/wire.go) answers a cancel before it looks at whether the call ever connected, so freeRound (internal/core/landreview/converse.go) does not see a request that never arrived: the round is charged the most it could have cost and the record of the call is kept. commands/land.md says a request that never arrived is free. The figure is too high, never too low. Read in the code, not run; no test covers a stop during the connection.
