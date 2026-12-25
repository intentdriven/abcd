---
schema_version: 1
id: "iss-2612232149110446"
slug: "an-agent-s-loop-that-saves-the-shell-s"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/payload.go"
remedy: "Let the save itself pass under these two names, and nothing wider. Every other line the rule refuses today stays refused, and a test shows that before and after. Test: the loop with each name, refused today, allowed after."
---

An agent's loop that saves the shell's field separator in `SAVEIFS` or `OLDIFS` and restores it is refused by the shell guard (`abcd guard hook`) as too long to read: `SAVEIFS=$IFS; IFS=$'\n'; for f in $files; do ls $f; done; IFS=$SAVEIFS`. The line is short, and the guard means to let such a restore pass (dcn-2611260453108828). None of 311,423 real lines a reviewer read does this, so it is rarely met. Seen with `guard check`, none run.
