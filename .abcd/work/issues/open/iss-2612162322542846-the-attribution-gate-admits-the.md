---
schema_version: 1
id: "iss-2612162322542846"
slug: "the-attribution-gate-admits-the"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "depbot-1216 build, 16 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-attribution.sh"
remedy: "In CI, where the pull request's head ref is known, have the attribution job pass the head ref and the commit count to the gate, and refuse a bot-authored commit outside a dependabot/ branch or beside other commits; locally the per-commit check stays as it is."
---

The attribution gate admits the dependency bot inside its bound by judging each bot commit against its own parent, so it cannot check two parts of the bound dcn-2612162243070521 states: that the commit sits on a dependabot branch and that it is the branch's only commit. A commit carrying the bot's name and mail on another branch, or among other commits, is still admitted when it changes only declared files.

Reading the declaration from the range's base narrows what such a commit can do, not the gap itself. Before, a commit among others could edit the declaration and widen the bound for itself and the commits after it. Now the declared files are the ones the base already holds, and a bot commit that touches the declaration is refused. So a misplaced bot-identity commit can still change only the content of the manifest and lock files the default branch already declares. The branch and one-commit checks are still not made, and the remedy stands.
