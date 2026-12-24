---
schema_version: 1
id: "iss-2612231432434120"
slug: "a-person-waits-in-abcd-status-and-abcd"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/copykey.go"
remedy: "In `siblingCopies` and `siblingRoots`, read each worktree's key with the guarded read alone, and run the tracked check only where it matches a wanted key. Keep that unchecked read unexported. This also covers `renewsForSibling` (`remote.go`). Must stay: proof that every used key was not committed, both names when two worktrees share a key, and shortest names judged against all worktrees. Then let the heartbeat's loop read the worktrees once; an actual renewal still reads afresh. Test, seen to fail first: many keyed worktrees and several sibling reservations, lapsed and due for renewal; count git calls, which must follow matching keys, not worktrees. A committed key still names no worktree."
---

A person waits in `abcd status` and `abcd peers`, and far longer in `abcd implement heartbeat`, while abcd finds which worktree their reservations came from. It runs one `git ls-files` in every worktree with a copy key, to prove the key was not committed, although only keys on listed reservations matter. Status and peers do this in `siblingCopies` (`view.go`) when any of the person's reservations, released included, was made elsewhere. The heartbeat does it twice (`siblingRoots` and `siblingCopy`, from `renewheld.go`) for each live or lapsed one from another worktree, holding the renewal lock. Here 138 worktrees hold a key. Status or peers lose an estimated 1.5 to 4 s, not profiled. One heartbeat with 19 such reservations would start about 5,200 processes, calculated at 50 s to 2 min 20 s; one real call was found in 20 days. Ordinary projects hardly notice: ten worktrees cost well under a second, and with up to about 16 keyed ones later readings reuse kept listings. Related: iss-2612230853248952.
