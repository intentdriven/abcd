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
refines: [iss-2610240859590333]
remedy: "Make every record writer (capture, intent, decide, spec close and the index generator) refuse an agent session's write in a main working tree whatever the live-session count, judged by the path it would write, naming the scripts/abcd.sh ahoy worktree add command, since agents and drains do all record writing in a linked worktree (dcn-2612111200395493); extend the guard's file-tool rule to the same, so the host's Edit and Write tools are refused on record paths, new or tracked, in a main checkout. This refines iss-2610240859590333, whose resolution refuses only from two live sessions up: the explicit override its remedy asked for, for a person working alone, stays, narrowed to the person's own hand use at their terminal, and no agent session may take it, so an agent session never clears the refusal by the override, by setting it or by naming it. Add tests where one live agent session's capture in a main checkout is refused (exit 3), the same capture in a linked worktree writes, and an agent session's use of the override is refused."
resolution: "every record writer (capture, intent, decide, spec close and the index generator) now refuses an agent session's write in a main working tree whatever the live-session count, exit 3, naming the ahoy worktree add command; an agent session is told by an agent host's session marker or a stage variable, and a person at a terminal with neither is held only to the two-session count. The guard hook denies the host's file tools a record's path, new or tracked, in a main checkout the same way"
impact: fix
resolved_by:
  commit: "5df1e11956"
---

The record writers (capture, intent, decide, spec close and the index generator) refuse a main checkout only when two or more live sessions started in it, so a lone agent session, or one whose peers have ended, writes records straight into the main checkout. On 9 and 10 December agent sessions left 32 uncommitted record files there, against the standing rule that no work happens on main: 18 modified open issues (10 promoted to draft intents, 8 given decision_needed), 10 draft intents and 4 decisions. The practice abcd follows elsewhere refuses by the path written, whatever the session count: Claude Code's background sessions cannot write the shared checkout until they move into a worktree, and the refusal names the worktree (https://code.claude.com/docs/en/agent-view.md, https://code.claude.com/docs/en/worktrees.md); each agent tool (Claude Code, Codex, Cursor, Copilot's coding agent) isolates a task in its own worktree or sandbox; pre-commit's no-commit-to-branch backs it with a commit-time check (https://github.com/pre-commit/pre-commit-hooks); and GitHub flow keeps every set of changes on a branch of its own (https://docs.github.com/en/get-started/using-github/github-flow).
