---
schema_version: 1
id: "iss-2612310135295291"
slug: "placement-files-a-newer-transcript-by-an"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "read of the transcript store findings"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/pending.go"
remedy: "Placement checks under the session's lock that the pending copy is still the one listed, and leaves one staged again since for the next pass"
resolution: "A copy staged again since the listing is left pending, and the next pass files it by its own directory"
impact: fix
---

A session start filing the transcripts left pending could file one under the wrong repository. Where no store had noted the session, it chose the store from the directory beside the copy it had listed, and if the same session ended again from another directory before that copy was read, the newer transcript went into the first directory's store and its pending copy was removed, so the second repository never received it.
