---
schema_version: 1
id: "iss-2612231314299814"
slug: "after-a-power-cut-a-reboot-or-a-hard"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "In `takeUp`, where there is no stop's mark, the run was not let go and an await's claim end is still ahead, ask the launch ledger (`agentProcs.judge`). Only when it answers `AgentLost` from a ledger entry, take the run over as `takeOver` does. Alive, unknown, an unreadable process table or no entry keeps today's wait. Never decide from the clock or fall back to `agentState`: that could start a second agent. Put this in one helper, shared with `settleStop` and with the fix of iss-2612231233339045, so that they cannot disagree. This also answers iss-2611060835384163. Test: a claim five hours ahead whose ledger process has gone: the role starts again at the drive's first step and the uncommitted file is saved aside. Beside it: the same claim with a live ledger process starts nothing."
---

After a power cut, a reboot or a hard kill in the middle of an agent's run, the next `abcd drain --drive` starts no agent on that lane until the dead agent's claim runs out. The claim lasts 6 hours 5 minutes from an implementer's start, and 2 hours 5 minutes for the other roles. With one lane at a time, the default, the whole drive stands still. The claim end is set in `internal/core/implement/loop/runner_pause.go`. `takeUp` in `terminal.go` takes such a run over only where a stop's mark stands on it or a drive let it go, and a crash leaves neither. The launch ledger can already show that the agent is gone (`judgeAgent` in `resume.go`), but the drive does not ask it. Ending the drive and running `abcd implement resume --take <run>` frees the lane. It needs a crash, so it is rare; time is lost, not work. Related: iss-2611060835384163, iss-2612231233339045. Older than the commits of 7 to 20 December; out since v0.16.2. Read in the code; no test was run.

Added 24 December 2026, from a comparison of all the open records with each other: The shared helper must not give only one answer: judge also says alive while the stepping process runs, which iss-2612231233339045 must not use. Report two facts: whether the agent's own process is alive, gone or unknown, and whether the stepping process runs. The lapsed-claim check uses the first alone. The take-over needs both gone. Test both callers with a dead agent and a live stepping process.
