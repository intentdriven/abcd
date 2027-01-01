---
schema_version: 1
id: "iss-2701011407370298"
slug: "long-preflight-log-opens-mid-line"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "Read one byte more than is kept and let tailOf cut; test first that what is read from an oversized log opens on a whole line."
---

When a preflight log is larger than 256 KiB, what abcd keeps of it opens partway through a line. readPreflightLog seeks to exactly the last 256 KiB (internal/surface/cli/build.go:1765-1771), so tailOf, which would cut at the start of a line (internal/core/implement/loop/preflightfix.go:116-129), gets nothing over its limit and keeps the fragment. The agent that repairs the head reads a first line that starts halfway.
