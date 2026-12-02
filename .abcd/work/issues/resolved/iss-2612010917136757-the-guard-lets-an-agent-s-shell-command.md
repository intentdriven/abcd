---
schema_version: 1
id: "iss-2612010917136757"
slug: "the-guard-lets-an-agent-s-shell-command"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "away-mode run 2026-12-01"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "The guard refuses, before the host's checker sees it, each command shape known to make that checker ask (zsh-only parameter expansion flags first, then each further shape as it is seen), naming the portable form: a script file written with the file tool and run with bash or python3 -I. Each refusal names the shape, so a new shape can be added when one is reported."
resolution: "The guard refuses zsh's flagged parameter expansions (host-unreadable-shape) on the line, in its substitutions and in a bash -c or zsh -c string, naming the shape and the portable form; it refuses a shell call whose input names its command more than once; and the PermissionRequest hook records every shell prompt it sees in .abcd/.work.local/permission-prompts.jsonl."
impact: fix
---

The guard lets an agent's shell command through that the host's own command checker cannot read, so the host stops for a person's approval even when every permission is waived, and an unattended run waits on a person who is away. Seen 2026-12-01 at 09:13Z: a review agent's command used zsh-only parameter expansions (${=cmd}, ${(@)args[2,-1]}) and the host asked whether to run it, saying it could not be sure it read the command the way the shell would. Earlier prompts of the same kind came from in-place sed edits and from interpreters fed a script through a heredoc. The product thinker has asked that these prompts stop for autonomous runs.
