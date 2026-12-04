---
schema_version: 1
id: "iss-2612021110112059"
slug: "github-sometimes-cannot-give-a-macos"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Add a workflow that runs when a ci or auto-release run completes and, at most twice, asks GitHub to re-run its failed jobs when the only failures are macOS shards that never got a runner and the gate that needs them, on the grounds of GitHub's re-run-failed-jobs API (https://docs.github.com/en/rest/actions/workflow-runs#re-run-failed-jobs-from-a-workflow-run) and its workflow_run event (https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_run)."
resolution: "runner-retry.yml runs when a ci or auto-release run completes and re-runs its failed jobs, at most twice, only when they are macOS shards GitHub never gave a runner and the gate that needs them; TestRunnerRetryReRunsOnlyShardsThatNeverGotARunner and TestRunnerRetryIsScopedAndNeverRequired in internal/core/lint/runnerretry_test.go hold it"
impact: internal
---

GitHub sometimes cannot give a macOS arm64 runner to a job: after about 15 minutes it cancels the job, with the annotation "The job was not acquired by Runner of type hosted even after multiple attempts". The macOS suite runs as four shards and its gate needs every shard to succeed, so one shard that never ran fails the whole gate, and nothing re-runs it. Release run 46863809645 (auto-release, v0.18.0) lost shards 2 and 3 this way, and nightly ci run 46731101893 (2026-12-01) lost shard 4, which failed check (macos-latest). An unattended release or nightly run stays red until a person notices, and a job inside the same run cannot retry its siblings, because GitHub re-runs a run's jobs only once the whole run has completed.
