---
schema_version: 1
id: "iss-2612112016080589"
slug: "a-drain-bundle-s-plain-release-of-its"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of drain-bundle step 5 fix round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reservation.go"
remedy: "Fence all four unfenced plain releases (releaseMembersHandedBack, the take-up retry in stoppedTakeUp, releaseIssueOnHandBack and releaseHandedBack): route the three whose holds the run has logged through releaseOwn, whose provablyOwn check proves the claim's commit against the run's logged acts, and for the take-up retry, whose holds are not logged yet, keep the commit the reserve returned in memory on the reserved result and release with releaseReservationAt on that tip; no new persisted state field is needed."
---

A drain bundle's plain release of its handed-back issues fences on the person and the copy but not on the run that took the hold. releaseMembersHandedBack, and the take-up retry added in step 5 of spc-2611201455051897, call releaseReservation with no tip, so a hold this same copy has since taken for another run or session in this checkout could be released. releaseOwn avoids this with its provablyOwn check, which these paths skip. Raised by the second reviewer of 1da0bc28c.
