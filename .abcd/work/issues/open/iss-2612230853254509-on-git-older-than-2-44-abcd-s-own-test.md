---
schema_version: 1
id: "iss-2612230853254509"
slug: "on-git-older-than-2-44-abcd-s-own-test"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/tracked_in_tree_test.go"
remedy: "Pin a version at or above 2.44 in the test with gitutil.SwapGitVersionForTest, so that it counts only the listing. Add a case pinned below 2.44 that expects a first listing to make the configuration read and the ls-files. Test: with git 2.43, TestATreeListingStartsOneGit fails today and passes after."
reported_in: ["https://github.com/intentdriven/abcd/issues/2139"]
---

On git older than 2.44 abcd's own test suite fails on an unchanged tree, so a contributor or a container with such a git cannot get a clean preflight. TestATreeListingStartsOneGit expects the listing of tracked files to start exactly one git process. Below 2.44, lazyFetchGuard also reads the repository's configuration before every ls-files, so the test counts two. The test does not fix the git version it runs against. CI has a newer git and passes. It was reported from git 2.43.0. A run on 23 December confirmed it: with the version set to 2.43.0, the listing started two git processes. Related: iss-2610120724251698, on tests that need a newer git, is older than this test and does not name it.

## Note, 25 December 2026

Also reported on 15 December 2026 in https://github.com/intentdriven/abcd/issues/2139. Please credit whoever reported this in the same change that fixes it.
