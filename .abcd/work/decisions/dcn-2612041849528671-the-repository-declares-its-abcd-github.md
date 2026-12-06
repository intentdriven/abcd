---
id: dcn-2612041849528671
slug: the-repository-declares-its-abcd-github
date: 2026-12-04
---
2026-12-04 — The repository declares its abcd GitHub App for the reserve branches' ruleset bypass with a new key, github.app_id in .abcd/config.json, a whole positive number; abcd's own repository declares 5456387, the App the reservation-sweep workflow already deletes spent reservations with. The bypass is set only when abcd: reserve branches is created; updating an existing ruleset never adds a bypass actor, since adding one loosens it. With no App declared, reserve_branches is owed (naming the key) and the apply writes neither the ruleset without its bypass, which would stop the sweep, nor one without its deletion rule. Each family is audited from GitHub's effective rules for one probe branch, so a hand-made ruleset already blocking deletion and forced pushes counts as ok. Grounds: dcn-2612021307052202 names the declared App as the one bypass and asks that the audit list it owed when none is declared. Reverse by removing the key from githubOverrides and the bypass from applyRulesets in internal/core/ahoy.
