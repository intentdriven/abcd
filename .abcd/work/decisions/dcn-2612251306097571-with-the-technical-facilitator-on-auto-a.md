---
id: dcn-2612251306097571
slug: with-the-technical-facilitator-on-auto-a
date: 2026-12-25
door: one-way
risk: high
reverse: "The person would have to rule that a yes of theirs is needed once more before a report is published or closed. Such a ruling reaches later reports only."
files: ["commands/embargo.md", "internal/core/autonomy/question.go", ".abcd/development/decisions/adrs/2610120558328615-a-private-advisory-s-record-never-enters.md"]
on_auto: true
held_for: facilitator
---
2026-12-25 — A ruling the person gave on 25 December 2026. With auto set for the technical facilitator, a session may on its own publish a private security report after a release has shipped its repair, and may close one found to be no real problem. The person's yes is awaited for neither, and their being away holds neither back. The question put to them set their ruling of 16 December (dcn-2612161202217130) against the away rules, which were stricter and had left all publishing and closing to them. Their answer upholds the 16 December ruling, and what dcn-2612111025096591 ruled on publishing. It overrides the away rules on these two acts alone, and it also overrides dcn-2612111025096591 where that record reserved the closing of such a report to the person. Nothing else on the list in the away rules changes hands, and that includes each other kind of message sent outward. A publication cannot be recalled, so the session that publishes has two things to do. Beforehand it checks the text against every report still open, to see that it neither describes nor hints at one. Afterwards it reads what was published. commands/embargo.md and the source of the away rules, internal/core/autonomy/question.go, do not yet say this. Nor does adr-2610120558328615, an accepted record: its decision point 4 still has a host pass an approval only after the person has seen what it covers and said yes, and lets no agent supply one on its own. iss-2612111025302103 holds that work. Why: a repaired and released fault stays unknown to users for as long as its report waits for a yes.
