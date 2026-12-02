---
schema_version: 1
id: "iss-2612022153543895"
slug: "a-bare-abcd-drain-prints-one-ledger-line"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain.go"
remedy: "while the bare drain reads its state, show one line with a moving indicator, such as 'Assessing the current state…' with a spinner, on a terminal only (a plain line once when output is not a terminal, nothing under --json); once the state is shown, say that the bare form starts nothing and name abcd drain --drive; then find and remove the thirty seconds of system time from the status path"
---

A bare abcd drain prints one ledger line and then nothing for about thirty seconds (8 s user, 23 s system on this machine, v0.18.0) before it shows the drain's state, so the person took it for a hang and stopped it with two Ctrl-C. The bare form only reports state and starts nothing, which the screen does not say either. The wait has no line saying what it is doing, and the time itself (mostly system time) suggests a walk or a repeated git read that a status view should not need.
