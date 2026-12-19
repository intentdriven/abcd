---
id: dcn-2612180911262643
slug: the-experiment-s-omlx-speed-reading
date: 2026-12-18
on_auto: true
---
2026-12-18 — The experiment's oMLX speed reading refines dcn-2612170856193255 on accuracy: oMLX rounds avg_generation_tps to one decimal, so the generation seconds recovered as tokens over that average carry an uncertainty of about tokens times 0.05 over the average squared, which late in a long uptime exceeds the window between two readings and would report the rounded lifetime average, or a wild figure when it ticks, rather than the speed now. abcd therefore carries each reading's seconds uncertainty and gives no figure until the window's seconds are at least ten times the two readings' uncertainty together, so a figure it gives is within about a tenth of the true speed; the earlier ruling's claim that a short window late in uptime is off by about a tenth is withdrawn. Grounds: the review of the change worked a case where a 12.5 second window at 40 tokens a second, after a million tokens at 50, read as 50. Reverse if oMLX publishes unrounded generation seconds, which would make the guard unnecessary.
