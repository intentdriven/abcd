---
schema_version: 1
id: "iss-2612100008146974"
slug: "a-drive-s-preflight-that-exits-with-make"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "landfix-1209 second ruthless review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Give abcd's own refusals inside the preflight's recipes (the receipt check, the merge check, a missing target) an exit status of their own that make passes on, and have the drive note only a failing check's exit; let --preflight-failed take an optional lane id."
---

A drive's preflight that exits with make's failure status opens a fix round at the landing even when the failure is no failing check: a recipe's child killed for memory, a receipt check over a tree that moved under it, a merge check that refuses, and a repository with no preflight target all exit 2 like a failing test. Only a load or race gate whose closing line is among the output's last is told apart. Each such event spends one of a lane's two fix rounds on a head whose content did not fail, and two of them hand the lane back as if its preflight failed twice. Separately, implement step --preflight-failed names no lane: the note goes to the run's current lane, the first not yet done, so a later lane at its receipt wait cannot take a note until the lanes before it are done or discarded; the refusal now names the lane it judged.
