---
schema_version: 1
id: "iss-2610262032353042"
slug: "build-s-landing-relies-on-the-spec-close"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 289 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/34-build.md:743"
remedy: "Ruled 2026-10-27, the recommended answer accepted (dcn-2610271112330536): Should build's start checks refuse an intent that records no impact, or accept it and let the landing close refuse after the lane has run? Answer A: add an impact-recorded check at the start, so the run is refused before any lane is built (recommended: the close ships only with an impact, the impact decides the version, and a model must not guess it). Answer B: keep the late refusal and document it in 34-build.md."
finding_ref: cfk-042ea5abe3c2df26
---

Build's landing relies on the spec close to ship the intent, but no build check secures the impact that launch says the close requires

A sequencing impossibility (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/34-build.md:743` — "In the lane's worktree it runs the spec's close (which ships the intent and parks the fidelity receipt)"
- End B: `.abcd/development/brief/04-surfaces/04-launch.md:516` — "the spec verb's close refuses to ship an intent that records none when none is given on the close, and moves nothing"

34-build's landing runs the spec's close in the lane's worktree as the step that ships the intent. None of its start checks (key, ready, open questions, claim sections, hold, blocked, steps, peers) asks for an impact, and the close it runs is given none. 04-launch says the spec verb's close refuses to ship an intent that records no impact when none is given on the close, and moves nothing; it also says a planned intent may still lack an impact. As written, a planned intent with no impact passes every build check and its run then cannot ship at the landing.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 289.

Carried over from iss-2610262033277086 when it was closed as a duplicate: 05-intent.md:518 (now 521) demands the impact at the close that ships and refuses it at any earlier one, so a READY intent planned without an impact builds through every lane and is refused at its last landing. It happened on 2026-11-03 in run-2611030127507347: the land stage's spec close refused the intent for having no impact, its remedy said to settle it on the lane's branch, and a commit there was refused as moving the branch past the judged head. It went through only by leaving the impact field as an uncommitted edit in the lane, which the records commit then folded in. The duplicate's ruling of the same day puts the refusal at build's start check or at the readiness gate; either refuses before any lane runs. The consistency pass of 2026-10-26 filed it as finding 407 (cfk-cc6323a3060cef58).
