---
id: dcn-2612230717216603
slug: the-redaction-of-the-home-directory-may
date: 2026-12-23
door: two-way
risk: low
reverse: "Revert the whole change that resolves iss-2611070737220024."
files: ["internal/fsutil/paths.go", "internal/core/implement/loop/state_mask.go", ".abcd/work/issues/resolved/iss-2611070737220024-the-loop-package-s-cached-test-log-is.md"]
on_auto: true
---
2026-12-23 — The redaction of the home directory may read and resolve the home once for one pass over a run state's text. The answer belongs to that pass and is dropped with it: it is never kept in a package variable, for the process, or between two passes. A redaction outside a state mask reads the home on each call. Within one call, HomeSpellings resolves a home written as it cleans once rather than twice, for every caller, and gives the same spellings in the same order. Accepted: if the home, or a link above it, is re-pointed while one mask runs, that mask still uses the earlier spelling and the next one reads it afresh; before the change the same could happen between two strings of one state. Not covered: the checks that decide whether something may be read, written or run (the lane's linked git directory, the containment checks, the probes for .git, the scanner's home sweep) answer as before and take no reuse from this ruling; reusing an answer there would need its own decision. Rejected: a process-wide cache of the home, because a stale home would leave a path under the new one whole; and skipping strings with no path separator, because it saves little once the home is read once. Grounds: the diagnosis and measurements of 2026-12-23 (on TestThreeFailuresInARowEnterTheOutageSchedule, go test's log falls from 301,016 lines to 99,007 and the home redactions it records from 9,445 to 1,022), and the output is unchanged for every home shape the tests hold. This rules on iss-2611070737220024: an earlier drain handed it back as turning on a trust rule, which is why there is a record. Decided by the technical facilitator on auto.
