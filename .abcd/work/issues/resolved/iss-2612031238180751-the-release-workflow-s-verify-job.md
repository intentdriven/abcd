---
schema_version: 1
id: "iss-2612031238180751"
slug: "the-release-workflow-s-verify-job"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Cut verify to its release-specific steps and, in place of the tests, require a successful check (ubuntu-latest) check run from a merge_group run of .github/workflows/ci.yml on this repository at the released sha, read in one GraphQL call with read-only scopes, refusing a sha with no such run"
resolution: "release.yml's verify job no longer runs the tests: its first step requires a successful check (ubuntu-latest) from a merge_group run of .github/workflows/ci.yml on this repository at the released commit, read in one GraphQL call with checks: read and actions: read, and refuses any other; the rest of verify is the release-specific gates"
impact: internal
---

The release workflow's verify job re-runs the merge queue's tests on the commit the queue already passed: lab 8 (R2) found every release run since 1 Nov ran on a head sha whose merge_group ci run had passed, verify repeating the race step, build, vet and smoke plus a plain go test on a cacheless runner, 55 to 85 Linux minutes per attempt, and all four verify failures in the window were flakes on trees the queue had passed; v0.17.1 lost three runs to them
