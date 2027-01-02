---
schema_version: 1
id: "iss-2701020403348466"
slug: "drive-keeps-wrong-previous-abcd"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_update.go"
remedy: "Check, before anything is swapped, that the installed file has the same hash as the running binary. On a mismatch either save the running binary as the go-back copy, or leave the release untaken and report that something other than the drive has altered the installed file."
---

The go-back copy a drive saves when it updates itself is whatever stood at the installed path, which need not be the abcd it was running. Example: a drive works from its private copy of v1; meanwhile somebody types abcd update, gets v2 and is told that the drive continues; later the drive's own check fetches v3 and swaps it in. The swap code (internal/surface/cli/drain_drive_update.go) never asks whether the installed file still matches the running one, so the file saved under the previous name is v2. That matters when v3 cannot be started, because only two things may be restored: the drive's own binary, or the release it moved from. v2 is neither, so nothing is put back. If v3 cannot be executed at all, the drive carries on from v1 with v3 left installed. If v3 runs but fails before the drive's first move, the drive exits, no automatic rollback takes place, and no work goes on until somebody steps in. The same swap also overwrites a file somebody had placed there by hand, and the previous name then holds its only remaining copy. Read in the code, not run.
