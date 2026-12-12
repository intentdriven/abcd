---
schema_version: 1
id: "iss-2612092055087995"
slug: "harness-guard-home-exception"
severity: "nitpick"
category: "documentation"
source: "plan-review"
found_during: "security review of the harness-age plan at 1ac84a7"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610031342374947-when-a-person-runs-abcd-s-check-on.md"
remedy: "Say in the spec that the guard is HostGuards' and that the account's home is the one case it sets aside, matched by file identity so repository content cannot become it."
---

The planned harness version reading (spc-2610031342374947, open on branch harnessage-1209 until it lands) says the reading is never made without a guard, but ahoy.HostGuards drops the account's home even as the working folder (internal/core/ahoy/copies.go, the home check in HostGuards), so a check run from home hands the reading an empty guard list by design.
