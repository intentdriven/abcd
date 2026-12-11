---
schema_version: 1
id: "iss-2612111459412366"
slug: "at-the-end-of-a-drive-the-automatic"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
remedy: "End a drive with one summary line of the sweep's counts and the command that lists the rows, and give the sweep's process and worktree reads a timeout that scales with load, or skip the sweep and say so when the machine is too busy"
---

At the end of a drive, the automatic sweep printed a single line of several thousand characters, holding five kept rows and a count of 230 more. Under load, its lsof checks and git worktree list timed out, so it could prove nothing and kept everything.
