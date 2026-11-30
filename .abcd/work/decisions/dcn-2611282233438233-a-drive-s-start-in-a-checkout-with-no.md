---
id: dcn-2611282233438233
slug: a-drive-s-start-in-a-checkout-with-no
date: 2026-11-28
---
2026-11-28 — A drive's start in a checkout with no hooks in its tree is not held back by an origin it cannot ask, though spc-2611251808377435 step 4 makes the start's ask wherever the repository has an origin and calls a lost network the start's wait: a network the outage has down, an ask or a fetch that fails for any reason, or a tip still not held after the fetch leaves the checkout as it stands, says why on one line, and the start goes on. Where the checkout has in-tree hooks, the ask and the fetch wait and refuse exactly as before. Grounds: before step 4 such a start asked origin nothing and started offline; there nothing needs the tip but the fast-forward, which the spec has a boundary skip on a lost network too, so a wait would hold a drive back for a convenience. A refusal of the drive's own comparison is still passed on. Reverse: in loop.askStartTip, drop the !hooked branches so every failure takes the hooked path, and give the hooked wording a form that names no hooks.
