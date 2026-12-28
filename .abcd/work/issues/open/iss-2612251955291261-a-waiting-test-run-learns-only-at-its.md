---
schema_version: 1
id: "iss-2612251955291261"
slug: "a-waiting-test-run-learns-only-at-its"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "a building agent's report from the test runs made for a release, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "As a wait begins, write a trial file where the hold goes, in the way the hold is written (a temporary file, then a rename), and remove it. If that fails, refuse at once with the cause and the file names a sandbox has to allow in ~/.abcd.noindex. The page that documents the wait should also say which files there a sandbox profile must let through, the temporary one among them. To cover the change, give a wait that would have to queue a stand-in folder which holds the lock file and admits no new file, and expect it to stop before it first sleeps."
---

A waiting test run finds out that it cannot write its hold only when its turn comes. `abcd implement load --wait` takes a lock in `~/.abcd.noindex/` at its looks, but writes the hold there, by way of a temporary `.abcd-tmp-<hex>` file, only at the look that would admit it, and nothing tries that write earlier. On 25 December 2026 this happened to two runs inside a sandbox. Each had queued for some two hours when it was refused permission to write the hold, and it ended with status 1, so all that queueing bought nothing. The sandbox profiles allowed the load gate's files but not the temporary one. Two more runs with the same fault in their profile, found by reading it, were restarted after some 90 minutes of waiting. A changed owner or a folder made read-only would likely end the same way (not tried). A disk short of room would not: the disk floor check refuses that at the first look, and again before the gate opens. The error belongs in the first second of the wait. Related, and asking for something else: iss-2612231149523197 (compile the tests before queueing) and iss-2612240110361325 (keep test runs off the person's settings).
