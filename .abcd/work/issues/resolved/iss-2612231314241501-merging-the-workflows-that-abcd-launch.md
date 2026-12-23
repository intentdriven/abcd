---
schema_version: 1
id: "iss-2612231314241501"
slug: "merging-the-workflows-that-abcd-launch"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/templates/auto-release.yml.tmpl"
remedy: "In `detect` (`auto-release.yml.tmpl`), for every repository but abcd's own, whose rendering stays byte for byte the same, before the tag check: fail with a clear message, releasing nothing, if `git rev-parse --is-shallow-repository` says true; keep `fetch-depth: 0`. Find the commit that last added the workflow: `git log --first-parent -1 --diff-filter=A --format=%H -- .github/workflows/auto-release.yml` (`--first-parent` picks the merge, not the branch commit); none found, fail. Read `CHANGELOG.md` at that commit into a variable (empty only if absent there), then search it without a pipe: under pipefail, `git show | grep -q` can fail on a closed pipe and would release. If it holds the version's dated heading, log that, set `need_tag` and `need_release` false, and exit. The scaffold report, for all three kinds, names the newest dated version and says abcd will not release it. Correct `commands/launch.md` and the runbook. Tests in `internal/core/lint/autoreleasedetect_test.go`, committing the workflow first in existing cases: an old heading releases nothing, also when it reached the default branch while the scaffold branch was open; a later heading releases; a `--depth 1` clone from a `file://` address fails and releases nothing."
resolution: "The detect step of every managed rendering releases no version the changelog already dated in the commit that brought auto-release.yml onto the default branch on the first-parent line, and stops on a shallow checkout or a history that never added the file. The scaffold report, the command page and the runbook say so. The decision dcn-2612231313445693 names how this differs from the remedy as first written."
impact: fix
resolved_by:
  commit: "07c5db1eb5"
---

Merging the workflows that `abcd launch scaffold` writes can tag and publish an old version nobody asked for, where `CHANGELOG.md` has a dated heading (`## [1.4.0] - date`) and no `v1.4.0` tag. `auto-release.yml` runs on every push to the default branch, the one that brings the files in included. `detect` reads the newest dated heading, finds no such tag and has the release workflow tag that push and publish a GitHub Release. Outside abcd, nothing in that workflow asks whether the version is old; a healthy Go module passes its own checks. Not hit: a newest version already tagged and released, or a binary or application with its own `release.yml`. The command page says scaffold never publishes, and the runbook says a push with no new dated heading does nothing. Deleting the tag and Release does not help: the next push makes both again. Second, where the newest version has a `v` tag but no GitHub Release, every push gives a failed run. `verify` checks out the old commit, which lacks the script it runs. Older than the commits of 7 to 20 December; out since v0.4.1 for a plugin, v0.11.1 otherwise. Read in the code; no test was run.
