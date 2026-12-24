---
schema_version: 1
id: "iss-2612240840363326"
slug: "a-pause-for-the-whole-computer-is-a"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Add `abcd implement load pause \"<reason>\" --until <time>` at the load gate: every run of every account waits there and says that a pause stands and until when, and the pause ends by itself. The reason is shown only in the account that set it. Setting it only holds runs back, so it needs no permission, and it never stops a run that has begun. The pause is a process that waits until its end time and says in its arguments that it is a pause and until when, which every account's gate reads in the process table as it reads waiters today; it lasts a day at most. The command starts the waiting process without the reason and keeps the reason in its own account's home. A test puts such a process of another account in a stand-in table and sees a run wait and name it."
---

A pause for the whole computer is a message, and it holds only where it is read. On 24 December 2026 builds had to stop in both accounts of one computer. One stopped by message within minutes. The other was told by a note file: it started another group of checks nine minutes after the note was written and read it after about 34 minutes, and two builds that abcd starts by itself broke the pause unseen. abcd has no command for this, and the load gate reads another account's runs from the process table alone and no file another account can write (`internal/core/implement/load_wait.go`), so a pause kept in one account's home would not reach the other. Any computer with more than one session or account has the same.
