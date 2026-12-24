---
schema_version: 1
id: "iss-2612231601176259"
slug: "a-person-running-abcd-experiment-whose"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/resume.go"
remedy: "First, words only: where tries did not start, the resume refusal says `the run <id> has ended; N of M tries did not run, and a resume does not make them again; to make them, run abcd experiment and repeat it, with those models among the builders`; the end screen and `commands/experiment.md` say it too. Test, failing first: after a 402, the refusal names that number and the repeat. Second, only with a decision that amends dcn-2612161359197988 and says why a provider with a key differs from dcn-2612170943170660: leave such tries without a record so a resume makes them; stop the cell, not the provider; draw no review of the task while one waits, as it is drawn once."
---

A person running `abcd experiment` whose provider goes down, runs out of credit or refuses the key loses that provider's further tries for the run: abcd uses each up as not started. `abcd experiment resume` does not make them again, and once nothing else is left it says the run is finished. The person is told neither that a resume cannot make them nor what does. In `internal/core/matrix`, `runCopy` gives `not_started` at once for a 401, 402 or 403 and after three tries for an outage, the lane takes the next try, and `readProgress` counts any try with a trial record as done. Finished tries are kept, the end screen shows Failed with how many did not run and why, and other providers go on. Recording such a try is chosen (dcn-2612161359197988). Read in the code, not seen, and no test ran. The command is in no release yet.

Added 24 December 2026: A provider that throttles uses tries up in the same way. The `claude` harness differs: a rate limit it names is the run's error (`runCopy`), so every lane stops, the local one too, and a resume makes the rest, if the cap allows (iss-2612222356223782). Read in the code, not seen. The decision for the second step should give one rule for both.
