---
schema_version: 1
id: "iss-2612230855393071"
slug: "abcd-intent-audit-ingest-can-resolve-the"
severity: "major"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/audit.go"
remedy: "Compose and check the whole audit block, citations included, before the ledger is asked, so that a refusal moves nothing. Where a write fails after the ledger has moved, move the issues back, and do not say that nothing was written. Once a release holds the fix, set the advisory's patched version to it. Test: with an open owed issue, a passing verdict that cites a missing id leaves the issue in open/ and the intent unchanged; with every citation resolved, the issue is resolved and the flag cleared together."
resolution: "The whole audit block is now composed and checked before the issue ledger is asked, and a write that fails after the ledger moved puts it back, except what another run's recorded verdict rests on. Decision dcn-2612230938175620."
impact: fix
resolved_by:
  commit: "dd2db59ffe"
---

abcd intent audit ingest can resolve the issue an audit owes and then refuse the verdict with the words nothing written. The release gate is then clear while the intent still owes its audit. In internal/core/intent/audit.go, askAuditLedger runs before ingestLocked. For a passing verdict it moves every matching open issue to resolved/, and only afterwards does checkReviewCitations refuse a verdict that cites an id no record has. The size refusal, the refusal of a degraded redactor and a failed write come after it in the same way. Nothing moves the issues back, and a dry run does not show the move. Found by reading the code. The published advisory GHSA-72gv-2jgj-8v6q holds a reproduction, and no release holds a fix. Related: iss-2609301913458174 settled the opposite order, an issue filed before a failed write.

The forge rates the advisory high, which makes this record major. The two reviewers would rate it minor, because it takes a passing verdict that cites a missing record. Only the person may lower it (invariant 34).

The fault would not exist without abcd: the audit and the order of its writes are abcd's own.
