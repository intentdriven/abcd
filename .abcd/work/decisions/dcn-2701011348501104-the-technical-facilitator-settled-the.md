---
id: dcn-2701011348501104
slug: the-technical-facilitator-settled-the
date: 2027-01-01
door: two-way
risk: low
reverse: "Reopen question 4 of itd-2611011325430933 and record a decision that supersedes this one"
files: [".abcd/development/intents/planned/itd-2611011325430933-a-person-can-set-an-old-linux-pc-or-mac.md", ".abcd/development/specs/open/spc-2611241502296629-a-person-can-set-an-old-linux-pc-or-mac.md"]
rule_texts: none
on_auto: true
---
2027-01-01 — The technical facilitator settled the open question on the part added to the spare computer intent (itd-2611011325430933, dcn-2701011300461270): the added part is the run on the Mac its owner controls and its report, and nothing more. The ruling that the change goes on is read narrowly. Lacking a Mac of the forge gives neither abcd nor the checker a ground to keep any change back; this follows from adr-2611241456294452, by which the result from a checking machine is never required, and so it is true in every project that uses abcd. What a project has itself made a condition at its forge remains that project's own: where a hosted Mac result is demanded, the change waits there just as it would with no checking machine, and the report never stands in for that result. No landing rule and no release rule changes, and a release build never runs on the machine of the owner.
