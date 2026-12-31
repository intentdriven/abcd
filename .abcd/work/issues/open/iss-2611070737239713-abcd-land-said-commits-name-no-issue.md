---
schema_version: 1
id: "iss-2611070737239713"
slug: "abcd-land-said-commits-name-no-issue"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "follow-up list from a release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/announce.go"
remedy: "Cause read on 30 December 2026: the announce step takes git trailers (branchItems in internal/core/landing/announce.go), which are the lines of the last paragraph of a message alone, while the commit-msg hook and CI (scripts/check-issue-resolution.sh, declared_ids) take a Refs: or Resolves: line wherever it starts a line. So a line followed by a blank line and then Assisted-by: passes every check and is not announced; a branch with seven such Refs: lines and one Resolves: was pushed that day unannounced. Read the lines in land as the gate reads them, or have the hook refuse a record line outside the last paragraph (settle with iss-2611170028005924); test with a blank line before Assisted-by:, and have the skip sentence say where git reads a trailer."
refines: [iss-2611011155419019]
---

abcd land said commits name no issue, intent or pull request in a Refs:, Resolves: or Delivers: trailer on a branch whose commits carry all of those, and the announce step was skipped on that false reading.
