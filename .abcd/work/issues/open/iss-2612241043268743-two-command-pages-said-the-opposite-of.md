---
schema_version: 1
id: "iss-2612241043268743"
slug: "two-command-pages-said-the-opposite-of"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands"
remedy: "For each changed sentence that names a command, give the author the sentences on the other pages that name the same command: a search and no judgement, since the pages are in one folder and command names stand in backticks. Test, failing first: a changed sentence naming `ahoy worktree prune` brings up the sentence of the other page."
---

Two command pages said the opposite of each other, and only a reviewer saw it. A sentence written on the page of `implement` said that a run's bundle is archived before `abcd ahoy worktree prune` removes the worktree; the page of `ahoy` says that such a file stops the archive and keeps the worktree. The author had not looked at the second page, and it took one more round with the code reviewer, about 6 minutes. Any project with more than one page on the same command has the same.
