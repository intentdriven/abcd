---
schema_version: 1
id: "iss-2612231856273792"
slug: "other-copies-can-be-turned-away-from"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/agents_held.go"
remedy: "Give the watch a time limit (12 hours, with a flag) and a closing line: nothing was held, start it again. Leave the gate's wait alone: its receipt serves the next session. Stop only the renewal of reservations once the host process noted at the start is gone; with none noted, or the hang-up ignored, change nothing. A look at the parent process does not work: the direct parent is `go run` or a shell, which lives on, so it never changes. Tests, failing first: the watch ends at its limit, not before; once the noted process is gone, no renewal follows. With none noted, renewals go on."
---

Other copies can be turned away from records for hours after a session's host is killed: a queued `abcd implement load --wait` left behind waits on, and renews the reservations this copy pushed, the dead session's among them. A left `abcd agents held --watch` has no time limit and, unless a call was left unanswered, reads on for good. Neither loop asks whether its session lives; only the wait ends by itself, after six hours by default and twelve from `make preflight`. It needs a host that was killed; one ending normally is expected to stop its background commands (not tested). Read in the code; no test was run. Neighbours: iss-2612230848546567, iss-2612231758299622, iss-2611022247128872.

Added 24 December 2026, from a comparison of all the open records with each other: Do not end the watch with a bare `nothing was held`: a transcript that could not be read may hide a waiting call (iss-2612231758299622). Print the ordinary report of the last scan, which says how many transcripts were read and names those that were not, then say to start the watch again. Neither record has to be built first. Test that at the time limit an unreadable transcript is named.
