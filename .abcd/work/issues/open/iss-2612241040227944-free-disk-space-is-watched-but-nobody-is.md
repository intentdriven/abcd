---
schema_version: 1
id: "iss-2612241040227944"
slug: "free-disk-space-is-watched-but-nobody-is"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "retrospective of 24 December 2026 on dangerous events"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_disk.go"
remedy: "When the free space falls under a warning line, the load gate and the block abcd adds to a prompt name it once, with what wrote most in the last hour where abcd can tell, and again only after the space has been back above the line by a fifth. The line is 100 GB or a tenth of the disk, whichever is less, and the person moves it in their own settings. Test, failing first: a stand-in reader of free space that gives 120, 99, 98, 130 and 99 gives exactly two warnings."
---

Free disk space is watched, but nobody is told on the way down. The load gate knows two states, enough and below its floor (`internal/core/implement/load_disk.go`), and speaks when work already stops. Counted in a log of free space with one line every five minutes, from 6 November to 24 December 2026 on one computer: a warning at 100 GB, given again only after the free space had been back above 120 GB, would have come 15 times; in 8 of them the floor of 12 GB followed, 5.4 to 45.9 hours later, in the middle 10.3; in 7 nothing followed (without that margin: 19 warnings, 10 of them followed by nothing). Naming who writes, when the gate refuses, is iss-2612240840386061; this is about the hours before. Any project whose checks have a disk floor has the same.

## Note, 25 December 2026, twenty-third round

On 25 December free space fell by about 30 GB an hour in one afternoon. One account's Go build cache stood at 112 GB and grew by about 14 GB within an hour (reported). Nothing said that the floor for a full run was coming closer.

## Note, 25 December 2026, twenty-fourth round

Finding what was filling a shared disk took two accounts from 17:26 to 19:31 GMT, about ten messages, a watcher script and three wrong figures. Counting files by their changed date overstated the Go build cache, because Go renews that date on entries it only reads; counting by creation date gave figures that added up. What the warning names as written in the last hour should be counted by creation date, and should cover each account's build cache, worktrees and temporary files as far as the account reading them may see them.
