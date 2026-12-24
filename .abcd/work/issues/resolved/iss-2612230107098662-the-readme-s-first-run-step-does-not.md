---
schema_version: 1
id: "iss-2612230107098662"
slug: "the-readme-s-first-run-step-does-not"
severity: "major"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "README.md"
remedy: "Change the README only. Say that in a plugin session the agent files the issue in a worktree of its own, that this needs a repository with at least one commit, and that the issue reaches this checkout once that branch is merged. Give abcd capture in a terminal as the way that takes one step, and say that it needs the command-line install. Add a test that runs each first-run command of the README as an agent session would. Allowing an agent to file in the main checkout when no other session is open would need a new decision."
resolution: "The README's first-issue step is abcd capture in a terminal, with the command-line install it needs, and it says that the plugin command files the issue in a worktree, needs a commit and reaches the checkout once merged. A test runs each first-run command as an agent session does."
impact: fix
resolved_by:
  commit: "55c3017bda"
---

The README's first-run step does not work as written for someone who uses the plugin. It tells them to file their first issue with /abcd:capture inside a repository they own, and then to look it up with /abcd and its id. Since 5df1e11956 (11 December 2026) abcd refuses every capture by an agent in a repository's main checkout and writes nothing. The refusal says how to go on, so the agent makes a separate worktree and files the issue there. The lookup in the person's own checkout then fails: it names the branch that holds the issue, but shows neither its status nor its next step. Nothing is lost, but the first thing a new user tries is refused. The refusal is intended (dcn-2612111200395493); the README was not changed with it.
