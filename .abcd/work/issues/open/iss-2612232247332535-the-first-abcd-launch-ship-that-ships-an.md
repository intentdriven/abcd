---
schema_version: 1
id: "iss-2612232247332535"
slug: "the-first-abcd-launch-ship-that-ships-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/defaults/docs-lint.json"
remedy: "Add `RELEASE` to the bundled allowlist. Projects already set up keep their own file, so also let the rule pass a root `RELEASE.md` whose first line is the heading `abcd launch ship` writes, read with the same reader the cut uses. Test: install, cut a release with an intent, and `abcd lint docs` finds nothing, also with the old list; a root `NOTES.md` and a `RELEASE.md` without that heading are still found."
---

The first `abcd launch ship` that ships an intent writes `RELEASE.md` at the top of your project. From then on `abcd lint docs` fails (exit 1): `RELEASE.md` is `not in the root allowlist; documentation belongs under docs/`. The list comes from `abcd ahoy install`, which does not name that file (`internal/core/ahoy/defaults/docs-lint.json:180`). abcd's own repository has it on its list. If you follow the message and move the page to `docs/`, the next cut with an intent writes a new one at the top and does not archive the old one, and the check fails again. The cut itself is not stopped by default. Add `RELEASE` to the allowlist in `.abcd/docs-lint.json` to end it. The list is as it is since v0.10.0; until v0.19.1 the cut was refused in projects other than abcd's own, so v0.19.2 is the first release where they meet this. Seen in two npm projects.
