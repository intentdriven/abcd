---
schema_version: 1
id: "iss-2612251753331490"
slug: "a-longer-file-name-is-taken-for-a-stop"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-third round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/allowonce.go"
remedy: "Where the guard cannot place a write, match a reserved name only as a whole part of a path (the name itself, or the name with its number), and have the refusal say which word matched and that the place of the write is unknown. Test, failing first: a write of a longer name after an unset variable is allowed, and a write of the stop folder's own name after it is still refused."
---

An agent may write a file of its own whose name starts with the stop folder's name and has more letters after it. It is then told that it writes or removes a stop file, and that lifting a stop is for the person.

This happens when the guard cannot tell from the line where the write goes: the folder is in a variable that the line does not set, or that it sets from the output of a command. The rule then asks only whether the letters of a reserved name stand anywhere in the line (`stopStoreSignal` and `stopStoreUse` in `internal/core/guard/allowonce.go`). Judged with `abcd guard check` on 25 December 2026: the longer name after an unset variable is refused, the same longer name written out is allowed, and an unrelated name after the same variable is allowed. The refusal names neither the word it matched nor the file, so the agent cannot see that a new name for its own file would be enough. Any project whose own file names share that beginning has the same.
