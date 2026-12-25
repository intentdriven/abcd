---
schema_version: 1
id: "iss-2612241140088842"
slug: "a-record-with-a-newer-text-on-another"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eleventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/peers/read.go"
remedy: "Where abcd shows, reserves or builds an issue, say that a branch in this checkout or on origin holds a newer text of it, and name the branch; `abcd peers` lists such records as one more way they differ. Newer means changed on that branch since the merge base and not changed here. Test, failing first: a branch adds a note to an open record, and showing the record on the default branch names that branch."
---

A record with a newer text on another branch looks current. `abcd peers` reports records that stand in another folder on a peer (open there and closed here, and so on); a copy in the same folder counts as a copy and is not named (`Holders` in `internal/core/peers/read.go`), so notes and corrections added on a branch are not shown to who reads the default branch. On 24 December 2026, 26 issues were given to a session that reads only the default branch: seven were not on it yet and seven others had newer notes on a branch, five of them on issues to be built now. Two scripts found this, about 10 minutes (estimate); without them those five would have been built without their latest corrections. Any project whose records wait on a branch while somebody starts from the default branch has the same.
