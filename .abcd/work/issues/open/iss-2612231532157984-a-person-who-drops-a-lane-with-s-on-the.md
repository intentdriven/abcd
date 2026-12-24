---
schema_version: 1
id: "iss-2612231532157984"
slug: "a-person-who-drops-a-lane-with-s-on-the"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "Add `LaneStop.pending(runID)`, which does not use up the ask. Read it on the ticker in `preflight()`, in the first case of the switch in `stepRefused`, and in `ownPreflight`'s failure branch (`preflightcheckout.go`), which would otherwise log that the preflight failed. Add `t.stopHolds()` to that branch too. Correct `commands/drain.md` and the drain brief: `s` ends a preflight and lets an agent's call finish. Test, seen failing first: a preflight stub that blocks until its context ends, and an ask during it; the context ends, no \"preflight failed\" line or refusal is recorded, the lane is passed over and the drive goes on."
---

A person who drops a lane with `s` on the drive's board while its preflight runs waits for the whole preflight before `abcd drain --drive` goes on. The ask is read only between a lane's steps (`driveLane`, `terminal.go`); `preflight()` watches the other two stops and never this one. In one drive log 79 min 22 s passed between the ask and the lane being passed over, after the preflight had passed. A later drive does not use that pass and runs the preflight again. Nothing would be lost by ending it: the head is committed and the checkout is a throwaway. The pass stays usable by hand, since its receipt is copied into the main checkout and the kept branch can be pushed with it. Seen once in 24 logs. Read in the code and that log; no test was run.

Added 24 December 2026: For the page: `s` does not shorten a wait on a provider's limit (`limited`, `terminal.go`) either, and that wait can last hours. The ask is taken when the wait ends, before the lane's next step. No agent starts meanwhile and the next lane would meet the same limit, so no code change is needed. Whoever does read `pending` in `sleep` must also return on it in `limited`, before the probe; otherwise the drive probes again and again without a pause.
