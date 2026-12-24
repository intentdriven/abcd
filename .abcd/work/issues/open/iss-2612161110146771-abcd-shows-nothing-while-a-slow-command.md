---
schema_version: 1
id: "iss-2612161110146771"
slug: "abcd-shows-nothing-while-a-slow-command"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "at a terminal, any command whose first output has not appeared after a short delay (about 300 ms) draws a one-line working indicator on stderr in the CLI output style, naming what it is reading, which the first output replaces; nothing is drawn under a pipe, --json, NO_COLOR or TERM=dumb; then measure where the bare board's 30 seconds go and cut them, with a test that the indicator appears only at a terminal"
---

abcd shows nothing while a slow command works, so a person at a terminal cannot tell it is busy from it being stuck. Measured on 16 December with the installed v0.19.0 in this repository's checkout: a bare abcd, which draws the status board, took about 30 seconds both piped and under a terminal (29.8, 31.0, 31.3 and 31.5 s), and only 0.12 s outside a repository, so the time goes on reading the record; abcd --help took 0.02 s in every case, so the wait the person met after typing it was the board before it, not the help. The person asked that abcd show it is working, a spinner for one, on any command that takes time.

## Added 2026-12-23

The second half of the remedy, finding out where the board's time goes, is done. Most of it does not go on reading the record, as this record supposed. It goes on looking through every worktree of the repository, which the board does twice when an intent is ready to start. In one traced run on 22 December 2026, on a busy machine with 326 worktrees, that was about 42 of 46 seconds.

The ways to cut it are recorded apart: the worktree scans in iss-2612230006420867, and three smaller shares in iss-2612222340061175 (review folders), iss-2612230006447622 (owed retrospectives) and iss-2612230014505089 (decision records). What is left for this record is its first half: at a terminal, show that a slow command is working. Found by the review of the commits of 7 to 20 December 2026.

Added 23 December 2026: in small and middle repositories the bare board starts 8 and 10 more processes than on 6 December, and its text forms take 45 to 70 ms more. Part is the owed-retrospective line (iss-2612230006447622). Part is a second reading of the default branch's committed settings file: since bec255be7f `statusline.Compose` reads the mode even when no merge element shows, so `boardPresence` reads it and `readBoardFacilitator` reads it again. That part's cost was not measured alone.
