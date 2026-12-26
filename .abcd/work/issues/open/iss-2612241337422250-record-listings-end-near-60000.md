---
schema_version: 1
id: "iss-2612241337422250"
slug: "record-listings-end-near-60000"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of iss-2612231845443500, 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/pendingref/pendingref.go"
remedy: "Read all three listings one path at a time, so that no cap on the whole answer is needed, and hold them to the record resolver's own limit, 200,000. Raise two further listings too, which also end below it: `maxIssueListing` in `internal/core/implement/loop/adopt.go` and `maxRecordListing` in `internal/core/experiment/records.go`. Until then, say in each refusal that the limit is abcd's own, and let the pull-request note keep 400 characters. Correct the comment on maxTreeListing, which calls the ledger a few thousand files. Test each reader with a small limit given to an inner function."
---

Near 60,000 records, abcd cannot tell whether a record waits on an open pull request or stands on the default branch. Both answers come from a git listing capped at 8 MiB: `maxTreeListing` in `internal/core/pendingref/pendingref.go`, over the five record families together, and `maxListing` in `internal/core/findings/records.go`, over one family. A path takes about 138 bytes in this repository, so the listing ends near 60,650 records. Past that, a citation of a record on an open pull request stays refused, and the stop check holds a session whose closing text names a record. `maxBaseListing` in `internal/core/implement/loop/brief.go` is a third cap of 8 MiB, over one family with each file's mode and size, about 147 bytes an issue: near 57,000 issues, a build could not read the ledger at its base commit. All refuse rather than guess, but the reason of the first two names git's output and not a limit of abcd's; in the pull-request note it is cut at 200 characters, which ends just as the cause begins. `maxTreeListing` covers all five record families, which held 9,855 files at c2f70d6d3e; at the 66 to 86 files a day that iss-2612231845443500 states, its end comes in about 590 to 770 days, between August 2028 and February 2029. Only the limits on a single family are some years away. Found by both reviews of iss-2612231845443500, worked out from the code and the lengths of the paths, not seen in a run. Two further capped listings also end below 200,000, and both refuse and do not cut in silence: `maxIssueListing` in `internal/core/implement/loop/adopt.go`, 8 MiB of paths over one ledger folder, near 96,000 records in that folder, and `maxRecordListing` in `internal/core/experiment/records.go`, 16 MiB over intents, specs, ADRs and issues, near 114,000. Both are further listings to raise; their figures are worked out from the code and the listing's size at c2f70d6d3e, not seen in a run.
