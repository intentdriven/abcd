---
schema_version: 1
id: "iss-2612310323067122"
slug: "dropping-an-old-copy-can-remove-an-open"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the placement repair"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/pending.go"
remedy: "Write the session's repository note before placement runs, and have the drop keep a marker that names a running host"
---

Dropping an old pending copy as belonging to no repository can remove the start marker of a session that is open. A marker is kept only where it was noted after the copy was staged. Where the end of a run outside a repository is staged after the same session has already started again in one, and placement runs before that start has written its repository note, or the note cannot be written, the drop takes the new run's marker with it. If that run's end hook then does not run, its later text is not recovered.
