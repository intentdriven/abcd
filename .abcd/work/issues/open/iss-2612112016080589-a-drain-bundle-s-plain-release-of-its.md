---
schema_version: 1
id: "iss-2612112016080589"
slug: "a-drain-bundle-s-plain-release-of-its"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of drain-bundle step 5 fix round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reservation.go"
remedy: "Carry the commit of each hold the run took (on the run's reservation line and on a carried take-up hold) and fence the plain release on it, as releaseOwn's provablyOwn check does, so only a hold this run still provably owns is released."
---

A drain bundle's plain release of its handed-back issues fences on the person and the copy but not on the run that took the hold. releaseMembersHandedBack, and the take-up retry added in step 5 of spc-2611201455051897, call releaseReservation with no tip, so a hold this same copy has since taken for another run or session in this checkout could be released. releaseOwn avoids this with its provablyOwn check, which these paths skip. Raised by the second reviewer of 1da0bc28c.
