---
schema_version: 1
id: "iss-2612250401153753"
slug: "after-a-renewal-pass-a-lapsed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/renewheld.go"
remedy: "Say a lapsed reservation is lapsed whatever else failed. Where the worktrees cannot be listed, keep the row and say that it may be held on another computer; when a later listing finds no worktree here for it, drop it without the words 'no longer held'. Write a line for a worktree that git could not be asked about. Tests, failing first: a failed listing with a lapsed reservation reads lapsed; a reservation from another computer never reads as no longer held after a failed listing; a git failure in one worktree names it and drops no reservation."
---

After a renewal pass a lapsed reservation can read as held, and one still held as no longer held. When the worktrees cannot be listed, a lapsed reservation reads as held until a time already past, and a reservation held on another computer gets a row for that one pass and at the next reads as no longer held. When git fails for one worktree only, that worktree's reservation gets no line and may read as no longer held. Read in the code (internal/surface/cli/implement_heartbeat.go and internal/core/claim/renewheld.go). Any project with several worktrees has the same.
