---
id: dcn-2612230855308028
slug: a-finding-whose-advisory-is-already
date: 2026-12-23
door: two-way
risk: low
reverse: "The person closes the issues; findings of this kind then stay in the embargo store."
on_auto: true
---
2026-12-23 — A finding whose advisory is already published on the forge, but which no release fixes, is recorded as a public issue that cites the advisory and gives an attacker no more than the advisory does. The rule that a security finding stays private, in .github/SECURITY.md and in the SECURITY rules, holds until its text is public; after that a private record only hides that the fix is missing. Eight such advisories were found on 23 December 2026 in the review of the commits of 7 to 20 December, and both reviewers found none of them fixed. Each gets an open issue in the category security, with the grade that embargo intake gives the forge's rating: high is major, medium and low are minor. The reviewers would rate three of the four high ones lower, and would close one of those because its cause exists without abcd. Their view stands in the records, but lowering or closing such a finding is the person's act alone (invariant 34, adr-2612111049468239), so it waits for the person. One issue, iss-2612230855394059, also names a second way to the same fault, by ordinary use. That is acceptable, because only somebody who runs the audit in the checkout can use it, and a fix of the published case alone would leave it open. Grounds: the fault and the missing patched version are both on the published page already, and the drain and the release gate read only the issue ledger.
