---
schema_version: 1
id: "iss-2612121925217991"
slug: "runs-lists-runs-oldest-first-by"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/loop.go"
remedy: "Make creation order a total order: write each new run's CreatedAt strictly after every run the checkout holds, under the run lock, and break any remaining tie by id explicitly."
resolution: "Start writes CreatedAt through createdAt, a nanosecond past the newest run when the clock has not moved past it, and Runs and the renewal read sort by byCreation; a deterministic test mints three runs in one second with falling digits and checks the order and superseded."
impact: fix
---

Runs lists runs oldest first by CreatedAt, which is written to the whole second, so two runs minted in one second tie and fall back to their ids' random digits. A bundle's run handed back can then be listed after the newer runs that carry its issues, superseded reports it live, and a build can resume the handed-back run; TestABuildAfterTheSplitNeverResumesTheBundle fails now and then on CI for this reason.
