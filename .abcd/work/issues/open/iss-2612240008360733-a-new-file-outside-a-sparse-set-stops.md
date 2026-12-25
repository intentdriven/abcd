---
schema_version: 1
id: "iss-2612240008360733"
slug: "a-new-file-outside-a-sparse-set-stops"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "building asidekeep-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/restart.go"
remedy: "Take git's refusal of paths outside the set apart from its other failures, name the files in the refusal, and say to save them by hand and move them out, or to widen the set. Test: a sparse lane with a new file outside the set is refused naming it, and passes once the file is moved out."
refines: [iss-2612231540314723]
---

In a sparse checkout, a new file the agent wrote outside the set stops a restart, a take-over or a stop with git's own error and no way on. git add -A then exits 1 and stages nothing of that file, so the save is refused; nothing is lost. Run with git 2.52.0 in a throwaway repository, git alone; that the restart ends there is read from the code.
