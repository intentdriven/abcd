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
remedy: "When the next step of a run is one the spec marks needs the person, open no implementer lane on it: hand that step back to the person, naming it and the steps its own outcome line says it holds back, and go on opening lanes only for steps that outcome line does not name; when no such step is left, end the run with that hand-back."
---

abcd build opens its first lane on a spec step marked needs the person, so a run with no person at hand stops at once. On 11 Dec abcd build itd-2610120738075547 opened lane-1 on step 1 of spc-2610120941441282, the proof rung on a real hosted session, which only the person can run, although later steps are marked build-alone; several of them (2, 4, 6 and 8) wait on that step's outcome, so it cannot simply be skipped. The implement stage then waits for an implementer receipt for work no agent can do. The one way a lane is handed back is an implementer receipt that carries a handback; nothing in the loop sees a person-only step and hands it back on its own, so here the agent released the run's reservation and left run-2612111138181169 idle at that stage.
