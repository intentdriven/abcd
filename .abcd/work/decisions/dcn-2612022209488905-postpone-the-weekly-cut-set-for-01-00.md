---
id: dcn-2612022209488905
slug: postpone-the-weekly-cut-set-for-01-00
date: 2026-12-02
---
2026-12-02 — Postpone the weekly cut set for 01:00 GMT on 3 Dec until every cause of v0.18.0's 20-hour cut is fixed on main, on the person's instruction of 2 Dec 22:10Z; this supersedes dcn-2612022203471418 (the bounded wait for #1971). The causes: waiting at the freeze for open PRs; docs reviews at the cut and the release commit rolled four times; no macOS verdict before the cut; flaky tests; GitHub macOS runners not acquired; the loop package's growth; an agent cancelling a healthy job on a stale estimate and freezing after a declined tool call; slow merge-queue throughput. Each gets a captured issue and a fix, or for the GitHub-side cause the best mitigation; causes 6 and 8 are settled by labs run on another computer. The next cut is set when the last fix lands. Grounds: a cut on today's tooling repeats today's delays, and the cut time can move. Reverse: cut from main as it stands with whatever has landed
