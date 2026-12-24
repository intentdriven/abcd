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
resolution: "One State.masked call now reads and resolves the home at most once, in a value built for that call and dropped with it (fsutil.HomeRedactor), and HomeSpellings resolves a home written as it cleans once instead of twice. A home link re-pointed after a mask has read it is seen by the next mask, not that one. Measured on 2026-12-23 on macOS, without -race, by the same command before (c0aced673f) and after, on TestThreeFailuresInARowEnterTheOutageSchedule: go test's log went from 301,016 lines to 99,007 (stat 260,893 to 84,153, getenv 31,048 to 5,779, open 9,075 unchanged), its reads of ABCD_PERSON_HOME from 9,445 to 1,022, of which the home redactions (a read after two reads of HOME and before the lookups of its spellings) from 9,250 to 827, and its size from 15.5 MB to 6.4 MB. A mask of a state with six entries in every list made 12,348 lookups before and read ABCD_PERSON_HOME 588 times; it now reads it once, and its lookups no longer grow with the entries. Estimates, not measured: for the whole package, extrapolating from a sample of 38 tests, the log falls from 83.7 million lines to about 43 million, go's cache step from about 10 minutes to about 5, and the tests themselves run about 1% faster. Lookups that remain (a share is of the package log before this change, unless another basis is given): probes for .git up the tree (about 9% of lines); other lookups of the fixture repository and the paths under it (about 9%: a mix, ordinary reads of run state, receipts and record files among them, and reads of files inside .git, hooks included); git looked for along PATH (about 7%); HeldLane resolving a lane's folder and reading its linked git directory chiefly before a git command (share not measured); and the home redactions, one for each mask that has free text and one for each call outside a state mask (827 on the measured test, about 11% of its remaining lines at 13 lines each). HeldLane and the .git probes are security checks, read afresh on purpose. The ordinary reads and the redactions outside a state mask also remain and could be reduced. This change reuses none of these lookups from one call to the next beyond the one reading inside a state mask. The trust rule this turns on is ruled in dcn-2612230717216603."
impact: fix
---

The loop package's cached test log is 800 to 840 MB per run (about 14.8 million lines), mostly from RedactHome resolving home's symlinks about 742,000 times plus PATH lookups; 232 such files hold 51 GB of one account's Go cache.
