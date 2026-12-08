---
id: dcn-2612070716532871
slug: the-branch-listing-in-capture-resolve-s
date: 2026-12-07
on_auto: true
---
2026-12-07 — The branch listing in capture resolve's unreachable-commit refusal reads history as stored, since the fix that moved the listing onto the as-stored runner its two verdict reads already used, under the same deadline and cap, with no test that fails on the plain runner: the listing only shapes which branch names the refusal shows, the verdict comes from the two as-stored reads, which are pinned at the gitutil runner (internal/gitutil/stored_ancestor_test.go, TestIsAncestorAsStoredReadsTheStoredParents) and not by a capture test, and a fixture that makes a replace ref misname a branch costs more than the wording it would guard. Reverse by adding a capture test that plants a replace ref and asserts the refusal names only branches that hold the commit as stored.
