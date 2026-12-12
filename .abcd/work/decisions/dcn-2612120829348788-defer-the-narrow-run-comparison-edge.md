---
id: dcn-2612120829348788
slug: defer-the-narrow-run-comparison-edge
date: 2026-12-12
on_auto: true
---
2026-12-12 — Defer the narrow-run comparison edge found by the autoscope-1211 security review: load_narrow.go compares a run's narrow value against the default reckoned from the Go runtime's processor count, while the load look reckons it from the online cores it reads, so with no person value set and fewer online cores than that count, a run value between the two defaults could apply above the default the look would use. Grounds: the reviewer found no configuration on macOS where the two counts differ that way, abcd has no Windows target, the gap is between two defaults the machine reckons and they agree wherever online cores equal the runtime's count, and making the look carry the person's narrow value is a larger change than the cut allows. Reverse by passing the online core count, or the person's narrow value, into the run-limit comparison so both sides use one default.
