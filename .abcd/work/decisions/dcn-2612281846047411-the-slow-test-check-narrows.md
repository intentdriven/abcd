---
id: dcn-2612281846047411
slug: the-slow-test-check-narrows
date: 2026-12-28
door: two-way
risk: low
reverse: "A decision that lets a person or a session re-arm an entry the comparison fails, or removal of the two comparison steps from .github/workflows/ci.yml with their tests."
files: [".github/workflows/ci.yml", "cmd/ci-race-times/main.go"]
rule_texts: [".github/workflows/ci.yml"]
rule_texts_edited: true
on_auto: true
---
2026-12-28 — The slow-test check narrows dcn-2611062201286033 in one point, ruled by the technical facilitator and recorded by the session that built the check. A person or a session does not re-arm a merge-queue entry that leaves the queue because the comparison of race-test times after a race step names a package: the slowing is repaired, or the package's line in .github/race-times.txt is raised in the same change with its reason. The same holds for a reference or a log the comparison cannot read, which names no package: it is repaired, not re-armed by hand. The rule binds people and sessions. The build loop and drain are not changed by it and still arm such an entry again, at most three times at one head, as itd-2611141610201875 says (decisions 1 and 7); the hand-back that follows advises a rerun, which iss-2612281905440621 records. Everything else of dcn-2611062201286033 stands: the job's limit still judges no speed, and an entry dropped with no failing test and no failure of this comparison is still re-armed until it lands. The comparison judges a whole passed race step only: a step that failed, was cancelled or was skipped is compared with nothing, and its own result stands. Grounds: such an entry has no failing test, yet its finding is about the tree, the runner's speed being divided out, so a re-run is expected to name the same package again and to spend another queue run for nothing; and a slowing that merges is met by every later run, as the one of 27 December 2026 was. Reverse by a decision that re-arms such entries, or by removing the two comparison steps.
