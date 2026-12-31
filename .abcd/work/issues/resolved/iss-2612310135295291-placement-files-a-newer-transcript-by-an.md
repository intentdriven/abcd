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

A session start filing the transcripts left pending could file one under the wrong repository. It chose the store before it read the copy, from a repository's note of the session or else from the directory beside the copy it had listed. If the same session ended again from another directory in between, the newer transcript went into the store chosen for the older copy and its pending copy was removed, so the second repository never received it. This reached a session no repository had noted and a session two had noted, which both go by the directory, and a session one repository had noted when the choice was made that was then resumed and ended in another before the copy was read.
