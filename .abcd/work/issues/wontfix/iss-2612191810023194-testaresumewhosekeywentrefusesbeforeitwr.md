---
schema_version: 1
id: "iss-2612191810023194"
slug: "testaresumewhosekeywentrefusesbeforeitwr"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "vulnhup-1219 preflight, 19 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/resume_key_test.go"
remedy: "Give the matrix tests the same PATH isolation the experiment tests got for iss-2612172205153891, and check every package that starts a cell for the same leak"
wontfix_reason: "Duplicate of iss-2612181328336209: the same opencode-on-PATH gap in the matrix tests, fixed by matrixpath-1218 (#2193), which drops every folder holding opencode from the matrix tests' PATH."
duplicates: [iss-2612181328336209]
---

TestAResumeWhoseKeyWentRefusesBeforeItWritesAnything in internal/core/matrix resolves the real opencode on the test's PATH, so on a machine with opencode installed the cell start asks it for the provider address, gets none, and PlanResume refuses: the test fails on this machine on main whatever branch runs it, passes with every opencode folder off PATH, and held vulnhup-1219's preflight on 19 Dec. It is the experiment tests' PATH leak (iss-2612172205153891, fixed for those) in a package the fix did not reach, and the refusal it hits is iss-2612172205234690.

## Grounds

- declined: Duplicate of iss-2612181328336209: the same opencode-on-PATH gap in the matrix tests, fixed by matrixpath-1218 (#2193), which drops every folder holding opencode from the matrix tests' PATH.
