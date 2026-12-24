---
schema_version: 1
id: "iss-2612232328376216"
slug: "when-abcd-ahoy-install-writes-abcd"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/docslint_seed.go"
remedy: "When `docs/` holds a Markdown page and no entry in `roots` covers it or a folder inside it, let `abcd lint docs` print one warning that names the folder and the settings file. Keep the exit code and do not edit the file. Say in `commands/ahoy.md` that a folder made later must be added. Test: a page under a later `docs/` gives the warning; `docs/user` in `roots` gives none."
---

When `abcd ahoy install` writes `.abcd/docs-lint.json`, it lists `docs` as a folder to check only if the folder exists at that moment (`internal/core/ahoy/docslint_seed.go`). In a new project with only a `README.md`, the list holds that file alone. If you add `docs/` later, with a dead link in it, `abcd lint docs` reports 0 findings and exits 0. abcd's own check for stray pages makes this worse: it says that documentation belongs under `docs/`, and a page moved there is no longer read. `commands/ahoy.md` says the list is made at install time, but not that a later folder is left out. The fix today is to add `docs` to `roots` yourself. Seen in a throwaway repository. Since v0.14.0.
