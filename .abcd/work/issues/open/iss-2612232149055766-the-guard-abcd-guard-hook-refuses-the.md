---
schema_version: 1
id: "iss-2612232149055766"
slug: "the-guard-abcd-guard-hook-refuses-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/match.go"
remedy: "Where commands plainly run one after another, do not count a `cd` that comes after the delete. That half narrows dcn-2611300957040798 and needs a recorded decision. Do not refuse a delete for a `cd` where every target is a full path in fixed text, without `..`, pattern or braces; that half needs only the guard's page. Other delete rules still apply. Refused, shown before and after: a relative delete after a `cd`, in a loop with one, or in a function, a trap or a string for a shell or `eval` beside one; a full path beside a relative one. Test: the lines above, refused today, allowed after."
---

The guard (`abcd guard hook`) refuses the usual clean build: `rm -rf build && mkdir build && cd build && cmake ..`. It says that the line changes directory, although the delete runs before the `cd`. With the folder in a variable it says the delete stands after a `cd`. It also refuses `cd sub && rm -rf /srv/scratch/a` and advises an absolute path, which the line already has. Each delete is allowed as a command of its own. Of 176 such refusals in the transcripts read, 60 had the delete before the `cd`. Running the delete as its own command works today. Seen with `guard check`, none run.

Added 24 December 2026: both halves change when the one rule `rm-rf-after-cd-chain` applies, so build them in one change, under one recorded decision.
