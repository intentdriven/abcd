---
schema_version: 1
id: "iss-2610241613191748"
slug: "the-after-merge-fidelity-audit-of"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "abcd intent audit ingest, the after-merge fidelity audit of itd-2610111707085098 (receipt rcp-efcb50874c2d)"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/shipped/itd-2610111707085098-the-status-line-should-show-which.md"
remedy: "fix, then re-run the audit: commit the live C13 receipt (C1 to C8, each before and after), or re-take it on the current release, beside itd-2610111707085098's spec and link it from the intent's Audit Notes, then re-emit the request with `abcd intent audit itd-2610111707085098` and ingest the re-run's verdict; a verdict with no criterion NOT_MET or INCONCLUSIVE clears the flag and resolves this record"
related_intents: [itd-2610111707085098]
refines: [iss-2610241427397332, iss-2610241431221889, iss-2610241551259104]
deferred_after: v0.15.1
deferral_reason: "Owed the product thinker's live before-and-after walk of the status line; the behaviour is covered by tests (ac-1 to ac-12), and the walk is theirs to do after the cut (ruled 27 October 2026)."
---

The after-merge fidelity audit of itd-2610111707085098 judged a criterion unmet, so its check is still owed: ac-13 NOT_MET

The audit of itd-2610111707085098 (receipt rcp-efcb50874c2d) judged ac-13 NOT_MET. The intent stays in shipped/ and its changelog entry stands; its Audit Notes carry an audit-owed flag naming these criteria until a re-run of the audit passes (ruling DQ1c, 2026-09-30).

Remedy: fix, then re-run the audit. `abcd intent audit itd-2610111707085098` rewrites the review request for the re-run, and `abcd intent audit ingest --verdict-json <path>` ingests its verdict: one with no criterion NOT_MET or INCONCLUSIVE clears the flag and resolves this record.

## Deferral 2026-10-27

Deferred past v0.15.1: Owed the product thinker's live before-and-after walk of the status line; the behaviour is covered by tests (ac-1 to ac-12), and the walk is theirs to do after the cut (ruled 27 October 2026).

Carried over from iss-2610252224309038 when it was closed as a duplicate: criterion C13 (ac-13) asks for a live receipt, C1 to C8 each captured before and after, attached to the pull request. PR #1033 says the receipt is in the local tier, and the pull request carries no comment, review or file holding it. ac-13 holds once the live receipt, or one re-taken on the current release, is committed beside the intent's spec and linked from the intent's Audit Notes, before the audit re-runs.
