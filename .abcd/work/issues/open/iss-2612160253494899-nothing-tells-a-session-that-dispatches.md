---
schema_version: 1
id: "iss-2612160253494899"
slug: "nothing-tells-a-session-that-dispatches"
severity: "minor"
category: "process"
source: "impl-review"
found_during: "heldwatch-1214 ruthless review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules"
remedy: "A rule, injected when a prompt dispatches sub-agents or sets the away mode, tells the session to start abcd agents held --session-dir <its session dir> --watch in the background and to stop or answer the agent it names; the away-mode setup names the same command"
---

Nothing tells a session that dispatches sub-agents to start abcd agents held --watch. Only commands/agents.md says to arm it. No rules domain, hook or away-mode step mentions the verb. So an unattended interactive session that never reads that page can dispatch a sub-agent whose call the host holds for a person, and the stall goes unreported for hours, as on 1 and 13 December, with the watcher unused. Found by the ruthless review of the held-confirmation resolve on heldwatch-1214.
