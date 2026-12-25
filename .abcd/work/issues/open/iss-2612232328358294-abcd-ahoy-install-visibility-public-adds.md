---
schema_version: 1
id: "iss-2612232328358294"
slug: "abcd-ahoy-install-visibility-public-adds"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/setup.go"
remedy: "Before asking or writing anything, let `abcd site setup` ask git whether the settings file and the identity file are ignored. If so, refuse and name the files, the ignore line and the setting. Say that changing the setting to private makes the records committable, and so public in a public repository. Add the same to `commands/site.md`. Test: with `--visibility public`, setup writes nothing; with committed records it works as today."
---

`abcd ahoy install --visibility public` adds `/.abcd/` to `.gitignore` in a project that does not commit that folder yet. `abcd site setup` then writes `.abcd/site.json` and reports a change. Its first remaining step is `git add .abcd/site.json` with the other files. Git answers that the path is ignored. It stages the other files and exits with an error. If you commit and push those, the project has the site's workflow but not its settings. `abcd site build`, which the workflow runs, then stops: `this repo declares no site composition`. Neither setup nor `commands/site.md` mentions this (`internal/core/site/setup.go`). Seen in throwaway repositories on both site routes, with a stand-in for the forge; the workflow itself was not run. Since v0.11.1.
