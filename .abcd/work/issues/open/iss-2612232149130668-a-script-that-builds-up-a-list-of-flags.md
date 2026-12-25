---
schema_version: 1
id: "iss-2612232149130668"
slug: "a-script-that-builds-up-a-list-of-flags"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/carried.go"
remedy: "Read a step that names itself only with the values since the last assignment that is certain to have run: a command of its own, not behind `&&`, `||` or a condition, not in a loop, function, subshell, pipeline or background command, and not a prefix. Any doubt keeps the earlier values, as today. All values stay recorded for other uses, and the bounds stay. Test: fourteen plain steps, each with another flag, refused today, allowed after; a command put together in steps, with each kind of doubtful assignment between them, refused before and after. Low priority: do it when this file is next opened."
---

A script that builds up a list of flags step by step, `CFLAGS="$CFLAGS -Wall"`, then the next one, is refused by the shell guard (`abcd guard hook`) as too long after about ten steps, though it is short. `carriedReadings` keeps every value the name has had and reads each step with all of them, so the work doubles each time and runs into the guard's bound. libvpx's configure script is refused for this alone. In real agent lines it is rare: 3 refusals in 311,423. Flags given at once pass. Seen with `guard check`, none run.
