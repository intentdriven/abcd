---
schema_version: 1
id: "iss-2701020442219977"
slug: "setup-asked-again-forgets-named-models"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the provider setup"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "Keep every named model in the request made after the key or the model is asked for again."
resolution: "The request made after the key or the model is asked for again lists every model named, with the one picked first where the verified one was chosen again."
impact: fix
---

A setup that asks for the key or the model again at a terminal forgets the other models the person named. After a refused key the next request lists only the model that was verified, and after a model the service does not have it lists only the one picked. A setup that named a second model because a route needs it is then refused again and told to name a model that was named.
