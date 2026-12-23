---
schema_version: 1
id: "iss-2612230245017161"
slug: "pausing-abcd-drain-drive-can-cost-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/proc.go"
remedy: "Count the time a launch spent stopped. Let procgroup note when SignalLed sent the stop and when it sent the continue. Where the timer in proc.go comes due, add any pause since the last check, one still open included, to the limit and wait on instead of ending the launch. The check belongs there because the timer is already due when the drive wakes, so a credit given after the continue comes too late. Move the end of the step's claim (RunnerClaim.Until, set in core/implement/loop/runner_pause.go) by the same pause: the claim is meant to outlast the launch, and once it has lapsed a second runner could start for the same role. Move only a claim that is still this launch's own, as releaseClaim checks it. A stopped drive cannot move anything, so in a long pause the claim lapses first and is moved after the continue. Say so in the code as a limit: claimDriverMade in control.go refuses another session's step for as long as the drive's process is alive, so a second runner could start only where the process table cannot be read. Test with a short limit: stop the group, wait past the limit, continue it, and the launch is not ended for its time. Read the end of the claim before and after, and require that it moved by the length of the pause: that the launch still holds its claim proves nothing, since the claim is set to twice the limit and five minutes."
---

Pausing abcd drain --drive can cost the stage in hand. The pause stops the stage's agent, but the stage's time limit goes on running: it is a timer in the drive's own process (core/runner/proc.go), credited only for waits at the load gate. When the pause is longer than the time the stage had left, the drive ends the agent as soon as it is continued and says it did not finish within the time allowed. The limit is 3 hours for an implementer and 1 hour for every other role, unless the person has set another. Time the computer spends asleep does not count on macOS. The pause was made to stop the agents in iss-2612080850202953, which did not mention the limit, and neither the paused screen nor commands/drain.md says that a stage can be lost.
