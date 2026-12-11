---
schema_version: 1
id: "iss-2612100530165558"
slug: "a-suspend-can-resume-a-program-s-paused"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/keymode.go"
remedy: "Stop the process with a thread-directed SIGSTOP (tgkill to the calling thread, as raise(3) does) on Linux, so the caller takes the stop before it returns and runs nothing after it until a SIGCONT."
resolution: "internal/term stops the process with a SIGSTOP sent to the calling thread on Linux (tgkill, as raise(3) does), so the thread that stops takes the stop before it returns and the suspend hook's resume runs only after a continue."
impact: fix
---

A suspend can resume a program's paused lanes before its own stop takes hold on Linux: internal/term stops the process with kill(getpid(), SIGSTOP), which Linux hands to the group leader thread, so the calling thread runs on and calls the suspend hook's resume (the drive's SIGCONT to its lanes) or even exits before the stop lands. Seen as TestTheSuspendHookRunsAroundTheStop/suspend-hook-plain exiting 0 instead of stopping on CI's ubuntu suite.

## Notes

- The mechanism above is inferred, not observed. It rests on the kernel's documented signal delivery and one CI failure. No Linux run failed on the old code and then passed on the fix.
- The test, TestTheSuspendHookRunsAroundTheStop, tells the old fault apart from the fix only when the child exits before its stop lands. If the resume runs early but the stop still lands before the child exits, the test passes on the old code too, so a green run on Linux is weaker evidence than it looks.
