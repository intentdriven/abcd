---
schema_version: 1
id: "iss-2612231758299622"
slug: "a-session-that-runs-abcd-agents-held"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/agents_held.go"
remedy: "Refuse at once with exit 2 (`agents/held-unreadable`) a folder with no `subagents` folder but `.jsonl` files at its top: a project's folder. The exit wakes the session; a line on standard error alone wakes nobody. Then print the opening line after the first scan, saying what was found: no transcript yet, or how many were read and each one not read, with its reason. Later, one line only when a name joins the unread. An empty session folder is still watched. Tests, seen failing first, with the sleep stood in: a project's folder exits 2 with no poll; an empty session folder's opening line says no transcript is there yet."
---

A session that runs `abcd agents held --watch` in the background hears nothing when the folder it gave holds no sub-agent's transcript, or holds one that cannot be read, and takes the silence for nothing held. A held sub-agent then waits until somebody looks. The loop in `newAgentsHeldCommand` draws the report only when a call is held, so what `heldcall.Scan` says it did not read is dropped at every poll. The bare form does warn. The likely mistake is giving the project's transcript folder instead of the session's: it opens, so nothing is refused. A missing folder is refused, and a watch that reads its session's transcripts is not affected. The chance is estimated as low to medium; this was not seen to happen. Read in the code; no test or command was run.
