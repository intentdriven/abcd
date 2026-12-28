---
schema_version: 1
id: "iss-2612251403113532"
slug: "the-dashboard-s-spec"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610040741034208-a-product-thinker-opens-abcd-s-dashboard.md"
remedy: "Waits on: the product thinker's answer on the colour of a card with nothing broken and nothing left to finish behind its block (one that has used up its spending limit, for instance), which under decision 97 is no longer red and must be asked about ahead of step 12's item cards; and pull request 2044 merging. Then, before this issue closes, write into the spec: (a) decision 96, in D18, D30, P14, the view button's description, step 14 and every other step that draws part of the facilitator's view (step 11's status row, step 12's lanes and step 15's timeline included), with their tests, naming both personal settings and the step that reads each. (b) Under D30, that an act reserved to a person, switching auto among them, gets a control only once adr-2610032150581128 has been amended to allow that very write, and until then is plain text saying where to do it; an amendment unlocks only its own act, and step 21's covers answering a hand-back alone, so the auto switch, Mark reviewed and Reverse… stay text after it. (c) Where the page needs a proof of the person no agent can produce, on top of the owner's checked device and an amended ADR: changing a facilitator setting (decision 96) and confirming the acts iss-2612162212260030 names (review marks, held one-way decisions, every act refused to an agent). No such proof is asked for a hand-back answered at step 21 (dcn-2612260937165533); whether Reverse… (carried out in a session under decision 53) needs one, the spec must not settle by itself. (d) dcn-2612050859470628 on the status pills (red ! blocked pill and red border, blue for work under way and the rest), set against R8 and decisions 65 and 66 as decision 98 reads them. (e) dcn-2612261150047329 (decision 97), yellow in place of red on a card held back only by unfinished work elsewhere, with no red border, which stays on broken cards; and settle in the design that card's word, its mark, whether it has a border of another colour and how its yellow differs from the amber for a person's turn."
---

The dashboard's spec, spc-2610040741034208, was written before decision 96 of itd-2610032150577708 and has not caught up. Three places still say the old thing, with their tests: P14 (no load shows a view button or any role but the product thinker's), the account of the view button, and step 14. So does D18, which fixes the product thinker as the starting role of each load and leaves the server blind to the view.

Decision 96 gives a person two settings of their own, which a repository never sets. Neither has effect except on a checked device of the computer's owner; elsewhere the product thinker's view opens as before. The first opens the dashboard on the facilitator's view, with the view button showing from the start. The second is the detail mode for the facilitator's view on auto. It brings the whole view back, within decision 34's limit for that device, for looking only: decision 42's list (steps 14 and 16), the status row of decision 37 (drawn from step 11), the builds by lane of decision 40 (step 12), decision 53's decisions timeline (step 15) and anything added to the view later. The spec mentions neither setting, and no step reads either one.

Decision 96 also lets the web change the facilitator's settings at a later date. Only the dashboard may, from the owner's checked device, after adr-2610032150581128 has been amended for it, and with a proof of the person that an agent cannot produce; which proof serves is open. Settings are not the only case: iss-2612162212260030 records the product thinker's ruling that person-only acts moved to the web, review marks and held one-way decisions among them, are each confirmed by such a proof. The spec says nothing of any such proof.

The spec was not changed along with the decision (dcn-2612251401449816) because pull request 2044 is changing the same file.

## Note, 26 December 2026

Decision 96 is no longer the only one the spec has to catch up with. It must also take in dcn-2612261150047329, entered as decision 97 of itd-2610032150577708: on the dashboard, a card held back by nothing but unfinished work elsewhere is yellow, and red is kept for a broken one, the red border with it: a yellow card has no red border. So a card stopped by neither, such as by a used-up spending limit, is no longer red either, and the product thinker has yet to be asked what colour it takes. Whoever writes this into the spec also has the pill's word, its mark, whether that card has a border of another colour and its difference from the amber for a person's turn to design.

The spec also lags behind a third decision, the one the yellow amends: dcn-2612050859470628 of 5 December, on the status pills. The spec knows nothing of it, so it has no red for a blocked card, no red border and no blue for work under way. What it says of pills is its rule R8 and the intent's decisions 65 and 66, under which work under way pulses green and waiting pills pulse too. Decision 98 of the intent has the 5 December ruling govern both points. Until that ruling is written in, the yellow has nothing in the spec to stand on.

On answering a hand-back, dcn-2612260937165533, also of 26 December, trusts the owner's checked device, so step 21 takes no proof of the person.
