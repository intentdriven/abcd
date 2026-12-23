---
schema_version: 1
id: "iss-2612231709075191"
slug: "a-person-who-ticks-a-use-such-as-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/uses.go"
remedy: "Smaller first step: `SetUses` returns each replaced value, and the end screen names the use, in plain words, and the provider that lost it, in the same change as the line iss-2612230849145419 asks for. Then restore on untick and in `UndoConnect`, which lifts the deferral, within limits: keep each route's first earlier value for the whole run; put it back only where the file still holds what this run wrote; and only if it named another provider. Test, seen failing first: B takes `shadow:a/m`; the result and end screen name a; unticked, even after two answers, the file is as before; another's change stays."
---

A person who ticks a use, such as the drain's checks, for a new provider in `abcd ahoy connect` takes it from the provider that had it, and no screen or `--json` field says so. Unticking it one step back from the end screen deletes the route instead of putting it back, so the use is left without the route it had before the run. `SetUses` (internal/core/oracle/uses.go) writes over whatever stands, and `UsesResult` has no field for a replaced route of another provider. A trial route (`shadow:`) becomes one that acts. It needs two providers and an earlier route. dcn-2612120755234699 deferred putting back an overwritten route when a setup is taken back, because the change to the result's shape was larger than that round, and the loss needs a person to go back past the verification. It covers neither the silence nor this untick. Read in the code; no test was run.
