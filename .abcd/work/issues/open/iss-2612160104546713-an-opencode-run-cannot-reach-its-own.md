---
schema_version: 1
id: "iss-2612160104546713"
slug: "an-opencode-run-cannot-reach-its-own"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "reading the results of matrix run mx-261214150607-063f"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode.go"
remedy: "Give every opencode launch, pinned or not, a sealed configuration that allows external_directory for the run's own brief and receipt folder alone, and keeps the session going when any other outside path is refused, so the refusal reaches the model as a tool error; prove it with one live run on a local model"
---

A role abcd runs through opencode is never given access to the folder its brief and receipt sit in, and opencode ends the session at the first path outside its working directory. Run headless, opencode 1.18.31 answers its own external_directory question with a rejection, and a rejection stops the agent loop. The matrix keeps each copy's brief and receipt in matrix-handoff/, outside the copy, so of the 24 local copies of matrix run mx-261214150607-063f (14 and 15 December) 20 ended on such a rejection, several while writing the receipt and one after 5 seconds, and all 24 were scored as failures of the model. Any role routed through opencode whose receipt lies outside its working directory meets the same end. Read from opencode's own session store after the run.
