---
schema_version: 1
id: "iss-2611290852012305"
slug: "while-the-person-was-away-abcd-mode"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "away run 2026-11-28/29"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_permission_request.go"
remedy: "Count the away mode as unattended in the PermissionRequest hook, so a prompt while the person is away is refused at once with the rewrite advice and the agent goes on; record each refused or waiting prompt (the refusal, and the host's permission_prompt Notification for one no hook can answer) where the person's waiting list reads it, so the dashboard and the status line show it; the grounds are the host's documented behaviour in its permission-modes and hooks pages."
resolution: "fixed in two changes: the approval-prompt hook refuses a prompt at once while the person is away (#1885), and the hooks record every refused or waiting prompt and bare abcd mode lists them (#1891). The dashboard's reading of the list is designed into spc-2610040741034208 and is built with the dashboard; the status line does not show the list yet, which iss-2611300053442453 carries"
impact: fix
resolved_by:
  commit: "bd593fde413d01eb5fdb422976a526da1a3d49f5"
---

While the person was away (abcd mode autonomous, facilitator on auto), two of the host's own approval prompts held background agents for hours overnight: a mock-up builder from 03:17 to 08:42Z and a status-line builder from 04:51 to 08:42Z, and a third came at 08:46Z. Each was the host's removal check for a shell command it could not parse well enough to rule out a delete (an inline Python heredoc chained with other steps; a zsh-only expansion feeding a reservation take-over), which no PreToolUse allow can pass and which bypassPermissions still prompts for. abcd's PermissionRequest hook (internal/surface/cli/hook_permission_request.go) refuses such prompts only while a build or drain runs for the checkout (loop.RunningUnattended), so in the away mode it said nothing and the prompt waited on a person who was not there. Nothing showed the person that a prompt was waiting, either.
