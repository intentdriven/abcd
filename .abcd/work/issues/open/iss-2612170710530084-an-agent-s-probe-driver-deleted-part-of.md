---
schema_version: 1
id: "iss-2612170710530084"
slug: "an-agent-s-probe-driver-deleted-part-of"
severity: "major"
category: "process"
source: "user-observation"
found_during: "procsub-1217 round 4 review"
origin: researcher-authored
production_mode: hand-written
found_at: "agent probe drivers run outside any sandbox"
remedy: "Give agents a probe runner that runs each line under sandbox-exec with a profile denying every file write outside one scratch directory, refuses a line holding a delete, and is the only route a brief names for shell probes; until it exists, briefs require that sandbox by hand (decision of 17 Dec)."
---

An agent's probe driver deleted part of the person's home folder: a review agent fed each line of a probe file to bash and zsh through a Python driver, one line carried a real delete of the home folder in place of a harmless payload, and bash ran it twice at 07:05 on 17 Dec, removing ~/.config, most of ~/go and the top of ~/Music before a five-second timeout stopped it. The shell guard judges only the command the agent types, so a script that feeds lines to a shell runs anything they hold unread, and nothing confines an agent's shell writes to its scratch directory.
