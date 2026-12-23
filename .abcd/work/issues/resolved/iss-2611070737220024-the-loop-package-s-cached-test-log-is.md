---
schema_version: 1
id: "iss-2611070737220024"
slug: "the-loop-package-s-cached-test-log-is"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "follow-up list from a release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/fsutil"
remedy: "Cache the resolved home, or skip strings with no path separator."
resolution: "One State.masked call now reads and resolves the home once, in a value built for that call and dropped with it (fsutil.HomeRedactor), and HomeSpellings resolves a home written as it cleans once instead of twice. A home link re-pointed while one mask runs is seen by the next mask, not that one. Measured on 2026-12-23 on macOS, without -race, by the same command before (c0aced673f) and after, on TestThreeFailuresInARowEnterTheOutageSchedule: go test's log went from 301,016 lines to 99,007 (stat 260,893 to 84,153, getenv 31,048 to 5,779, open 9,075 unchanged), the home redactions it records (reads of ABCD_PERSON_HOME) from 9,445 to 1,022, and its size from 15.5 MB to 6.4 MB. A mask of a state with six entries in every list made 12,348 lookups before and read ABCD_PERSON_HOME 588 times; it now reads it once, and its lookups no longer grow with the entries. Estimates, not measured: for the whole package, extrapolating from a sample of 38 tests, the log falls from 83.7 million lines to about 43 million, go's cache step from about 10 minutes to about 5, and the tests themselves run about 1% faster. Lookups that remain, with their share of the package log before this change: HeldLane re-reading a lane's linked git directory before a git command (about 13% of lines), probes for .git up the tree (about 9%), the repository root (about 9%) and git found along PATH (about 7%). They are security checks read afresh on purpose, or the cost of starting processes, and none of them is cached. A redaction outside a state mask still reads the home on each call. The trust rule this turns on is ruled in dcn-2612230717216603."
impact: fix
---

The loop package's cached test log is 800 to 840 MB per run (about 14.8 million lines), mostly from RedactHome resolving home's symlinks about 742,000 times plus PATH lookups; 232 such files hold 51 GB of one account's Go cache.
