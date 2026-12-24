---
schema_version: 1
id: "iss-2612241203075793"
slug: "reserve-build-and-drain-stop-at-20000"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "building iss-2612231845443500, 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/peers/read.go"
remedy: "Change `internal/core/implement/loop/drain_unreadable_test.go` first: it makes the reservations unreadable by pushing 20,001 record files, so give it another cause, or a limit the test sets. Then raise `maxEntries` to the figure of the record resolver, 200,000, with a comment saying that it stops a runaway tree and is not a size to stay under, and raise `maxListing` with it, to 32 MiB: at about 139 bytes a record today, its 16 MiB end near 120,000 records. Say in the refusal that this is a limit of abcd, not a fault in a record. Test, failing first: a tree listing of 20,001 record files is read and the last one found; the refusal is tested through an inner function that takes the limit."
resolution: "abcd reserve, abcd build and abcd drain now read up to 200,000 issue and intent files instead of 20,000, so they go on working as the record grows, and a refusal past that says that the limit is abcd's own and not a fault in a record."
impact: fix
resolved_by:
  commit: "d2adfcf4ffa58827019a40d90a40a0ed7eeb427a"
---

Once the issues and intents of this repository pass 20,000 files, between about late July 2027 and January 2028, `abcd reserve`, `abcd build` and `abcd drain` will refuse for everyone. They read the reservations against the default branch through `internal/core/peers/read.go`, whose `maxEntries` bounds the issue and intent files of one tree at 20,000. On 24 December 2026 the default branch held 6,895, growing by 34 a day over 30 days, 51 over 14 and 61 over 61; closing a record removes none. Raising the limit of the record resolver (iss-2612231845443500) does not raise this one. The counts were measured and the dates calculated from them; that the three commands refuse was read in the code and in `drain_unreadable_test.go`, and no test was run.
