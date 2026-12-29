---
schema_version: 1
id: "iss-2612241344577754"
slug: "embargo-page-says-advisories-take-no"
severity: "nitpick"
category: "documentation"
source: "plan-review"
found_during: "plan review of itd-149, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/embargo.md"
remedy: "Say in every place that abcd puts the closing text at the head of the description and does not use the comment API, which GitHub offers as a public preview, and give no other reason: commands/embargo.md, the comment in internal/core/embargo/close.go, the help in internal/surface/cli/embargo.go with docs/reference/cli/commands.md regenerated from it, and .abcd/development/brief/04-surfaces/37-embargo.md. The behaviour does not change"
---

commands/embargo.md, the command's help and the brief say GitHub offers no comment on a repository advisory, and the page gives that as the reason a closing text goes into the description; GitHub has offered advisory comments through its REST API, as a public preview, since 2026-10-02
