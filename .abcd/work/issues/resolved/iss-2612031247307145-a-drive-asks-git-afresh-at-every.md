---
schema_version: 1
id: "iss-2612031247307145"
slug: "a-drive-asks-git-afresh-at-every"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/gitenvs.go"
remedy: "List each environment's settings once a comparison, keep the answers that follow from them under the listing, the environment's variables and the git executable, reusing one only while all three are unchanged and confirmed by a second listing, batch the two layout reads into one rev-parse, and give the person's read-only asks no ssh command"
resolution: "A comparison now lists each environment's settings once and reuses the answers that follow from that listing, keyed on the listing, the environment's variables and the git executable; the two layout reads are one, and the person's read-only asks start no read of core.sshCommand"
impact: fix
---

A drive asks git afresh, at every comparison of what it holds, for answers that follow from the settings the same comparison lists: each environment's attributes files (git var GIT_ATTR_GLOBAL and GIT_ATTR_SYSTEM), the hooks directory (rev-parse --git-path hooks), whether git reads a worktree's own settings, each include's path, and the common git directory and sparse-checkout patterns file in two reads; every ask in the person's environment also reads core.sshCommand first. A comparison runs before every hooked or networked git of a step, so one step starts some eighteen git processes per comparison where four would answer. Lab lab-261203071958-f920124 measured the same old loop tests starting 68% more git processes since b30f2b62b and 1c66aa113 (13 Nov), mostly these reads.
