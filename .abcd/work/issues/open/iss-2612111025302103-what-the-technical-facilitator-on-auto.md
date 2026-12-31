---
schema_version: 1
id: "iss-2612111025302103"
slug: "what-the-technical-facilitator-on-auto"
severity: "minor"
category: "inconsistency"
source: "user-observation"
found_during: "advisory publishing after the v0.18.3 cut, 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/embargo.md"
remedy: "Hold a sit-down with the person to agree what facilitator mode auto covers and what it never covers, act by act, record it as one ADR, then reword the away rules, the embargo command page, the facilitator-mode docs and any other page that names a person-only act so they all match it."
---

What the technical facilitator on auto covers, and what stays the person's, is not agreed in one place, and the record contradicts itself. On 11 Dec the person ruled in session that with the facilitator on auto the agent files, triages as a vulnerability, records the fix of and publishes a security advisory itself once its fix is in a published release, passing the publish approval digest without asking them to read the text (dcn-2612111025096591). The embargo command page still says a host passes that digest only after the person has seen the text and said yes in that session, and the away rules (internal/core/autonomy/question.go, the person-only acts) list the embargo close's approval, the triage verdict and publishing anything as acts only the person may approve, so the away question route still tells an agent to queue them, and a page reword alone would leave that code unchanged. An agent following the written rules asks where the person has said not to, and one following the ruling acts where the pages and that code forbid it. Other acts sit on the same line and are not settled either: the drain's hand-back, pushing and merging pull requests, a release sign-off, deleting work another session made, and marking a decision reviewed.

## Note, 25 December 2026: part of this needs no sit-down

Two weeks on, both texts still leave all publishing to the person. Some of the acts above are ruled: publishing an advisory (dcn-2612161202217130), the drain's hand-back (dcn-2612111730178396) and landing one's own finished work (dcn-2612080902430433). On 25 December the person was asked about publishing and closing an advisory against what the away rules say, and their answer is on record in dcn-2612251306097571. The answer on closing does not apply yet, because the record is waiting for the facilitator (`held_for: facilitator`) and nothing may be closed by relying on it; publishing rests on dcn-2612111025096591 and does not wait. The wait ends when the person themselves, not an agent passing on their agreement, marks it reviewed by typing `abcd decide --reviewed` at a terminal. Rewording commands/embargo.md and internal/core/autonomy/question.go needs no sit-down: the part on publishing can be done now, and the part on closing waits for that mark. A third text says the older rule: decision point 4 of adr-2610120558328615, an accepted ADR, still lets no agent supply an approval on its own, so it needs an amendment too, for publishing now and for closing after the same mark. The wider gap, a ruling about who acts leaving older wording behind unnoticed, is iss-2612251255369938.

## Note, 26 December 2026: publishing and closing are now in the texts

The change that joins the advisory work to the question check rewords the texts named above for two acts. commands/embargo.md, the away rules in internal/core/autonomy/question.go, an amendment of adr-2610120558328615, invariant 22, the mode and guard pages and the help of the embargo verbs now let a session on auto publish an advisory whose fix a published release holds, and close one judged not-a-vulnerability, each only with the steps the embargo page sets out. The wait the note of 25 December gives for closing is over: dcn-2612251306097571 carries the person's review mark of 26 December. What is left of this record is the sit-down over the acts no ruling covers yet, deleting work another session made, a release sign-off (ruled since for abcd's own repository, dcn-2612300159189836) and marking a decision reviewed among them, and the one ADR that says in one place what auto covers.
