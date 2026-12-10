---
id: dcn-2612100802431578
slug: a-vertex-http-400-whose-google-error
date: 2026-12-10
door: two-way
risk: low
reverse: "Drop keyInvalid from vertexai.hint."
files: ["internal/adapter/vertexai/client.go"]
on_auto: true
---
2026-12-10 — A vertex HTTP 400 whose Google error details carry an ErrorInfo reason API_KEY_INVALID takes the refused-key hint of a 401 or 403, since Google's APIs commonly answer an invalid key with 400; a 400 without that reason keeps no hint (the step-4 plan's open question 8). The 400 shape is not confirmed on Vertex's own pages.
