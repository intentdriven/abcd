---
schema_version: 1
id: "iss-2612240840385742"
slug: "the-build-that-the-hooks-start-after-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/dogfood/dogfood.go"
remedy: "Ask the load gate's disk floor before this build and wait with one line that says so, keeping the previous verified build in use until the new one is ready. The pause of iss-2612240840363326 holds this build too."
---

The build that the hooks start after a merge asks neither the disk floor nor anybody. On 24 December 2026 at 06:29 UTC the hooks built the newest default branch in the background, 452 MB in the Go store beside the program, while every session had stopped building and 13.7 GiB were free over a floor of 12 (measured). The builder in `internal/core/dogfood/dogfood.go` reads no disk figure. It also records the new tip before it builds it, so while the build runs the hooks run the installed release and not the previous verified build. About 0.5 GB for each merge, and about 10 minutes of two sessions to find what it was (estimate).
