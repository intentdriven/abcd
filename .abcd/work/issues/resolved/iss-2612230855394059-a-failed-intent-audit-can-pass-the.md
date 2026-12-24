---
schema_version: 1
id: "iss-2612230855394059"
slug: "a-failed-intent-audit-can-pass-the"
severity: "major"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/auditowed.go"
remedy: "On a failed audit, link only to an open issue that is already major or critical. Where there is none, file the new major and decline the undecided minor as its duplicate. The order that picks the issue puts severity before age. Raising the minor in place is not enough, because the release gate skips an issue that was in the ledger at the last tag. An undecided verdict still links to whatever issue is open, and a passing re-run still resolves every one. Change commands/intent.md with it, and record a decision that amends dcn-2609300000000027. Once a release holds the fix, set the advisory's patched version to it. Test: an undecided audit followed by a failed one leaves one open major and GuardFindings refuses, once with the minor new since the tag and once with it already in the ledger at the tag; the advisory's own case files a major too."
resolution: "A failed audit now leaves the owed check on an open issue that holds the next release: it links one only where the findings gate would stop for it, and files a major or a critical otherwise. Decision dcn-2612230906009283 amends dcn-2609300000000027."
impact: fix
resolved_by:
  commit: "a028ef0c76"
---

A failed intent audit can pass the release gate. When an audit is first undecided, abcd files a minor issue for it. When the re-run of that audit then fails, abcd links the failure to the same minor and files no major. The release gate stops only for major and critical issues, so the cut goes through although an acceptance criterion was found not met. carriesOwedAudit in internal/core/capture/auditowed.go accepts any open issue that names the intent and the receipt, whatever its severity, and fileAuditOwed returns it before the new verdict's severity is used. Nothing else at the cut reads the audit. A re-run is the remedy abcd itself gives for an undecided audit, so ordinary use is enough. Two such minors are open, iss-2610241426406882 and iss-2610241604049754. Neither audit has been run again, so no failed audit has been hidden so far. Found by reading the code; auditowed_test.go requires the link to the same issue and does not look at its severity. The published advisory GHSA-35x3-5r24-jjmw describes the same matcher met by a planted issue, and no release holds a fix.

The fault would not exist without abcd: the audit, its issues and the release gate are abcd's own.
