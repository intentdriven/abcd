---
schema_version: 1
id: "iss-2612251139300446"
slug: "make-lint-issues-takes-minutes-so-a"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "friction round 21 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-issue-resolution-cases.sh"
remedy: "Split the Makefile target: a second target that runs only the ledger and commit modes of check-issue-resolution.sh, named in the guidance for a change to records, while lint-issues keeps all three for make preflight and CI keeps its own cases step. Then see whether the cases can run side by side, since each builds its own scratch repository. Time both targets before and after."
---

make lint-issues takes minutes, so a correction to a record is slow to prove: a change of one sentence starts the whole target again. Timed once on 25 December on a 16-core computer at a load of 24 to 52, over 6,703 issue records and a range of 2 commits: the script cases (check-issue-resolution-cases.sh) 82 seconds, the ledger check under 1 second, the commit check 2 seconds. So almost all of the time goes on proving that the gate script can still refuse, which a change to a record cannot alter. A larger ledger takes longer.

## Note, 25 December 2026, twenty-fourth round

The target also adds to a crowded machine: it belongs to the quick checks, which never queue at the load gate, so it starts however high the load is. Another session sampled short-lived processes at 20:21 GMT, with the load over 200. Roughly 190 of them, shell, text-tool and git invocations together, came from the issue-resolution script and its case runner working in two worktrees; for comparison, a race stage accounted for 424 git calls in that sample. The figures are that session's and have not been reproduced.
