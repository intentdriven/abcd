---
schema_version: 1
id: "iss-2612230016185294"
slug: "the-experiment-tests-can-lose-a-key"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens_test.go"
remedy: "In presses (experiment_screens_test.go), wait for the program itself to say that it has applied the key and waits again, through one test hook in the ask package like term.EnterReadyHook. Waiting for the screen to change does not work, because some keys draw nothing on purpose. Strip the hook's marker where the test checks that eight keys wrote nothing, and in experimentReplay. In the board test, wait with testtiming in place of the sleep. Prove it by stopping the child, typing an arrow and a space, and letting it go on."
---

The tests of abcd experiment's screens can lose a key on a busy machine. The helper types the next key once the screen has been quiet for 60 milliseconds, which does not show that the program has read the key before. If it has not, it reads both together and drops one, for example the space after an arrow, and the test then waits a minute and fails. No such failure was found in 75 CI runs or about twenty local ones, so this is a risk and not a known failure. A test of the drive's board has a weaker form of the same thing: it sleeps 0.2 seconds after ESC and expects the board to be there.
