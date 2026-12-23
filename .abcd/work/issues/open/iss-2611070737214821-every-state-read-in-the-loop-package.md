---
schema_version: 1
id: "iss-2611070737214821"
slug: "every-state-read-in-the-loop-package"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "follow-up list from a release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Keep the git answers fixed by a full object name or by the repository's layout, and the root commit; leave the held-settings check's reads fresh; measure the loop package before and after."
---

The loop package's tests start about 365 git processes each, about 600,000 to 900,000 a run at about 7.5 ms of wall time apiece, and git is about 80% of their time without the race detector (measured on 23 December 2026 on a sample of 61 tests and the ten heaviest; the figures for a whole run are scaled from the sample). The pair of reads this record first named, `git rev-parse --is-inside-work-tree` and then `git ls-files -z` on every state read, is gone (e3ae0fe2ed): `ls-files` is under 1% of starts. What remains is `config` (20% of starts), `rev-parse` (19%), `for-each-ref` (18%), `cat-file` (13%), `ls-tree` (10%) and `rev-list` (5%, nearly all of it the root commit). Reservation reads account for about 45% of the sampled time spent in git.

Under `-race`, each fake agent the package started from its own test binary also slept one second at every clean exit. The change that rewords this record removes that sleep; the saving on the race stage is estimated at 5.5 to 7 minutes and has not been measured. The record stays open for the git calls.
