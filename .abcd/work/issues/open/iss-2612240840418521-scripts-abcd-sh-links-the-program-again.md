---
schema_version: 1
id: "iss-2612240840418521"
slug: "scripts-abcd-sh-links-the-program-again"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/abcd.sh"
remedy: "Say in one line on stderr when the script links the program, with the time it took, and add no second switch. During the pause of iss-2612240840363326 it does not link: it runs the program that is there and says how old it is."
---

`scripts/abcd.sh` links the program again without saying so, also for a call that only writes a record. The script runs `go build` at every call, and after a change of the sources the first call in each worktree links anew, about 82 MB and 9 seconds (measured), with nothing printed. On 24 December 2026 this happened while building was agreed to be stopped, and it was noticed only by looking for what filled the disk, about 5 minutes (estimate). Only abcd's own repository has this script.
