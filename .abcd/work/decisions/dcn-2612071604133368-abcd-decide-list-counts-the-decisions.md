---
id: dcn-2612071604133368
slug: abcd-decide-list-counts-the-decisions
date: 2026-12-07
door: two-way
risk: low
on_auto: true
---
2026-12-07 — abcd decide --list counts the decisions and shows the newest 20 rows, with abcd decide --list --all as the Run line for the rest; --all lists every one and implies --list, the flag name agents and ahoy worktree list already use for the whole set. --json still carries every decision with or without either flag. Reverse by raising decideListCap or making --list imply --all
