---
schema_version: 1
id: "iss-2612041637323859"
slug: "with-the-technical-facilitator-on-auto"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/embargo.md"
remedy: "Make embargo triage follow facilitator.mode: under auto, abcd records the verdict in the private store itself, with its grounds, and tells the person afterwards how to reverse it; every act that takes an advisory out of the store (publishing, closing it on the forge, and the public issue a public-track verdict files) keeps one person's yes per release cut, given once for the release's whole set, so the person reads no advisory text; under human every act stays the person's as today (dcn-2612041639531352)."
deferred_after: v0.18.1
deferral_reason: "Carried past this cut: the remedy changes which advisory acts belong to the person under auto, a trust-boundary redesign of the embargo verbs that needs its own planned change and review. Until then every advisory waits on the person, which delays it but never publishes or closes one wrongly. Ruled for this cycle on 5 December."
---

With the technical facilitator on auto, the embargo verbs still reserve two acts to the person whatever the mode: embargo triage keeps the verdict for the person, and embargo publish and close need the person's --approve after they have read the advisory text. Under auto the person has handed technical judgement to abcd, so any advisory would wait on a person who has said they will not read it, and a fix could not reach a published advisory without them.

## Deferral 2026-12-05

Deferred past v0.18.1: Carried past this cut: the remedy changes which advisory acts belong to the person under auto, a trust-boundary redesign of the embargo verbs that needs its own planned change and review. Until then every advisory waits on the person, which delays it but never publishes or closes one wrongly. Ruled for this cycle on 5 December.

## Note, 25 December 2026: later rulings answer part of this

The person has since answered for three of the acts for which the remedy above asks one yes per release. Marking an advisory fixed, and publishing it when a release carries the repair, are a session's on auto (dcn-2612111025096591, 11 December; dcn-2612161202217130, 16 December). Those two differ on closing one that turns out to be no real problem. The person's answer of 25 December, which gives that act to a session on auto too, is on record in dcn-2612251306097571. For now that record carries `held_for: facilitator`, so it cannot yet justify closing any advisory; publishing rests on dcn-2612111025096591 and does not wait. Its grant to close takes effect only after the person has run `abcd decide --reviewed` on it from a terminal of their own; no agent may run that for them, even one that has been told they agree. Triage needs no further work: under auto `abcd embargo triage` takes `--by technical-facilitator` (dcn-2612111730178396). For the acts not named here the remedy still holds, pending a ruling. Rewording the texts that lag behind is iss-2612111025302103.

## Note, 26 December 2026: what the texts say now

Both waits are over. The person marked dcn-2612251306097571 reviewed on 26 December, so its grant to close is in force, and commands/embargo.md, the away rules, adr-2610120558328615, invariant 22 and the verbs' help say what the rulings say. Under auto a session records a fix, publishes an advisory whose fix a published release holds and closes one judged not-a-vulnerability, with no yes from the person, for the release or for the act. What the remedy above still asks for, and nothing builds, is one yes per release for the rest that takes an advisory out of the store: a close on not-abcds or public-track still takes the person's yes, one advisory at a time.
