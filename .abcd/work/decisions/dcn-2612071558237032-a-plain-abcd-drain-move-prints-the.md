---
id: dcn-2612071558237032
slug: a-plain-abcd-drain-move-prints-the
date: 2026-12-07
on_auto: true
---
2026-12-07 — A plain abcd drain move prints the approved summary, and its whole old text moves behind a new --full flag rather than behind --list or --show. Those two are the dry run's detail and write nothing, so giving them to the move would make a read-only flag start a move; --full makes the same move and prints the rule, order, cap, pace, every lane, hand-back and rule flag and the next step in words, as before. --full refuses --json, which already carries every field, and the dry run's flags. Grounds: nothing printed before is lost, and no flag changes whether a command writes. Reverse by a decision that moves the detail elsewhere.
