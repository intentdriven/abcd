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
