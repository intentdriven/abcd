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
remedy: "Read all three listings one path at a time, so that no cap on the whole answer is needed, and hold them to the record resolver's own limit, 200,000. Until then, say in each refusal that the limit is abcd's own, and let the pull-request note keep 400 characters. Correct the comment on maxTreeListing, which calls the ledger a few thousand files. Test each reader with a small limit given to an inner function."
---

Near 60,000 records, abcd cannot tell whether a record waits on an open pull request or stands on the default branch. Both answers come from a git listing capped at 8 MiB: `maxTreeListing` in `internal/core/pendingref/pendingref.go`, over the five record families together, and `maxListing` in `internal/core/findings/records.go`, over one family. A path takes about 138 bytes in this repository, so the listing ends near 60,650 records. Past that, a citation of a record on an open pull request stays refused, and the stop check holds a session whose closing text names a record. `maxBaseListing` in `internal/core/implement/loop/brief.go` is a third cap of 8 MiB, over one family with each file's mode and size, about 147 bytes an issue: near 57,000 issues, a build could not read the ledger at its base commit. All refuse rather than guess, but the reason of the first two names git's output and not a limit of abcd's; in the pull-request note it is cut at 200 characters, which ends just as the cause begins. At the growth of December 2026 this is some years away: the ledger holds about 6,900 issues and intents. Found by both reviews of iss-2612231845443500, worked out from the code and the lengths of the paths, not seen in a run.
