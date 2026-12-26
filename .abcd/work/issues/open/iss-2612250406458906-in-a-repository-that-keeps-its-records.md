---
schema_version: 1
id: "iss-2612250406458906"
slug: "in-a-repository-that-keeps-its-records"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "build of iss-2612232149566399 step 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain.go"
remedy: "Say in those three forms that git ignores the records here, so the count leaves out every issue in the checkout."
refines: [iss-2612232149566399]
---

Take a repository with an origin that keeps its records out of git. The drain's practice run, list and show forms go on answering there, reading the default branch as origin has it, which holds no record, so they report a count of nothing although the checkout has open issues.
