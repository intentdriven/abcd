---
id: dcn-2612161448085201
slug: the-plain-lists-ticks-pick-one-exactly
date: 2026-12-16
door: two-way
risk: low
reverse: "Give MultiSelect a read loop of its own again and drop the asked interface from loop.go"
files: ["internal/surface/cli/ask/loop.go", "internal/surface/cli/ask/list.go"]
on_auto: true
---
2026-12-16 — The plain lists (ticks, pick one, exactly one) and the numbered question list are held on the terminal by one loop, and the kinds no command puts on screen yet stay unexported in package ask until steps 10 and 12 of spc-2612160118357936 call them. Grounds: one loop gives every list the same hidden cursor, the same way out on ENTER, ESC, Ctrl-C, a signal and a panic, and the same repaint; a second loop had already drifted, with no repaint on a resize. An exported name with no caller is dead scaffolding.
