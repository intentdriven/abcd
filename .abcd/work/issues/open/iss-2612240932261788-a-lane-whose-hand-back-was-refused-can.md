---
schema_version: 1
id: "iss-2612240932261788"
slug: "a-lane-whose-hand-back-was-refused-can"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "the review round of the drive's wait for free disk space"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "Skip the look at the disk where the lane is stopped on a refused receipt, since that step starts no agent. Test: a lane with a standing refused hand-back and a short disk goes back as stuck and gives its reservation up."
---

A lane whose hand-back was refused can keep its reservation through a wait for free disk space, although none of its next steps starts an agent. An agent hands its lane back and the loop refuses, because a file is not committed or the lane's commits could not be saved. Further refused steps would hand the lane back as stuck. If the disk is short by then, the drive looks at the disk before each step of a lane at implement or validate and waits, so these steps never run. The issue stays reserved until there is room or the drive ends, seven days on by default. No work is lost, and the wait says what to free. Read in the code.
