---
schema_version: 1
id: "iss-2701011407312832"
slug: "refused-step-leaves-its-preflight-note"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/build.go"
remedy: "Judge the stop mark, the stop and the pause before NotePreflightFailed writes, or write the note inside the move of the step; test first that the command on a paused run is refused and leaves no preflight_failed in the state."
---

abcd implement step --preflight-failed writes its failure note into the run state before a stop or a pause is judged. The note is written at internal/surface/cli/build.go:1675-1678 and loop.Drive refuses a stopped or paused run only afterwards, so the command says that the step opens a fix round, is then refused and leaves the note behind. A later step opens that round although the command that noted the failure did not succeed.
