---
id: dcn-2612022203471418
slug: the-3-dec-weekly-cut-freezes-when-pr
date: 2026-12-02
---
2026-12-02 — The 3 Dec weekly cut freezes when PR #1971 (the five-shard macOS split) merges, if it is in the merge queue at 01:00, waiting at most until 02:30 GMT; if it has not merged by then, or has left the queue, the cut freezes on main as it stands on the four-shard layout. This narrows the runbook rule 'never wait at the freeze for open PRs' to this one change. Grounds: with the split the release's macOS phase measured 48-52 min per shard (run 46970285763); without it the loop shard took 151 min against its 150 min limit on 2 Dec and grows nightly, so a time-out and a 2.5 h re-run is likely, costing more than the wait; the queue at 22:03Z put #1971 at about 00:35-00:50. Releasing the cut reservation's withdrawal before #1971 merges would also leave its resolved record out of the cut's changelog. Reverse: freeze at 01:00 regardless and cut on four shards, re-running a timed-out shard
