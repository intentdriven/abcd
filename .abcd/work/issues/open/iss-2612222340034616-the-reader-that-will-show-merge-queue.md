---
schema_version: 1
id: "iss-2612222340034616"
slug: "the-reader-that-will-show-merge-queue"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landings/sheetreads.go"
remedy: "Before or with step 6, give the question a created window, from the earliest reviewed head being read to the latest merge time, and follow pages up to a ceiling that then says unread. Grounds: the forge returns at most 1,000 results for a filtered run listing, so paging over the whole history cannot work. Follow pages the same way for the per-branch pull-request read. Test with a total above one page."
---

The reader that will show merge-queue failures on a review sheet can never read them in a repository with more than 100 merge-queue runs. ReadCIRuns (landings/sheetreads.go) asks the forge for one page of 100 runs, and its only merge-group caller names no branch and no time window, so the question is every such run the repository ever had; when the forge's total is above the page the whole answer is refused as unread. This repository had 2,500 on 22 December 2026. It says unread rather than none, and no command calls the reader yet (step 6 of spc-2612181856357566 has not landed), so nobody meets it today.

## The page of 100 is itself too large, added 2026-12-23

Following pages is not enough while a page holds 100 runs. The forge client takes at most 1,048,576 bytes of an answer (MaxOutput in internal/core/landing/primitives.go). On 23 December 2026 this repository's answers were 373,259 bytes for 30 runs, 628,172 for 50 and 1,247,247 for 100, so a full page is refused as unread and the limit is passed from about 85 runs. In the same change, ask for 50 runs, as internal/core/github/passed.go does, and add exclude_pull_requests, since nothing here reads those lists. Correct the 300 KiB in the comments of passed.go and scheduled.go, which is about 370 KiB today. Found by the review of the commits of 7 to 20 December 2026.
