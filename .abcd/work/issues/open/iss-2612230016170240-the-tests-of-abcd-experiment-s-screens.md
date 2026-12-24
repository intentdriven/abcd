---
schema_version: 1
id: "iss-2612230016170240"
slug: "the-tests-of-abcd-experiment-s-screens"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens_test.go"
remedy: "First split the tests that must run every time across processes (iss-2612230009226782), which saves an estimated 5 to 11 of those minutes and changes no test. Then make the 0.3 seconds settable and shorten it only in the experiment tests' own child process (main_test.go), not for the whole test program: drain_drive_launch_test.go types a key at half that time and would become unreliable. Keep one test that pins 0.3 seconds as the shipped value, and leave the ahoy connect child on it, so TestABurstOfEntersAnswersOneQuestion still tests the real length. This part is the only one that also helps CI. Do not shorten the Ctrl-Z watch or draw fewer screens: both would weaken what the tests catch, for seconds."
---

The tests of abcd experiment's screens account for at least half of about 14 minutes that every full make preflight gained on 18 December 2026. They were merged that day. By the preflight logs of one machine, the cli package's tests that must run every time took about 10 minutes before it (9.8 to 10.7 in 19 runs from 16 December) and about 24 after it (23 to 25 in 12 runs up to 21 December). Each session starts the test program again on a terminal of its own and walks about nine questions, and at every question it waits out the real 0.3 seconds that guard against an early ENTER. That wait alone is an estimated 2 to 2.5 minutes, from counting 400 to 540 questions in the code; it was not timed. How the rest divides among starting the program, building the test repository and the run itself has not been measured. All of these tests run one after another, and in the one run tried, without the race detector on a busy machine, 39 of the 59 had finished when a lane's limit of 7 minutes was up. The time is the same time that iss-2612230009226782 describes from the runner's side, so the two savings do not add up.

Added 24 December 2026: Skip the first step: the split across test processes is built (iss-2612230009226782). Left is the settable 0.3 seconds, shortened only in the experiment tests' own child process, with one test that pins the value that ships.
