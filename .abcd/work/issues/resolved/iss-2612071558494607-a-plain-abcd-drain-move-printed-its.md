---
schema_version: 1
id: "iss-2612071558494607"
slug: "a-plain-abcd-drain-move-printed-its"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain.go"
remedy: "Draw the move through the summary renderer: the move made beside the title, the warning as one short line with its command, what the move did, pull requests and hand-backs so far with the hand-backs in a tree by the command that clears them, and one Run line; keep the whole text behind a --full flag and --json unchanged."
resolution: "The move now draws the approved summary (drainMoveSummary); --full keeps the whole text and the off-profile line in full on stderr, and --json is unchanged."
impact: fix
---

A plain abcd drain move printed its whole state in prose: a long off-profile WARNING paragraph, rule, order, cap, pace and lanes lines, one row for every lane the drain ever opened, every hand-back and every flag the rule raised as a paragraph, the hand-backs per pull request and a next paragraph, while the dry run had moved to the approved summary style on 4 Dec.
