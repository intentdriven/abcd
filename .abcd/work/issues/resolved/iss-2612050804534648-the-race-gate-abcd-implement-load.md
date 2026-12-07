---
schema_version: 1
id: "iss-2612050804534648"
slug: "the-race-gate-abcd-implement-load"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "a machine setting load.race_runs (default 1, at most 2) the race gate honours, with -p divided among live race runs"
resolution: "the race gate admits up to load.race_runs race runs of one account at once, a machine setting read as load.preflights is (1 by default, 2 at most, never from a repository), with each race stage's -p divided among the live race runs"
impact: additive
---

The race gate (abcd implement load --race-gate, and the command form of a go test -race run) admits one race stage per account at a time whatever load.preflights says, so on a machine set to admit several preflights at once, with cores and memory to spare, the admitted preflights queue behind each other at their race stage and landings run at one per race-stage length, about an hour each.
