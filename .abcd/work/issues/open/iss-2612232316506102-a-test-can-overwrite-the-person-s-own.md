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
remedy: "Give the tests that write under the home folder a home of their own in their package's `TestMain`, and have `personGlobalConfig`, and each helper like it, fail the test, writing nothing, when `HOME` is not a test's folder; a test calls it before any repository is made and finds the real home untouched."
deferred_after: v0.19.1
deferral_reason: "No released program is affected: only somebody who runs a new, unsafe test in a source checkout can meet this, and the test that did it never reached the default branch. In the released tree every caller of the helper sets the test's home first. The repair, tests with a home of their own and a check in the helper, changes test files in many packages and would restart every check of this cut."
---

A test can overwrite the person's own git configuration. The helper `personGlobalConfig` in `internal/core/implement/loop/globalconfig_test.go` writes `.gitconfig` and `global-ignore` into whatever `HOME` holds and does not check that this is a test's own folder (read in the code). `HOME` is a test folder only once `gittest` has set it up, and the package's `TestMain` does not set it, so a test that calls the helper first writes to the real home folder. In the released tree every caller sets the test's home first, so no test there does this harm (checked by reading). Other helpers write the same file, the first being `SplitIdentity` in `internal/gittest/identity.go`, which sets up a test home before it writes. On 23 December 2026 a new test, not on the default branch, replaced the git settings of the account that ran it. Any later run of such a test does it again. Any project whose tests write a configuration file under the home folder can meet the same.

## Figures 2026-12-23, fifth round

Asked for, for any project: run a project's tests with a `HOME` of their own, or say after a run which files of the real home folder changed.

## Deferral 2026-12-23

Deferred past v0.19.1: No released program is affected: only somebody who runs a new, unsafe test in a source checkout can meet this, and the test that did it never reached the default branch. In the released tree every caller of the helper sets the test's home first. The repair, tests with a home of their own and a check in the helper, changes test files in many packages and would restart every check of this cut.

## Correction 2026-12-24

A better repair than the remedy above, checked by two readers in the code and not yet built: one test-only `init` in `internal/abcdhome` that replaces the account's real `HOME` by a path that does not exist, so a test that forgets to set a home reads nothing and writes nothing. It runs before every `TestMain`. It must first pin `GOENV`, `GOCACHE`, `GOMODCACHE`, `GOPATH` and `XDG_CACHE_HOME` to the real folders: without the last one the command-line tests do not start on Linux. The load check of the evals needs the real home. Every test package must link `internal/abcdhome`, and a test holds that. Prove it with a full run on macOS and on Linux, with writes to the home denied.

## Note, 24 December 2026, after the retrospective

A step that proves before a release that a test cannot write into the protected files and folders of the home folder is asked for in iss-2612241040255608. A home folder of the tests' own, as this record asks, does not by itself make that step pass, since a program can still find the real one through the account database.
