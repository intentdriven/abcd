---
id: dcn-2612251244308318
slug: the-shell-guard-s-delete-proof-never
date: 2026-12-25
files: ["internal/core/sweep/deleteproof.go"]
on_auto: true
---
2026-12-25 — The shell guard's delete proof never proves abcd's worktree store, a folder that holds it, or a repository's folder directly in it that is not empty or cannot be read. It judges these by path alone, before it asks git anything.
