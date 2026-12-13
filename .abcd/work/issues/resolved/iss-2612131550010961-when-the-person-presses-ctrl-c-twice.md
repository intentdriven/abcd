---
schema_version: 1
id: "iss-2612131550010961"
slug: "when-the-person-presses-ctrl-c-twice"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "drain --drive stopped with Ctrl-C twice, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/remoteid.go"
remedy: "Treat a git child that died of the person's own interrupt, or any refusal raised after a stop was asked, as the stop itself: end with the stopped line alone and record the state as stopped by the person, never refused; and while a stop is pending, say the drive is finishing its current step, naming it, until it ends."
resolution: "A start the person stops ends stopped: a refusal once the stop was asked is the stop, and so is a git the start runs that died of an interrupt, a termination or a hang-up when, within two seconds, a stop is recorded or the drive's own signal handling received the signal, as where keys are read; a fast-forward left part-way stays refused; the stop notice names the step the drive finishes first"
impact: fix
resolved_by:
  commit: "658e487725513065dbce60f475666fdf7d80142c"
---

When the person presses Ctrl-C twice while abcd drain --drive is still starting, the second interrupt reaches the git ls-remote the drive runs to compare the checkout's hooks with origin, and the drive reads git's death as its own failure: after it has printed that it stopped and took nothing, it adds a refusal saying the drive cannot start because it could not ask origin for its default branch's tip (git ls-remote: signal: interrupt), with a remedy to settle what git reports, and the drive's state file records the end as refused, needing a look. Nothing was wrong with origin; the person stopped the drive. The first interrupt also says only that the drive is stopping, with nothing telling the person it is still finishing its current step.
