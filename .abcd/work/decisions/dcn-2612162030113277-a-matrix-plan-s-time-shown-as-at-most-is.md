---
id: dcn-2612162030113277
slug: a-matrix-plan-s-time-shown-as-at-most-is
date: 2026-12-16
on_auto: true
---
2026-12-16 — A matrix plan's time, shown as at most, is a ceiling over the launch's lanes: the larger of the local copies' minutes one after another and the remote copies' minutes shared over the concurrency plus the longest provider lane, never more than the remote copies one after another, with the reviewers' answers added after. The longest lane stands where the longest cell was proposed, because two cells on one provider never run beside each other, so a bound taken over cells can be passed. Grounds: the lanes in internal/core/matrix/lanes.go, and the reviewers being asked one at a time once every copy is made. Not covered: waits for an outage, and metered copies waiting on a nearly spent cap while they hold a place. To undo: take the longest cell again in planTime.
