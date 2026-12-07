---
id: dcn-2612071604121428
slug: abcd-lint-docs-draws-its-summary
date: 2026-12-07
door: two-way
risk: low
on_auto: true
---
2026-12-07 — abcd lint docs draws its summary (blockers, warnings and notes, each a tree by rule family, the id's part before its slash) only at a terminal, and prints its old rows and count line byte for byte off one and behind --list: the docs gate runs through make and CI, where its log is the only place a person sees which file and line failed, and changing the gate invocations would also mean changing the release scaffold's substitution and its tests. --list and --show <family> match bare abcd lint's flags. Reverse by dropping the bannerTTY test in the render and adding --list to make docs-lint, ci.yml, release.yml and the scaffold substitution
