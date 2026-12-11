---
id: dcn-2612100802393508
slug: the-vertex-adapter-shapes-a-block-s-base
date: 2026-12-10
door: two-way
risk: low
reverse: "If a live call shows Vertex refuses an API key on the projectful path, change vertexai.BaseURL to return the express base https://aiplatform.googleapis.com/v1 (and, if needed, callURL), keep ValidateBaseURL admitting existing blocks, and update the adapters brief page; no caller changes."
files: ["internal/adapter/vertexai/client.go"]
on_auto: true
---
2026-12-10 — The vertex adapter shapes a block's base address in one function, vertexai.BaseURL (global host for the global location, the location's regional host otherwise, each with the path /v1/projects/<project>/locations/<location>, as spc-2612081304326083 says), and composes each call's address in one function, callURL; ValidateBaseURL admits both the projectful path and express mode's bare /v1. Grounds: Google's express-mode reference verifies an API key in x-goog-api-key on the projectless /v1 path, but no Vertex page shows an API key accepted on the projectful path, and the fakes prove only abcd's half, so the shape is kept where a live check can switch it without touching a caller (spc-2612081304326083 step 4, itd-2612081243126597).
