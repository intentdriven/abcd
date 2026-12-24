---
schema_version: 1
id: "iss-2612230849043494"
slug: "if-another-git-command-takes-the-index"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/checkoutff.go"
remedy: "When nothing was written, HEAD has not moved and git exited by itself naming the lock, decline as in progress and say another git holds the index. Test: take index.lock between the first reading and the merge and check the message."
---

If another git command takes the index lock just before a drive's fast-forward, the drive says its own merge stopped part-way and left the index locked, when the merge changed nothing and the lock belongs to the other command. After a failed merge, actCheckoutFF (checkoutff.go) treats any lock or marker present in its second reading as a merge that stopped part-way, even with no path written and HEAD unmoved. The error ends the drive, or refuses its start, where the same lock a moment earlier only passes over the fast-forward. The refusal asks the person to look at git status and settle it, which may lead them to remove a lock that a running commit holds. Git's own words about the lock follow in the message. The window is only between the drive's last reading and its merge, so it is rare. A test that put a lock in place between the two got this message.
