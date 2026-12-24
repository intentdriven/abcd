---
schema_version: 1
id: "iss-2612230106465882"
slug: "listing-the-stored-session-transcripts"
severity: "major"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/store.go"
remedy: "In history/store.go, copy the header fields out of the text in parseRecord (strings.Clone), which alone frees almost all of the memory. Then have listRecords read each file only up to the end of its header, with the same guards and a small limit such as 64 KiB. The save of a waiting transcript lists twice on purpose, the second time under the lock; keep both once each is cheap. Test with records of several megabytes, and count the bytes one listing reads and keeps."
resolution: "The listing now reads each record's header alone and copies the values it keeps, and a transcript whose record cannot be read is stored again. The last section, on a save needing only its own session's records, is not done here and is filed as iss-2612231102345964."
impact: fix
resolved_by:
  commit: "916f1b0021"
---

Listing the stored session transcripts reads every transcript whole and keeps all of them in memory, though it needs only the few lines at the top of each. On 23 December 2026 one abcd history list over 6,416 transcripts took 2.8 seconds and 8.9 GB of memory. The memory goes because the header fields are cut out of the file's text, so each entry holds on to its whole file. The hook that runs at every prompt lists the store twice for each finished transcript that is waiting to be saved, while the person waits, so the first prompt after a sub-agent ends can take about five seconds longer. Nothing stops two sessions from doing so at once. With none waiting it reads no transcript. The code is older than the review's range, and the cost grows with every session.

## Seen in several sessions, 2026-12-23

Within one hour that day, several of these prompt hooks were seen on one computer with 10 to 21 GB of memory each. Two of them at once took 38 GB. Releases v0.19.0 and the default branch both do it. Three hooks were sampled while they grew: they were reading the stored records, in listRecords, called from captureStaged. The store held 6,631 records in 6.1 GB. The transcripts that waited to be saved were small, 1.4 and 0.7 MB, so their size does not matter: every sub-agent that ends costs two full listings at the next prompt. On a computer with less memory this can stop other work, and it grows with every session.

## A save needs only its own session's records, added 2026-12-23

With both parts of the remedy done, a listing still opens every record, and nothing removes old ones, so its time goes on growing. A save does not need the whole list. Both of its lookups, alreadyStored and resolveSupersession in internal/core/history/history.go, look only at records of the same session and the same agent, and the file name holds both. Let a save open the files whose names end in that session and agent, and check their headers as now. Let it also open every file whose name is not in today's form: abcd history migrate corrects the session and the agent in an old record's header and keeps the file's old name on purpose, so its name does not hold them. Such a name has --agent- where today's has -agent-, and a loose test for today's form would accept it. Without that, the transcript of a migrated record would be saved a second time. The name then only narrows the search and is not read as a field; correct the comments at recordFilename and at the top of internal/core/history/migrate.go, which say that nothing reads it. A record renamed by hand to another session's name would still be missed. abcd history list still needs every header. Tests: with many records of other sessions in the store, one save opens only those of its own; and a migrated record whose transcript is saved again is recognised.
