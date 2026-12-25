---
schema_version: 1
id: "iss-2612231845443500"
slug: "anyone-landing-a-record-in-this"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/recordid/resolve.go"
remedy: "Raise `maxScanEntries` to 200,000. Its comment should say that it stops a runaway tree, is not a size to stay under, and that the 8 MiB listings behind `NewResolverFromPaths` end near 60,000 records. Add to the refusal that this is abcd's own limit, not a fault in a record. No warning. Correct the comment in `internal/core/peers/read.go` that calls its 20,000 the resolver's ceiling; raising that copy is a change of its own, since `drain_unreadable_test.go` must change first. Test, failing first: 20,001 empty record-named files over two families; `NewResolver` returns no error and finds the last. Test the refusal through an inner function that takes the limit."
deferred_after: v0.19.1
deferral_reason: "The limit of 20,000 records is reached between about 25 April and 2 June 2027 at the earliest, so nothing stops in this release or in the months after it. The repair is small and lands through the gate it repairs. It was found on the evening of the release and is built for the next one."
resolution: "abcd's lookup of a record by its id now reads up to 200,000 records in one scan instead of 20,000, and the check of the built site reads a page, or the record export, of up to 256 MiB instead of 32. A lookup refused past its limit says that the limit is abcd's own and not a fault in a record."
impact: fix
---

Anyone landing a record in this repository will be refused by `make precheck`, `make preflight`, the pull request and the merge queue once records pass a limit, between about 25 April and 2 June 2027. `NewResolver` spends one budget, `maxScanEntries` = 20,000, on intents, specs, issues, ADRs and decisions together, folders included. On 23 December they held 9,426 entries, growing by 66 a day over 14 and 30 days and 86 over 61; closing a record removes none. About three landings in four add records on balance, and a release cut as done now adds one. A branch adding none still passes. Seen on a scratch copy at 20,001 entries: `record-lint` exits 2 with `more than 20000 record files`. The dates are calculated, the rest read; no test was run.

## Deferral 2026-12-23

Deferred past v0.19.1: The limit of 20,000 records is reached between about 25 April and 2 June 2027 at the earliest, so nothing stops in this release or in the months after it. The repair is small and lands through the gate it repairs. It was found on the evening of the release and is built for the next one.

Added 24 December 2026: the second limit, in `internal/core/peers/read.go`, needs a record of its own before this one closes. It counts issues and intents alone: 6,895 files on 23 December, 34 more a day over 30 days, 53 over 14. So it is reached between about September 2027 and January 2028. Then `abcd reserve`, builds and drains refuse.
