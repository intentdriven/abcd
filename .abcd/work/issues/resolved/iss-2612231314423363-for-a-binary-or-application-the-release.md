---
schema_version: 1
id: "iss-2612231314423363"
slug: "for-a-binary-or-application-the-release"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "Words first. Where the cut would run no suite, which the preview can tell from the kind and the version-location contract, print `the cut does not check these; settle them before you cut`, carry `gates_run_in_cut: false` in `--json`, and say the same at `would_refuse_on` on `commands/launch.md`. Running the checks in the cut is a later decision, to take with iss-2611060809192132; the preview's false lockstep error on a versioned `package.json` must be fixed first, or an npm project with a list would be stopped. Test, in `dryrun_kind_test.go` and `launch_kind_test.go`: a binary's preview carries the line, and a plugin that publishes its archive does not."
resolution: "The preview now says that the cut does not check what it lists where the cut renders no payload, the report carries gates_run_in_cut, and the launch command page says the same. The cut still runs no such check there."
impact: fix
resolved_by:
  commit: "add8f76b4f"
---

For a binary or application, the release preview promises refusals that the cut does not make. `abcd launch --dry-run` runs the secret and personal-data scan, the dirty-tree check, the merge hold and the version files, and `commands/launch.md` calls `would_refuse_on` every finding a cut would refuse on. `abcd launch ship` runs its pre-flight suite only where it renders a payload (`stage` in `internal/surface/cli/ship.go`): a published plugin archive or `--payload-dir`, which is refused for these kinds. A plugin that publishes no archive skips it too without `--payload-dir`. The page says elsewhere that only a rendering ship runs the suite, but never joins the two, and the cut prints nothing about it. It cannot be met today in any repository but abcd's own, because the cut is refused first (iss-2611060809192132). Older than the commits of 7 to 20 December; out since v0.11.1 for these kinds. Read in the code; no test was run.
