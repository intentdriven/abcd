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

Stopping a review during the connection attempt costs money on paper although the request never went out. In CallError (internal/adapter/modelapi/wire.go) the test for a cancelled context comes ahead of the test for a connection that was never made, so the error carries no mark of that. freeRound (internal/core/landreview/converse.go) then treats the round like a sent one: it books the highest possible cost for it and keeps the call record. That contradicts commands/land.md, under which nothing is charged for a request that did not reach the provider. The error is only ever on the high side. Read in the code, not run; the tests have no case of a stop while connecting.
