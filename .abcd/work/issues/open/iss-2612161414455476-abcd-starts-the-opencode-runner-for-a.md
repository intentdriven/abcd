---
schema_version: 1
id: "iss-2612161414455476"
slug: "abcd-starts-the-opencode-runner-for-a"
severity: "minor"
category: "security"
source: "agent-finding"
found_during: "itd-84 decomposition of the opencode route to Vertex, 16 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode.go"
remedy: "The opencode runner refuses, before opencode starts, a role that runs the shell or writes files on a lane's tree, and names the claude runner as the way on, with a test like TestAShellLaunchWithNoApproverIsNotStarted. It lifts the refusal for an opencode version once a committed probe log shows that the version meets adr-2612100728177286, and only for a launch set up as that log shows."
related_intents: [itd-2612161413391767]
---

abcd starts the opencode runner for a role that runs the shell without putting that role's shell commands or file writes to abcd's guard. The launch passes --pure, which loads no plugin (internal/core/runner/opencode.go:8-9, :94), and leaves permissions to the person's own opencode configuration but for the folder grant (opencode.go:20-27), while the claude runner hands every shell prompt of such a role to abcd guard approve (internal/core/runner/claude.go:13-28, :117). dcn-2610161624025493 left opencode unchanged for want of an approval callback, and adr-2612100728177286, accepted on 23 December 2026, says a runner gains shell or write grants in a lane only through a seam that fails closed. Under abcd-fixes-what-it-adds the gap is abcd's: abcd starts the agent with no one watching and hands it a lane's work, and the same role on the claude route meets the guard. It is graded minor: the route needs the person's own opt-in in their machine layer (runner.opencode and a role routed to it, rulings OC2 and RN2, invariant 33); the drive puts every role on the claude runner whatever is routed (Config.Walled, internal/core/runner/config.go:1190-1198); the command reference says the opencode runner works under its own permission configuration; and under adr-42 the guard is a mistake filter, not a boundary. What it costs is that a destructive mistake the guard would stop on the claude route can run on this one. The opencode route to Vertex (itd-2612161413391767), which would have closed it, is held (dcn-2612241135066951), so the fix no longer waits for that route.
