---
schema_version: 1
id: "iss-2610160925028248"
slug: "abcd-reserve-holds-one-record-per"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "v0.15.0 deferred findings, reserving PR3, 2026-10-16"
origin: researcher-authored
production_mode: hand-written
found_at: "abcd reserve"
remedy: "Let one reservation name several records (one hold, one footprint, one lease, released together), or count holds per pull request rather than per record; test that a four-record reservation takes one slot of the cap and that each named record reads as held."
---

abcd reserve holds one record per reservation and caps a person at ten live reservations across every session and copy of that account, so a small documentation pull request that fixes N records spends N of the ten: on 2026-10-16 two four-record follow-up PRs plus two intents another session held filled the cap, and every further reservation by any session of that person was refused until those PRs merged. The cap meant to bound one person's holds instead bounds how many record-sized fixes can be in flight.

## Figures 2026-12-23

On 23 December one issue was held back from 11:23 because one person's sessions already held ten reservations, several of them for finished work that waited to land. The present count, which keeps a queued pull request's hold, was decided in dcn-2611251747513582.

## Figures 2026-12-23, fourth round

A follow-up on a file already being worked took the last of the ten places a person may hold, while another session's work waited for one, and a second issue of the same file was then refused. The place was given back and the files were added to a reservation already held, which is safe only because both issues were on one branch not yet pushed (about 3 minutes, measured, 17:34 to 17:37). Asked for as well: the refusal says who waits for a place.
