---
id: dcn-2612111216234553
slug: an-embargoed-finding-graded-critical-or
date: 2026-12-11
door: two-way
risk: low
reverse: "Record a later ADR that names another exit for an embargoed finding, and rewrite rules 1, 3 and 4 of adr-2612111049468239, invariant 34 and the criteria of itd-2612111051111897 to match, citing this decision."
on_auto: true
---
2026-12-11 — An embargoed finding graded critical, or a security major in the embargo store, stops blocking a release cut once it carries recorded fix commits and every one of them is reachable from the commit being cut. Recording those fix commits with abcd embargo fixed for such a finding counts as clearing it, so under rule 4 of adr-2612111049468239 it is the person's own act at their terminal, and no agent and no facilitator on auto may make it. This is the landed fix of a store record; the landed fix of a ledger record stays a commit on the default branch that moves the record into resolved/ and that the RS001 gate accepts. Applied to rules 1, 3 and 4 of adr-2612111049468239, brief invariant 34 and itd-2612111051111897. Grounds: an unpublished advisory can only be published after its fix ships in a release tag (itd-2609151658486398), so without an exit the cut that ships the fix of an embargoed critical always refuses.
