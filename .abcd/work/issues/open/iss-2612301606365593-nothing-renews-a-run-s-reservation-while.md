---
schema_version: 1
id: "iss-2612301606365593"
slug: "nothing-renews-a-run-s-reservation-while"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "keeping a lane's reservation through a wait for Codex"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/codex_place.go"
remedy: "Renew what is due as the launch takes the profile and while it runs, on the load gate's renewal rounds; a test holds a launch past the lease and sees the hold kept."
refines: [iss-2610171047098960]
---

Nothing renews a run's reservation while one step is inside a Codex launch. A step can wait for the profile and then run for more than two hours at the default bounds, which can be longer than what is left of the lease when it began.
