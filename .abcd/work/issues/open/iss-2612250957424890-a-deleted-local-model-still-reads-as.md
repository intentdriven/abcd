---
schema_version: 1
id: "iss-2612250957424890"
slug: "a-deleted-local-model-still-reads-as"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect.go"
remedy: "Have `abcd ahoy --providers` fetch the list of models each server offers and show every configured one as present, missing, or unverified where no list came back. It edits nothing: dropping a model from the settings stays the person's call."
---

`abcd ahoy --providers` (`internal/surface/cli/ahoy_connect.go`) prints model names straight from the settings file and does not check them with the server. So a model deleted on a local server is still listed as though it could be used.
