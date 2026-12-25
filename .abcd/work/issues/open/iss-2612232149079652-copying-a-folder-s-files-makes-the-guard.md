---
schema_version: 1
id: "iss-2612232149079652"
slug: "copying-a-folder-s-files-makes-the-guard"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/speculate.go"
remedy: "When the guard searches the later words of a line, warn only where a word spells at least part of the dangerous program's name. A word that ends in a lone wildcard, like one that is only a variable, spells nothing. A few lines in `speculate.go`. A dangerous command written out behind an unknown program still warns, also with a wildcard or a variable before it, shown before and after. Test: the lines above, a warning today, allowed after."
---

Copying a folder's files makes the guard (`abcd guard hook`) warn about `kill-port`. `cp dist/* /srv/www/`, `git add docs/* notes.md` and `python3 "$S/tool.py" "$F" out.md` each warn that this hazard appears after a program the guard does not recognise; `cp dist/*.js /srv/www/` does not. The guard looks for a dangerous command among the later words, and takes a lone wildcard or a variable for the name of one. The advice, to stop only processes one started, has nothing to do with the line. Of 733 such warnings in the transcripts read, 505 name `kill-port` or `killall`. Nothing is stopped. Seen with `guard check`, none run.
