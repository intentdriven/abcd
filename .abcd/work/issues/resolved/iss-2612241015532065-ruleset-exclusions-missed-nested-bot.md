---
schema_version: 1
id: "iss-2612241015532065"
slug: "ruleset-exclusions-missed-nested-bot"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of a stuck dependency bump, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/rulesets/no-history-rewriting.json"
remedy: "End both exclusions in /**/* so they match a branch at any depth, and refresh the mirror and its README in the same change"
resolution: "Both exclusions on the live ruleset now end in /**/* (changed 2026-12-24 with the person's yes); the mirror is refreshed from it and the README states what the pattern matches. The rules API lists no force-push rule for nested dependabot and merge queue names, and still lists it for main and any other branch."
impact: internal
---

The no history rewriting ruleset refused a force push to the branches it meant to exclude. Its exclusions ended in /**, which GitHub matches one level deep, while a dependabot branch (dependabot/go_modules/...) and a merge queue branch (gh-readonly-queue/main/...) are two or more levels deep. So from 4 November to 24 December 2026 dependabot could not rebase its own pull requests, and the re-author workflow, while this repository still had it, had its push refused on 16 and 18 December. The mirror and its README carried the same patterns. The rules API showed it: it listed the rule for a nested dependabot branch name.
