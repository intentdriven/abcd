---
schema_version: 1
id: "iss-2612251139272217"
slug: "when-a-line-has-more-readings-than-the"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "friction round 21 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/carried.go"
remedy: "Have the signal carriedUnreadSignal builds name, where the budget ran out, the variable or loop variable holding the most values on that command (the name alone, cleaned, never a value), and keep its two bounds in the text. Test, failing first: a line with one variable of many values and a loop over many values are each refused with that name in the reason."
---

When a line has more readings than the guard reads, the refusal (command-too-long) does not say which variable or loop made them. It names the two bounds and tells the caller to run the commands one at a time, so the caller has to guess which value to spell out. Seen on an ordinary line that closes several pull requests with each path held in one variable, and on a loop over five pull requests. Neighbours: iss-2612130556518225 and iss-2612231632059983 are lines that should not reach the bound at all; this is about what the refusal says when a line does.
