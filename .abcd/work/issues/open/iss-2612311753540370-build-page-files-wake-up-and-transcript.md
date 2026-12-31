---
schema_version: 1
id: "iss-2612311753540370"
slug: "build-page-files-wake-up-and-transcript"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/build.md"
remedy: "Give the two steps headings of their own and name the run in the capture command; try any new wording against the old with the model that runs the prompt before it replaces it."
---

The build page puts two steps of every run under the heading for a lost connection, and its capture line names no run. The standing wake-up armed when a run starts (commands/build.md:1564) and the capture of transcripts when it completes (:1615-1627) both stand under the heading When a connection is lost (:1540). The capture command (:1618) takes no --run, and with no run in progress it falls back to the last-started run (LatestRun, internal/core/implement/loop/record.go:308), so one run's transcripts can be recorded against another.
