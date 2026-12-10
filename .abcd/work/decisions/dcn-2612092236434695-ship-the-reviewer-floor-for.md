---
id: dcn-2612092236434695
slug: ship-the-reviewer-floor-for
date: 2026-12-09
on_auto: true
---
2026-12-09 — Ship the reviewer floor for iss-2612092109501194 now, ahead of the model-map plan: the code-review fallback walk in otherClass never steps down to the small class unless the role's entry is itself small, so a collapsed class map or sibling diversity can no longer hand a code review to Haiku. The rest of spec spc-2612092144538198 step 1 (aliases, state version 34, the collapse line on drain and drive) stays with the plan, whose step 1 records this part as already shipped. Grounds: the person asked for an urgent fix; reviewers.go is now free of the other account's hold while state.go and drain_drive.go are not; the floor alone touches one function. Reverse by dropping the small-class skip in otherClass. Also deferred to the plan's step 1: the command page and the class-map line abcd build prints, which still describe the walk without the floor, and the hand-back home's wording; and state version 34, so until it lands a build without the floor refuses a run this build handed a reviewer out at top or research where the old walk gave small. <!-- record-lint: forward-looking -->
