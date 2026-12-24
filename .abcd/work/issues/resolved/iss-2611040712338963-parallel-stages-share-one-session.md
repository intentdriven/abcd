---
schema_version: 1
id: "iss-2611040712338963"
slug: "parallel-stages-share-one-session"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "the v0.16.1 cut, 2026-11-04"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/release-gate/brief-surface-crosscheck.js"
remedy: "Give each stage its own directory in its brief, and have the release gate's hand-run procedure require it."
resolution: "The release gate's runbook gives each stage a directory of its own, named in its brief, and the cross-check's pinned context tells every checker to make one with mktemp -d, write only there and remove it by its exact path."
impact: internal
resolved_by:
  commit: "fd56046d47153be69306680d190dbadd1e81693c"
---

Parallel stages share one session scratchpad with nothing to keep them apart: on 2026-11-04 a release-gate checker reused names another checker was using, committing and installing into that checker's test repository for three minutes, so findings from that window had to be rechecked.

## Grounds

- pursued: the next cut's checkers do not write into one another's test repositories; shown wrong by a finding traced to another checker's files
