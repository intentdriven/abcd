---
id: dcn-2612010918448874
slug: the-guard-refuses-zsh-only-parameter
date: 2026-12-01
---
2026-12-01 — The guard refuses zsh-only parameter expansions in an agent's shell command whatever the mode, and abcd's permission-request hook keeps a local record of every shell prompt it sees (iss-2612010917136757). Grounds: the host stops for a person even when every permission is waived when it cannot be sure it read a command as the shell will, its documentation says a hook's allow does not clear that prompt and a hook's deny prevents the call, and the guard runs before the host's check for sub-agents too; a refusal costs the agent one rewrite to a script file, while a prompt costs a person's attention or stalls an unattended run. The list is short on purpose: in-place sed edits and heredoc-fed interpreters are left alone until the record shows the host asks about them, because a heredoc commit message is common and harmless. To reverse: remove the rule from the hazard registry, or narrow it to unattended runs and away mode only.
