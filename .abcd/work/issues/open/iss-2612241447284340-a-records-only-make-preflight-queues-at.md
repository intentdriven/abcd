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

## Note, 25 December 2026, twenty-fourth round

Another account measured one records-only run that waited 1 hour 38 minutes for its smoke test and then stood behind 41 others for the next.
