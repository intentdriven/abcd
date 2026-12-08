# The pre-push check's reuse and time, measured over ten landings of December

Dated 2026-12-08. A third reading of the measure that criterion 6 of
itd-2611011325421304 asks for, written as step 3 of spc-2611012047503720. The
notes of 2026-11-19 and 2026-11-20 read earlier sets. This one reads the ten most
recent landings on main whose preflight report this account still holds, all
merged on 2026-12-03 and 2026-12-04, after step 2 landed (5795e213f668). Every
figure below is one a preflight printed in a log, or a share or median of
printed figures. Nothing is estimated.

## Result in short

- **Reuse is measured, and it is smaller than the two earlier notes found.**
  Over the nine landings that ran test stages, 819 of 1426 package runs were
  reused (57.4%): 65 of 171 in the unit stage (38.0%) and 754 of 1255 in the
  race stage (60.1%). The baseline of 2026-11-01 is 0 of 133. This note counts
  packages, not tests. A reused package is not always a package that ran no
  test: in the race stage 405 of the 1255 ran no test at all (32.3%), and the
  other 349 were replayed but still ran their always-rerun tests; in the unit
  stage 32 of the 171 ran no test (18.7%).
- **No time saving is stated.** The baseline of 2026-11-01 records no time, and
  no run made on purpose to reuse nothing (a fresh run) is on record. The
  check time of these landings is a figure by itself. The one logged
  preflight on this machine that reused nothing was not a fresh run and ran a
  different suite, and it checked in faster than the median of these nine. A
  second reference, a single commit run cold and then fresh, is in iss-2611011343052330
  (see "The time").
- **Criterion 6 is not met.** The ten are not ten consecutive landings, and
  the time half cannot be compared. The intent stays planned.

## The baseline

The baseline is in the body of iss-2611011343052330, captured on 2026-11-01:
"A full preflight on 2026-11-01 reported 0 cached results of 133 packages."
That count is the whole of the baseline: no time, and no split between the
unit and race stages. This note keeps it as the only baseline.

## How the ten were chosen

- **A landing's report** is a preflight log that minted a push receipt for the
  head a merged pull request carries. The measuring tool, `cmd/reuse-measure`,
  read the logs in the main checkout's local logs directory and in every
  worktree's, and the landing reports `abcd land` keeps for the repository. It
  matched each head on the first-parent line of main to a report. A full head
  below is the commit that preflight checked.
- **The ten are the newest ten landings that have a report here**, taken from the
  60 most recent merges on main (#1967 to #2028). 16 of those 60 have a report
  on this machine. The 44 with none include every landing from #1995 to #2028,
  so no landing after 2026-12-04 has a report here, and the ten are not the
  ten newest landings. Landings with no report inside the span of the ten are
  #1978, #1979, #1981, #1984 and #1988, so the set is ten of fifteen
  consecutive landings.
- **One of the ten took the records-only path.** #1987 changed only record
  files, so the preflight skipped the unit and race stages and printed no
  reuse counts. It counts as a landing and appears in the table, and it is left
  out of the reuse shares and the medians, which therefore cover nine landings.
- All ten logs are in the main checkout's `.abcd/.work.local/logs/`.

## The ten reports

Merge times are UTC. "Checked in" and "Waited" are as the report prints them;
the wait counts the load gate, the race gate and the check lock, and is not
part of "Checked in" (in #1994 the stage times 5m36s, 1m48s and 15m33s add to
the 22m57s printed).

| PR | Merged | Head checked | Unit reused | Race reused | Race stage | Checked in | Waited | Log |
|---|---|---|---|---|---|---|---|---|
| #1980 | 12-03 12:29 | 69fd0f4c3af528b844b37e60f40112e894912e38 | 12 of 19 | 127 of 139 | 17m36s | 27m24s | 3h35m45s | cutfix-a-1202-preflight-69fd0f4.log |
| #1983 | 12-03 16:29 | 29d9b3a4325dac732d0c16831152784a40708aaa | 2 of 19 | 31 of 139 | 1h24m02s | 1h31m47s | 3h47m48s | cutfix-b-1202-preflight-29d9b3a.log |
| #1985 | 12-03 18:28 | 2da7a08c1746234d22d89aec4e8aa882185ac11d | 5 of 19 | 79 of 139 | 1h08m11s | 1h15m14s | 5h38m14s | docscut-1203-preflight-2da7a08.log |
| #1987 | 12-03 20:47 | 56bd6e84aa1e3d2b638104f7d636ef7754df75b9 | records-only | records-only | records-only | 5m27s | 6m36s | ghpolicy-1203-preflight-56bd6e8.log |
| #1982 | 12-04 00:38 | 4e4e89805cfcb5f5cde8324072e7b248bd337b1f | 4 of 19 | 45 of 140 | 1h08m11s | 1h15m31s | 5h35m19s | cutfix-c-1202-preflight-4e4e898.log |
| #1989 | 12-04 06:53 | 7ffa8511138add2c86f457b52036eda3237e9718 | 12 of 19 | 115 of 140 | 1h08m51s | 1h15m02s | 1m28s | rel-0190-preflight-7ffa851.log |
| #1990 | 12-04 12:01 | 3a68017f6d58a2af8ee7bced48c9f396f7fcf6a7 | 12 of 19 | 129 of 140 | 1h05m57s | 1h12m04s | 1m37s | testclock-1204-preflight-3a68017.log |
| #1991 | 12-04 15:47 | abc1c73c6c4c95e171065c99aaf234f19fe09f32 | 2 of 19 | 42 of 139 | 1h04m05s | 1h12m47s | 1h00m21s | docfix-1202-preflight-abc1c73.log |
| #1993 | 12-04 15:49 | 4e3d70e62a960b60df3863bd822d705fd4e38b3c | 5 of 19 | 56 of 139 | 1h09m15s | 1h16m43s | 22m47s | jsonend-1203-reword-preflight-4e3d70e.log |
| #1994 | 12-04 15:53 | e8506e197f9fc75874248922468e0dffc80945cd | 11 of 19 | 130 of 140 | 15m33s | 22m57s | 51m14s | postcut-1204-preflight-e8506e1.log |

The rows are in merge order, oldest first. Each log's receipt line and its
`the unit stage reused N of M packages and the race stage N of M` line carry the
counts above, and the `checked in` line carries the two times; the tool's table
over the last 60 landings prints the same figures.

## The reuse the reports show

| Over the nine test-running landings | Unit stage | Race stage |
|---|---|---|
| Packages reused, pooled | 65 of 171 (38.0%) | 754 of 1255 (60.1%) |
| Reuse share per landing, median | 26.3% | 56.8% |
| Reuse share per landing, range | 10.5% (#1983, #1991) to 63.2% (#1980, #1989, #1990) | 22.3% (#1983) to 92.9% (#1994) |

Taking both stages together, 819 of 1426 package runs (57.4%) were reused,
against 0 of 133 on 2026-11-01. In every one of the nine, at least 31 of the
139 race packages were reused, so the reuse is real in each. The spread is
wide: three landings reused over 90% of the race stage (#1980, #1990, #1994)
and three reused under a third (#1983, #1991, #1982).

For scale, the note of 2026-11-20 pooled 80.5% in the race stage and 40.6% in
the unit stage over eight landings, and the note of 2026-11-19 pooled 73.1% and
51.4%. The race share here, 60.1%, is lower than both, and the unit share,
38.0%, is close to the 40.6% of the 2026-11-20 note. The package counts also
grew, from 128 to 132 race and 14 to 16 unit packages in the two November sets
(134 and 18 in the 2026-11-22 run that reused nothing) to 139 or 140 and 19.
This note draws no trend
from three sets that differ in size and in what changed between their
landings.

## The time

Nine landings ran test stages and printed a time.

| Over the nine timed landings | Median | Range |
|---|---|---|
| Race stage | 1h08m11s | 15m33s (#1994) to 1h24m02s (#1983) |
| Checked in, whole preflight | 1h15m02s | 22m57s (#1994) to 1h31m47s (#1983) |

The records-only landing #1987 checked in 5m27s after waiting 6m36s.

The wait ranged from 1m28s (#1989) to 5h38m14s (#1985), mostly at the race
gate. It is kept out of every claim here: it reflects how many other checks
were on the machine, not what reuse saved.

**A run that reused nothing.** The only logged run on this machine whose reuse
counts are 0 of 18 unit and 0 of 134 race packages is
`drain-night-lane1-preflight-1dad7121.log` (head
1dad712139ddffed1e93462a519c8eeb44f2cb24, 2026-11-22). It checked in 52m31s,
with a race stage of 46m18s. It was not made on purpose as a fresh run: the log
names no request for one, and it
ran against a smaller suite (18 and 134 packages) on a different commit and a
different load. So it is a reference and not the timed baseline
dcn-2611202032152249 asks for. Set beside it, the nine landings above, which
reused 57.4% of their packages, checked in at a median of 1h15m02s, longer than
the cold run, and only two of the nine (#1980 and #1994) were faster than it.

**A same-commit pair.** The resolution of iss-2611011343052330 records one
commit run twice: a cold race stage that reused 0 of 126 packages took 1811s,
and the same commit from a fresh worktree reused 125 of 126 and took 800s. It
is the only same-commit comparison on record. It covers the race stage only,
one commit and one load (about 10), so it is a reference too, not the timed
baseline. It points to a saving for a reused stage, where the nine landings
above show none at the median, because their race time follows one package's
miss of the cache (next section).

## Where the race stage's time goes

The reports print each package's elapsed time. `internal/core/implement/loop`
runs twice in the race stage: a cacheable run in the check directory, which Go's
test cache can replay, and a run of its always-rerun tests with `-count=1`.
The log prints the cacheable run first.

| PR | Cacheable run | Always-rerun run | Race stage |
|---|---|---|---|
| #1980 | (cached) | 348.324s | 17m36s |
| #1983 | 3522.102s | 331.011s | 1h24m02s |
| #1985 | 3079.798s | 302.732s | 1h08m11s |
| #1982 | 3099.344s | 305.830s | 1h08m11s |
| #1989 | 3220.284s | 301.024s | 1h08m51s |
| #1990 | 3042.923s | 315.719s | 1h05m57s |
| #1991 | 2860.361s | 316.613s | 1h04m05s |
| #1993 | 3174.979s | 304.021s | 1h09m15s |
| #1994 | (cached) | 298.712s | 15m33s |
| 1dad7121 (cold run) | 1949.409s | 322.907s | 46m18s |

The two landings whose race stage took under 20 minutes are the two where the
cacheable run was `(cached)`. In the seven where it ran, it took 2860s to 3522s
and the race stage took 1h04m to 1h24m, whatever the reuse share: #1990 reused
129 of 140 race packages and took 1h05m57s, while #1983 reused 31 of 139 and
took 1h24m02s. The cold run's cacheable run took 1949s, so the seven took between 1.47 and 1.81
times as long as it (2860s to 3522s against 1949s). The time follows that
one package's cache hit, as the note of 2026-11-20 found, and not the count of
packages reused. iss-2611202032159749 holds that open question.

## What the numbers support

- **A reuse share of packages.** Over the nine landings that ran test
  stages, 22% to 93% of the race stage's packages and 11% to 63% of the unit
  stage's were reused, against 0 of 133 on 2026-11-01. Reused is not the same
  as not run: 405 of 1255 race packages and 32 of 171 unit packages ran no
  test, and the rest of the reused ones still ran their always-rerun tests.
  This holds on this machine, for these nine heads.

## What the numbers cannot show

- **A saving in time.** No timed baseline exists, and the one logged run
  that reused nothing differs in suite size, commit and load, and the
  same-commit pair of iss-2611011343052330 is a single race-stage figure. The nine timed
  landings are no faster than it at the median. The reuse is not a cause of
  that, since the race stage's time follows one package's miss of the cache.
- **Ten consecutive landings.** The ten are the newest with a report here, and
  five landings between them have none. Every landing after #1994, 36 of them,
  has no report on this machine. Each account keeps its own logs, so the
  reports of landings made elsewhere do not reach this reader.
- **A like-for-like baseline.** The baseline is one run's count of 133
  packages, and these reports count 139 or 140 race and 19 unit packages. They
  compare as shares of reused packages, not package for package.
- **That each reused result was right.** Reuse replays a cached pass. The
  hosted run, which passes `-count=1` on every test step, is the check for that.

## What this does not settle

Criterion 6 of itd-2611011325421304 is not met as written, for the reasons
dcn-2611202032152249 gives and one more: ten consecutive landings after the
measuring tool shipped have no reports on this machine, and the time half still
has no timed baseline. This note is a third reading of the reuse half and the
first to read December landings. It carries no `Delivers` claim, the spec stays
open and the intent stays planned. What would complete it: one timed run made
to reuse nothing (`make preflight PREFLIGHT_FRESH=1`), and the reports of ten
consecutive landings after that, read together by the tool.
