---
schema_version: 1
id: "iss-2612170911263477"
slug: "abcd-build-drain-and-drive-start-agents"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 home-folder delete follow-up with the person"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner"
remedy: "Until the fence's launch step lands, have each runner-launching verb print one line at its start saying its agents run unfenced and naming the spec, and drop the line in the change that fences the launch."
---

abcd build, drain and drive start agents headless with permission prompts bypassed, and the fence of spc-2610161751056096 that would contain them has 1 of its 25 steps landed (17 Dec), so every runner launch today runs with the account's full write reach, and no run says so to the person who starts it.
