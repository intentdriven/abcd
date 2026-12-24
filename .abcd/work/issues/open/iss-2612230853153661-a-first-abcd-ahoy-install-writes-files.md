---
schema_version: 1
id: "iss-2612230853153661"
slug: "a-first-abcd-ahoy-install-writes-files"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_plan.go"
remedy: "Widen the missing pre-commit hook gap's title to name what comes with it, the pre-merge-commit hook and the .gitattributes line, each only when it will be written; that one string feeds both the plan and the approval. Have the plan also name .abcd/docs-lint.json as a file to create. Test: the first setup plan names all three."
---

A first abcd ahoy install writes files that its plan never lists as changes. It creates the pre-merge-commit hook, appends lines to the person's own .gitattributes and creates the documentation check's config. In a repository with no hooks, mergeHookGaps raises nothing and the line ending gap needs an installed hook, yet stepBanlist in banlist_scaffold.go writes the merge shim and calls pinHookEOL. The plan and the approval list gap titles only, so neither names the two. The append is the graver part, since the file is the person's. The config is the weaker part: its path does appear, but only as the place to change the em dash default. The receipt afterwards lists all three. This was found by reading; no test was run. It happens on a first setup. Related: itd-2610240823055889, whose criterion asks for every change and default on one screen.
