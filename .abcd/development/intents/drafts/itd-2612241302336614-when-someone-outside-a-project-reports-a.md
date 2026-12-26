---
id: itd-2612241302336614
slug: when-someone-outside-a-project-reports-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-149, itd-2610161621364075]
blocked_by: [itd-2610161621364075]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_adrs: [adr-2612241302351648, adr-2610120558328615]
---

# A report from outside is reproduced in a sandbox before anyone acts on it

## Press Release

> **When a stranger reports a problem, abcd finds out whether it is real before it asks for your time.** abcd tries the report inside a sealed space on your computer that has no network and none of your keys. If it can make the problem happen, it writes a failing test of its own and passes on that test, never the stranger's words, to be fixed like any other work. If it cannot, it says so to you and leaves the report open.
>
> "I came back to three reports," said Kira, an open-source project lead. "One had a failing test and a fix beside it. The other two said abcd could not make them happen, and what it had tried. I knew where to start."

## Why This Matters

The intake of [itd-149](../planned/itd-149-abcd-handles-inbound-security-advisories.md) answers a reporter and asks for what is missing, and stops there. Whether the report is true is still a person's work, and it is the slow part. A test that fails on the current code settles it without anyone's opinion, a model's included.

Running a stranger's steps is also the most dangerous thing abcd could do with a report, so it waits for the sandbox the operating system enforces (itd-2610161621364075) and for that sandbox's later part that limits the network, which no record holds yet, and was split from itd-149 for that reason on 2026-12-24.

## Mechanism

We expect a report abcd marks as reproduced to be real, because the mark needs a test that fails on the current code and nothing else counts. It would be shown wrong if a person reviewing the first twenty marked reports finds one whose test fails for a reason other than the problem reported.

## Scope Conditions

- Projects whose person has turned on the intake of itd-149.
- Computers on which the operating system's fence can start; with no fence, no report is run.
- Reports whose problem shows in a test that runs without the network and without a person's accounts.

## Acceptance Criteria

Seeded by the technical facilitator on 2026-12-24; proposals until this draft is planned.

- **Given** a report from outside with steps to follow, **when** abcd tries it, **then** everything taken from the report runs inside the fence, with no network, no login, no private record and a limit on time and disk, and nothing the run writes leaves it but a test and a result.
- **Given** a test that fails on the current code, **when** the try ends, **then** the report is marked reproduced, and the test is what a fix lane receives once the report is in the ledger; the lane is never shown the report's text.
- **Given** a report abcd cannot reproduce, **when** the try ends, **then** it is marked unconfirmed, stays open, waits for the person with what was tried, and nothing abcd posts says the report is wrong.
- **Given** a private report that is reproduced, **when** its test and fix are written, **then** its record stays in the embargo store, and its test and fix stay on a local branch until they land just before the release that publishes it.
- **Given** a fix that began with an outsider's public issue, in a project whose technical facilitator is on auto, **when** it has passed every ordinary gate, **then** it still waits for a person's approval before it lands, and holds no other work while it waits.

## Decisions

1. **No such fix lands unread: dcn-2612241303149948.** The two reviewers of the admission verdict (dcn-2612241300113242) disagreed on this, and the decision settles it for this draft until the person says otherwise.

## Open Questions

- What may the model that reproduces a report hold, and what may leave the sandbox? adr-2612241302351648 forbids a model that has read an outsider's report any tools and any text of its own, so it must be amended before this draft can be planned.
- Does a test that fails on the current code count as the adoption itd-116 asks of someone in the project, or does a reproduced public issue still wait for a person to adopt it?
- Does a reproduced private report let an agent on auto record it as a vulnerability, which itd-149 refuses for an outsider's report until then?
- Which sandbox runs a report where the project's tests need a service or a device the fence does not offer?
- What stops a report whose steps pass for a different reason from being marked reproduced: is a second model's reading of the test enough, or must the test also pass once the fix is in?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
