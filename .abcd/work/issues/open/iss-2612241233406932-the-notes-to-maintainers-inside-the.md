---
schema_version: 1
id: "iss-2612241233406932"
slug: "the-notes-to-maintainers-inside-the"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "second token audit, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/command-facts-sync/main.go"
remedy: "After step 3 of itd-2612241024469494, which changes the same generators, shorten each marker to a name the generators and the drift tests still find without doubt, and keep the note on how to regenerate in the generator and the test's failure text; bump each agent's prompt_version."
---

The notes on regenerating inside the generated blocks reach the model: 12,345 bytes over the command pages and 8,032 over the agent definitions, about 450 bytes in every reviewer and read again on every call it makes.
