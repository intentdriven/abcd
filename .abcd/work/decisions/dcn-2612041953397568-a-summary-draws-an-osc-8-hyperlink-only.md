---
id: dcn-2612041953397568
slug: a-summary-draws-an-osc-8-hyperlink-only
date: 2026-12-04
---
2026-12-04 — A summary draws an OSC 8 hyperlink only when stdout is a terminal and its colour mode is not mono, so TERM=dumb, NO_COLOR and --no-color get the words with the URL whole on the grey line beneath, as a pipe does. Grounds: the ruthless review of cliout-1204 at aad2f49 found that links followed the terminal check alone, so those three modes still wrote OSC 8 escapes to a reader who asked for plain text. To reverse: set the frame's Links from the terminal check alone in summary_frame.go's frameOf.
