---
schema_version: 1
id: "iss-2612130557357397"
slug: "commands-ahoy-md-says-ctrl-c-at-any-step"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "connect-1211 ruthless review of c9887a3"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "Make Ctrl-C there exit 130 as at the other steps, or say on the page that it ends the setup without uses and exits 0."
---

commands/ahoy.md says Ctrl-C at any step of ahoy connect exits 130, but at the uses step and the end screen Ctrl-C breaks to the ready screen and the run exits 0. Found by the connect-1211 ruthless review of c9887a3.

## Added 2026-12-23

The weekly limit question does the same in two places (ahoy_connect_limit.go, setLimitOnly and the limit step after a new account): Ctrl-C there is treated as going back, and the run exits 0. When only the limit is being changed, it also says that nothing was written. Found by the review of the commits of 7 to 20 December 2026.
