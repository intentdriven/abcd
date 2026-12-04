---
id: dcn-2612032319080995
slug: re-ran-1982-s-failed-linux-check-run
date: 2026-12-03
---
2026-12-03 — Re-ran #1982's failed Linux check (run 47212325409) rather than change the branch. Grounds: the only failure was internal/core/implement/loop's race pass reaching the 1h20m CI watchdog on a slow runner (SIGQUIT at 1h20m, every other package passed); the same head passed the full local preflight, and dcn-2612031055007506 records the same margin on #1971. Reverse: push a change that splits the loop package's race pass (ABCD_TEST_PART), the capture owed after the cut.
