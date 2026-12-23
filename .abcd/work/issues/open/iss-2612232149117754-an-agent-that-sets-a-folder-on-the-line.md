---
schema_version: 1
id: "iss-2612232149117754"
slug: "an-agent-that-sets-a-folder-on-the-line"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/defaults/guard.json"
remedy: "First correct the reason: the guard does not read what the line gives the variable. Freeing any such line needs a decision of the person, since iss-2610091942156774 made the rule. Whatever is decided, a line where the variable may be empty or unset stays refused, and every other rule still judges the target; tests show both before and after. Test for the reason, seen failing first: the refusal of the line above no longer says that nothing on the line sets the variable."
---

An agent that sets a folder on the line and deletes below it, `S=/srv/scratch; rm -f $S/app.bak`, is refused (`abcd guard hook`), although the line sets `S`. The printed reason says that nothing on the line says whether `S` is empty, which is untrue here. The rule, `rm-unguarded-variable-path`, is deliberate: with an empty variable the path starts at the root of the disk. `opensUnguardedPath` asks only how the word is written. In 103 of 141 real refusals the line had set every such variable to a full path; on a typed line `${VAR:?}` works, though not for a sub-agent or with the person away. Projects' own scripts, CMake's and moby's builds among them, meet it too, where that advice means editing the tool's file. Seen with `guard check`, none run.
