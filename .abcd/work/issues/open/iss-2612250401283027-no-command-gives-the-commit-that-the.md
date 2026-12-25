---
schema_version: 1
id: "iss-2612250401283027"
slug: "no-command-gives-the-commit-that-the"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/land.md"
remedy: "Add one command that prints the commit the queue tests for a pull request, shows that it holds the default branch and the pull request's head, and waits until the pull request lands or drops out. A test uses a stand-in forge: a queued entry, one that lands and one that drops out."
refines: [iss-2610161639025702]
---

No command gives the commit that the merge queue is testing for a pull request, so sessions watch the queue by hand and merge its commit early to start their full runs before the landing. On 24 December 2026 this saved about an hour (reported). Any project with a merge queue has the same.
