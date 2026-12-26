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
remedy: "Wait for pull request 2044 to merge, then write decision 96 into the spec: D18, D30, P14, the view button's description, step 14 and every other step that draws part of the facilitator's view (the status row of step 11, the lanes of step 12 and the timeline of step 15 included), with their tests, naming both personal settings and which step reads them. Under D30 also say that each act reserved to a person, switching auto among them, gets a control only after adr-2610032150581128 has been amended to allow that very write, and before then is plain text naming the place to do it. The amendment of step 21 covers answering a hand-back and nothing else, and each amendment unlocks only its own act, so after step 21 the auto switch, Mark reviewed and Reverse… are still shown as text. State too where the page needs, on top of the owner's checked device and an amended ADR, a proof of the person that no agent can produce: changing a facilitator setting (decision 96), and confirming the acts iss-2612162212260030 names (review marks, held one-way decisions and every act refused to an agent). Leave open whether the latter covers two others, answering a hand-back at step 21 (dcn-2612050959292450 gives its terms) and Reverse… (carried out in a session under decision 53): the spec should not settle that by itself."
---

The dashboard's spec, spc-2610040741034208, was written before decision 96 of itd-2610032150577708 and has not caught up. Three places still say the old thing, with their tests: P14 (no load shows a view button or any role but the product thinker's), the account of the view button, and step 14. So does D18, which fixes the product thinker as the starting role of each load and leaves the server blind to the view.

Decision 96 gives a person two settings of their own, which a repository never sets. Neither has effect except on a checked device of the computer's owner; elsewhere the product thinker's view opens as before. The first opens the dashboard on the facilitator's view, with the view button showing from the start. The second is the detail mode for the facilitator's view on auto. It brings the whole view back, within decision 34's limit for that device, for looking only: decision 42's list (steps 14 and 16), the status row of decision 37 (drawn from step 11), the builds by lane of decision 40 (step 12), decision 53's decisions timeline (step 15) and anything added to the view later. The spec mentions neither setting, and no step reads either one.

Decision 96 also lets the web change the facilitator's settings at a later date. Only the dashboard may, from the owner's checked device, after adr-2610032150581128 has been amended for it, and with a proof of the person that an agent cannot produce; which proof serves is open. Settings are not the only case: iss-2612162212260030 records the product thinker's ruling that person-only acts moved to the web, review marks and held one-way decisions among them, are each confirmed by such a proof. The spec says nothing of any such proof.

The spec was not changed along with the decision (dcn-2612251401449816) because pull request 2044 is changing the same file.
