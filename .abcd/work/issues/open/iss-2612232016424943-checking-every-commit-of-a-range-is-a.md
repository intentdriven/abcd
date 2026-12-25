---
schema_version: 1
id: "iss-2612232016424943"
slug: "checking-every-commit-of-a-range-is-a"
severity: "nitpick"
category: "future-work-seed"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Add a command that runs one named check on each commit of a range, one at a time, on a copy and through the load gate, and names the first commit that fails it."
---

Checking every commit of a range is a loop written by hand. On 23 December 2026 a build and a word scan were run for each commit of a range in such a loop, and no command for either was found. iss-2612231104011725 asks that the range check search messages and added lines for branch names, which would cover one kind of word and no build. Any project whose commits must each stand alone has the same.
