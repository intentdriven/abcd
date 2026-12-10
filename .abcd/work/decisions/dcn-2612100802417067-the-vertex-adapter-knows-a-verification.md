---
id: dcn-2612100802417067
slug: the-vertex-adapter-knows-a-verification
date: 2026-12-10
door: two-way
risk: low
reverse: "Add an explicit verify option to modelapi.CallOptions and test it in vertexai.admit instead of contract == nil."
files: ["internal/adapter/vertexai/stream.go"]
on_auto: true
---
2026-12-10 — The vertex adapter knows a verification call by its nil output contract, which modelapi.Client already defines as a verification call, and admits empty text under finishReason MAX_TOKENS for that call alone; no new option is added to the seam (the step-4 plan's open question 4).
