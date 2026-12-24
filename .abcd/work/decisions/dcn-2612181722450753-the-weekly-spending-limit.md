---
id: dcn-2612181722450753
slug: the-weekly-spending-limit
date: 2026-12-18
on_auto: true
---
2026-12-18 — The weekly spending limit (iss-2612181504252516) is built in two parts so it never touches files dev holds for Vertex step 1. This branch adds the question to ahoy connect, keeps the answer only in the person's machine config beside the account's block with a shipped default of one US dollar a week, and adds a small core package that keeps each block's priced spend for the week and refuses a start once the limit is reached, naming the block and the setting. The one-shot provider reviewer calls it once both are on main; the runner's launches call it in dev's Vertex step-1 work, since dev holds internal/core/runner, and the shared note asks dev to. Grounds: dev's note of 18 December gives the weekly limit to this session and reserves the runner, experiment and matrix code to dev; the person's standing rule leaves dev's runner code alone unless dev agrees. Reverse by moving the ledger into the runner if dev prefers it there.

Refined by dcn-2612241345359580: no default ships.
