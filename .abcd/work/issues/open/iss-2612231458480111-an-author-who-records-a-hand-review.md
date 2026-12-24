---
schema_version: 1
id: "iss-2612231458480111"
slug: "an-author-who-records-a-hand-review"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/store.go"
remedy: "In `pick`, for the hand route, when the newest sheet of the branch has ended but holds a round at the write's head with one of its return digests, write to that sheet; match head and digest together. Otherwise open a new sheet, as now. Send a `--builder` given on such a re-recording to the same sheet, by its id, not through a second `pick`, which finds it ended. Leave the loop route and the closing tests as they are. Test in `store_test.go`: write a hand round with one finding, let `Reached` answer true, write the same return again with a disposition: same sheet, `Opened` false, finding filed. A write at a new head still opens a new sheet."
---

An author who records a hand review again after the change has merged, to declare what became of a finding, gets a second sheet. The disposition goes there, the first sheet still reads unknown, and the command exits 0. `pick` treats a sheet whose last head the default branch reaches as ended (`Store.closed`) and opens a new one before `resolveHand` looks for the return, although spc-2612181856357566 says a digest already held at that head is a re-recording, never a new round. A third recording opens a third sheet. The planned reader would give the landing the newer sheet with one round, but no command reads sheets yet. It needs a merge commit, since a squash or rebase leaves the head unreached, and the local branch still present. It has not been seen: no branch among one computer's 31 sheets has two. Read in the code; no test was run. Nothing is deleted, and `--record-round` does name the new sheet.
