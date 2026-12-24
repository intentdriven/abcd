---
schema_version: 1
id: "iss-2612231646149038"
slug: "a-person-who-stops-one-lane-of-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/lanestop.go"
remedy: "Print the stop record's `Released` clause in both lines; it is right for a release, a failure, another holder and a run that held nothing. In `haltOnSignal` keep the words \"halted, and what its lanes left is saved\" and add the clause after them; in `stopLane` it replaces \"its reservation released\". In `commands/drain.md`, add \"if origin takes the release\" to the two sentences that promise it. Test, seen failing first: with a refused release push, both lines hold \"could not push\" and neither says that the reservation was released."
---

A person who stops one lane of `abcd drain --drive` with `s` is told its reservation was released even when the release failed, and one who stops the whole drive is not told of the failure. Colleagues, and the person's other accounts, then get exit 3 from `abcd build` or `abcd reserve` until the lease lapses: up to two hours, or a day once the pull request was armed. `haltRun` records what became of the release, but `stopLane` and `haltOnSignal` print fixed words. Of five halts recorded in one checkout, two had a failed release, seen on whole-drive stops; the false line after `s` was read, not seen. `abcd implement resume` shows the truth, and the same copy can take the lane up again. No test was run.
