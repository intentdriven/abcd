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
related_issues: [iss-2610231127555243]
decision_needed: "For the product thinker: should finished work that only waits to land (it has both review receipts, or waits only for its full run or its merge) still take one of a person's places under the reservation ceiling? Choices: its reservation keeps holding the record and its files and is not counted, which changes dcn-2611251747513582; the repository raises reservation.max_live above ten in its settings; or it stays as ruled."
---

abcd reserve holds one record per reservation and caps a person at ten live reservations across every session and copy of that account, so a small documentation pull request that fixes N records spends N of the ten: on 2026-10-16 two four-record follow-up PRs plus two intents another session held filled the cap, and every further reservation by any session of that person was refused until those PRs merged. The cap meant to bound one person's holds instead bounds how many record-sized fixes can be in flight.

## Figures 2026-12-23

On 23 December one issue was held back from 11:23 because one person's sessions already held ten reservations, several of them for finished work that waited to land. The present count, which keeps a queued pull request's hold, was decided in dcn-2611251747513582.
## Figures 2026-12-23, fourth round

A follow-up on a file already being worked took the last of the ten places a person may hold, while another session's work waited for one, and a second issue of the same file was then refused. The place was given back and the files were added to a reservation already held, which is safe only because both issues were on one branch not yet pushed (about 3 minutes, measured, 17:34 to 17:37). Asked for as well: the refusal says who waits for a place.

## Figures 2026-12-23, fifth round

At 22:13 on 23 December all ten places were held on one computer, at least five of them by finished work that only waited for the release, and two builds could not start, a wait of some hours (estimate). Asked for: only work still being built is counted, so that a branch with its approvals that waits to land keeps its reservation without using a place, or the places are counted by session where one person runs several. dcn-2611251747513582 keeps a queued pull request's hold in the count, so this is a question for that decision.

## Note, 24 December 2026, tenth round

Seen again: a group of issues was ready to build from 09:30, when builds were allowed again, while all ten places were taken, two of them by finished branches that could not land before another change was on the default branch: about four hours of building lost if they land at 13:30 (estimate). Asked for as well: do not count a branch against the ten once it has both review receipts and only waits to land, its reservation still holding its files.

Noted on 24 December 2026. All ten places were one holder's from 19:29Z on, and a single finished branch, queued for its full run, accounted for two; at 22:42Z `abcd peers` still read ten of ten. dcn-2611251747513582, ruled on 25 November after iss-2610231127555243, has each live reservation count, a queued pull request's among them, and its text is silent on finished work that sits for hours until a full run can take it. `internal/core/claim/crowd.go` does the counting. The key `reservation.max_live` sets the ceiling per repository; it is ten when unset, as it is here, and a machine may lower the figure but never raise it. Not counting such a hold would alter what was ruled, so the matter waits for the product thinker.
