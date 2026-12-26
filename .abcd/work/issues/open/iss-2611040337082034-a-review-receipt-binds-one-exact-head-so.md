---
schema_version: 1
id: "iss-2611040337082034"
slug: "a-review-receipt-binds-one-exact-head-so"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "the v0.17.0 cut and the overnight lanes, 2026-11-04"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/land.go"
remedy: "Let a review receipt name the head it read and the earlier receipted head its delta starts from, so land accepts a chain; hold a preflight until the last review round where a lane expects changes; a test records a chain and refuses a gap in it."
decision_needed: "May a review receipt carry over, with no new reading, to a merge of origin's default branch that git made by itself, whose two sides changed no file in common and which meets every condition commands/land.md sets for a merge under a delta review? And may the review receipt and the push receipt stand for a merge commit that is exactly what git's own merge of its two parents gives, whose tree is the checked tree and whose other parent is on origin's default branch, as last fetched, however many merge bases the two have?"
---

A review receipt binds one exact head, so a one-line fix after a review means the whole review pair again, and a preflight already running is thrown away: on 2026-11-03 and 04 the CI split went through four rounds and its preflight was stopped three times. Reviewing a small delta costs little, but the receipt has no way to say that a delta was what was read.

2026-11-04: the same cost when only comments move. The change that followed #1401 took four review rounds, three of them for wording, and each read the whole branch again.

## Figures 2026-12-23

One session counted 31 review returns over four branches, the later ones confirming changes to tests and wording alone (measured).

## Figures 2026-12-23, second round

One session's count, from its logs: four queued full runs were stopped as superseded on 23 December, two on one branch and two on another (measured), and each of those branches went through several review pairs; a correction to one sentence in a record voids both reviews. It asks for a delta review to be accepted when only records changed. The help of abcd land now lists --rests-on, a delta review resting on a full one; whether that covers the remedy above, or was tried here, was not checked. The queue place lost by the same commit is iss-2612231247394103.

## Figures 2026-12-23, evening

One new sentence, one merged records branch or a moved default branch voids the reviews of code that did not change. Figures of 23 December: on the other account, the new review after reviewed records were taken in ran 11 and a half minutes and about 220,000 tokens for no change to its own code, and two extra rounds for a byte-identical diff after the default branch moved took about 17 minutes (measured). Two rounds of about 15 minutes followed a change of a few sentences in one branch's records (estimate), and one session made five short confirmations in a day (counted). A bundle pays it too: merging a reviewed records branch into a reviewed code branch asks for a new look at the whole, by a model that wrote no part of it, although where git shows the reviewed part unchanged, only the new part needs reading. No command says whether a merge keeps a receipt or which models may still review the merged head; finding that out took about 15 minutes of reading help text and code (estimate).
## Figures 2026-12-23, fourth round

A session that reads a branch which another session is still joining has the same gap from the reader's side. On 23 December one release bundle got new commits at 19:21, from 19:28 to 19:30 and at 19:40 while it was being read, and one commit already read was made again with a better message. Working out each time what was new, and whether what had been read was still in it, took three rounds of about 5 minutes (measured by the clock), with `git log` from the last head read and `git merge-base --is-ancestor` for each commit. Asked for: abcd keeps the last head a reader passed and shows only what is new since then, also after a commit was made again.

## Figures 2026-12-23, fifth round

Three commits that changed test files alone, each on an approved head, cost four re-readings each (two reviewers and two gate reviewers) and a peer's approval. Both readers stay for such a commit: a change to tests can loosen the very test that proves the change, so no shorter review is asked for. The same evening a repair that changed no file but moved the head needed the full-run receipt again: a full run with all its tests reused, the 27 audit groups for the third time that evening, two confirmations and a peer's approval. Asked for: where a head's tree equals the tree of one with a receipt and the new commits are only merges of the default branch and reverts of records, run the record gates alone.

## Figures 2026-12-24, seventh round

Seven changes of a few sentences were made in one night (counted), each with two new readings of 1 to 3 minutes and 4.5 to 5 minutes of checks (measured).

## Note, 24 December 2026, fourteenth round

On 24 December the default branch moved and each approved branch needed a join, a new reading and a new receipt before its full run, also where git's own merge gives the tree and no file is changed by both sides: four branches that day, two readers each. Asked for: one narrow rule that carries a receipt over for exactly that case, a merge of origin's default branch that git made by itself, whose two sides changed no file in common and which meets every condition commands/land.md sets for a merge under a delta review, judged by the binary, never where a file was changed by both sides or a hunk was resolved by hand; the full checks on the new head stay as they are. It touches what a landing rests on, so it needs a decision first. Test, failing first: a receipt carries over a merge whose tree is git's own and whose sides share no file, and is refused where both sides changed one file or the tree differs from git's own, and is refused where the second parent is not on origin's default branch.

## Note, 24 December 2026, sixteenth round

A further case: a branch whose check had passed was joined with the default branch because the forge reported a conflict. git's own merge was clean and changed no file, so the joined commit's tree was the tree already read and checked, yet the review receipt and the push receipt each named the old commit: two readings and the whole short check ran again. Asked for: a receipt stands for a merge commit that is exactly what git's own merge of its two parents gives, whose tree is the checked tree and whose other parent is on origin's default branch, as last fetched (a local one may hold commits nobody pushed), however many merge bases the two have. A test shows it for such a merge, and shows that a merge which keeps the branch's tree although git's own merge gives another, or whose other parent is not on it, is not covered. This needs a decision too.

## Figures 2026-12-25, twentieth round

Wording changes in records went on costing whole pairs. On 25 December two sessions reported at least seven pairs of readings in one night that followed such changes, 10 to 20 minutes each (estimate), and one branch of records had three full pairs, the second and third after small fixes of wording. Asked for again: let open issues take a delta review, a second reading of the changed lines only that rests on a full pair. `commands/land.md` offers that for some Markdown paths and leaves open issues out on purpose, since later steps read their bodies, so this needs a decision too.
