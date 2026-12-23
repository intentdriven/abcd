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
---

A bare abcd took 46.5 and 48 seconds in two timed runs in this repository on 22 December 2026. In a run of about 46 seconds, traced with git's own log, about 42 went on scanning worktrees, not on reading the record as iss-2612161110146771 supposed. The machine was busy (load about 20), so the steadier figure is that run's count: 1,747 git processes with 326 worktrees. The board scans every worktree for peers, and when an intent is ready to start, its status block runs the same scan a second time. Each scan starts one git process per worktree and up to three for one whose branch has merged, and keeps nothing. The board also gathers every part before it knows which ones the chosen view draws. The wait grows with the number of worktrees (iss-2610130501296659 is about how they pile up). By the traced run each one adds about 0.13 seconds on a busy machine, so ten would add about a second; no smaller repository was timed. Both scans are older than the reviewed range, the second since 30 September 2026.
