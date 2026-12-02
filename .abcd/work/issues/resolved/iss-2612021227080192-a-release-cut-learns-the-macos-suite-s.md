---
schema_version: 1
id: "iss-2612021227080192"
slug: "a-release-cut-learns-the-macos-suite-s"
severity: "major"
category: "process"
source: "user-observation"
found_during: "weekly release cut preparation, 2026-12-02"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch"
remedy: "Give launch --dry-run and launch ship a gate row that reads the macOS suite's latest scheduled or dispatched verdict from claim's kept answer, refusing on a failing test and warning when the reading is missing, stale or only a lost runner."
resolution: "launch --dry-run and launch ship read the macOS suite's latest verdict from what abcd status keeps (the macos-suite row): a macOS job that failed, or was stopped, on its runner refuses the cut before it writes, and stands for two days until a run passes on HEAD's line; a green on HEAD or an ancestor, asked for under six hours ago, passes naming the run, its commit and its age; and a lost runner, no run in 48 hours or a missing, stale or unreadable reading warns, naming the reading's age and abcd status, at the cut too. The status refresh now reads dispatched runs, newest created first, and the newest run's jobs, kept in a file of their own."
impact: additive
---

A release cut learns the macOS suite's verdict only after the release pull request has merged: the suite runs nightly and inside release.yml, and neither launch --dry-run nor launch ship reads the latest verdict, although claim's scheduled reader already keeps it for abcd status. On v0.17.0 the macOS nightly was red for three days before the cut, the release run then failed on it, and that failed run sat unseen for 14.8 hours, so the cut was merged, failed and stalled on a red that was known locally before it began.
