---
schema_version: 1
id: "iss-2612222356287028"
slug: "on-the-experiment-screens-opening-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/details.go"
remedy: "Read only the run's own items at its commit: list the intents and open issues folders filtered to their ids, read those few files and take each title. That needs no drain plan, no temporary folder and no cache, and it does not depend on today's drain rule. Measure one press before and after."
---

On the experiment screens, opening an earlier run's details reads nearly the whole record store to show a few titles, and does it again on every press. Host.Details (experiment/details.go) calls the reader behind the Work step, which reads 2,796 records (15.9 MB) at that run's commit, writes 958 of them to a temporary folder, and plans a whole drain, then keeps only the titles of the run's own items. By reading, an item that today's drain rule no longer takes would also show an empty title. The time per press was not measured.
