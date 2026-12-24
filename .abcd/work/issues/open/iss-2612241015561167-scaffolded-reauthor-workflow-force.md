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
remedy: "Push the re-authored commit to a new branch and open a pull request that says it supersedes the bot's, keeping the bound checks. Either way needs a new decision first: this one departs from shipped itd-2609221842494980, which updates the bot's own pull request, and retiring the template departs from adr-2612162248157957, which keeps it"
---

The dependency re-author workflow that launch scaffold offers a managed repository force-pushes the re-authored commit over the bot's own branch. A repository that refuses forced pushes on the bot's branches therefore cannot use it. This repository's own copy had its push refused on 16 and 18 December 2026, before the route was retired here (adr-2612162248157957): its ruleset meant to exempt those branches, but the pattern missed them (iss-2612241015532065). The workflow also overwrites a branch that another party writes to.
