---
schema_version: 1
id: "iss-2612022220481334"
slug: "scripts-abcd-sh-builds-the-tree-it-lives"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/abcd.sh"
remedy: "scripts/abcd.sh prints one line on stderr when the tree it builds is behind its upstream or origin's default branch by more than a day, naming how far and the up-to-date worktree to run from, and ahoy lists a stale main checkout as a gap; the build itself stays the tree's own"
---

scripts/abcd.sh builds the tree it lives in, and the main checkout sits 1297 commits behind origin's default branch (still on 26 Nov), so every verb run through it from there is a six-day-old abcd with nothing saying so. A sweep run that way kept 1098 of 1107 rows on a recent-write rule the default branch fixed in c0147f43e (abcd's own reservation state counted as a session's write), and records and landings went through the old build too.
