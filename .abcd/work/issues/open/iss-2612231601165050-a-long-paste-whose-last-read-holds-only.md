---
schema_version: 1
id: "iss-2612231601165050"
slug: "a-long-paste-whose-last-read-holds-only"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask/loop.go"
remedy: "In package `ask`, remember when the last read that held a key press came, and let `answering` not count a `y` that comes within `drivekeys.EscWait` (50 ms) of it at a one-key question; drop it with the note already there. Hold back the `y` alone: ESC, Ctrl-C and a no act as now. The fix sits in the shared package, so it covers every question that uses it. Test: at an experiment's plan, write 256 letters and a `y` in one go; the question still waits and says the keys were not used, and a `y` typed 100 ms later agrees. Watch it fail first."
---

A long paste whose last read holds only a `y` counts as a yes at the two questions `Start the experiment?` and `Resume the experiment?` of `abcd experiment`, and a yes there begins paid tries. abcd's own rule is that pasted keys answer no approval. In `internal/surface/cli/ask`, `loop.run` reads 256 bytes at a time and `answering` judges each read alone, without looking at the read before. So 256 letters and then a `y` arrive as one read that is dropped and one with a lone `y`, which `PutPlan` takes as the answer. It needs a paste longer than one read, ending in `y` with no line end after it, split at just that byte while the question stands, so it should be very rare. Found by reading; it has not been seen to happen and no test ran.
