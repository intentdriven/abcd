---
schema_version: 1
id: "iss-2612231900360283"
slug: "the-fail-closed-runner-guard-rule-has-no"
severity: "minor"
category: "documentation"
source: "agent-finding"
found_during: "accepting three ADRs, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/02-constraints/03-invariants.md"
remedy: "Add this invariant to 03-invariants.md under the next free invariant number: restate points 1 to 6 of adr-2612100728177286 in must form, say that nothing in the binary enforces the whole of it until itd-2612100728152309 ships, state the gaps listed in the body, name TestAShellLaunchWithNoApproverIsNotStarted (internal/core/runner/approve_test.go) as the test that pins the claude runner's shell half, link the ADR, and in the same change strike the third open question of itd-2612100728152309, which this answers."
---

The brief has no invariant for adr-2612100728177286, which is accepted since 2026-12-23: its consequences say an invariant for the rule that every runner abcd starts meets a fail-closed guard, or gets no write access to a lane, is owed when the person accepts it, and 03-invariants.md states the rules of the two ADRs accepted beside it (30 and 33) but not this one.

The invariant must state these gaps and limits, so that nobody reads it as already met:

- The claude runner puts a shell role's permission prompts to abcd's guard, but its file tools answer to no approver, and no live probe per harness version is committed for either (points 1 and 3).
- The opencode runner starts a role that runs the shell without putting its commands or file writes to the guard (iss-2612161414455476).
- Sub-agents a host session dispatches are outside the rule (point 6).
- The person's own session, one they start and sit at, `abcd start` included, is no runner in the ADR's sense, which is a harness started headless in a lane's tree; so point 5, never skipping permissions, does not reach the permission mode they choose there.
