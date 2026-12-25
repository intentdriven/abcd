---
schema_version: 1
id: "iss-2612250401215066"
slug: "a-drive-that-waits-for-disk-space-does"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_disk.go"
remedy: "Ask go afresh at each of the drive's own looks. Test, failing first: with GOENV naming a file in the test's own folder from the start, two looks in one process with the cache's place changed in that file between them judge the new volume at the second."
---

A drive that waits for disk space does not notice a Go build cache moved with `go env -w GOCACHE=...`. The kept answer to where the cache is (goCacheDir in internal/core/implement/load_disk.go) is asked again only when the environment changes, and `go env -w` changes a file, so a long drive goes on judging the old volume: it waits on, or pays an agent too early. Nothing is lost. Read in the code.
