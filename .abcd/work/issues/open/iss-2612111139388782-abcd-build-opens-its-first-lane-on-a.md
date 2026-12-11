---
schema_version: 1
id: "iss-2612111139388782"
slug: "abcd-build-opens-its-first-lane-on-a"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "autonomous build attempt, 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/build.md"
remedy: "When the loop picks a lane's step, skip a step the spec marks needs the person while a later build-alone step does not depend on it, and when only needs-the-person steps remain, end the run with a hand-back naming them instead of opening a lane."
---

abcd build opens its first lane on a spec step marked needs the person, so a run with no person at hand stops at once. On 11 Dec abcd build itd-2610120738075547 opened lane-1 on step 1 of spc-2610120941441282, the proof rung on a real hosted session, which only the person can run, although steps 2 to 6 and 8 to 11 are marked build-alone and need no one. The implement stage then waits for an implementer receipt that no agent can honestly write, and no verb parks the lane or moves it to the next build-alone step, so the agent released the run's reservation by hand and left run-2612111138181169 idle at that stage.
