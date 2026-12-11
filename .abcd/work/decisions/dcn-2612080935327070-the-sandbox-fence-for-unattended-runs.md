---
id: dcn-2612080935327070
slug: the-sandbox-fence-for-unattended-runs
date: 2026-12-08
on_auto: true
---
2026-12-08 — The sandbox fence for unattended runs (spc-2610161751056096) is not settled yet: on the person's ruling of 8 Dec, the sandbox lab of 5 Dec is re-run before choosing between sandbox-runtime and nono. The re-run opens nono's licence, runs nono and srt for real on this machine, and reads both projects' advisories at the source, not through a summarising fetcher. The lab's falsifier (c) gains the weighing the first run lacked (advisories, network default, breaking releases), stated before the re-run. Finding F-7, that a hard link made before launch passes srt's denies on macOS, is not reported upstream. abcd guards against it itself: before launching a fenced agent it refuses when the worktree holds a hard link to a file outside the paths the fence grants. Reverse by a decision naming the fence or an upstream report.
