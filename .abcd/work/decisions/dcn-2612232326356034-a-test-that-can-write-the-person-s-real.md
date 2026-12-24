---
id: dcn-2612232326356034
slug: a-test-that-can-write-the-person-s-real
date: 2026-12-23
door: two-way
risk: low
reverse: "Repair it before the cut and resolve the record there."
on_auto: true
---
2026-12-23 — A test that can write the person's real git configuration (iss-2612232316506102) is carried past the cut after v0.19.1. It is graded major, because it destroyed a file outside the repository on 23 December. No released program is affected: it takes a new, unsafe test run in a source checkout, that test never reached the default branch, and in the released tree every caller sets the test's home first. The repair, tests with a home of their own and a check in the helper, changes test files in many packages and would restart every check of the cut.
