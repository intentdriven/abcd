---
schema_version: 1
id: "iss-2612230006420867"
slug: "a-bare-abcd-took-46-to-48-seconds-in"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "First, run the scan once and hand its report to the status block (statusblock.Read takes a peer reader; boardScan already holds the report), which halves the wait. Second, find each worktree's repository from its .git and commondir files instead of calling gitutil.CommonDir, which starts git, for each one (peers/read.go). That read must refuse everything git refuses today, a worktree swapped for another repository among them, and ask git whenever it is in doubt. Third, gather only what the chosen view and form draw. Do not skip the check for uncommitted records in a worktree that looks unchanged: a new, unstaged capture changes neither the index nor the times that check would read. Test with N worktrees and a count of git processes: one scan per board, and a count that grows in step with N."
reported_in: ["https://github.com/intentdriven/abcd/issues/2139"]
---

A bare abcd took 46.5 and 48 seconds in two timed runs in this repository on 22 December 2026. In a run of about 46 seconds, traced with git's own log, about 42 went on scanning worktrees, not on reading the record as iss-2612161110146771 supposed. The machine was busy (load about 20), so the steadier figure is that run's count: 1,747 git processes with 326 worktrees. The board scans every worktree for peers, and when an intent is ready to start, its status block runs the same scan a second time. Each scan starts one git process per worktree and up to three for one whose branch has merged, and keeps nothing. The board also gathers every part before it knows which ones the chosen view draws. The wait grows with the number of worktrees (iss-2610130501296659 is about how they pile up). By the traced run each one adds about 0.13 seconds on a busy machine, so ten would add about a second; no smaller repository was timed. Both scans are older than the reviewed range, the second since 30 September 2026.

## Note, 23 December 2026: more commands pay for the same scan

The text forms of bare `abcd intent` and bare `abcd spec` run the whole scan only to choose the id in their closing Run line. A well-formed id that is not found runs it before it is refused, in `abcd <id>`, `abcd capture resolve`, `abcd intent audit` and `abcd intent consistency`. Measured once each with 353 worktrees, 486 local branches and a load of 14 to 23: bare `abcd intent` started 833 git processes and took 27.5 s, bare `abcd spec` 834 and 38.5 s, and an id no ledger holds 806 and 31 s. With ten worktrees the scan would be a few tens of processes at most and under a second, estimated from the figure above; no smaller repository was timed. `abcd intent audit` and `abcd intent consistency` also scan on every refusal of their main step, not only for a missing id, and before asking whether this checkout holds the id. All of this is older than the reviewed commits.

The first step of the remedy does not help these callers, since they have no other scan to share, and the second helps only in part. Better is one lookup for named ids that they all share: in each worktree, look by file name for the ids asked about, and start git only for a worktree that holds one of them in a different status folder from this checkout, or whose .git file is in doubt. A refusal should first look in this checkout's own folders, which needs no git. The lookup must keep the ruling dcn-2610020000000005, that the next id shown is the one a build would take. It must never read or name the embargo store. It must keep the other skips (a fenced lane, another repository's worktree, an unreadable worktree that holds every intent, one id in two folders, a merged and clean worktree) and still list each unmerged branch checked out nowhere. Test: with one ready intent and N merged worktrees, bare `abcd intent`, bare `abcd spec` and a missing id start a number of git processes that does not grow with N; and where a worktree has shipped the head, the next intent is named.

## Note, 25 December 2026

Also reported on 15 December 2026 in https://github.com/intentdriven/abcd/issues/2139. Please credit whoever reported this in the same change that fixes it.
