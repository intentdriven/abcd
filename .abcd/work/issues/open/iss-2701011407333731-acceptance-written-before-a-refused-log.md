---
schema_version: 1
id: "iss-2701011407333731"
slug: "acceptance-written-before-a-refused-log"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "Read and judge the log before the acceptance is written; test first that an empty log given with --accept-config-change leaves the run state as it was."
---

With --accept-config-change and --preflight-failed together, a log that cannot be used is refused with the words that nothing was changed, after the acceptance has already been written. The acceptance is recorded at internal/surface/cli/build.go:1601 and the log is read only at line 1632. The person believes the change to the git settings still waits for them, while the run no longer asks about it.
