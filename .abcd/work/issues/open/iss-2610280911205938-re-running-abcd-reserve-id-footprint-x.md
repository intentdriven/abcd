---
schema_version: 1
id: "iss-2610280911205938"
slug: "re-running-abcd-reserve-id-footprint-x"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "autonomous-run-2026-10-28"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim"
remedy: "Give `reserve` a new option that appends one path to the footprint already held, and have it print the list that results. Leave a repeated `--footprint` replacing the footprint, warning included. Have the help of `reserve`, and the refusal that another person is shown, say that replacing is how a footprint is made smaller. Test, seen failing first: after the option, the printed footprint holds every earlier path and the new one; a repeated `--footprint` still replaces."
---

Re-running abcd reserve <id> --footprint X on an id already held replaces the held footprint with X instead of adding X to it, so extending a reservation path by path silently drops the earlier paths and leaves them open to peers. Two sessions met it on 27-28 Oct and had to re-reserve with the full list in one call.

2026-11-02: AGENTS.md's Concurrent sessions rule says to reserve "once per path the work will change", which reads as one call per path; each call replaced the last footprint (the verb warns so), and the reservation had to be made again with every --footprint in one call.

## Figures 2026-12-24, sixth round

A related cost on 23 or 24 December: a finished one-line edit held a whole page of 2,100 lines (counted) and stopped another account's build; a few minutes, because somebody wrote, and about 20 hours otherwise (estimate). The same `reserve` command run again with the footprint without the page freed it, which is the replacing that this record describes, used on purpose; if a repeated `--footprint` comes to add, that way out goes, so narrowing needs its own flag, as the remedy says. Neither the help of `reserve` nor the refusal that the other person meets says that a footprint can be made smaller (read in the help and `internal/core/claim/crowd.go`). Asked for: both say so, and the refusal says how many lines of the page the holder's branch changes.

## Note, 25 December 2026

The remedy changed on this day. Its first form had a repeated `--footprint` add to the footprint, with narrowing moved to a flag of its own, which would have taken away the way of narrowing described under 24 December. A new option for adding, with replacement left as it is, serves both. The need to add came up again: to add one file, the whole footprint has to be typed, or the paths not typed are no longer held.

## Note, 25 December 2026, twenty-fourth round

With the ceiling on reservations reached, one reservation covered three issues, and adding one file meant passing all of about two dozen paths again; a script read them back from the peer listing, about 10 minutes over several renewals (estimate).
