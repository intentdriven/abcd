---
id: dcn-2612232218300088
slug: the-paid-lane-that-cannot-land-in-a
date: 2026-12-23
door: two-way
risk: low
reverse: "Build the warning before the cut."
on_auto: true
---
2026-12-23 — The paid lane that cannot land in a project without a preflight that writes abcd's receipt (iss-2612232218277597) is carried past the cut after v0.19.1. It stands in the releases since v0.12.0, its paid fix rounds since v0.18.3, so this cut makes it no worse; it was confirmed only while the cut was being tested. It is graded major, because a person pays for up to six agent runs that cannot help by following what abcd prints. The finished work stays on the lane's branch. The repair is the first of the next release: a warning at the start of a build and of a drain that an agent runs, and no fix round for a missing target. A warning and not a refusal, since a build may be the one that adds the target; dcn-2612231240371273 keeps its refusal for the drive alone. Whether a repository may name its own check command is a question for a later decision.
