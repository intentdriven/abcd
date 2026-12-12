---
schema_version: 1
id: "iss-2612111249517667"
slug: "testthesuspendhookrunsaroundthestop"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "CI for PR 2079"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/keymode_child_test.go"
remedy: "Find why the plain suspend-hook job can run its hook and exit 0 without the shell's blocking WUNTRACED Wait4 (internal/term/keymode_child_test.go, the suspend cases) ever reporting a stop: check whether the job really stops itself after its hook, and whether anything resumes it before the shell has collected the stop; fix the ordering, not the wait."
wontfix_reason: "Duplicate of iss-2612100530165558: the same plain suspend-hook flake on Linux was fixed by bd5add4d5 (SIGSTOP aimed at the calling thread with tgkill), which reached main with the post-v0.18.3 code bundle before this branch's matching fix could land."
duplicates: [iss-2612100530165558]
---

TestTheSuspendHookRunsAroundTheStop/suspend-hook-plain in internal/term failed once on the CI ubuntu suite for PR 2079, a records-only change that touches no code (workflow run 48782066629, 2026-12-11, first attempt; read from its failed-job log before the rerun). The test's shell exited 3 (wait status 768) after printing that the job's wait status was 0 where it wanted stopped: the hook ran around the stop, then the job exited 0 and the shell's Wait4, which blocks with WUNTRACED until the job stops or exits, never saw a stop. So the job did not stay stopped long enough to be reported, or never stopped. It passes on other runs, so it is a timing flake in the pty suspend test, and the cause is not yet known.

## Grounds

- declined: Duplicate of iss-2612100530165558: the same plain suspend-hook flake on Linux was fixed by bd5add4d5 (SIGSTOP aimed at the calling thread with tgkill), which reached main with the post-v0.18.3 code bundle before this branch's matching fix could land.
