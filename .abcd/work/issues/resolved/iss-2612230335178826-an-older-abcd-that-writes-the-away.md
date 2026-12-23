---
schema_version: 1
id: "iss-2612230335178826"
slug: "an-older-abcd-that-writes-the-away"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/record.go"
remedy: "Build this with iss-2612230335150347. Leave record.json in the shape that v0.19.1 writes, and keep everything added since in a second file of the same store, written under the same lock and keyed by the step's handle, which an older rewrite does not change. Write a class to the second file before the step goes into record.json, and refuse an agent every settling while that file cannot be read. Do not raise schema_version instead: abcd mode back, in every release up to v0.19.1 and today, replaces a record whose version it does not know with an empty closed one, so the whole queue would be lost. Test: write a record with a class and a settling, rewrite record.json with only the fields of v0.19.1, and find that the class still refuses an agent and that the settled step is still listed as settled."
resolution: "Every field added since v0.19.1 now lives in extras.json, and settled steps in settled.json, both read back over record.json, which keeps v0.19.1's shape at schema_version 1, so an older build's rewrite of record.json erases none of them."
impact: fix
resolved_by:
  commit: "5c6108deb7"
---

An older abcd that writes the away record erases what newer versions added to it, and says nothing. The record is one file that every working copy of a repository on the computer shares. Since v0.19.1 a queued step has gained its act class, its handle and what settled it, and the record the count of steps let go, the mark that a sentinel file was laid and the note on a handed-back run, all under the unchanged schema_version 1. A build up to v0.19.1 accepts the record, ignores the fields it does not know and writes the whole file back without them. Then settled steps are owed again, a step reserved to the person has no class and an agent may settle it, and the stop check no longer looks for the sentinel. No step's words are lost. Any build from an older worktree does this with one mode queue, and so does the installed release's stop hook when it runs. It has not been seen to happen.

## Grounds

- pursued: after record.json is rewritten through v0.19.1's struct, a step's class still refuses an agent's settle and a settled step is still listed settled; either failing after such a rewrite would show it wrong
