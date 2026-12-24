---
schema_version: 1
id: "iss-2612230107129128"
slug: "the-brief-s-chapter-on-abcd-mode"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/26-mode.md"
remedy: "Bring .abcd/development/brief/04-surfaces/26-mode.md in line with commands/mode.md on these four points: the two exit codes, what a full queue drops and what it never drops, when --act is required, and how a step is settled and by whom. iss-2611040555347290 disputes the same sentence about exit codes for another reason; settle both together."
resolution: "The chapter on abcd mode now says when exit 3 is given, when a step needs its class, how a step is settled and by whom, and that a settled step is kept, which iss-2612230335150347 changed. The dispute on exit codes stays with iss-2611040555347290."
impact: internal
resolved_by:
  commit: "11feed0eae"
---

The brief's chapter on abcd mode describes the queue of steps for the person as it was before 20 December 2026. It says every refusal ends with exit 2, but an agent that tries to settle a step reserved to the person gets exit 3. It says a full queue is never cut, but settled steps without a class are now dropped to make room. It does not say that a step needs its class (--act) while the technical facilitator is on auto, and apart from the list of options it does not mention settling a step. The command page is up to date.

Added 24 December 2026, from a comparison of all the open records with each other: The brief chapter 26-mode.md already states all four points. Do not write that settled steps are dropped: iss-2612230335150347 ended that. Check the four points against the chapter and commands/mode.md, then resolve this record. Leave the dispute on exit codes to iss-2611040555347290. This is a documentation change only, so the documentation lint is the test.
