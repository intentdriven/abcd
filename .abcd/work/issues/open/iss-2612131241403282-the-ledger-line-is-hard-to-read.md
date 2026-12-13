---
schema_version: 1
id: "iss-2612131241403282"
slug: "the-ledger-line-is-hard-to-read"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Render the ledger line as a short block in the drawn screens' style: one blank line before it, the verb's name as a heading, and beneath it in grey a tree (├─ └─) of labelled rows: checkout (the worktree's name, with the store named apart from it and the root-commit hash shortened, or the main checkout's path), branch, and anything else the line now carries; keep the one-line form for no colour or a pipe, and test both."
---

The ledger line every ledger verb prints on stderr is hard to read under a drawn screen. Seen by the product thinker on 13 Dec 2026 with v0.19.0, running abcd drain --dry-run then abcd drain --drive in one paste: the line abcd drain: ledger of ~/.abcd.noindex/worktrees/<root-sha>/drive-1213 on branch drive-1213 follows the dry run's closing Run line with no blank line between them, carries the ledger and the branch inline in one long sentence rather than as a grey list under the abcd drain: heading with tree connectors as the drive's own plan is drawn, and prints the whole worktree path, with its forty-character root-commit hash, as one string. The line comes from sayLedger in internal/surface/cli/cli.go (the plain render documented in commands/capture.md).
