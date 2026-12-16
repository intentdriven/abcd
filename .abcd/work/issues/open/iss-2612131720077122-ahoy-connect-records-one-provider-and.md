---
schema_version: 1
id: "iss-2612131720077122"
slug: "ahoy-connect-records-one-provider-and"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "local-model setup, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/connect.go"
remedy: "Make ahoy connect keep a list of models per provider, each probed at connect (it loads and answers) and pinned for a local server (runtime, version, weights checksum and for llama.cpp also the weights file name, quantisation, context length, KV-cache type; a pin written only when whole), and let lab matrix, drain, build and review take a recorded model as provider/model; add an end-to-end test proving --use readings,drain sends a real call to the provider."
deferred_after: v0.19.0
deferral_reason: "The end-to-end proof that --use readings,drain reaches the provider ships in this cut and found nothing broken; the remaining half, a probed and pinned list of models per provider picked by name, is a new capability that belongs in an intent, not a defect fix (dcn-2612161357073747)."
---

ahoy connect records one provider and prints how to put it to use (--use readings,drain), but nothing shows that route reaches the provider end to end, and there is no easy record of several models: the person wants to keep several local models, and API models such as one on OpenRouter, recorded side by side, have abcd check that each one loads and answers before offering it, and then pick any recorded model by name for a matrix cell, a drain lane, a build or a review, with no hand edits to the settings file.

## Deferral 2026-12-16

Deferred past v0.19.0: The end-to-end proof that --use readings,drain reaches the provider ships in this cut and found nothing broken; the remaining half, a probed and pinned list of models per provider picked by name, is a new capability that belongs in an intent, not a defect fix (dcn-2612161357073747).
