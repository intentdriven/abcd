---
schema_version: 1
id: "iss-2612242143500888"
slug: "no-command-says-which-commits-and-lines"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, fifteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/land.md"
remedy: "Have `abcd land` print, before it pushes and on request on its own, the commits origin does not hold and, for each line that those commits add and the head's tree no longer has, the commit, the file and the line number, with the line's text only when asked. A test pushes a branch where one commit adds a line and the next removes it, reads both commits, the file and the line number without the text, and reads the text when asked."
---

No command says which commits and lines a push makes public for the first time, so it is worked out by hand at each reading. A push carries every commit that origin does not hold yet, and with it the lines that a later commit removed again, which the final diff does not show. On 24 December 2026 a reader worked this out twice for one landing. Such a line may have been taken out on purpose, so a list of them should say where each one is and not repeat it unasked. Any project with a public repository has the same.
