---
id: dcn-2612100802417790
slug: a-vertex-base-on-a-google-regional-host
date: 2026-12-10
door: two-way
risk: low
reverse: "Drop the regionalHostRe check from vertexai.ValidateBaseURL."
files: ["internal/adapter/vertexai/client.go"]
on_auto: true
---
2026-12-10 — A vertex base on a Google regional host (<region>-aiplatform.googleapis.com) whose region differs from the path's location is refused when the block is read, because Google states a regional endpoint processes the call in the host's region and ignores a conflicting location in the path, so the brief would go somewhere the block does not say; a gateway host and the multi-region rep hosts are left alone (the step-4 plan's open questions 5 and 10).
