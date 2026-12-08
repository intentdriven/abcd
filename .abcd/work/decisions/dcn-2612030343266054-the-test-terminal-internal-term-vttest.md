---
id: dcn-2612030343266054
slug: the-test-terminal-internal-term-vttest
date: 2026-12-03
---
2026-12-03 — The test terminal internal/term/vttest keeps rows with a wrapped mark, as a terminal does, and reflows on a resize, keeping the cursor with its text and the foot of the text on the window's last row, taking rows back from the scrollback when the window grows; it takes only carriage return, line feed, cursor up, cursor position, delete lines, the cursor-position question and the painter's colour codes, and fails the test on erase below, erase line or any other escape. It measures runes by internal/textwidth, with options to draw as most terminals do, to keep rows on a resize, and to answer no question. Cost: its reflow is one model of several real ones. To reverse: a target terminal whose reflow the live writer must also survive, added as an option.
