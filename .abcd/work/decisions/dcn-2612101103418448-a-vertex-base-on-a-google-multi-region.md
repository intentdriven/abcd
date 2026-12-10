---
id: dcn-2612101103418448
slug: a-vertex-base-on-a-google-multi-region
date: 2026-12-10
door: two-way
risk: low
reverse: "Drop repHostRe from the agreement loop in vertexai.ValidateBaseURL."
files: ["internal/adapter/vertexai/client.go"]
on_auto: true
---
2026-12-10 — A vertex base on a Google multi-region host (aiplatform.<loc>.rep.googleapis.com) whose location differs from the path's location is refused when the block is read, as a regional host's is under dcn-2612100802417790, which had left the rep hosts alone: the rep host is as much a statement of where Vertex processes the call as the regional one, so a us host with a path naming eu would send the brief somewhere the block does not say. The match takes any location label, not only us and eu, so a locational rep host Google adds later is held to the same agreement; a gateway host stays unjudged. Carried as a low finding from the step-5 security review into step 6 of spc-2612081304326083.
