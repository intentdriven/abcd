---
schema_version: 1
id: "iss-2612021201375528"
slug: "a-lane-s-fix-rounds-stop-at-three-by"
severity: "major"
category: "process"
source: "user-observation"
found_during: "the person's review of the autonomous run, 2 December"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/pace.go"
remedy: "Raise BundledFixRounds to 5, keeping pace.fix_rounds and --fix-rounds as the repository and run layers; at the cap, hand the lane back only when a review still reports a security finding or a major or critical one, and otherwise capture each remaining minor or nitpick finding as an open issue that names the lane's intent or issue and the reviewed head, then let the lane go on to preflight and landing; state both rules where a run starts and in the drain and build pages, with tests for each outcome at the cap."
resolution: "A lane now runs up to five fix rounds by default, and a security finding at any severity holds the lane rather than spending rounds on it."
impact: fix
resolved_by:
  commit: "6e8a929f15d61d374f2bf11e130a2cc128c3d438"
---

A lane's fix rounds stop at three by default and the lane is then handed back whatever the remaining findings are, so a lane whose reviews ask only small fixes is stranded as surely as one with an open security finding. In the autonomous run of 25 November to 2 December, three lanes were set aside on one small finding each after their third round and two later steps never opened. The product thinker ruled on 2 December that the default becomes five rounds, still settable per repository, and that what happens at the cap depends on what is left: a lane stops only while a security finding or a major or critical finding persists, and otherwise its remaining minor and nitpick findings are captured as open issues linked to the lane and the lane lands. This replaces the default of three ruled on 29 September (DR1, itd-50 Decision 6), and it applies to every lane of a run, whether abcd or a host session drives it.
