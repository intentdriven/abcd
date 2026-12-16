---
id: dcn-2612160113344379
slug: how-the-sandbox-spec-s-readiness-check
date: 2026-12-16
door: two-way
risk: low
reverse: "Edit step 18 and the paragraph on the readiness check in the spec, and criterion 10 of the intent, then record the new choice."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md", ".abcd/development/intents/planned/itd-2610161621364075-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — How the sandbox spec's readiness check is built (spc-2610161751056096 step 18, itd-2610161621364075 criterion 10, technical facilitator). It stands before the step that puts the fence up by default, which stays last. It judges the machine with the fence's own check and trial launch from step 5, not with step 1's probes, which leave no code. Every yes it takes is typed by the person at a terminal with no host session above it, the rule the install offer already has, because an answer given inside a host session reaches abcd through the agent; in a host session it names each step and asks nothing. It makes a profile only through runner.MakeProfile, the one writer of a profile, so its tests sit with the command line and the runner and not with the fence package, which imports neither. The settings file of a launch is not a missing piece, since abcd writes it for each launch unasked. Its offer about a login found in the keychain is to open the keychain app and name the item to look for, because no supported way to open the app at a named item is known; step 1 probes for one, and where it finds one the offer opens the app there.
