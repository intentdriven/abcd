---
schema_version: 1
id: "iss-2612241447284340"
slug: "a-records-only-make-preflight-queues-at"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, twelfth round"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main.go"
remedy: "Let one waiter take the whole list of a records-only run and keep its place for it up to a stated time, after which it queues again, so that a drive lane's short check still gets its turn. Until then have the rule say at its start how many narrow runs are queued and that `ABCD_RECORDS_ONLY_BASE=unverified make preflight` takes the full run; have the Makefile's comment on `PREFLIGHT_RECORDS_ONLY=` name that form too, and have `TestMakePreflightTakesTheRecordsRuleOnlyForARecordsChange` clear MAKEFLAGS for the make it starts. `make preflight PREFLIGHT_FRESH=1`, which the Makefile's comment offers, should by reading fail the same test for the same cause, so the repair covers it too. A test queues another waiter between the first and second of three runs and sees all three end before it opens, and `TestMakePreflightTakesTheRecordsRuleOnlyForARecordsChange` passes with `PREFLIGHT_RECORDS_ONLY=` or `PREFLIGHT_FRESH=1` on the outer command line."
refines: [iss-2612132133274076]
---

A records-only `make preflight` queues at the narrow gate once for every one of its test runs, so on a busy computer it takes far longer than the full run it is meant to shorten. Its test lines run as 27 narrow runs, one at a time (`cmd/precheck-audits`), after its two eval lanes. Each run is a new waiter, and the queue is ordered by when a waiter started, so each goes to the end; the sequence token the runs share keeps their settle and stand-aside time, not their place. Measured on 24 December 2026: one branch of records only had 1 of 27 runs passed after 1 hour 57 minutes, the first opening after 41 minutes 14 seconds; a second had not begun the first of its 27 after 45 minutes, and one eval lane alone had waited 33 minutes 7 seconds. With about 20 runs waiting that adds up to more than 12 hours (estimate), against about 1.5 to 2 hours for the full run (estimate). The runs measured here were also counted as running full runs; that is repaired (iss-2612042056121798). Until the queuing is fixed, `ABCD_RECORDS_ONLY_BASE=unverified make preflight` takes the full run, by the script's own text (scripts/records-only.sh). `make preflight PREFLIGHT_RECORDS_ONLY=` takes it too but cannot pass: the setting is handed on (MAKEFLAGS) to every `make` started inside the run, so `TestMakePreflightTakesTheRecordsRuleOnlyForARecordsChange` (internal/surface/cli) fails every time and no receipt is made, as seen on 24 December 2026 three hours into a run. Any project that runs a list of small checks through the gate one at a time has the same.

## Note, 24 December 2026, sixteenth round

The short check of a branch with no Go change waits at the gate once for each of its 28 or 29 small steps: 10 of them had run after 80 minutes beside one full run and eight small runs. One such check took 100 minutes, and a second of the same tree 22 minutes, where the results of unchanged tests were reused and the rest was waiting. `make precheck` waits the same way. The repair above serves both.

## Figures 2026-12-25, twentieth round

The records-only run before pull request #2236 took 4 h 06 min, nearly all of it waiting. Another, of one issue file, had passed 17 of its 28 groups after 3 h 50 min, with 19 waits at the gate of 172 minutes in all, the longest 26. A third, of 20 changed lines, had waited 12 times, 1 h 39 min in all, and was in a 13th wait 2 h 43 min after its start. One such run was put at 8 to 14 hours (all reported; the last an estimate). One account now runs the full form of preflight for a records-only branch it cannot put in a bundle.

## Note, 25 December 2026, twenty-third round

Further figures from another account: the 28 groups of one records-only run went through the narrow gate one after another, with waits of 17 to 30 minutes each, so that one change of records alone was put at 7 to 13 hours (waits reported, total estimated).

## Note, 25 December 2026, twenty-fourth round

Another account measured one records-only run that waited 1 hour 38 minutes for its smoke test and then stood behind 41 others for the next.
