---
schema_version: 1
id: "iss-2612231314347261"
slug: "a-record-finished-or-a-major-issue-filed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/shipped.go"
remedy: "Take the base of both lists, the cut's records in `ShippedSince` and the findings in `GuardFindings`, from the last commit before the newest tag that added its `CHANGELOG.md` heading, and fall back to the tag where there is none. It must be the last: v0.17.0's heading was written, reverted and written again. The tag stays the anchor for the version number and for `deferred_after`. The next cut then lists and judges what came in between. This does not cure the version of the release already tagged, nor bring back what older releases missed. Add one sentence to `commands/launch.md`: a repair landed after the changelog is made is `impact: internal`. Test: roll a release, add a resolved record with `impact: fix` and an open major issue, then tag; the next cut lists the first and refuses on the second. Second case: a heading added, reverted and added again; a record resolved in between is not listed twice."
---

A record finished, or a major issue filed, after a release's changelog is made and before its tag is in neither that release's lists nor any later one: no changelog line, no effect on the version, and no refusal for the major issue. `ShippedSince` (`internal/core/changelog/shipped.go`) and `GuardFindings` (`findings.go`) take the newest tag's tree as their base, while the previous cut listed what the tree held when its heading was written, often an earlier commit. abcd's own release instructions lead there: a fix landed after a failed release test, or captures committed after the receipts. Three resolved records of impact internal were missed (v0.17.1, v0.18.0, v0.18.1), so no user-facing line has been lost. Four major issues captured in v0.16.1's window, with no deferral, were passed over by the next cuts. Three have since been resolved; iss-2611040555097951 is still open. Older than the commits of 7 to 20 December; present in every release checked, from v0.16.0. Read in the code and git history; no test was run.
