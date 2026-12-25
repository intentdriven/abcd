---
schema_version: 1
id: "iss-2612241043235799"
slug: "the-disk-floor-cannot-be-raised-for-a"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_limits.go"
remedy: "Take the disk floor into the same command: a value above the computed floor only, for all sessions of the account (another account sets its own), with a reason, lapsing and reset like the others, and named in the waiting line. Test, failing first: a raised floor above the free space refuses a run that the computed floor admits, and a value below the computed floor is refused."
---

The disk floor cannot be raised for a while. `abcd implement load limit` moves five of the gate's limits the safer way for a day at most, and the disk floor is not among them: it follows the person's `load.preflights` alone (`internal/core/implement/load_limits.go`, `load_disk.go`). On 24 December 2026, after the system had dropped a local snapshot at about 11 GiB free, the sessions on one computer agreed to start nothing below 17 GiB and to stop below 14, while the gate went on refusing only below 12. The figures stood in three handover notes and one note for the other account, and each session had to read the free space itself. No run slipped through, since everything was paused. Any computer with more than one session has the same.
