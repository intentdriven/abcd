---
schema_version: 1
id: "iss-2612241233423916"
slug: "two-command-pages-that-refuse-an-agent"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "second token audit, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/start.md"
remedy: "Set the host's field that keeps a command from being offered to the model on those two pages, after checking in a live session that the host honours it for a plugin's pages; leave the planning interviewer's definition where its tests and the agent contract read it."
---

Two command pages that refuse an agent, start and experiment, are still listed to agents at every start, so a session reads two descriptions of commands it cannot run.
