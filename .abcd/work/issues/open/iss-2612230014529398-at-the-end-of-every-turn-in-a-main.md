---
schema_version: 1
id: "iss-2612230014529398"
slug: "at-the-end-of-every-turn-in-a-main"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "In sharedMain (autonomy/holders.go), read the marker files first and read the process table only when a marker other than this session's own names this checkout. Keep the present test of a live session, which checks the process and its start time: a check on the number alone could take a reused one for a live session and hide the session's own unpushed branch. Do not call occupancy.sharers as it is, since it deletes dead markers."
---

At the end of every turn in a main checkout, the stop hook reads the computer's whole process table, which adds about 50 milliseconds here and more on a busier machine. It wants to know whether another live session shares the checkout. It reads the table whenever any session marker exists, and the session's own always does, so it reads it even when no other session is there. This came in with 1da7d13683.
