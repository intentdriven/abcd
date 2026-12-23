---
schema_version: 1
id: "iss-2612230003149663"
slug: "an-agent-landing-a-lane-can-waste-a"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/implement.md"
remedy: "Name an ignored path in commands/implement.md, commands/build.md and the wait's message in land.go: make preflight > .abcd/.work.local/logs/preflight.log 2>&1. Have make preflight print one line before its first stage when the tree is not clean, saying that this run will give no receipt and naming the first path. Do not refuse such a run: running the gates on uncommitted work is a use kept on purpose."
---

An agent landing a lane can waste a whole preflight, because the pages tell it to keep the output in a file and do not say where. If it redirects the output into the lane's worktree, that file makes the tree unclean before the run starts, so every stage runs and a full pass gives no receipt. Nothing says so until the end. No such case is on record.
