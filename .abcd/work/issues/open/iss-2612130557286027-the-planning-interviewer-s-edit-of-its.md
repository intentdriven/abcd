---
schema_version: 1
id: "iss-2612130557286027"
slug: "the-planning-interviewer-s-edit-of-its"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "recwriters-1211 full-head ruthless review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_occupancy.go"
remedy: "Extend TestGuardHookLetsThePlanningInterviewerEditItsOwnRecord with a second live occupancy marker, and exempt the interviewer's own record from the shared-checkout count too."
---

The planning interviewer's edit of its own intent record may still meet the shared-checkout denial when the person has one live host session in that checkout, since the guard hook's two-session count does not exempt the interviewer's own record. Unconfirmed; found by the recwriters-1211 full-head ruthless review.
