---
schema_version: 1
id: "iss-2612300732087951"
slug: "the-write-proof-s-option-for-a-machine"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "review of iss-2612241040255608"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/write-proof/main.go"
remedy: "Ask for a second sign the forge sets besides RUNNER_ENVIRONMENT before cmd/write-proof accepts -try-missing"
---

The write proof's option for a machine thrown away after its job should rest on more than one sign that the machine is one, since it makes files below the home folder.
