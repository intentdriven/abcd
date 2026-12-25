---
schema_version: 1
id: "iss-2612232149074046"
slug: "the-guard-abcd-guard-hook-warns-that-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/script.go"
remedy: "Compare names, ignoring case where the file system does, only where the write names its own file (a redirection, `tee`, `dd`, `sed -i`), and not where the script loads another file. Do not count a `git -C` command that only reads, unless the line sets a `GIT_` variable. Decision 6 of adr-2610091150447054 warns for a write it cannot place, so record the narrowing. Every other line warned today stays warned, with rows for the script itself written, an unknown name, a copy, move, link, install, archive, sync or patch. Correct the guard's page. Test: the lines above, a warning today, allowed after; four rows for reading git commands change."
---

The guard (`abcd guard hook`) warns that a script may just have been written, although the line wrote a file of another name, or none. `cd web && echo x > notes.md; ./build.sh` warns, and so do `echo x > "$S/notes.md"; bash build.sh` and `git -C /srv/x status; bash build.sh`. Without the `cd`, the variable or the `-C` they are allowed. It is the guard's most common warning: 3,044 of 4,978 in the transcripts read, about three in four beside a write with another name or a git command that only reads. Nothing is stopped, but such a warning is soon ignored. Seen with `guard check`, none run.
