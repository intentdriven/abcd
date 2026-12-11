---
schema_version: 1
id: "iss-2612111035265445"
slug: "the-record-writers-capture-intent-decide"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "conversation: the person asked why records were written to main"
origin: researcher-authored
production_mode: hand-written
remedy: "Make every record writer refuse a main working tree whatever the live-session count, judged by the path it would write, with no override, naming the scripts/abcd.sh ahoy worktree add command; extend the guard's file-tool rule to the same, so the host's Edit and Write tools are refused on tracked record paths in a main checkout; add a test where one live session's capture in a main checkout is refused (exit 3) and the same capture in a linked worktree writes."
---

The record writers (capture, intent, decide, spec close and the index generator) refuse a main checkout only when two or more live sessions started in it, so a lone agent session, or one whose peers have ended, writes records straight into the main checkout. On 9 and 10 December agent sessions left 28 uncommitted record edits there (a batch of 14 capture promotes that minted 10 draft intents, and four decisions), against the standing rule that no work happens on main. The practice abcd follows elsewhere refuses by the path written, whatever the session count: Claude Code's background sessions cannot write the shared checkout until they move into a worktree, and the refusal names the worktree; each agent tool (Claude Code, Codex, Cursor, Copilot's coding agent) isolates a task in its own worktree or sandbox; and pre-commit's no-commit-to-branch backs it with a commit-time check. Primary sources are listed in the local SOTA note sota-main-writes-1211.md.
