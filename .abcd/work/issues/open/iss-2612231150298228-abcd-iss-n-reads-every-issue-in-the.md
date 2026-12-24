---
schema_version: 1
id: "iss-2612231150298228"
slug: "abcd-iss-n-reads-every-issue-in-the"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/record/record.go"
remedy: "Add a one-record read to capture, built on findIssue and issuerecord.Judge with the same masking of paths, and use it in describeIssue and runFootprint. Run checkOneStatusPerID unchanged first, so a duplicated id anywhere in the ledger still refuses. findIssue misses some misnamed files, so on a miss still name a skipped record with its reason, as skippedIssue does, and keep runFootprint's fallback to the origin record. Test, failing first: through a seam in capture, count the record files whose content abcd iss-N reads in a ledger of several issues; it must be one, where today it is all of them. The skipped-record tests in record_test.go still pass."
---

abcd iss-N reads every issue in the ledger to describe one. describeIssue (internal/core/record/record.go) calls capture.List for all states, which reads and sorts every record, reads the open ones a second time, asks git about the ledger and then keeps one. The id starts the file's name, so listing the folders already finds the file. runFootprint (internal/core/implement/loop/reservation.go) does the same to find one issue's found_at, for each issue a build or a drain reserves. Measured in a ledger of 5,931 issues on a busy computer: abcd iss-N took about 1.3 seconds in two runs, and abcd capture list --all, which also reads every file, 0.6 seconds, so the saving is under a second. In a small ledger nobody would notice. Today the read also refuses when any id in the ledger is claimed by two files, whether in two status folders or in one, so a duplicate anywhere makes abcd iss-N refuse for every issue. That check reads file names only. Older than the reviewed commits. Related: iss-2612230107016214, another double read through the same listing.
