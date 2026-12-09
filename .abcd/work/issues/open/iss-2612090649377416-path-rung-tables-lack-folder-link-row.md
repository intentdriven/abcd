---
schema_version: 1
id: "iss-2612090649377416"
slug: "path-rung-tables-lack-folder-link-row"
severity: "minor"
category: "security"
source: "plan-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hooks_pathrung_walk_test.go"
remedy: "add one row to internal/surface/cli/hooks_pathrung_walk_test.go for an out-of-tree PATH entry that is a folder link into the tree, refused"
---

The reference PATH-rung test tables have no row for a PATH entry outside the working tree that is a folder link into it; the reference shim refuses that case by reading (hooks/user-prompt-submit.sh:4), but the itd-22 plan (spec line 59) makes those tables the measure for every generated shim of every host, so the case is proved for none. Found by the security review of the itd-22 plan at 2e42922.
