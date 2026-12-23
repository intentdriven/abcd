---
schema_version: 1
id: "iss-2612230114509461"
slug: "build-next-starts-a-second-run-on-an"
severity: "minor"
category: "observation"
source: "agent-observation"
found_during: "autonomous build session 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/next.go"
remedy: "Have the pick pass over an intent with a run on record in any worktree of the checkout that is neither complete nor stopped, naming that run, and have build <itd-N> refuse the same unless told to resume it."
---

build next starts a second run on an intent that already has an unfinished run in a sibling worktree. Seen 23 Dec: the pick took itd-2612141509467149 and started run-2612230111095326 while run-2612160700200950, started 16 Dec on the same intent and spec, was still in a sibling worktree's local tier with step 1 built and handed back and its other lanes pending. Cause: the run exclusion in candidatesAt (internal/core/implement/loop/next.go:140-181) lists only the runs under this checkout's own tier, and the resume that build <itd-N> makes (resumeLive, loop.go:1268) reads the same place. None of the other exclusions reads another worktree's run state: the peers check sees a record moved to another bucket, a session claim or a reservation, so once the old run's reservation lapsed nothing held the intent and the duplicate run started.
