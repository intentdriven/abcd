---
schema_version: 1
id: "iss-2612102229418962"
slug: "fold-the-guards-three-directory-walkers"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "routeflag-1210 round 13"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/storewalk.go"
remedy: "Fold the three walkers into one walk that yields, for each place on the line in the line's own offsets, the directories a relative word there resolves in and whether they are fixed, with a group's or a substitution's cd holding only in its own shell, and read a glob by one rule, the leading dot included, for the line and the word."
resolution: "the guard reads where each command on a line runs through one walk, with a group's cd holding only in its group and one glob rule for the line and the word"
impact: fix
---

The guard reads a line's directories through three walkers, lineDirs, storeLineCDs and misreadCDs, which each count places and cds their own way: lineDirs walks segments and maps the one it stops at back to a place in the line through the text each command was read from, storeLineCDs joins every cd on the line whatever shell it runs in, and misreadCDs corrects the walker where a cd holds only in its own shell. Each seam between them has needed its own fix, and the line and the word read a leading-dot glob by different rules.
