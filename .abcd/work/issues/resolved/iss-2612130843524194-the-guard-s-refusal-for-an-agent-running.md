---
schema_version: 1
id: "iss-2612130843524194"
slug: "the-guard-s-refusal-for-an-agent-running"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut docs fidelity"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/personacts.go"
remedy: "Word the refusal as what the registration will do once itd-2611041815429986 ships, or say the list records the tool's location only for now, keeping the person's-act reason"
resolution: "The guard's refusals for abcd needs add, register and waive now say what each act records today, and say the PATH placement, the running of the registered file and the check before a run come once itd-2611041815429986 ships; TestTheToolRefusalsSayWhatShipsNow holds all three to it"
impact: fix
---

The guard's refusal for an agent running abcd needs add (internal/core/guard/personacts.go, the abcd-needs-add entry) says the list decides which registered programs move ahead on PATH for every command abcd starts there, but brief invariant 26 says no command abcd starts is yet given a PATH from the registrations, so the refusal states as current a behaviour that has not shipped; found by the v0.19.0 docs-fidelity review.
