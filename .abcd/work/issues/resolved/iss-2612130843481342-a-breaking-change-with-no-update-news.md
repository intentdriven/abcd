---
schema_version: 1
id: "iss-2612130843481342"
slug: "a-breaking-change-with-no-update-news"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut retrospective"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/afterupdate/act.go"
remedy: "Make launch ship --dry-run (and the ingest before it writes the roll) refuse a cut whose breaking records have no update-news action in afterupdate's acts table, naming each record and the file, so the gap shows before the roll rather than in the preflight after it"
resolution: "launch ship's practice run and its ingest now stop a cut in abcd's own repository whose breaking line has no complete update-news action in internal/core/afterupdate/act.go, naming each key and the file, before anything is written; the check is afterupdate.ActionGaps, which TestEveryBreakingChangeInTheDigestHasAnAction now reads too"
impact: internal
---

A breaking change with no update-news action is found only by the hour-long preflight, after the release roll: in the v0.19.0 cut TestEveryBreakingChangeInTheDigestHasAnAction failed once the roll commit had written the digest, because itd-2610240823055889 had no entry in internal/core/afterupdate/act.go; launch ship --dry-run had passed, so the roll was undone, the action added, the roll redone and preflight run again, about an hour lost.
