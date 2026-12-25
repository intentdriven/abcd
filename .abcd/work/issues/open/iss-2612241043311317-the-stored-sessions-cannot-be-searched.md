---
schema_version: 1
id: "iss-2612241043311317"
slug: "the-stored-sessions-cannot-be-searched"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/history.md"
remedy: "Add a search to `abcd history`: a word, optionally a day or a range of days, answered from the stored, redacted sessions with the time, who spoke and a short piece of the line. Test, failing first: of two stored sessions, one holds the word, and the search names that one with its time."
---

The stored sessions cannot be searched for a word. `abcd history` lists and shows a stored session and has no search (`commands/history.md`). On 24 December 2026, to find every crash and loss since October, five small scripts were written over the session logs; two first searches ran for minutes and were stopped, a better one took 51 seconds for 94 logs, about 40 minutes in all (estimate). The same day the logs were searched by hand for who had run one command. Any project that keeps its sessions has the same.
