---
id: dcn-2612100802401894
slug: the-base-url-pin-every-provider-kind-is
date: 2026-12-10
door: two-way
risk: low
reverse: "Move ValidateBaseURL, Loopback, IsLocal and Unfence back into openaiapi and have vertexai import openaiapi; nothing else depends on where they live."
files: ["internal/adapter/modelapi/base.go"]
on_auto: true
---
2026-12-10 — The base-URL pin every provider kind is held to (https, or plain http to this machine; no credentials, query or fragment), its loopback test and the Markdown unfence move from openaiapi into modelapi (base.go), with one-line forwarding shims left in openaiapi, so the vertex adapter reaches them without importing another adapter and no copy can drift (the step-4 plan's open question 2, adr-2612081302311943).
