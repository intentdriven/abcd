---
id: dcn-2612300100296788
slug: until-sandbox-step-10-is-on-the-default
date: 2026-12-30
door: two-way
risk: low
reverse: "Record a new decision that lands steps 8 and 10 together instead, and take the macOS refusal out of step 8."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
rule_texts: none
on_auto: true
---
2026-12-30 — Until sandbox step 10 is on the default branch, a run on macOS that sets runner.sandbox.off to false is refused before anything is created, as such a run on Linux already is, with a reason that says no agent is yet started inside the fence; step 10 lifts the refusal. By the technical facilitator on auto, for spc-2610161751056096 steps 8 and 10. Grounds: with step 8 alone the fence check would pass and agents would start unfenced while the person believes they are fenced.
