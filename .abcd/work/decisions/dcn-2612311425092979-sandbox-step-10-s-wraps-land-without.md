---
id: dcn-2612311425092979
slug: sandbox-step-10-s-wraps-land-without
date: 2026-12-31
door: two-way
risk: low
reverse: "record a new decision that lifts the refusal with step 10, and apply the lift commit"
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md", ".abcd/development/brief/05-internals/03-configuration.md"]
rule_texts: none
on_auto: true
---
2026-12-31 — Sandbox step 10's wraps land without lifting step 8's refusal on macOS: a run that sets runner.sandbox.off to false is still refused before anything is created. The lift is a commit of its own that lands on top of step 11, after the trials and one answer of the person's. This replaces the part of dcn-2612300100296788 that had step 10 lift the refusal. Grounds: until step 11 a fenced launch that is granted a linked worktree is refused, so a run with the refusal lifted would reserve, make its lane and then be refused at the launch; and the fence has not had its trials.
