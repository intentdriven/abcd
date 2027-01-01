---
schema_version: 1
id: "iss-2612311754353167"
slug: "linux-suite-job-runs-close-to-its-time"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/ci.yml"
remedy: "Split the race step over more than one job, as the loop package's already is, or cut its longest packages, and keep a stated margin under the limit."
---

The Linux suite job runs close to its time limit. On 30 and 31 December 2026 the ubuntu suite job took up to 97 minutes, its race step 87 of them, against a limit of 115 minutes (.github/workflows/ci.yml:316). A slower machine or some growth in the tests would cancel a merge-queue entry that has no failing test.
