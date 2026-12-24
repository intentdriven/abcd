---
schema_version: 1
id: "iss-2612232004478894"
slug: "an-agent-s-session-that-has-a-cold"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reading/ingest.go"
remedy: "First, have `abcd reading assemble`, run by an agent's session in a main checkout, say before a model is paid that the ingest will be refused there and to assemble in a worktree; say it, do not refuse. Second, when an ingest or `--dispatch` in a linked worktree does not find the run, read it from the main checkout's local tier through the same bounded read and checks, the hash included. Keep the refusal; add the hand copy to `commands/reading.md`. Test: assemble says nothing today; assemble in a main checkout, then ingest from its worktree, exit 2 today."
---

An agent's session that has a cold reading made from a main checkout is sent by `abcd reading ingest` to a worktree where the run is missing (exit 2), and may then have the reading made and paid for again. `abcd reading assemble` is allowed in the main checkout and parks the run in its local tier; `resolveParkedManifest` reads only the tier of the checkout it runs in. Nothing is lost: copying `.abcd/.work.local/scratch/reading-runs/<run>/` into the worktree by hand lets the ingest succeed. A second paid reading is possible, not certain. `--dispatch` refuses before sending, so it spends no call. A `--dry-run` passes and gives no warning (see iss-2611011155020210). Seen in a run of the built program in a scratch repository.

Added 24 December 2026: `abcd scribe` has the same pair. An agent's session may run `scribe assemble` in a main checkout, which parks the context there. `scribe ingest` is then refused there, and in a worktree it does not find the run (`internal/surface/cli/scribe.go`, `internal/core/scribe/ingest.go`). No work is lost: `--context` with the path of the parked context works from the worktree, since the manifest is read beside it. Let assemble say the same sentence as the reading, and let the refusal name `--context`. Read in the code.

Added 24 December 2026: When a worktree ingests or refuses a run it read from the main checkout, write that into the parked run's folder there. Ask that mark, with `runOutcome`, before the send, before the ingest and in bare `abcd reading`, since the record stands only on that worktree's branch until it merges. Test: two worktrees, one run, one paid call.
