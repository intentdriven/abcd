---
id: dcn-2612082322134408
slug: a-walled-stage-whose-start-up-report
date: 2026-12-08
door: two-way
risk: low
reverse: "Loosen this to admit a report with no plugins field only if the pinned harness is shown to omit the field on stage launches; then treat its absence as an empty list for stage launches alone and keep the proof's requirement"
files: ["internal/core/runner/wall.go", "internal/core/runner/claude.go"]
on_auto: true
---
2026-12-08 — A walled stage whose start-up report names no plugins list fails as refused, as the live proof does, rather than passing unjudged. Grounds: the proof already requires the list, and the plugins wall admits nothing it has not judged, so a stage that reports no plugins gives no evidence that only the harness's own loaded; a missing field is read as unjudged, never as empty. The same holds for a start-up report that cannot be read and for a stage that writes none; a stage that already failed on its own account keeps that reason.
