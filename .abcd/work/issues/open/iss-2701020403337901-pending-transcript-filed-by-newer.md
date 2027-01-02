---
schema_version: 1
id: "iss-2701020403337901"
slug: "pending-transcript-filed-by-newer"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/pending.go"
remedy: "Write the digest of the transcript into the metadata file and have the listing and stillListed report a pair whose digest does not match as unplaced; test first that a failed transcript write beside new metadata places nothing."
---

A pending transcript can be filed under the metadata of a later end of the same session. A session in folder X ends and its transcript waits in the pending folder beside a metadata file naming X. The session is resumed and ends again in folder Y. StagePending (internal/core/history/pending.go) writes the new metadata first and the transcript second; if the second write fails, as on a full disk, or the run stops between the two, the old transcript stands beside the new metadata. The next start compares only the staging times, finds them equal and files the old transcript under Y, or drops the pending copy where Y is in no repository. The first part of one session then lands in the store of another repository or is lost from the pending folder; the transcript file of the host is not touched. Read in the code, not run.
