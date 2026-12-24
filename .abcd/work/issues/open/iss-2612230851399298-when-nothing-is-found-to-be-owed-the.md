---
schema_version: 1
id: "iss-2612230851399298"
slug: "when-nothing-is-found-to-be-owed-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/judge.go"
remedy: "Mark the notes that say a source of owed work was not read. When the person is away and nothing is owed, append them to the reason that says so and to the person's line on an allowed stop. The stop while present can stay silent. Test: a failed listing with no owed item names the pull requests as not read."
---

When nothing is found to be owed, the stop check drops every note about what it could not read. An away session can be told that nothing is owed although the pull requests, branches or reservations were never read, and the person is not told either. ReadOwed records a failed read as a note without marking the reading incomplete. Judge in internal/core/autonomy/judge.go puts those notes only into the reason of a block that names owed work, and, when the time budget ran out, that one note into the person's line. The line shown while present never carries them. It happens when the forge listing fails, for example with a lost login or a rate limit, and nothing on disk is owed. While present the forge is not read at all, so only the other failed reads are lost. Found by reading the code. Related: spc-2610180914469489 expects the unread pull requests to be named.
