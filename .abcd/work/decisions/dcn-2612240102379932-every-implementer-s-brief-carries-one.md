---
id: dcn-2612240102379932
slug: every-implementer-s-brief-carries-one
date: 2026-12-24
door: two-way
risk: low
reverse: "Write the list beside standingFilesRule where an implementer's await is made or told again, and remove the rule if the list replaces it"
files: ["internal/core/implement/loop/brief.go"]
on_auto: true
---
2026-12-24 — Every implementer's brief carries one fixed rule on what already stands in its worktree, and abcd writes no list of those files into a brief. A restart, a stop or a rate limit can leave files a new agent did not write, and one may hold a secret. Grounds: a brief reaches an agent in many ways (a first start, a fix round, a sync, a preflight fix, a restart, a retry on a runner, a release to the host, a lifted stop), and a list has to be written anew on each of them, can fail there and must then refuse, and goes stale. The list was built first, in commits that were not kept, and three review rounds each found a way without it. A rule that is part of the brief holds on every way, and the agent reads git status itself. Cost: abcd names no file and does not check that the agent looked, and a lane whose brief an earlier version wrote goes on without the rule until its next fix, sync or preflight brief. The landing still refuses while anything but the lane's own spec record is uncommitted.
