---
schema_version: 1
id: "iss-2612301606351093"
slug: "an-implement-step-refused-because-the"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "keeping a lane's reservation through a wait for Codex"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/loop.go"
remedy: "Renew what is due before the pause refusal, or tell no time further off than the lease allows; a test sets a three-hour pause, follows the times and sees the hold kept."
---

An implement step refused because the run's pace pause is still on renews no reservation, and the time it prints is the end of the pause. A session that waits as told through a pause of more than about an hour, half the default lease, can find its reservation lapsed. The default pause is zero, so this takes a pause the person set, and it is older than the hand-over of a review to Codex.
