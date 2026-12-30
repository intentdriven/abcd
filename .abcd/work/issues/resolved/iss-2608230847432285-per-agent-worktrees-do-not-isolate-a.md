---
schema_version: 1
id: "iss-2608230847432285"
slug: "per-agent-worktrees-do-not-isolate-a"
severity: "major"
category: "process"
source: "user-observation"
found_during: "concurrent-session-coordination-2026-08-23"
found_at: "AGENTS.md"
related_issues: ["iss-213"]
related_intents: [itd-148]
deferred_after: v0.19.1
deferral_reason: "Still true in part: a record written through abcd's verbs or the host's file tools is now refused to an agent in a main checkout, so it no longer lands there unnoticed after the working folder reverts. A shell command run from the reverted folder still writes or commits there with nothing said. It can wait one release: naming the worktree in each command, by absolute path or git -C, is the standing practice. It waits on itd-148 (spc-42) being delivered."
resolution: "A shell command or a host file tool call that changes the main checkout of a repository abcd manages is now refused for every agent and sub-agent, so an agent whose shell folder jumped back there is stopped at the first command or file edit that would write a tracked file, commit or switch the branch, and is told to check where it stands (itd-148). abcd's record writers already refused it a record there. Not refused: a new or untracked file there, a program that writes files its command line does not name, and a command whose folder the line does not fix."
impact: fix
---

Per-agent worktrees do not isolate a session whose shell cwd reverts to the shared checkout, so the mitigation iss-213 recommended has a hole. This refines iss-213, which recorded several agents sharing one git worktree silently invalidating a verification result, and whose recommended direction was to give each agent its own worktree so the whole class disappears. That direction is now in force via the AGENTS.md Concurrent sessions section, and on 2026-08-23 three concurrent sessions demonstrated it does not hold. A session's shell cwd can be silently reset from its worktree back to the primary working directory, and the notice arrives on the tool result AFTER the command that caused it, so the contamination lands on the NEXT command. It fails toward the shared tree, which is the wrong direction: two sessions wrote into the main checkout while believing they were in their own worktree. One appended to two Go test files, the other filed a capture and edited three record files, and both discovered it only when a third session read git status in the main checkout and asked who owned the diffs. Nobody lost work, because the convention that a diff you did not make is a peer's work held and the owners were asked rather than the files committed. The isolation property did not hold; the coordination convention compensated for it. Two details generalise beyond this instance. First, the failure is silent in BOTH directions: nothing warns the writer, and nothing would have warned a committer using git add -A, because the misplaced files are indistinguishable from that session's own in git status. What stood between this and a bad commit was one session committing with explicit paths and another happening to run git status for an unrelated reason. Detection was not mechanical in any of the three cases. Second, this is the write-side twin of iss-213 rather than a restatement of it: iss-213's dangerous member was a verification result that described no tree in particular, on the read side, while this is work landing in a tree whose HEAD another session is preparing to move. Same root cause, that the checkout is the unit of isolation and nothing enforces which checkout a session is in, on opposite sides of the read/write boundary. The mechanical mitigation is to address the tree explicitly on every git invocation, git -C <abs-path>, and to use absolute paths for file writes, rather than relying on a persisted cd: a cd is a session-global mutation with no scope and no expiry, which is the wrong shape for the mechanism that is supposed to provide isolation. AGENTS.md states that the checkout is the unit of isolation without saying what makes a session stay in its checkout, and that gap is what let three sessions make the same mistake in one day. Decide the routing: an AGENTS.md line under Concurrent sessions is the cheapest rung and matches how the sequential-id caveat was handled, while the durable form is whatever makes a session's tree unambiguous rather than remembered.

## Deferral 2026-09-29

Deferred past v0.11.1: Carried by the planned itd-148, rewritten on 2026-09-29 to the product thinker's rulings: worktrees live in the store under the home folder, the store draft itd-2609091014076309 owns adding, listing and clearing them away, and a session that declares itself the coordinator is exempt from the block on writes in the primary checkout. itd-148 is blocked on that draft. Owed: the store draft's planning interview with the product thinker, before which nothing from the store draft is built (ruling Q4, 2026-09-29); itd-148 waits on the store's verbs through its blocked_by (ruling Q2).

## Deferral lapsed 2026-10-23

The deferral past v0.11.1 lapsed long ago and is withdrawn, on the old-majors triage of 2026-10-23. It stays open until itd-148 ships. The reason it carried stays in the body above.

## Deferral 2026-12-23

Deferred past v0.19.1: Still true in part: a record written through abcd's verbs or the host's file tools is now refused to an agent in a main checkout, so it no longer lands there unnoticed after the working folder reverts. A shell command run from the reverted folder still writes or commits there with nothing said. It can wait one release: naming the worktree in each command, by absolute path or git -C, is the standing practice. It waits on itd-148 (spc-42) being delivered.

## Note 2026-12-25

The written half now stands. The COMMITTING domain abcd ships to every repository says to name the tree in every command, by absolute path or `git -C <path>`, since a shell's working folder can revert to the main checkout with nothing reporting it, and a prompt naming a worktree recalls it. The enforced half does not stand: nothing refuses a shell command that leaves the tree unnamed and runs from a reverted folder, so the issue stays open.
