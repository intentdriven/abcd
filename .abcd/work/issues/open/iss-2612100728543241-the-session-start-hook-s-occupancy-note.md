---
schema_version: 1
id: "iss-2612100728543241"
slug: "the-session-start-hook-s-occupancy-note"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "fix of the status-line lane's session-start reset, run-2612090641027245 lane-2 at c6b182a, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_occupancy.go"
remedy: "Give noteOccupancy the hook's ctx and use gitutil's context form for the toplevel lookup and the machine's ReadTableContext for the table, with a test that a stalled git and a blocking table both return within the budget, the same budget the session-start hook already holds its other reads to."
---

The session-start hook's occupancy note (noteOccupancy) still makes an unbounded git toplevel lookup and an unbounded process-table read, one step before the mode reset that the status-line lane now binds to the hook's budget, so a stalled git or a slow process table can still run the hook past its budget at that earlier step; noteOccupancy takes no context, so the bounded forms already in the tree cannot be used without changing its signature and its call site.
