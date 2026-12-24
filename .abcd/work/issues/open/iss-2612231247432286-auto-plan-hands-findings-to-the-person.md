---
schema_version: 1
id: "iss-2612231247432286"
slug: "auto-plan-hands-findings-to-the-person"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/autoplan.go"
remedy: "With the facilitator on auto, hand a FIX FIRST plan back to the technical facilitator instead of the person, say so in the hand-back, and let the planning go on once their answers are recorded as decisions."
---

build --auto-plan hands its review findings back to the person even when the technical facilitator is on auto. A FIX FIRST verdict from either plan review hands the lane back as not-planned, and commands/build.md tells the session to point the person to the planning interview, whatever the facilitator mode. On 23 December 2026 sessions on the other account kept asking the person to plan, and the person asked why; the coordinating session settled the findings with abcd decide and ran --auto-plan again. Cost: days of delay on one intent (estimate) and the person's attention. Any project that plans with the facilitator on auto has the same.
