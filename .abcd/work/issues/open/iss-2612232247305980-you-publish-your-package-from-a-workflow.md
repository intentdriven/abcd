---
schema_version: 1
id: "iss-2612232247305980"
slug: "you-publish-your-package-from-a-workflow"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/kind.go"
remedy: "In the scaffold's report and its `--json`, name every workflow abcd did not write that runs on `release` or on pushed tags, and say: releases made by `auto-release.yml` do not start it; let it also run on `workflow_run` of `auto-release`, and there go on only when that run succeeded and a new release exists, from the new tag. In the runbook say this in general words, since a later scaffold compares that file. Say wherever the gate is written that its build job is empty. Change nothing else for the person. Test: `publish.yml` with either trigger is named, and a workflow for pull requests alone is not."
---

You publish your package from a workflow such as `publish.yml`, which runs when a release is published or a `v*` tag is pushed. `abcd launch scaffold` looks for a release workflow of your own only under the names `release.yml` and `release.yaml` (`internal/core/launch/scaffold/kind.go:35`), so it writes `auto-release.yml`. That workflow makes the tag and the release with the forge's built-in token, and by the forge's documented rule such events start no other workflow. Your next version then has a release page, while the package registry keeps the old one, and no run is red. The scaffold's report and its runbook do not mention your workflow. Nor do they say that the build job abcd wrote is empty; only the `launch` command page does. The scaffold does this since v0.11.1; until v0.19.1 the release cut itself was refused in such projects. The files and the report were seen in two npm projects; the forge's part was not tried.
