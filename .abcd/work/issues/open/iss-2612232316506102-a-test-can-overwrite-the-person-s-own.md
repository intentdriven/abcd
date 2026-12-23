---
schema_version: 1
id: "iss-2612232316506102"
slug: "a-test-can-overwrite-the-person-s-own"
severity: "major"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/globalconfig_test.go"
remedy: "Give the loop package's tests a home of their own in `TestMain`, and have `personGlobalConfig` fail the test, writing nothing, when `HOME` is not a test's folder; a test calls it before any repository is made and finds the real home untouched."
---

A test can overwrite the person's own git configuration. The helper `personGlobalConfig` in `internal/core/implement/loop/globalconfig_test.go` writes `.gitconfig` and `global-ignore` into whatever `HOME` holds and does not check that this is a test's own folder (read in the code). `HOME` is a test folder only once `gittest` has set it up, and the package's `TestMain` does not set it, so a test that calls the helper first writes to the real home folder. On 23 December 2026 at 23:10 a new test, not yet on the default branch, did that: the account's `.gitconfig` was replaced by the test's few lines, its name and address were gone and the commit hook refused commits there; whatever else the file held was lost unless a copy is restored. The person's work outside the repository was destroyed, and any later run of such a test does it again. Any project whose tests write a configuration file under the home folder can meet the same.

## Figures 2026-12-23, fifth round

Cost by the time it was understood: about 20 minutes for four sessions and one landing attempt, and a file of the person's that only they can restore.

Asked for, for any project: run a project's tests with a `HOME` of their own, or say after a run which files of the real home folder changed.
