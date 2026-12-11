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
remedy: "Make every record writer refuse a main working tree whatever the live-session count, judged by the path it would write, with no override, naming the scripts/abcd.sh ahoy worktree add command; extend the guard's file-tool rule to the same, so the host's Edit and Write tools are refused on tracked record paths in a main checkout; add a test where one live session's capture in a main checkout is refused (exit 3) and the same capture in a linked worktree writes. In a repository where the person works alone at a terminal in a single checkout, the refusal still applies and names the worktree command: that is the product choice, made to match the agent tools' practice."
---

The record writers (capture, intent, decide, spec close and the index generator) refuse a main checkout only when two or more live sessions started in it, so a lone agent session, or one whose peers have ended, writes records straight into the main checkout. On 9 and 10 December agent sessions left 32 uncommitted record files there, against the standing rule that no work happens on main: 18 modified open issues (10 promoted to draft intents, 8 given decision_needed), 10 draft intents and 4 decisions. The practice abcd follows elsewhere refuses by the path written, whatever the session count: Claude Code's background sessions cannot write the shared checkout until they move into a worktree, and the refusal names the worktree (https://code.claude.com/docs/en/agent-view.md, https://code.claude.com/docs/en/worktrees.md); each agent tool (Claude Code, Codex, Cursor, Copilot's coding agent) isolates a task in its own worktree or sandbox; pre-commit's no-commit-to-branch backs it with a commit-time check (https://github.com/pre-commit/pre-commit-hooks); and GitHub flow keeps every set of changes on a branch of its own (https://docs.github.com/en/get-started/using-github/github-flow).
