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
remedy: "When the next step of a run is one the spec marks needs the person, do not open an implementer lane on it: end the run at once with a hand-back that names the step and what it waits on, so the person sees it; open lanes past it only on steps the spec says do not wait on its outcome. Until then, the build page tells an agent to hand such a lane back through the implement verbs rather than leave it idle."
---

abcd build opens its first lane on a spec step marked needs the person, so a run with no person at hand stops at once. On 11 Dec abcd build itd-2610120738075547 opened lane-1 on step 1 of spc-2610120941441282, the proof rung on a real hosted session, which only the person can run, although later steps are marked build-alone; several of them (2, 4, 6 and 8) wait on that step's outcome, so it cannot simply be skipped. The implement stage then waits for an implementer receipt that no agent can honestly do the work for. A lane can be handed back by hand (implement step --release, or a receipt carrying a handback), but nothing in the loop sees a person-only step and hands back on its own, and the build page does not tell an agent to; here the agent released the run's reservation and left run-2612111138181169 idle at that stage.
