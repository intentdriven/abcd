---
schema_version: 1
id: "iss-2612281905440621"
slug: "the-build-loop-s-hand-back-of-a-pull"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "building iss-2612281623599846"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/queue.go"
remedy: "Keep the three re-arms of itd-2611141610201875 and, with no new read of the forge, have the hand-back say before the rerun command to read the failed run's log first, since a check that judges the tree ends the same at the same head"
resolution: "The hand-back after the last re-arm now says to read the failed run's log before the re-run command, since a check that judges the tree ends the same at the same head; no new read of the forge."
impact: fix
---

The build loop and drain arm a pull request the merge queue removed again, at most three times at one head, whatever failed (itd-2611141610201875, decisions 1 and 7), and the hand-back after that names gh run rerun and the arming command. Where the failed check judges the tree, as the race-time comparison does, each of those runs is expected to end the same at the same head: up to three queue runs are spent and the hand-back advises another, against what dcn-2612281846047411 asks of people and sessions.
