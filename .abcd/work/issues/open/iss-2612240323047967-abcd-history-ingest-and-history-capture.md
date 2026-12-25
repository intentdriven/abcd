---
schema_version: 1
id: "iss-2612240323047967"
slug: "abcd-history-ingest-and-history-capture"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/history_recovery.go"
remedy: "After the report, return an error that counts the transcripts that could not be read or stored, as the drain does. Do the same in resweep --apply when fewer files were rewritten than listed; a store that was not swept stays exit 0. Skipped and orphaned transcripts stay exit 0. Say it in commands/history.md and the history chapter. Tests, failing first: ingest one good transcript and one missing path; the good one is stored, the other named, and an error returned. The same with capture --all."
---

`abcd history ingest` and `history capture --all` exit 0 when a transcript could not be stored. `abcd history ingest` and `abcd history capture --session <id> --all` print a FAILED line for each transcript they could not read or store, and list it under `failed` in the JSON, but they exit 0. A script or an agent that reads only the exit code takes the save for complete. Ordinary causes are a transcript over the 64 MiB limit, one the redactor refuses, a full disk and a source path that does not exist. `abcd history drain` exits non-zero in the same case, and its page says so; the page says nothing about the exit of these two. `abcd history resweep --apply` has the same gap: it exits 0 when it could not rewrite a file that holds the home path. This was found by reading; no command was run. Ingest has done this since v0.9.0.
