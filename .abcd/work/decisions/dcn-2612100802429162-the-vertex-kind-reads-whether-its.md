---
id: dcn-2612100802429162
slug: the-vertex-kind-reads-whether-its
date: 2026-12-10
door: two-way
risk: low
reverse: "Make the vertex kind's Local answer false whatever the address."
files: ["internal/core/oracle/kinds.go"]
on_auto: true
---
2026-12-10 — The vertex kind reads whether its address is on this machine as every kind does (modelapi.IsLocal), since it is a fact about the address; a vertex block holds no local pin, so a loopback vertex block's record gains only the local fields' reasons (the step-4 plan's open question 6).
