---
schema_version: 1
id: "iss-2612222356310073"
slug: "abcd-guard-settings-tells-an-agent-that"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/settingsdir/settingsdir.go"
remedy: "Take the load.* rows out of the repository table in settingsdir.go and give such a change its own reason: the key is read only from the person's own file, and abcd implement load limit lowers it for a run. Correct the same claim in the help, the package comment, commands/guard.md, the generated reference and the refusal's explanation (codes_autoscope.go), and turn the load cases in settingsdir_test.go into that reading."
---

abcd guard settings tells an agent that lowering a load limit in the repository's .abcd/config.json is a stricter setting it may commit, but that change does nothing. Every load.* key is read only from the person's own ~/.abcd.noindex/config.json. An agent that lowers load.preflights there believes it has lowered the load when it has not, and never tries abcd implement load limit, which works. The command's help and commands/guard.md advertise the same thing. Nothing is loosened.
