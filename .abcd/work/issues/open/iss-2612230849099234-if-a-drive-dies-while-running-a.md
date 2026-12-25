---
schema_version: 1
id: "iss-2612230849099234"
slug: "if-a-drive-dies-while-running-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightcheckout.go"
remedy: "Hold a file lock in each preflight folder, beside the checkout and not in it, for the checkout's life. Before making a new one, remove the preflight worktrees git lists for this repository whose folder has that lock file with its lock free, naming them; also do this clearing when a drive starts, not only before a preflight. Never walk the folder, which repositories share. A preflight folder without that lock file is left alone, since an older release or another program may have made it. Test: leave such a worktree with a free lock, run a preflight, and check it and its registration are gone; a folder with no lock file is still there afterwards. Remove only a folder that lies directly under `preflight-checkouts` in abcd's own home, has the `abcd-preflight-` name and is reached through no link, whatever path git lists. Take its lock before removing it and hold it until it is gone. A drive takes the lock before it registers the worktree. Test: a listed worktree anywhere else stays, even with such a lock file beside it."
---

If a drive dies while running a preflight, the full checkout it made under the abcd home folder stays there for good, and no abcd command removes it or says it may be removed; abcd sweep lists it only as a worktree outside the store. Each death adds one more. The only removal is a deferred call in the same process (preflightcheckout.go), each preflight makes a new randomly named folder, and sweep and worktree prune never touch a worktree outside the store. git's own prune does not help while the folder exists. It needs a crash, a power loss, a kill, or a second interrupt that runs out of time before the removal ends. The cost is disk space. It was read in the code and not tried. Related record: iss-2612222354166763.

Added 24 December 2026: Clear these folders also when a drive starts, before its first look at the free disk space: a drive that waits for space starts no preflight, so a clearing only before a new one would never run, and each folder holds a whole checkout. Leave a folder without a lock file alone: an earlier abcd may still use it.
