---
schema_version: 1
id: "iss-2612232323097349"
slug: "a-folder-is-read-only-or-the-disk"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide.go"
remedy: "Give a refusal code only to an error the core marked as a refusal; a failed read or write gets no such code and exit 1, as in `capture`. Let the lock name the file it could not open, with the home folder shortened; every command that takes a lock gains by it. Test: with a read-only record folder both commands exit 1 and name the file; with a read-only run folder `abcd build` names the lock."
---

A folder is read-only, or the disk refuses writes. `abcd decide "Tables are UTF-8"` prints the true cause and then says `the text or title has nothing to name a record by`, with the code `decide/invalid-text`, exit 2 and the advice to run `abcd decide "<text>"`. `abcd intent "..."` does the same with `intent/invalid-request`. An agent that reads the code will change a good text and try again. `abcd capture` gives exit 1 and no such code for the same failure. `abcd build` and `abcd implement step` say only `operation not permitted`, also with `--json`. All of this was tried with writes switched off. The causes: `decideRefusalCode` (`internal/surface/cli/decide.go:400`) and `intentRefusalCode` (`internal/surface/cli/cli.go:3533`) take every unknown error for a refusal of the text, and the shared file lock returns the system's error without its path (`internal/fsutil/flock.go:118`). The two codes are there since v0.18.0.

Added 24 December 2026: the same fault, at its worst, in `abcd intent consistency ingest`: every error, a failed write included, gets `intent/invalid-findings` and exit 2 (`ingestConsistency`, `internal/surface/cli/intent_consistency.go`), so an agent would change good findings. Two milder places: `specRefusalCode` in `cli.go` gives an unreadable file at `spec close` the code `spec/invalid-request`, and `banlistRefusalCode` in `banlist.go` gives a failed write `banlist/invalid-store`, both with exit 2. Repair them with the two named here. Read in the code.
