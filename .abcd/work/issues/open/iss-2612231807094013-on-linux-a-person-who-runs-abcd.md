---
schema_version: 1
id: "iss-2612231807094013"
slug: "on-linux-a-person-who-runs-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/dashboard/proc.go"
remedy: "In `sameProcess`, keep pid, start time and path as the identity, and for the path alone also accept the two names an update gives the recorded file in its own folder, `.<name>.old` and `.<name>.previous`, each with or without ` (deleted)`; `stop`, `status` and the wait for the exit then follow. Do not drop the path: a run file outlives a reboot, and start times count from boot. Test, seen failing first: recorded `/x/abcd` matches `/x/.abcd.old (deleted)` and `/x/.abcd.previous`, and refuses `/y/.abcd.old (deleted)` and `/x/.other.old (deleted)`. A Linux CI test with a really renamed helper settles the kernel's answer."
---

On Linux, a person who runs `abcd dashboard stop` after `abcd update` is told that the dashboard was not running, while the old server goes on listening on their Tailscale network. The update renames the running file to `.abcd.old` before it puts the new one in place (a drive's own update keeps it as `.abcd.previous`). `executableOf` only cuts ` (deleted)`, so `sameProcess` sees another path, removes the run file and signals nothing. No abcd command can then stop that server; a kill or a restart ends it. It needs a dashboard started from the file the update replaces. macOS is not affected, nor a file replaced by a rename over its own name. Since v0.13.1. The kernel's answer was reasoned from how a rename works and was not run on Linux.

Added 24 December 2026, from a comparison of all the open records with each other: The terminal installer change (iss-2612231250221413) renames an unrecorded program to abcd.before-install, or a numbered name. A dashboard running from it would look stopped on Linux. The dashboard check (iss-2612231807094013) must also accept those names, only in the recorded file's folder, with or without ' (deleted)'. Whichever is built second adds this. Test one renamed file and the same name in another folder.
