---
schema_version: 1
id: "iss-2612231233339045"
slug: "after-the-computer-has-slept-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/runner_pause.go"
remedy: "Once a claim's time has passed, still hold it while the launch ledger has an entry written running, with a process id and start time, of a live process. Do not use judgeAgent as it stands: it also answers alive while the stepping process lives, which in a drive is the drive, so a claim whose release failed to save would never lapse. Put this in one helper, used by heldRole, releaseToHost, dispatchAwait, collectStanding and cannotMove. An unreadable ledger or process table keeps today's answer. Test, failing first: in internal/core/implement/loop, an await whose claim ended an hour ago and whose ledger entry names a live process starts no runner, and starts one once that process is gone."
---

After the computer has slept, abcd implement step can start a second paid agent in a lane whose first agent is still working, so two agents edit and commit in one worktree. The claim a step writes on a routed role ends at a clock time (dispatchAwait in runner_pause.go), while the agent's own time limit is a timer that stands still in sleep. Past that time heldRole and dispatchAwait treat the role as free without asking whether the agent lives, although the stop and the take-over do ask. It needs a role routed to a runner, a host session stepping the run (not the drive), and a step before the agent ends but after the claim has: with the default limits, over 6 hours 5 minutes from the start for an implementer, 2 hours 5 minutes for a reviewer. With the shipped 120-minute window, the first step after waking only closes the window; the next one starts the agent. A step killed outright whose agent lives on leads there too. Rare: read in the code, never seen, no test run. Older than the reviewed commits. iss-2612230245017161 is close by but does not cover this: it concerns a paused drive.
