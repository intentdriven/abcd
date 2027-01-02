---
schema_version: 1
id: "iss-2701020404077586"
slug: "setup-silent-on-tracked-local-file"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_tier.go"
remedy: "Give detectLocalTierShown a second question within the same deadline: which files of the local tier does git track (localtier.Carried)? Report each with the way to stop tracking it. Write first a test that force-adds a file there."
---

Setup says nothing about a file below .abcd/.work.local/ that git already tracks. Where such a file was once added by force and the ignore line is in place, setup asks git only whether the folder is ignored, without the index (internal/core/ahoy/ignore_tier.go), finds it kept out and reports no gap, while git goes on committing changes to that file. abcd lint does report it (internal/core/lint/localtier.go). A person can take the silence of setup to mean that the folder stays on this computer.
