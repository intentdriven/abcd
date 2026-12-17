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

abcd build, drain and drive start agents headless through the runner, which answers each tool call from an allow and a deny list and, for a role granted the shell, through abcd's guard as the permission tool (internal/core/runner/claude.go). What is missing is an operating-system fence beneath that: the fence of spc-2610161751056096 has 1 of its 25 steps landed (17 Dec), so a launch granted the shell can write wherever the account can through any program it starts, and no run says so to the person who starts it.
