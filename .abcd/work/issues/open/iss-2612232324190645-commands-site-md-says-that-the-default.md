---
schema_version: 1
id: "iss-2612232324190645"
slug: "commands-site-md-says-that-the-default"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/setup.go"
remedy: "Let `abcd site setup` add `/site/` to the project's `.gitignore`, outside the block that `abcd ahoy install` rewrites, and name that file among those to commit. Where `site/` holds anything abcd did not build, or tracked files, change nothing and say so. For pages that abcd built, let the refusal name the two steps that repair it. Correct the sentence in `commands/site.md`. Test, seen failing first: after setup and build in a new project, `git status` does not show `site/`; the refusal names the way out."
---

`commands/site.md` says that the default output folder `site` is one `which the repository does not track`. That holds in abcd's own repository, whose `.gitignore` names it. `abcd site setup` adds no such line in another project and does not mention it. After `abcd site build`, `git add -A` stages the built pages, 11 files in a small project. The next `abcd site build` then stops with exit 2: `./site holds 11 file(s) git tracks`, `a build output is never tracked`, `refusing to empty it` (`internal/core/site/outdir.go`, line 315). The refusal is right, but it names no way out. What helps is `git rm -r --cached site` and a line `/site/` in `.gitignore`. Seen. By reading only: the workflow that setup writes builds into `site` in a checkout of the release, so a release that holds the pages would not publish the site. Other projects can meet it since v0.11.1.
