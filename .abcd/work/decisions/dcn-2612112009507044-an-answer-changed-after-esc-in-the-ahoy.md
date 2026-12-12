---
id: dcn-2612112009507044
slug: an-answer-changed-after-esc-in-the-ahoy
date: 2026-12-11
door: two-way
risk: low
reverse: "Remove connectWizard.forget and the dependents table, and restore apply's conditional writes."
on_auto: true
---
2026-12-11 — An answer changed after ESC in the ahoy connect steps clears what rested on it: a new kind clears the address, project, location, home, variable, key and model; a new home clears the variable and the key; a new address, project or location clears the model; and a new name or address also clears a saved key chosen for the old one, since that consent named one credential and one host. Answers a flag gave are never cleared, and apply() writes every request field on every pass. Grounds: fix round ruling 3, both directions (openai to vertex, vertex to openai) tested.
