---
id: dcn-2612170446453201
slug: experiment-screens-steps-19-23-where-the
date: 2026-12-17
on_auto: true
---
2026-12-17 — Experiment screens, steps 19-23: where the mock left a choice, the Pick list starts its cursor on Random; the Random draw is kept in the screens, cached by build, sizes, count and commit, and shown in the plan as the Work row; sizes with nothing ready are grey and counts above what is ready are not offered. Grounds: the mock gave no start row and the draw must be stable across ESC and forward. Undo: move the cursor default in the Pick list and drop the cache key.
