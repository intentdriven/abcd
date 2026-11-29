---
id: dcn-2611291045344573
slug: an-ended-drain-whose-state-still-holds-a
date: 2026-11-29
---
2026-11-29 — An ended drain whose state still holds a skip list is one a drive kept that list for (drainGoesOn), with no new field in the drain's state: a --skip or --unskip from another terminal over such a state changes the list and begins no drain (keptSkipMove); any move that begins a drain over it takes the list; a drain that took it and ends in the same move keeps it, so a bare abcd drain in the wait does not undo it; the drive clears the list as it ends (clearKeptSkips). Grounds: an ended drain that is not a drive's always clears its list, so the list's presence is the mark, and marking it in a field would raise the drain state's schema version, which every earlier release refuses. A drive that crashes in a wait leaves the list, so the start that carries it on keeps the person's skips. Reverse by adding a kept mark to DrainState under a new schema version and reading that instead.
