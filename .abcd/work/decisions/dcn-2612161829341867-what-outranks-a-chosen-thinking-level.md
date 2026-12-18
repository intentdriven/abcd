---
id: dcn-2612161829341867
slug: what-outranks-a-chosen-thinking-level
date: 2026-12-16
door: two-way
risk: low
reverse: "Take claudeLevelHeld out of internal/core/runner/thinking.go, and a cell starts whatever those settings hold."
files: ["internal/core/runner/thinking.go"]
on_auto: true
---
2026-12-16 — What outranks a chosen thinking level refuses the cell before its run is recorded (step 22 of spc-2612160118357936). Claude Code takes a level in its settings' environment over the one it is started at, lowers it to a cap its settings hold for every model or for that one, and, for the models whose thinking can be turned off, runs them with none, or to a fixed budget, while the settings say so, whatever the level. Each would have a cell measured at another level than the one its record names, unsaid. So a claude cell set to a level is refused while a settings file abcd already reads for a cell's key holds one of them, naming the file and the setting; a cell with no level chosen is not asked. A cap an organisation holds on its server alone cannot be read from this machine and is not checked. A saved level or a default level in the settings is outranked by the one the cell is started at, so neither refuses it.
