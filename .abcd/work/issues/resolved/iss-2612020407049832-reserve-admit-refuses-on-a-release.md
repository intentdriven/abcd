---
schema_version: 1
id: "iss-2612020407049832"
slug: "reserve-admit-refuses-on-a-release"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "release cut v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/withdrawpush.go"
remedy: "Have place() read only the run since the newest push that made the branch (Before is no commit), as unbroken() already treats a push that made the branch anew after a deletion, so pushes from before the deletion are never placed; test it with a push record holding a deleted earlier run."
resolution: "A push of an earlier run of the same tag, below the newest push that made the branch (sinceMade in internal/core/claim/withdrawpush.go), is passed over when its After is not held here, so the deleted branch's commits no longer leave the record unsettled; an earlier-run push that is held is still placed, and gaps are still judged over every run. TestAPushOfARunBeforeTheBranchWasMadeAgainIsNotPlaced, TestAnEarlierRunsHeldPushIsStillPlaced and TestAPushMissingFromAnEarlierRunSettlesNothing cover it."
impact: fix
---

reserve --admit refuses on a release reservation whose branch an earlier reservation of the same tag made and the sweep deleted: the forge's push record still lists that earlier run's pushes, and place() in withdrawpush.go walks every push, so a commit only the deleted branch carried is not held in the checkout and the admit says a push is not held here to place. Fetching those commits by their full names cleared it during the v0.18.0 cut.

## Grounds

- pursued: a release reserved again after the sweep deleted an earlier reservation branch re-arms on admit; a record whose newest run is broken, or that has no push that made the branch, still settles nothing
