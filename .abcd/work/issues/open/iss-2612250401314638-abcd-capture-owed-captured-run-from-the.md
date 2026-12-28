---
schema_version: 1
id: "iss-2612250401314638"
slug: "abcd-capture-owed-captured-run-from-the"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/findings/records.go"
remedy: "Look in the repository's own linked worktrees too, or name in the refusal the worktree that holds the issue. A test files an issue in a linked worktree and settles a finding with it from the main checkout."
---

`abcd capture owed --captured` run from the main checkout refuses an issue that was filed in a linked worktree. The lookup reads the default branch, the checkout it runs in and the session's start copy, and no other worktree (read in internal/core/findings/records.go). Any project that uses worktrees has the same.

## Met again 2026-12-28

The hook that asks for a finding to be captured prints the command capture owed, handle, --captured, issue. Run as printed from the main checkout, it refused an issue captured in a linked worktree (no ledger the default branch or this checkout holds); run from that worktree it worked.
