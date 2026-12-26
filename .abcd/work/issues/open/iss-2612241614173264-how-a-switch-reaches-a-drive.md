---
schema_version: 1
id: "iss-2612241614173264"
slug: "how-a-switch-reaches-a-drive"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "planning the settings screens"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Design a way for a switch, turning a service on or off, a yes to a move and the choice to move begun work along to reach a running or waiting drive that a lane's own code cannot use, and have the design pass a security review before anything is built. Until then no step of itd-2612241549284040 that needs it is built, and a switch applies to the next start. So that saving a switch does not end a drive that is running, the setting it writes has to be one whose edit the hold in internal/core/runner/wall.go lets pass, which takes a recorded decision."
related_intents: [itd-2612241549284040]
---

A switch between subscriptions, turning a service on or off, or a yes to a move, has no way to reach a drive that is running or waits. The person ruled that a switch needs no restart (dcn-2612241412591208), but a drive holds the person's settings file on purpose, so that code a lane runs cannot change what the drive may spend, and an edit of a held setting ends the drive (commands/drain.md).
