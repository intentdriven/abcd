---
schema_version: 1
id: "iss-2610262033277086"
slug: "the-build-s-landing-runs-the-spec-close"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 407 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/05-intent.md:518"
remedy: "Ruled 2026-10-27, the recommended answer accepted (dcn-2610271112330536): Who supplies the impact an intent needs in order to ship when the build lands it? (a) the build's start check or the readiness gate refuses an intent with no recorded impact, so the judgement is made at planning; (b) the landing supplies one, for example from the audit, and ships regardless. Recommend (a): impact is the product thinker's judgement (adr-31), a lane has no basis to invent it, and refusing at the start costs less than refusing at the last landing after the lane's work."
finding_ref: cfk-cc6323a3060cef58
wontfix_reason: "Duplicate of iss-2610262032353042, which now carries its detail: It adds 05-intent's end (line 518 when filed, now 521: the impact is demanded at the close that ships) and a sighting on 2026-11-03 in run-2611030127507347, where the land stage's close refused for want of an impact and went through only by an uncommitted edit; its ruling also allows the readiness gate as the place to refuse."
duplicates: [iss-2610262032353042]
---

The build's landing runs the spec close as an automatic stage, but the close refuses without an impact judgement that no build check requires and no stage supplies.

A sequencing impossibility (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/05-intent.md:518` — "the impact is demanded at the close that ships and refused at any earlier one"
- End B: `.abcd/development/brief/04-surfaces/34-build.md:743` — "In the lane's worktree it runs the spec's close (which ships the intent and parks the fidelity receipt)"

05-intent says the impact is demanded at the close that ships the intent: a close with neither a recorded impact nor one given on the call is refused, and planning leaves the judgement owed when none is given. 34-build's landing runs the spec's close in the lane's worktree to ship the intent. Yet none of its start checks (key, ready, open questions, claim sections, hold, blocked, steps, peers) asks for an impact, and the landing passes none to the close. A READY intent planned without an impact therefore builds through every lane and is refused at its last landing. As written, the build cannot finish such an intent.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 407.

2026-11-03: hit on run-2611030127507347 (the memory floor). The land stage's spec close refused the intent for having no impact, its remedy said to settle it on the lane's branch, and a commit there was refused as moving the branch past the judged head. It went through only by leaving impact: as an uncommitted edit in the lane, which the records commit then folded in.

## Grounds

- declined: Duplicate of iss-2610262032353042, which now carries its detail: It adds 05-intent's end (line 518 when filed, now 521: the impact is demanded at the close that ships) and a sighting on 2026-11-03 in run-2611030127507347, where the land stage's close refused for want of an impact and went through only by an uncommitted edit; its ruling also allows the readiness gate as the place to refuse.
