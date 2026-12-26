---
schema_version: 1
id: "iss-2612251306520272"
slug: "abcd-decide-has-no-way-to-record-a"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "recording a ruling of the person, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "A decision can say who ruled, by a flag such as --ruled-by person. Which session gave the answer, and when, stays on this computer, in the store iss-2612251411081218 sets out. abcd leaves a one-way door unheld, recorded as ruled by the person, on one condition: it opens that session's transcript again and finds there, in the person's own words, an answer to this very decision's question. A pointer by itself lifts nothing, a message relayed by someone else is turned away, and where no answer turns up the decision is held as now. commands/decide.md states which door fits a standing rule whose individual acts are irreversible. Tests, failing first: not held when the answer is found; held when none is found, when the text found was relayed, and when the yes at that minute answered something else."
---

A ruling the person has already given has no form in abcd decide.

The instance, 25 December 2026: in a session of their own the person chose between two rules about publishing private reports. The session wrote the choice down with `--door one-way`, the facilitator being on auto, and abcd marked it held for the facilitator (`held_for: facilitator` on dcn-2612251306097571), telling the agent to wait for an answer in that person's session. That answer had only just been given. What holds a decision is the door its recorder states: dcn-2612111025096591 and dcn-2612161202217130, earlier rulings on this subject, state none and are not held. The person is thereby open to a second asking of a question they have answered.

## Note, 25 December 2026, twenty-second round

Only the name of who ruled goes into the committed record. The computer keeps a pointer to the answer itself; since every session of the account can write that pointer, it proves nothing alone.
