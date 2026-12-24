---
schema_version: 1
id: "iss-2612241015561167"
slug: "scaffolded-reauthor-workflow-force"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "review of a stuck dependency bump, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/templates/dependency-reauthor.sh.tmpl"
remedy: "Push the re-authored commit to a new branch and open a pull request that says it supersedes the bot's, keeping the bound checks; or retire the template in favour of admitting the declared bot, as this repository did"
---

The dependency re-author workflow that launch scaffold offers a managed repository force-pushes the re-authored commit over the bot's own branch. A repository that refuses forced pushes on every branch therefore cannot use it: this repository's own copy had its push refused that way on 18 December 2026, before the route was retired here (adr-2612162248157957). It also overwrites a branch another party writes to.
