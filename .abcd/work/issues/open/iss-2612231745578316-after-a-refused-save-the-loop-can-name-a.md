---
schema_version: 1
id: "iss-2612231745578316"
slug: "after-a-refused-save-the-loop-can-name-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "building the second look before a save-aside's reset, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/stop.go"
remedy: "In saveLaneForStop, report the refusal's reason without its remedy and say that the stop's next check tries again. In resume.go, keep the lanes that were not restarted apart from those whose work was not read or saved, and for the first name implement step --restart <lane>, not a second take-over. Test: a stop and a take-over that each meet a refused save; the command each names, run next, is accepted."
---

After a refused save the loop can name a next command that does not work. A stop repeats the refusal it met, remedy included, and that remedy is to run implement step --restart for the lane, which a stopped run refuses; the stop's next check saves the lane by itself, so nothing needs to be run. A take-over that could not restart a lane closes with the advice to take the run over again, but by then the driver has changed hands while the lost agent's await carries no mark, so the second take-over can answer that the agent may still be in its call and name implement step --restart instead. The lane's own refusal, earlier in the same text, already names that command. No work is lost in either case; the person needs one more step to find the right command. The stop was read in the code (restart asks stopCheck first); the take-over was read in the code and not run.
