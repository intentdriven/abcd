---
schema_version: 1
id: "iss-2612311753273528"
slug: "review-screening-finds-the-primary"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Resolve the roots and parse the two lists once for each screening and apply them to each text; a test counts the same git starts for one file and for 100."
---

Screening a change before a review is sent looks up the primary checkout and reads the private names lists once for every text. withheld (internal/core/landreview/landreview.go:652) calls banlist.ScanPrivate at :661 for the request, the names and each touched file whole; ScanPrivate (internal/core/banlist/private_match.go:129) calls PrimaryWorktreeRoot (internal/core/banlist/worktree.go:82), which starts git up to five times and keeps no answer. A change of 100 small files starts about 500 redundant git processes in a linked checkout, estimated at about 4 seconds. Read from the code, not run.
