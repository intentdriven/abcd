---
schema_version: 1
id: "iss-2612020610288691"
slug: "landings-help-lists-only-older-exit-2"
severity: "nitpick"
category: "documentation"
source: "drift-detection"
found_during: "v0.18.0 release docs-currency review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/landings.go"
remedy: "Add the commit-argument exit-2 causes to the landings long help in internal/surface/cli, then regenerate the CLI reference."
---

abcd landings --help, and so the generated CLI reference, lists only the older exit-2 causes; commands/landings.md also names a commit given that names no landing, more than one commit, and a commit given beside --since, --unattended or --reverted.
