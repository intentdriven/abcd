---
id: dcn-2612100943131469
slug: a-vertex-block-s-host-is-refused-when
date: 2026-12-10
door: two-way
risk: low
reverse: "Move the ASCII and empty-label host checks out of vertexai.ValidateBaseURL; blocks with such hosts load again and fail, if at all, at the call."
files: ["internal/adapter/vertexai/client.go"]
on_auto: true
---
2026-12-10 — A vertex block's host is refused when the configuration is read if it holds any byte outside ASCII or still ends in a dot after one trailing dot is trimmed (or is empty after it), in vertexai.ValidateBaseURL and for the vertex kind alone, not in the shared pin: net/http maps a non-ASCII host (an ideographic full stop becomes a dot) before it dials, so the regional mismatch check would read one host and the call reach another, and a double-dot host fails only at the call; the openai kind's pin is left as it is, so no existing block changes (the step-4 security review of cf1b149, carried to step 5).
