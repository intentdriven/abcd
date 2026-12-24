---
schema_version: 1
id: "iss-2612240840386061"
slug: "nobody-can-say-what-fills-the-disk-or"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_disk.go"
remedy: "When the gate refuses for low disk, name the three processes that wrote most in the last seconds (`proc_pid_rusage` on macOS, `/proc/<pid>/io` on Linux) and how many could not be read. Keep the free-space readings the gate takes anyway and say how fast space falls."
---

Nobody can say what fills the disk, or when the load gate's floor will be reached. The gate reads the free space when it looks and refuses below the floor, and says neither who is writing nor how fast space falls (`internal/core/implement/load_disk.go`). On 24 December 2026 free space fell from 19.8 to 12.4 GiB between 04:58 and 07:32 UTC. Looking for the cause took four alarms, a rate worked out by hand and a search for new files that ran 280 seconds without an end, about 40 minutes (estimate). The system counts the bytes each process writes and lets an account read that for its own: asked so at 08:18, it showed the writer at once, the system unpacking an app update at about 770 MB a minute (measured). Any project whose checks have a disk floor has the same.
