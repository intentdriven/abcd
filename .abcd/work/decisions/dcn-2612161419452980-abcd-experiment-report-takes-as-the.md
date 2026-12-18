---
id: dcn-2612161419452980
slug: abcd-experiment-report-takes-as-the
date: 2026-12-16
on_auto: true
---
2026-12-16 — abcd experiment report takes as the latest run the greatest run id across the repository's labs, whatever started the run, and where that run's lab is held halted it refuses with exit 1 and shows no earlier run in its place. Grounds: a run id opens with its UTC start, so no file time is read, and an earlier run shown as the latest would be a plausible wrong answer. The kind of check is read through one function from the run's declaration and results, hidden tests or not recorded, until the trial stores it. Undo: change ReadReport's choice, or replace checkOf's body. Serves itd-2612141509467149, spc-2612160118357936 step 9.
