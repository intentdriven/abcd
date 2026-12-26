---
id: dcn-2612261013016253
slug: a-fault-and-a-wait-get-different-colours
date: 2026-12-26
door: two-way
risk: low
reverse: "Give both states one colour again on each surface that has taken up the split; the commands need no change back, since none is made now."
on_auto: true
---
2026-12-26 — A fault and a wait get different colours on every abcd surface, by a choice of the product thinker. The starting point put to them was one state label, blocked, standing for both, painted yellow in command output and red elsewhere. From now on the two are told apart. Something broken that has to be repaired, an absent tool for example, is shown in red with a cross. Something that is only queueing, such as an idea that cannot be built for now, is shown in yellow. Holding on to a single colour for the two was weighed and turned down. No command changes yet: command output in this tree still draws the cross of its blocked mark in yellow (MarkNegative in internal/surface/cli/summary/summary.go, through the negative role of internal/term/palette.go) and keeps the red cross for what a gate refuses (MarkDanger).
