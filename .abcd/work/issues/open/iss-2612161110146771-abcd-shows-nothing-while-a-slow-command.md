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
