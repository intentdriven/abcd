---
id: dcn-2612191810035808
slug: until-the-matrix-tests-stop-resolving
date: 2026-12-19
on_auto: true
---
2026-12-19 — Until the matrix tests stop resolving the real opencode on PATH (iss-2612191810023194, beside iss-2612172205234690), this account's preflights run with every opencode folder off PATH, extending dcn-2612172205510227 and dcn-2612180722165227 to internal/core/matrix. Grounds: TestAResumeWhoseKeyWentRefusesBeforeItWritesAnything fails on this machine on main because the operator's own opencode answers it, passes with opencode off PATH, and CI installs none, so the failure says nothing about the branch under test. The same exclusion holds: a branch that changes internal/core/matrix, runner or experiment does not take the route. Reverse by running preflights on the plain PATH once the matrix tests are isolated. It widened dcn-2612181410356326, which covered one run, and keeps that decision's check: before the route is taken, the folder removed is confirmed to hold only opencode. It ended on 20 December, when pull request 2193 (matrixpath-1218) merged; any branch holding that merge runs its preflight on the plain PATH.
