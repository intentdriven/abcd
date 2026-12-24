---
id: dcn-2612232149586825
slug: the-loss-of-an-agent-s-records-in-a
date: 2026-12-23
door: two-way
risk: low
reverse: "Build the first step before the cut."
on_auto: true
---
2026-12-23 — The loss of an agent's records in a repository set up with visibility public (iss-2612232149566399) is carried past the cut after v0.19.1. It stands in the releases since v0.19.0, so this cut makes it no worse, and it was confirmed only while the cut was being tested. It is graded major, because abcd says a record is filed that the person's checkout never shows and no commit can carry. The record stays on disk until its worktree is removed, and the clean-up names the folder first. The first step of the repair refuses such a write and names the main checkout; it is built right after the release. Whether an agent may write in a main checkout whose records git ignores is a question for a later decision, which would refine dcn-2612111200395493.
