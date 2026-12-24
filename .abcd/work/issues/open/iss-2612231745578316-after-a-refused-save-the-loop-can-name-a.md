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
remedy: "In saveLaneForStop, report the refusal's reason without its remedy and say that the stop's next check tries again. In resume.go, record on the lost implementer's await that its agent was judged lost, with a mark the state already has, so that a second take-over restarts the lane or is refused again, and never names a step while that work is unsaved. Test: a stop and a take-over that each meet a refused save; the command each names, run next, is accepted, and a second take-over of the same session does not succeed with the lane unrestarted."
---

After a refused save the loop can name a next command that does not work. A stop repeats the refusal it met, remedy included, and that remedy is to run implement step --restart for the lane, which a stopped run refuses; the stop's next check saves the lane by itself, so nothing needs to be run. A take-over that could not restart a lane closes with the advice to take the run over again, but by then the driver has changed hands while the lost agent's await carries no mark. The second take-over therefore succeeds and restarts nothing: it lists the agent as one that may still be in its call, to be restarted with implement step --restart once it is known to be gone, and names an ordinary step as the next move, although the gone agent's uncommitted files are still in the worktree and saved nowhere. The take-over's own rule is that it never steps over such work. The lane's own refusal in the first take-over already names the right command. Neither case deletes work. The stop was read in the code (restart asks stopCheck first); the take-over was run on 3ebff5a970, the same session taking over twice, with a patch check made to fail.
