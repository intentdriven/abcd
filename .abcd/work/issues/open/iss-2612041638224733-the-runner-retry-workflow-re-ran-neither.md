---
schema_version: 1
id: "iss-2612041638224733"
slug: "the-runner-retry-workflow-re-ran-neither"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "release-pipeline lab harvest, 4 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/runner-retry.yml"
remedy: "Re-run a job lost for want of a runner whatever else in the run failed, and act as soon as that job ends rather than after the run, bounded to one retry per job"
---

The runner-retry workflow re-ran neither macOS shard GitHub lost for want of a runner on 2 December 2026. It stands down when any other job in the run failed, and it acts only after the whole run has ended, so a lost shard in a run with another failure is never re-run, and one in a long run waits for the slowest shard before it is.
