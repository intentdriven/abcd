---
schema_version: 1
id: "iss-2612160446186779"
slug: "abcd-implement-load-narrow-does-not"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/machineload/narrow.go"
remedy: "IsNarrowCommand also admits go test's own -C <dir> and -C=<dir> flags placed after test, as it already admits go -C <dir> test, so the same few-package run is narrow with the flag in either place go accepts; a fail-first test covers both spellings"
resolution: "The narrow gate admits go test's own -C <dir> and -C=<dir> as the first flag after test, as well as go -C <dir> test; a second -C, one later in the line and one with no folder stay whole runs."
impact: fix
---

abcd implement load --narrow admits go -C <dir> test as a narrow run (IsNarrowCommand in internal/core/machineload/narrow.go) but not the same flag placed after test, as in go test -C <dir>. On 16 December a reviewer sub-agent, whose shell working directory resets between calls, ran a single test as: abcd.sh implement load --wait --narrow -- go test -C <worktree> -count=1 -run <one test> ./internal/surface/cli/. The gate queued it as a whole run behind three preflights, so the review finished without a result and the run was left waiting until it was stopped. The -C form is the natural one for an agent whose cwd does not persist.
