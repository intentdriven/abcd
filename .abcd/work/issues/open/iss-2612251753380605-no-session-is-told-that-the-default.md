---
schema_version: 1
id: "iss-2612251753380605"
slug: "no-session-is-told-that-the-default"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-third round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/announce.md"
remedy: "Have the block that abcd adds to a prompt say once, with no network call, that origin's default branch as last fetched has gained commits the current branch lacks since the session's last prompt. Test, failing first: the first prompt after the tracked default branch moves carries the line, and the next does not."
---

Sessions that work side by side learn that the default branch has moved only when somebody tells them.

After a landing, each session with a branch of its own has to join the new default branch before its full run is of use. A session may post `abcd announce merged`, and `abcd status` lists it, but nothing puts the news in front of a session that does not ask. On 25 December 2026 one account told six sessions one by one and checked 15 branches by hand for a single merge base (reported). Any project with more than one session at work has the same.
