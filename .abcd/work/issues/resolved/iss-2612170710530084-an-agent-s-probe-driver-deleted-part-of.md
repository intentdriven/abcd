---
schema_version: 1
id: "iss-2612170710530084"
slug: "an-agent-s-probe-driver-deleted-part-of"
severity: "major"
category: "process"
source: "user-observation"
found_during: "procsub-1217 round 4 review"
origin: researcher-authored
production_mode: hand-written
found_at: "agent probe drivers run outside any sandbox"
remedy: "Give agents a probe runner that runs each line under sandbox-exec with a profile denying every file write outside one scratch directory, refuses a line holding a delete, and is the only route a brief names for shell probes; until it exists, briefs require that sandbox by hand (decision of 17 Dec)."
deferred_after: v0.19.1
deferral_reason: "Still true: abcd ships no probe runner that enforces a write-denying sandbox itself. It can wait one release: every agent definition abcd ships that can run a shell now carries the rule that a real shell runs a probe only inside such a sandbox, a test holds it there, the ruling of 17 December asks the same of every brief abcd's sessions write, and no further incident of the kind is on record since. A verb that runs probes for agents is a feature to be planned, not a repair for this release; the wait is for that feature to be planned."
resolution: "A new sub-verb of the guard, probe, is the one way an agent tries shell lines: every line is judged before any runs, a line holding a delete refuses the whole run, and each line runs under a macOS sandbox that reads the system's own programs, libraries and settings, the null, zero and random devices, the line's own open files and one new folder, writes that folder and the null device, and has no network. Where the sandbox cannot be proven first, Linux included, nothing runs. The probe rule in the agents' definitions names it instead of a sandbox built by hand."
impact: additive
---

An agent's probe driver deleted part of the person's home folder: a review agent fed each line of a probe file to bash and zsh through a Python driver, one line carried a real delete of the home folder in place of a harmless payload, and bash ran it twice at 07:05 on 17 Dec, removing ~/.config, most of ~/go and the top of ~/Music before a five-second timeout stopped it. The shell guard judges only the command the agent types, so a script that feeds lines to a shell runs anything they hold unread, and nothing confines an agent's shell writes to its scratch directory.

## Deferral 2026-12-23

Deferred past v0.19.1: Still true: abcd ships no probe runner that enforces a write-denying sandbox itself. It can wait one release: every agent definition abcd ships that can run a shell now carries the rule that a real shell runs a probe only inside such a sandbox, a test holds it there, the ruling of 17 December asks the same of every brief abcd's sessions write, and no further incident of the kind is on record since. A verb that runs probes for agents is a feature to be planned, not a repair for this release; the wait is for that feature to be planned.

Added 24 December 2026: the deferral above says that no further incident of the kind is on record. There is one now: on 23 December a test, not a probe, replaced a settings file in the home folder of the account that ran it (iss-2612232316506102). A sandbox that denies writes to the home folder would have stopped both.
