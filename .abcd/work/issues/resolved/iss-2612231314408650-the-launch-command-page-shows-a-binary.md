---
schema_version: 1
id: "iss-2612231314408650"
slug: "the-launch-command-page-shows-a-binary"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/kind.go"
remedy: "In `kindLockstep`, for a kind other than plugin, check that the listed files agree with the primary (`TreePublic`) when the preview asks for the source tree: such a repository commits its version. Say on `commands/launch.md` that a cut writes no version into these files, so the release change sets it, and show how to write `version-location.json`. Test, in `internal/core/launch/dryrun_kind_test.go`: an application with `package.json` as primary and `app/meta.json`, both at 1.4.0, has no lockstep line in `would_refuse_on`; with `app/meta.json` at 1.3.0 it has one that names both. The tests of the dev polarity stay."
resolution: "Where a binary or application commits a version, the listed files are now held to agreement with the primary instead of being reported as drift. The launch command page says that a cut writes no version into them and how to name the primary."
impact: fix
resolved_by:
  commit: "2f13fc16c9"
---

The `launch` command page shows a binary or application listing `package.json` under `lockstep` and says each listed file carries the version. The preview then reports an error whenever the file holds a version, which npm needs in order to publish. `abcd launch --dry-run` checks at `TreeDev` (`internal/core/launch/dryrun.go`), where `CheckDeclaredLockstep` (`lockstep.go`) requires every version key to be absent, abcd's own rule for its plugin manifests. Without `.abcd/config/version-location.json`, which the example does not mention, it reports that file as unreadable instead. Either finding is listed under `would_refuse_on`, although the cut of these kinds runs no such check. The page does not say that a cut writes no version into the listed files, so a release can go out with an old version in `package.json`. Older than the commits of 7 to 20 December; out since v0.11.1. Read in the code; no test was run.
