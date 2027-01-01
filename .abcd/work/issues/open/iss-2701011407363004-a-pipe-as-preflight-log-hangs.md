---
schema_version: 1
id: "iss-2701011407363004"
slug: "a-pipe-as-preflight-log-hangs"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "Look at the path before opening it, or open it without blocking and then check its mode; test first that a pipe is refused at once."
---

A named pipe given to abcd implement step --preflight-failed makes the command wait until something writes to the pipe. readPreflightLog opens the path first and only then asks whether it is a regular file (internal/surface/cli/build.go:1755-1764), and opening a pipe to read blocks. The refusal written for such a path is never reached.
