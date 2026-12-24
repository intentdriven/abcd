---
schema_version: 1
id: "iss-2612232152019771"
slug: "you-start-in-one-part-of-a-larger"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/detect.go"
remedy: "Have the board ask git for the top of the checkout first. Have `abcd ahoy` and `abcd ahoy install` stop when git names another folder as the top, and name that folder. Leave a folder with no git at all as it is today. Test, failing today: in a sub-folder of a registered repository, install exits 2 and writes nothing, and the bare board equals the one at the top."
---

You start in one part of a larger repository that abcd already manages. `abcd` says `Not a git repository`, which is untrue, and `abcd ahoy` lists many gaps and advises an install. If you follow the advice, abcd writes a second set-up of ten files into that sub-folder. Your records still go to the set-up at the top, so settings you change in the second copy have no effect there. The cause: the board and `ahoy` look for `.git` only in the current folder, while the check that would stop the install covers only repositories this computer does not know yet. The brief's `ahoy` chapter says that install stops here. Nothing is lost, and git status shows the extra files. Seen in a throwaway repository.

Added 24 December 2026: the sub-folder may already hold a second set-up, from an earlier install or made on purpose. Name that folder in the same message, call it neither a fault nor something to delete, and leave the choice to the person.

Added 24 December 2026: Put the stop into the two commands, `abcd ahoy` and `abcd ahoy install`, not into `Detect`: the session hooks and the history recovery call that in any folder. `abcd ahoy doctor` judges the top folder and says so, as iss-2612240313249076 expects an answer there. Test: a session that ends in a sub-folder still has its transcript stored.
