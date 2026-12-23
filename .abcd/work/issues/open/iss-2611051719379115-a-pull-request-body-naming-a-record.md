---
schema_version: 1
id: "iss-2611051719379115"
slug: "a-pull-request-body-naming-a-record"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "build run, 5 November"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "`abcd land` reads an existing pull request's body, runs the resolution check against it, and says why when it arms or finds a pull request whose body fails."
---

`abcd land` runs the mention check only on a body it composes, and never reads the body of a pull request that already exists (`PRStateQuery`, `internal/core/landing/land.go`). So a body written by hand that names a record without a `Refs:` or `Resolves:` line fails the resolution gate within about a minute of the pull request opening, and a later land run names the `attribution` check as held without saying why. This happened on #1408 on 5 November.

## Figures 2026-12-23, fourth round

A wider case: a pull-request text written by hand is compared with nothing that the branch does. The text for one landing named 67 resolved issues and gave several counts (new issues, majors put off, how many of them older). A script written to check it against the branch, in 5 minutes and 5 seconds a run (measured by the clock), found the list right and one count in need of a word. Asked for: `abcd lint outbound`, given a range, names the records that enter `resolved/` with no line in the text and the lines that move no record, and prints the counts.

## Figures 2026-12-23, fifth round

The same pull-request text was corrected by hand five times as its branch grew (counts of commits, records, findings and majors carried). A script checks such counts and nothing writes them. Asked for: print them ready to paste.
