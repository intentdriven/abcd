---
schema_version: 1
id: "iss-2612310323087922"
slug: "drain-can-store-a-later-repository-s"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "security review of the placement repair"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/staging.go"
remedy: "Settle by a test whether the host keeps one transcript file across folders, then take the longer source only where the session has not ended again elsewhere since the copy was staged"
---

The drain can store text written in one repository in the store of another. A copy whose store was found from its directory is staged there with the transcript's path, and the drain reads that file again and takes the longer text where it extends the staged copy. If the session goes on in the same file and ends in a second repository before the first is drained, the first repository's store gets the later text too, under its own redaction settings. The second repository still gets its own copy. Not confirmed: whether the host keeps one transcript file when a session is resumed from another folder.
