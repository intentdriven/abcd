---
id: dcn-2612232058038291
slug: the-guard-s-refusal-of-a-generated
date: 2026-12-23
door: two-way
risk: low
reverse: "Build the repair before the cut."
on_auto: true
---
2026-12-23 — The guard's refusal of a generated `./configure` (iss-2612232058019949) is carried past the cut after v0.19.1, on the grounds of dcn-2612232037352931: it stands in the releases since at least v0.18.2, so this cut makes it no worse, and a refusal stops a command and lets none through. It is graded major, because it stops the first step of building such a project and the printed advice cannot be followed. Several causes stand in each script, some of them the same as in the build wrappers, so its repair comes after theirs, with a review of its own.
